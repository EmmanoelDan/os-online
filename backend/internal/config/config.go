// Package config lê a configuração da aplicação a partir de variáveis de ambiente.
package config

import (
	"errors"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port             string
	DatabaseURL      string
	JWTSecret        string
	TokenTTL         time.Duration
	SeedDemo         bool // habilita POST /api/demo
	DemoTTL          time.Duration
	DemoMaxActive    int
	PasswordIter     int
	TrustedProxyHops int
}

func Load() (Config, error) {
	cfg := Config{
		Port:             getenv("PORT", "8080"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		TokenTTL:         getDuration("TOKEN_TTL", 24*time.Hour),
		SeedDemo:         getBool("SEED_DEMO", false),
		DemoTTL:          getDuration("DEMO_TTL", 6*time.Hour),
		DemoMaxActive:    getInt("DEMO_MAX_ACTIVE", 200),
		PasswordIter:     getInt("PASSWORD_ITERATIONS", 210_000),
		TrustedProxyHops: getInt("TRUSTED_PROXY_HOPS", 0),
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL é obrigatória")
	}
	if len(cfg.JWTSecret) < 32 {
		return cfg, errors.New("JWT_SECRET precisa ter pelo menos 32 caracteres")
	}
	return cfg, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getBool(k string, def bool) bool {
	if v, err := strconv.ParseBool(os.Getenv(k)); err == nil {
		return v
	}
	return def
}

func getInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil && v > 0 {
		return v
	}
	return def
}

func getDuration(k string, def time.Duration) time.Duration {
	if v, err := time.ParseDuration(os.Getenv(k)); err == nil && v > 0 {
		return v
	}
	return def
}
