package httpapi_test

// Testes de integração: sobem a API inteira contra um PostgreSQL real.
// Rodam quando TEST_DATABASE_URL está definida (no CI, um serviço postgres do GitHub Actions).

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"osonline/internal/auth"
	"osonline/internal/database"
	"osonline/internal/domain"
	"osonline/internal/httpapi"
	"osonline/internal/seed"
	"osonline/internal/store"
)

var (
	srv *httptest.Server
	db  *sql.DB
)

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		fmt.Println("TEST_DATABASE_URL não definida: pulando testes de integração")
		os.Exit(0)
	}
	ctx := context.Background()
	var err error
	db, err = database.Open(ctx, url)
	if err != nil {
		panic(err)
	}
	if _, err := db.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		panic(err)
	}
	if err := database.Migrate(ctx, db); err != nil {
		panic(err)
	}
	// TrustedProxyHops=1 simula o Render: o último IP do X-Forwarded-For é o do proxy.
	api := httpapi.New(store.New(db), auth.NewIssuer(strings.Repeat("t", 32), time.Hour),
		httpapi.Options{PasswordIterations: 1000, TrustedProxyHops: 1,
			CreateDemo: func(ctx context.Context) (domain.User, error) { return seed.CreateDemo(ctx, db, store.New(db)) }})
	static := fstest.MapFS{"index.html": {Data: []byte("<html>spa</html>")}}
	srv = httptest.NewServer(api.Handler(static))
	code := m.Run()
	srv.Close()
	db.Close()
	os.Exit(code)
}

type client struct {
	t     *testing.T
	token string
	ip    string
}

var ipCounter struct {
	sync.Mutex
	n int
}

// Cada cliente usa um IP diferente para não esbarrar no rate limit entre testes.
func newClient(t *testing.T) *client {
	ipCounter.Lock()
	defer ipCounter.Unlock()
	ipCounter.n++
	return &client{t: t, ip: fmt.Sprintf("10.0.%d.%d", ipCounter.n/250, ipCounter.n%250+1)}
}

func (c *client) do(method, path string, body any, out any) int {
	c.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, srv.URL+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", c.ip)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		json.NewDecoder(res.Body).Decode(out)
	}
	return res.StatusCode
}

func (c *client) expect(want int, method, path string, body, out any) {
	c.t.Helper()
	if got := c.do(method, path, body, out); got != want {
		c.t.Fatalf("%s %s: status %d, esperado %d", method, path, got, want)
	}
}

type authResp struct {
	Token string `json:"token"`
	User  struct {
		OrgID   string `json:"org_id"`
		OrgName string `json:"org_name"`
	} `json:"user"`
}

type order struct {
	ID           string   `json:"id"`
	Number       int      `json:"number"`
	Status       string   `json:"status"`
	NextStatuses []string `json:"next_statuses"`
	TrackingCode string   `json:"tracking_code"`
	PriceCents   int64    `json:"price_cents"`
	Diagnosis    string   `json:"diagnosis"`
	Customer     struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Phone string `json:"phone"`
	} `json:"customer"`
	Events []struct {
		Kind       string `json:"kind"`
		Status     string `json:"status"`
		Note       string `json:"note"`
		AuthorName string `json:"author_name"`
	} `json:"events"`
}

type orderPage struct {
	Items      []order `json:"items"`
	NextCursor string  `json:"next_cursor"`
}

var emailSeq struct {
	sync.Mutex
	n int
}

func registerOrg(t *testing.T, name string) *client {
	emailSeq.Lock()
	emailSeq.n++
	email := fmt.Sprintf("dono%d-%d@teste.dev", emailSeq.n, time.Now().UnixNano())
	emailSeq.Unlock()
	c := newClient(t)
	var res authResp
	c.expect(201, "POST", "/api/auth/register", map[string]string{
		"org_name": name, "name": "Dono", "email": email, "password": "senha-forte-1",
	}, &res)
	c.token = res.Token
	return c
}

func newOrder(c *client) order {
	var o order
	c.expect(201, "POST", "/api/orders", map[string]any{
		"customer":       map[string]string{"name": "Maria", "phone": "(85) 99999-0000"},
		"device":         "iPhone 12",
		"reported_issue": "Tela quebrada",
		"price_cents":    50000,
	}, &o)
	return o
}

func TestFullOrderLifecycle(t *testing.T) {
	c := registerOrg(t, "Loja Fluxo")
	o := newOrder(c)

	if o.Number != 1 || o.Status != "recebido" || len(o.TrackingCode) != 10 {
		t.Fatalf("ordem inicial inesperada: %+v", o)
	}
	if len(o.Events) != 1 || o.Events[0].AuthorName != "Dono" {
		t.Fatalf("evento inicial inesperado: %+v", o.Events)
	}

	// Pular etapas não pode.
	c.expect(409, "POST", "/api/orders/"+o.ID+"/status", map[string]string{"status": "entregue"}, nil)

	diag := "Display danificado"
	c.expect(200, "PATCH", "/api/orders/"+o.ID, map[string]any{"diagnosis": diag, "price_cents": 65000}, &o)
	if o.Diagnosis != diag || o.PriceCents != 65000 {
		t.Fatalf("patch não aplicado: %+v", o)
	}

	for _, s := range []string{"em_analise", "aguardando_aprovacao", "em_reparo", "pronto", "entregue"} {
		c.expect(200, "POST", "/api/orders/"+o.ID+"/status", map[string]string{"status": s, "note": "ok " + s}, &o)
		if o.Status != s {
			t.Fatalf("status %s não aplicado", s)
		}
	}
	// 6 mudanças de status + 1 mudança de valor (PATCH de R$ 500 para R$ 650, RN06).
	if len(o.NextStatuses) != 0 || len(o.Events) != 7 {
		t.Fatalf("ordem entregue deveria ser final com 7 eventos: %+v", o)
	}

	var st struct {
		Open             int   `json:"open"`
		DeliveredLast30d int   `json:"delivered_last_30d"`
		Revenue          int64 `json:"revenue_last_30d_cents"`
	}
	c.expect(200, "GET", "/api/stats", nil, &st)
	if st.DeliveredLast30d != 1 || st.Revenue != 65000 || st.Open != 0 {
		t.Fatalf("stats inesperadas: %+v", st)
	}

	// Link público: funciona sem login, ignora caixa e não expõe quem mexeu na ordem.
	anon := newClient(t)
	var pub struct {
		ShopName string `json:"shop_name"`
		Status   string `json:"status"`
		Events   []struct {
			AuthorName string `json:"author_name"`
		} `json:"events"`
	}
	anon.expect(200, "GET", "/api/public/orders/"+strings.ToLower(o.TrackingCode), nil, &pub)
	if pub.ShopName != "Loja Fluxo" || pub.Status != "entregue" || len(pub.Events) != 6 {
		t.Fatalf("rastreio inesperado: %+v", pub)
	}
	for _, e := range pub.Events {
		if e.AuthorName != "" {
			t.Fatal("rastreio público não pode expor nome do funcionário")
		}
	}
	anon.expect(404, "GET", "/api/public/orders/NAOEXISTE1", nil, nil)
}

func TestTenantIsolation(t *testing.T) {
	a := registerOrg(t, "Loja A")
	b := registerOrg(t, "Loja B")
	oa := newOrder(a)

	b.expect(404, "GET", "/api/orders/"+oa.ID, nil, nil)
	b.expect(404, "PATCH", "/api/orders/"+oa.ID, map[string]any{"price_cents": 1}, nil)
	b.expect(404, "POST", "/api/orders/"+oa.ID+"/status", map[string]string{"status": "em_analise"}, nil)

	var list orderPage
	b.expect(200, "GET", "/api/orders", nil, &list)
	if len(list.Items) != 0 {
		t.Fatalf("loja B enxergou %d ordens da loja A", len(list.Items))
	}

	// Usar cliente de outra empresa ao abrir ordem também é barrado.
	b.expect(422, "POST", "/api/orders", map[string]any{
		"customer_id": oa.Customer.ID, "device": "X", "reported_issue": "Y",
	}, nil)

	// Numeração é por empresa: a primeira ordem da B também é a nº 1.
	ob := newOrder(b)
	if ob.Number != 1 {
		t.Fatalf("numeração deveria ser por empresa, veio %d", ob.Number)
	}
}

func TestConcurrentOrderNumbersAreUnique(t *testing.T) {
	c := registerOrg(t, "Loja Concorrente")
	const n = 15
	numbers := make(chan int, n)
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			numbers <- newOrder(c).Number
		}()
	}
	wg.Wait()
	close(numbers)
	seen := map[int]bool{}
	for num := range numbers {
		if seen[num] {
			t.Fatalf("número %d repetido", num)
		}
		seen[num] = true
	}
	for i := 1; i <= n; i++ {
		if !seen[i] {
			t.Fatalf("número %d faltando: sequência deveria ser 1..%d sem buracos", i, n)
		}
	}
}

func TestAuthAndValidation(t *testing.T) {
	anon := newClient(t)
	anon.expect(401, "GET", "/api/orders", nil, nil)
	anon.token = "token.invalido.aqui"
	anon.expect(401, "GET", "/api/me", nil, nil)

	c := registerOrg(t, "Loja Validação")
	c.expect(422, "POST", "/api/orders", map[string]any{"device": "", "reported_issue": ""}, nil)
	c.expect(400, "POST", "/api/orders", map[string]any{"campo_estranho": true}, nil)
	c.expect(404, "GET", "/api/orders/nao-e-uuid", nil, nil)
	c.expect(422, "POST", "/api/orders/nao-e-uuid/status", map[string]string{"status": "voando"}, nil)

	var e struct {
		Error struct {
			Fields map[string]string `json:"fields"`
		} `json:"error"`
	}
	newClient(t).expect(422, "POST", "/api/auth/register",
		map[string]string{"org_name": "", "name": "x", "email": "sem-arroba", "password": "123"}, &e)
	for _, f := range []string{"org_name", "email", "password"} {
		if e.Error.Fields[f] == "" {
			t.Errorf("faltou erro no campo %s: %+v", f, e.Error.Fields)
		}
	}
}

func TestLoginAndDuplicateEmail(t *testing.T) {
	c := newClient(t)
	body := map[string]string{"org_name": "Loja Login", "name": "Ana", "email": "Ana@Login.dev", "password": "senha-forte-1"}
	c.expect(201, "POST", "/api/auth/register", body, nil)
	c.expect(409, "POST", "/api/auth/register", map[string]string{
		"org_name": "Outra", "name": "Ana", "email": "ana@login.dev", "password": "senha-forte-1"}, nil)

	var res authResp
	c.expect(200, "POST", "/api/auth/login", map[string]string{"email": "ANA@login.dev", "password": "senha-forte-1"}, &res)
	if res.Token == "" || res.User.OrgName != "Loja Login" {
		t.Fatalf("login inesperado: %+v", res)
	}
	c.expect(401, "POST", "/api/auth/login", map[string]string{"email": "ana@login.dev", "password": "errada-123"}, nil)
	c.expect(401, "POST", "/api/auth/login", map[string]string{"email": "ninguem@login.dev", "password": "errada-123"}, nil)
}

func TestLoginRateLimit(t *testing.T) {
	c := newClient(t)
	got429 := false
	for range 15 {
		if c.do("POST", "/api/auth/login", map[string]string{"email": "x@y.z", "password": "12345678"}, nil) == 429 {
			got429 = true
			break
		}
	}
	if !got429 {
		t.Fatal("esperava 429 depois de muitas tentativas de login")
	}
}

// R01: cada visitante ganha a própria assistência demo; ninguém vê o que o outro escreveu.
func TestDemoIsPrivatePerVisitor(t *testing.T) {
	newDemo := func() *client {
		c := newClient(t)
		var res authResp
		c.expect(201, "POST", "/api/demo", nil, &res)
		c.token = res.Token
		return c
	}
	a, b := newDemo(), newDemo()

	var la, lb orderPage
	a.expect(200, "GET", "/api/orders?limit=100", nil, &la)
	b.expect(200, "GET", "/api/orders?limit=100", nil, &lb)
	if len(la.Items) != 12 || len(lb.Items) != 12 {
		t.Fatalf("cada demo deveria ter 12 ordens: %d e %d", len(la.Items), len(lb.Items))
	}
	// O que A faz não aparece para B.
	a.expect(201, "POST", "/api/orders", map[string]any{
		"customer": map[string]string{"name": "Texto ofensivo"}, "device": "X", "reported_issue": "Y",
	}, nil)
	b.expect(200, "GET", "/api/orders?limit=100&q=ofensivo", nil, &lb)
	if len(lb.Items) != 0 {
		t.Fatal("demo de um visitante vazou para outro")
	}
	b.expect(404, "GET", "/api/orders/"+la.Items[0].ID, nil, nil)

	var me struct {
		Email  string `json:"email"`
		IsDemo bool   `json:"is_demo"`
	}
	a.expect(200, "GET", "/api/me", nil, &me)
	if !me.IsDemo || !strings.HasSuffix(me.Email, ".invalid") {
		t.Fatalf("usuário demo inesperado: %+v", me)
	}
	// Não existe senha que entre numa conta demo.
	for _, pw := range []string{"", "!", "demo1234", "!demo"} {
		newClient(t).expect(401, "POST", "/api/auth/login", map[string]string{"email": me.Email, "password": pw}, nil)
	}
}

func TestDemoCleanupRemovesOldAndCapsActive(t *testing.T) {
	ctx := context.Background()
	st := store.New(db)
	if _, err := db.Exec(`DELETE FROM organizations WHERE is_demo`); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		if _, err := seed.CreateDemo(ctx, db, st); err != nil {
			t.Fatal(err)
		}
	}
	// Uma demo "antiga": criada há 7 horas.
	if _, err := db.Exec(`UPDATE organizations SET created_at = now() - interval '7 hours'
		WHERE id = (SELECT id FROM organizations WHERE is_demo ORDER BY created_at LIMIT 1)`); err != nil {
		t.Fatal(err)
	}
	removed, err := seed.CleanupDemos(ctx, db, 6*time.Hour, 2)
	if err != nil {
		t.Fatal(err)
	}
	var left, real int
	db.QueryRow(`SELECT count(*) FROM organizations WHERE is_demo`).Scan(&left)
	db.QueryRow(`SELECT count(*) FROM organizations WHERE NOT is_demo`).Scan(&real)
	// 1 removida por idade + 1 pelo limite de 2 ativas.
	if removed != 2 || left != 2 {
		t.Fatalf("removidas %d, restaram %d; esperava 2 e 2", removed, left)
	}
	if real == 0 {
		t.Fatal("a limpeza não pode tocar em contas reais")
	}
}

func TestDemoDisabledReturns404(t *testing.T) {
	api := httpapi.New(store.New(db), auth.NewIssuer(strings.Repeat("t", 32), time.Hour),
		httpapi.Options{PasswordIterations: 1000})
	s := httptest.NewServer(api.Handler(fstest.MapFS{}))
	defer s.Close()
	res, err := http.Post(s.URL+"/api/demo", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 404 {
		t.Fatalf("sem demo configurada deveria ser 404, veio %d", res.StatusCode)
	}
}

func TestHealthAndSPAFallback(t *testing.T) {
	c := newClient(t)
	c.expect(200, "GET", "/healthz", nil, nil)
	c.expect(404, "GET", "/api/nao-existe", nil, nil)
	res, err := http.Get(srv.URL + "/ordens/qualquer-coisa")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var b bytes.Buffer
	b.ReadFrom(res.Body)
	if res.StatusCode != 200 || !strings.Contains(b.String(), "spa") {
		t.Fatalf("rota do React deveria cair no index.html: %d %q", res.StatusCode, b.String())
	}
}

// ---------------------------------------------------------------------------
// Sprint 1: testes de regressão. Cada um reproduz um defeito de docs/04-qualidade.md.
// ---------------------------------------------------------------------------

// DEF-01: o IP do cliente vem do que o proxy confiável acrescentou (último item do
// X-Forwarded-For), não do que o próprio cliente escreveu no header.
func TestRateLimitCannotBeSpoofedWithForwardedFor(t *testing.T) {
	c := newClient(t)
	got429 := false
	for i := range 15 {
		// O atacante troca o primeiro IP a cada tentativa; o proxy sempre acrescenta o real.
		c.ip = fmt.Sprintf("6.6.6.%d, 172.31.255.9", i)
		if c.do("POST", "/api/auth/login", map[string]string{"email": "x@y.z", "password": "12345678"}, nil) == 429 {
			got429 = true
			break
		}
	}
	if !got429 {
		t.Fatal("trocar o X-Forwarded-For não pode zerar o rate limit")
	}
}

// DEF-03: ordem entregue ou cancelada não aceita mais mudança de valor ou diagnóstico.
func TestFinalizedOrderIsReadOnly(t *testing.T) {
	c := registerOrg(t, "Loja Finalizada")
	o := newOrder(c)
	c.expect(200, "POST", "/api/orders/"+o.ID+"/status", map[string]string{"status": "cancelado"}, nil)

	var e struct {
		Error struct{ Code string } `json:"error"`
	}
	c.expect(409, "PATCH", "/api/orders/"+o.ID, map[string]any{"price_cents": 1}, &e)
	if e.Error.Code != "order_finalized" {
		t.Fatalf("código de erro inesperado: %q", e.Error.Code)
	}
	c.expect(409, "PATCH", "/api/orders/"+o.ID, map[string]any{"diagnosis": "x"}, nil)

	var after order
	c.expect(200, "GET", "/api/orders/"+o.ID, nil, &after)
	if after.PriceCents != 50000 {
		t.Fatalf("valor de ordem finalizada mudou para %d", after.PriceCents)
	}
}

// DEF-04: toda mudança de valor fica no histórico interno, e não vaza no link público.
func TestPriceChangeIsAudited(t *testing.T) {
	c := registerOrg(t, "Loja Auditoria")
	o := newOrder(c) // R$ 500,00
	c.expect(200, "POST", "/api/orders/"+o.ID+"/status", map[string]string{"status": "em_analise"}, nil)
	c.expect(200, "POST", "/api/orders/"+o.ID+"/status", map[string]string{"status": "em_reparo"}, &o)
	before := len(o.Events)

	c.expect(200, "PATCH", "/api/orders/"+o.ID, map[string]any{"price_cents": 72050}, &o)
	if len(o.Events) != before+1 {
		t.Fatalf("esperava 1 evento novo, veio %d", len(o.Events)-before)
	}
	last := o.Events[len(o.Events)-1]
	if last.Kind != "price_change" || !strings.Contains(last.Note, "R$ 500,00") || !strings.Contains(last.Note, "R$ 720,50") {
		t.Fatalf("evento de valor inesperado: %+v", last)
	}
	if last.AuthorName != "Dono" {
		t.Fatalf("evento de valor sem autor: %+v", last)
	}

	// Mesmo valor, ou só diagnóstico: nada novo no histórico.
	c.expect(200, "PATCH", "/api/orders/"+o.ID, map[string]any{"price_cents": 72050, "diagnosis": "ok"}, &o)
	if len(o.Events) != before+1 {
		t.Fatal("salvar sem mudar o valor não pode gerar evento")
	}

	var pub struct {
		Events []struct {
			Kind string `json:"kind"`
		} `json:"events"`
	}
	newClient(t).expect(200, "GET", "/api/public/orders/"+o.TrackingCode, nil, &pub)
	for _, e := range pub.Events {
		if e.Kind != "status" {
			t.Fatal("mudança de valor não deve aparecer no link público")
		}
	}
}

// DEF-06: % e _ digitados na busca são texto, não curinga.
func TestSearchTreatsWildcardsLiterally(t *testing.T) {
	c := registerOrg(t, "Loja Busca")
	newOrder(c)
	for _, q := range []string{"%25", "_", "%25%25"} {
		var list orderPage
		c.expect(200, "GET", "/api/orders?q="+q, nil, &list)
		if len(list.Items) != 0 {
			t.Fatalf("busca %q devolveu %d ordens; curinga não pode casar tudo", q, len(list.Items))
		}
	}
	var list orderPage
	c.expect(200, "GET", "/api/orders?q=iphone", nil, &list)
	if len(list.Items) != 1 {
		t.Fatal("busca normal parou de funcionar")
	}
}

// DEF-07: telefone precisa ter de 10 a 13 dígitos e é guardado só com os dígitos.
func TestPhoneIsValidatedAndNormalized(t *testing.T) {
	c := registerOrg(t, "Loja Telefone")
	body := func(phone string) map[string]any {
		return map[string]any{
			"customer": map[string]string{"name": "Ana", "phone": phone},
			"device":   "Moto G", "reported_issue": "Não liga",
		}
	}
	for _, bad := range []string{"abc", "123", "(85) 9999", "+55 85 99999-0000 ramal 2"} {
		c.expect(422, "POST", "/api/orders", body(bad), nil)
	}
	var o order
	c.expect(201, "POST", "/api/orders", body("(85) 99812-3344"), &o)
	if o.Customer.Phone != "85998123344" {
		t.Fatalf("telefone deveria ser guardado só com dígitos, veio %q", o.Customer.Phone)
	}
	c.expect(201, "POST", "/api/orders", body(""), nil) // telefone continua opcional
}

// DEF-08: cabeçalhos de segurança em todas as respostas.
func TestSecurityHeaders(t *testing.T) {
	for _, path := range []string{"/", "/healthz", "/api/me"} {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		csp := res.Header.Get("Content-Security-Policy")
		for _, want := range []string{"default-src 'self'", "frame-ancestors 'none'", "object-src 'none'"} {
			if !strings.Contains(csp, want) {
				t.Errorf("%s: CSP sem %q (veio %q)", path, want, csp)
			}
		}
		if !strings.HasPrefix(res.Header.Get("Strict-Transport-Security"), "max-age=") {
			t.Errorf("%s: sem HSTS", path)
		}
	}
}

// DEF-05: a lista é paginada por cursor, sem repetir nem pular ordens entre páginas.
func TestOrdersPagination(t *testing.T) {
	c := registerOrg(t, "Loja Paginação")
	const total = 7
	created := map[string]bool{}
	for range total {
		created[newOrder(c).ID] = true
	}

	seen := map[string]bool{}
	sizes := []int{}
	path := "/api/orders?limit=3"
	for pages := 0; ; pages++ {
		if pages > 5 {
			t.Fatal("paginação não terminou")
		}
		var page orderPage
		c.expect(200, "GET", path, nil, &page)
		sizes = append(sizes, len(page.Items))
		for _, o := range page.Items {
			if seen[o.ID] {
				t.Fatalf("ordem %d repetida entre páginas", o.Number)
			}
			seen[o.ID] = true
		}
		if page.NextCursor == "" {
			break
		}
		path = "/api/orders?limit=3&cursor=" + page.NextCursor
	}
	if fmt.Sprint(sizes) != "[3 3 1]" || len(seen) != total {
		t.Fatalf("páginas %v, %d ordens vistas; esperava [3 3 1] e %d", sizes, len(seen), total)
	}

	// Filtros continuam valendo dentro da paginação.
	var filtered orderPage
	c.expect(200, "GET", "/api/orders?limit=3&status=entregue", nil, &filtered)
	if len(filtered.Items) != 0 || filtered.NextCursor != "" {
		t.Fatal("filtro por status ignorado na paginação")
	}

	// Entradas inválidas.
	c.expect(422, "GET", "/api/orders?cursor=lixo", nil, nil)
	c.expect(422, "GET", "/api/orders?limit=0", nil, nil)
	c.expect(422, "GET", "/api/orders?limit=101", nil, nil)

	// O cursor de uma empresa não serve para enxergar dados de outra.
	var first orderPage
	c.expect(200, "GET", "/api/orders?limit=1", nil, &first)
	other := registerOrg(t, "Loja Outra Paginação")
	var leaked orderPage
	other.expect(200, "GET", "/api/orders?cursor="+first.NextCursor, nil, &leaked)
	if len(leaked.Items) != 0 {
		t.Fatal("cursor vazou ordens de outra empresa")
	}
}

// RNF08 (LGPD): o dono exclui a conta e todos os dados somem na hora, inclusive o link público.
func TestDeleteAccountRemovesAllData(t *testing.T) {
	c := newClient(t)
	var res authResp
	c.expect(201, "POST", "/api/auth/register", map[string]string{
		"org_name": "Loja Que Sai", "name": "Dono", "email": "sai@loja.dev", "password": "senha-forte-1",
	}, &res)
	c.token = res.Token
	o := newOrder(c)

	c.expect(401, "DELETE", "/api/account", map[string]string{"password": "errada-123", "confirm_org_name": "Loja Que Sai"}, nil)
	c.expect(422, "DELETE", "/api/account", map[string]string{"password": "senha-forte-1", "confirm_org_name": "Outra"}, nil)
	newClient(t).expect(401, "DELETE", "/api/account", map[string]string{"password": "senha-forte-1", "confirm_org_name": "Loja Que Sai"}, nil)

	c.expect(204, "DELETE", "/api/account", map[string]string{"password": "senha-forte-1", "confirm_org_name": "Loja Que Sai"}, nil)

	c.expect(401, "GET", "/api/me", nil, nil)
	newClient(t).expect(404, "GET", "/api/public/orders/"+o.TrackingCode, nil, nil)
	newClient(t).expect(401, "POST", "/api/auth/login", map[string]string{"email": "sai@loja.dev", "password": "senha-forte-1"}, nil)
	var left int
	db.QueryRow(`SELECT (SELECT count(*) FROM organizations WHERE id = $1) + (SELECT count(*) FROM customers WHERE org_id = $1)
		+ (SELECT count(*) FROM service_orders WHERE org_id = $1)`, res.User.OrgID).Scan(&left)
	if left != 0 {
		t.Fatalf("sobraram %d registros da empresa excluída", left)
	}
	// O e-mail fica livre para um cadastro novo.
	newClient(t).expect(201, "POST", "/api/auth/register", map[string]string{
		"org_name": "Loja Voltou", "name": "Dono", "email": "sai@loja.dev", "password": "senha-forte-1",
	}, nil)
}

// Visitante da demo pode apagar a própria demo sem senha (ela não tem senha).
func TestDemoCanBeDeletedWithoutPassword(t *testing.T) {
	c := newClient(t)
	var res authResp
	c.expect(201, "POST", "/api/demo", nil, &res)
	c.token = res.Token
	c.expect(204, "DELETE", "/api/account", map[string]string{"confirm_org_name": res.User.OrgName}, nil)
	c.expect(401, "GET", "/api/me", nil, nil)
}

// RNF09: respostas de texto saem comprimidas para quem aceita gzip (achado do Lighthouse).
func TestGzipCompression(t *testing.T) {
	get := func(path string, gz bool) *http.Response {
		req, _ := http.NewRequest("GET", srv.URL+path, nil)
		if gz {
			req.Header.Set("Accept-Encoding", "gzip")
		}
		res, err := http.DefaultTransport.RoundTrip(req) // RoundTrip não descomprime sozinho
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	for _, path := range []string{"/", "/healthz", "/api/nao-existe"} {
		res := get(path, true)
		if res.Header.Get("Content-Encoding") != "gzip" || !strings.Contains(res.Header.Get("Vary"), "Accept-Encoding") {
			t.Fatalf("%s: esperava gzip, headers %v", path, res.Header)
		}
		zr, err := gzip.NewReader(res.Body)
		if err != nil {
			t.Fatalf("%s: corpo não é gzip: %v", path, err)
		}
		body, _ := io.ReadAll(zr)
		res.Body.Close()
		if len(body) == 0 {
			t.Fatalf("%s: corpo vazio depois de descomprimir", path)
		}
	}
	res := get("/healthz", false)
	res.Body.Close()
	if res.Header.Get("Content-Encoding") != "" {
		t.Fatal("sem Accept-Encoding não pode comprimir")
	}
}
