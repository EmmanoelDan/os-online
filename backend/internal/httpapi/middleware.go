package httpapi

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"osonline/internal/auth"
)

type ctxKey int

const claimsKey ctxKey = 1

func claimsFrom(r *http.Request) auth.Claims {
	c, _ := r.Context().Value(claimsKey).(auth.Claims)
	return c
}

func (a *API) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized", "Faça login para continuar.")
			return
		}
		claims, err := a.tokens.Verify(token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "Sessão expirada. Faça login de novo.")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), claimsKey, claims)))
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func logRequests(clientIP func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/healthz" {
			slog.Info("http", "metodo", r.Method, "rota", r.URL.Path, "status", rec.status,
				"duracao_ms", time.Since(start).Milliseconds(), "ip", clientIP(r))
		}
	})
}

func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("panic", "valor", v, "rota", r.URL.Path)
				writeError(w, http.StatusInternalServerError, "internal", "Erro interno.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; " +
	"img-src 'self' data:; connect-src 'self'; font-src 'self'; object-src 'none'; " +
	"base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		// O painel não carrega nada de fora: tudo vem da própria origem (DEF-08).
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		// Navegadores ignoram HSTS recebido por HTTP; em produção o Render serve só HTTPS.
		h.Set("Strict-Transport-Security", "max-age=15552000")
		next.ServeHTTP(w, r)
	})
}

// rateLimiter é um token bucket por IP, suficiente para frear força bruta no login
// numa instância única. Com várias réplicas, isto iria para o Redis.
type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    float64 // tokens por segundo
	burst   float64
	keyOf   func(*http.Request) string
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newRateLimiter(perMinute, burst int, keyOf func(*http.Request) string) *rateLimiter {
	rl := &rateLimiter{buckets: map[string]*bucket{}, rate: float64(perMinute) / 60, burst: float64(burst), keyOf: keyOf}
	go func() {
		for range time.Tick(10 * time.Minute) {
			rl.mu.Lock()
			for k, b := range rl.buckets {
				if time.Since(b.last) > 10*time.Minute {
					delete(rl.buckets, k)
				}
			}
			rl.mu.Unlock()
		}
	}()
	return rl
}

func (rl *rateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{tokens: rl.burst, last: now}
		rl.buckets[key] = b
	}
	b.tokens = min(rl.burst, b.tokens+now.Sub(b.last).Seconds()*rl.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (rl *rateLimiter) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !rl.allow(rl.keyOf(r)) {
			w.Header().Set("Retry-After", "60")
			writeError(w, http.StatusTooManyRequests, "rate_limited", "Muitas tentativas. Aguarde um minuto.")
			return
		}
		next(w, r)
	}
}

// clientIPResolver devolve a função que descobre o IP de quem fez a requisição.
//
// O X-Forwarded-For é uma lista "cliente, proxy1, proxy2": cada proxy ACRESCENTA no final
// o IP de quem se conectou a ele. Os primeiros itens são escritos por quem fez a
// requisição e, portanto, podem ser falsificados. Só o item que o nosso proxy confiável
// acrescentou é confiável: o hops-ésimo de trás para frente (DEF-01).
func clientIPResolver(hops int) func(*http.Request) string {
	return func(r *http.Request) string {
		if hops > 0 {
			var parts []string
			for _, h := range r.Header.Values("X-Forwarded-For") {
				for _, p := range strings.Split(h, ",") {
					if p = strings.TrimSpace(p); p != "" {
						parts = append(parts, p)
					}
				}
			}
			if len(parts) >= hops {
				return parts[len(parts)-hops]
			}
		}
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return r.RemoteAddr
		}
		return host
	}
}
