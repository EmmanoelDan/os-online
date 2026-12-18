// Package httpapi expõe a API REST e serve o painel React compilado.
package httpapi

import (
	"context"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"osonline/internal/auth"
	"osonline/internal/domain"
	"osonline/internal/store"
)

type Options struct {
	PasswordIterations int
	// TrustedProxyHops é quantos proxies confiáveis ficam na frente da aplicação.
	// 0 (padrão): ignora X-Forwarded-For e usa o IP da conexão.
	// N: usa o N-ésimo IP de trás para frente no X-Forwarded-For. No Render são 2
	// (Cloudflare + proxy do Render); ver render.yaml.
	TrustedProxyHops int
	// CreateDemo cria uma assistência demo para quem clicou. nil = demo desligada (404).
	CreateDemo func(context.Context) (domain.User, error)
}

type API struct {
	store        *store.Store
	tokens       *auth.Issuer
	passwordIter int
	clientIP     func(*http.Request) string
	createDemo   func(context.Context) (domain.User, error)
	authLimiter  *rateLimiter
	demoLimiter  *rateLimiter
	trackLimiter *rateLimiter
}

func New(s *store.Store, tokens *auth.Issuer, opt Options) *API {
	ip := clientIPResolver(opt.TrustedProxyHops)
	return &API{
		store:        s,
		tokens:       tokens,
		passwordIter: opt.PasswordIterations,
		clientIP:     ip,
		createDemo:   opt.CreateDemo,
		authLimiter:  newRateLimiter(10, 10, ip),
		demoLimiter:  newRateLimiter(3, 5, ip),
		trackLimiter: newRateLimiter(60, 30, ip),
	}
}

// Handler monta as rotas usando o roteador da stdlib (Go 1.22+: método e curingas no padrão).
func (a *API) Handler(static fs.FS) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", a.health)

	mux.HandleFunc("POST /api/auth/register", a.authLimiter.wrap(a.register))
	mux.HandleFunc("POST /api/auth/login", a.authLimiter.wrap(a.login))
	mux.HandleFunc("GET /api/me", a.requireAuth(a.me))
	mux.HandleFunc("POST /api/demo", a.demoLimiter.wrap(a.demo))
	mux.HandleFunc("DELETE /api/account", a.authLimiter.wrap(a.requireAuth(a.deleteAccount)))

	mux.HandleFunc("GET /api/customers", a.requireAuth(a.listCustomers))
	mux.HandleFunc("POST /api/customers", a.requireAuth(a.createCustomer))

	mux.HandleFunc("GET /api/orders", a.requireAuth(a.listOrders))
	mux.HandleFunc("POST /api/orders", a.requireAuth(a.createOrder))
	mux.HandleFunc("GET /api/orders/{id}", a.requireAuth(a.getOrder))
	mux.HandleFunc("PATCH /api/orders/{id}", a.requireAuth(a.updateOrder))
	mux.HandleFunc("POST /api/orders/{id}/status", a.requireAuth(a.changeStatus))
	mux.HandleFunc("GET /api/stats", a.requireAuth(a.stats))

	mux.HandleFunc("GET /api/public/orders/{code}", a.trackLimiter.wrap(a.track))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Rota não encontrada.")
	})
	mux.Handle("/", spaHandler(static))

	return recoverPanics(logRequests(a.clientIP, securityHeaders(gzipResponses(mux))))
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "database": "down"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "up"})
}

// spaHandler entrega arquivos do build do Vite e devolve index.html para rotas do React Router.
func spaHandler(static fs.FS) http.Handler {
	files := http.FileServerFS(static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path != "" {
			if _, err := fs.Stat(static, path); err == nil {
				if strings.HasPrefix(path, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		index, err := fs.ReadFile(static, "index.html")
		if err != nil {
			http.Error(w, "Front-end não compilado. Rode `npm run build` em /frontend.", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(index)
	})
}
