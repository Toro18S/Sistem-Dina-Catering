// Package config membaca konfigurasi aplikasi dari environment variable.
package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL   string
	Port          string
	SessionSecret string
	AdminPassword string
	SeedOnBoot    bool
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		Port:          env("PORT", "8080"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		SeedOnBoot:    envBool("SEED_ON_BOOT", true),
	}

	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL wajib diisi")
	}

	if len(cfg.SessionSecret) < 32 {
		return cfg, errors.New("SESSION_SECRET minimal 32 karakter")
	}

	if cfg.SeedOnBoot && cfg.AdminPassword == "" {
		return cfg, errors.New("ADMIN_PASSWORD wajib diisi")
	}

	return cfg, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}

	return parsed
}
