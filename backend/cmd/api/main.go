package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"osonline/internal/auth"
	"osonline/internal/config"
	"osonline/internal/database"
	"osonline/internal/domain"
	"osonline/internal/httpapi"
	"osonline/internal/seed"
	"osonline/internal/store"
	"osonline/web"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("encerrando", "erro", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return err
	}
	st := store.New(db)

	opts := httpapi.Options{
		PasswordIterations: cfg.PasswordIter,
		TrustedProxyHops:   cfg.TrustedProxyHops,
	}
	if cfg.SeedDemo {
		opts.CreateDemo = func(ctx context.Context) (domain.User, error) { return seed.CreateDemo(ctx, db, st) }
		// Demos expiram em DEMO_TTL; a limpeza roda na subida e a cada 10 minutos.
		go func() {
			t := time.NewTicker(10 * time.Minute)
			defer t.Stop()
			for {
				if _, err := seed.CleanupDemos(ctx, db, cfg.DemoTTL, cfg.DemoMaxActive); err != nil {
					slog.Error("limpando demos", "erro", err)
				}
				select {
				case <-ctx.Done():
					return
				case <-t.C:
				}
			}
		}()
	}

	api := httpapi.New(st, auth.NewIssuer(cfg.JWTSecret, cfg.TokenTTL), opts)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.Handler(web.Static()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("servidor no ar", "porta", cfg.Port)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("desligando com graceful shutdown")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
	return nil
}
