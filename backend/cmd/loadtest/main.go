// Command loadtest mede a latência da API com carga concorrente (RNF09), só com a stdlib.
//
// Uso:
//
//	go run ./cmd/loadtest -url http://localhost:8080 -email dono@loja.dev -password segredo \
//	    -concurrency 10 -duration 20s
//
// Para o cenário do RNF09 (5 mil OS numa empresa), crie os dados com -seed antes.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

type scenario struct {
	name string
	path func() string
	auth bool
	// manyClients simula um IP diferente a cada requisição (ex.: muitos clientes abrindo o
	// link público). Sem isso, o rate limit por IP responderia 429 e não mediria nada.
	manyClients bool
}

func main() {
	base := flag.String("url", "http://localhost:8080", "endereço da aplicação")
	email := flag.String("email", "", "e-mail de uma conta existente")
	password := flag.String("password", "", "senha da conta")
	conc := flag.Int("concurrency", 10, "requisições simultâneas")
	dur := flag.Duration("duration", 20*time.Second, "duração de cada cenário")
	seed := flag.Int("seed", 0, "antes de medir, cria esta quantidade de OS na conta (via API)")
	flag.Parse()
	if *email == "" || *password == "" {
		flag.Usage()
		os.Exit(2)
	}

	client := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: *conc * 2}}
	token := login(client, *base, *email, *password)

	if *seed > 0 {
		log.Printf("criando %d ordens...", *seed)
		createOrders(client, *base, token, *seed, *conc)
	}

	// Uma ordem qualquer para os cenários de detalhe e link público.
	var page struct {
		Items []struct {
			ID           string `json:"id"`
			TrackingCode string `json:"tracking_code"`
		} `json:"items"`
	}
	getJSON(client, *base+"/api/orders?limit=1", token, &page)
	if len(page.Items) == 0 {
		log.Fatal("a conta não tem ordens; use -seed")
	}
	id, code := page.Items[0].ID, page.Items[0].TrackingCode

	scenarios := []scenario{
		{"painel: em aberto (1ª página)", func() string { return "/api/orders?open=true" }, true, false},
		{"painel: todas (1ª página)", func() string { return "/api/orders" }, true, false},
		{"busca por cliente", func() string { return "/api/orders?q=Cliente%204242" }, true, false},
		{"indicadores", func() string { return "/api/stats" }, true, false},
		{"detalhe da OS", func() string { return "/api/orders/" + id }, true, false},
		{"link público", func() string { return "/api/public/orders/" + code }, false, true},
	}

	fmt.Printf("\n%d requisições simultâneas, %s por cenário\n\n", *conc, *dur)
	fmt.Printf("| Cenário | Req/s | p50 | p95 | p99 | Erros | 429 |\n|---|---|---|---|---|---|---|\n")
	for i, sc := range scenarios {
		// Cada cenário usa um IP diferente para não esbarrar no rate limit do link público.
		ip := fmt.Sprintf("198.18.0.%d", i+1)
		run(client, *base, token, ip, sc, *conc, *dur)
	}
}

func run(client *http.Client, base, token, ip string, sc scenario, conc int, dur time.Duration) {
	var (
		mu        sync.Mutex
		latencies []time.Duration
		errs      atomic.Int64
		limited   atomic.Int64
		seq       atomic.Int64
		wg        sync.WaitGroup
	)
	deadline := time.Now().Add(dur)
	for range conc {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := make([]time.Duration, 0, 4096)
			for time.Now().Before(deadline) {
				req, _ := http.NewRequest("GET", base+sc.path(), nil)
				if sc.auth {
					req.Header.Set("Authorization", "Bearer "+token)
				}
				if sc.manyClients {
					n := seq.Add(1)
					req.Header.Set("X-Forwarded-For", fmt.Sprintf("100.%d.%d.%d", n>>16&255, n>>8&255, n&255))
				} else {
					req.Header.Set("X-Forwarded-For", ip)
				}
				start := time.Now()
				res, err := client.Do(req)
				if err != nil {
					errs.Add(1)
					continue
				}
				io.Copy(io.Discard, res.Body)
				res.Body.Close()
				if res.StatusCode == http.StatusTooManyRequests {
					limited.Add(1)
					continue
				}
				if res.StatusCode != 200 {
					errs.Add(1)
					continue
				}
				local = append(local, time.Since(start))
			}
			mu.Lock()
			latencies = append(latencies, local...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	slices.Sort(latencies)
	pct := func(p float64) string {
		if len(latencies) == 0 {
			return "-"
		}
		d := latencies[int(float64(len(latencies)-1)*p)]
		return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000)
	}
	fmt.Printf("| %s | %.0f | %s | %s | %s | %d | %d |\n", sc.name, float64(len(latencies))/dur.Seconds(),
		pct(0.50), pct(0.95), pct(0.99), errs.Load(), limited.Load())
}

func login(client *http.Client, base, email, password string) string {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	res, err := client.Post(base+"/api/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	var out struct{ Token string }
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&out) != nil {
		log.Fatalf("login falhou: HTTP %d", res.StatusCode)
	}
	return out.Token
}

func getJSON(client *http.Client, url, token string, out any) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		log.Fatal(err)
	}
}

func createOrders(client *http.Client, base, token string, n, conc int) {
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range conc {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				body, _ := json.Marshal(map[string]any{
					"customer":       map[string]string{"name": fmt.Sprintf("Cliente %d", i)},
					"device":         fmt.Sprintf("Aparelho %d", i),
					"reported_issue": "Gerado pelo teste de carga",
					"price_cents":    10000 + i,
				})
				req, _ := http.NewRequest("POST", base+"/api/orders", bytes.NewReader(body))
				req.Header.Set("Authorization", "Bearer "+token)
				res, err := client.Do(req)
				if err != nil || res.StatusCode != 201 {
					log.Fatalf("criando ordem %d: %v", i, err)
				}
				res.Body.Close()
			}
		}()
	}
	for i := 1; i <= n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}
