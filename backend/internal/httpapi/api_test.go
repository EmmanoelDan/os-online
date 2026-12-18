package httpapi_test

// Testes de integração: sobem a API inteira contra um PostgreSQL real.
// Rodam quando TEST_DATABASE_URL está definida (no CI, um serviço postgres do GitHub Actions).

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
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
	api := httpapi.New(store.New(db), auth.NewIssuer(strings.Repeat("t", 32), time.Hour), 1000)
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
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"customer"`
	Events []struct {
		Status     string `json:"status"`
		Note       string `json:"note"`
		AuthorName string `json:"author_name"`
	} `json:"events"`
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
	if len(o.NextStatuses) != 0 || len(o.Events) != 6 {
		t.Fatalf("ordem entregue deveria ser final com 6 eventos: %+v", o)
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

	var list []order
	b.expect(200, "GET", "/api/orders", nil, &list)
	if len(list) != 0 {
		t.Fatalf("loja B enxergou %d ordens da loja A", len(list))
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

func TestDemoSeedIsRepeatable(t *testing.T) {
	ctx := context.Background()
	st := store.New(db)
	for range 2 {
		if err := seed.ResetDemo(ctx, db, st, 1000); err != nil {
			t.Fatal(err)
		}
	}
	c := newClient(t)
	var res authResp
	c.expect(200, "POST", "/api/auth/login", map[string]string{"email": seed.DemoEmail, "password": seed.DemoPassword}, &res)
	c.token = res.Token
	var list []order
	c.expect(200, "GET", "/api/orders", nil, &list)
	if len(list) != 12 {
		t.Fatalf("demo deveria ter 12 ordens, tem %d", len(list))
	}
	var orgs int
	db.QueryRow(`SELECT count(*) FROM organizations WHERE is_demo`).Scan(&orgs)
	if orgs != 1 {
		t.Fatalf("reset deveria deixar 1 org demo, há %d", orgs)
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
