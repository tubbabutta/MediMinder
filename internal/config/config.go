package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv            string
	HTTPAddr          string
	BaseURL           string
	DatabaseURL       string
	SessionSecret     string
	CSRFSecret        string
	CookieSecure      bool
	CookieSameSite    string
	BootstrapEmail    string
	BootstrapPassword string
	BootstrapName     string
	SessionTTL        time.Duration
	WebDir            string
	MigrationsDir     string
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:            getenv("APP_ENV", "development"),
		HTTPAddr:          getenv("HTTP_ADDR", ":8080"),
		BaseURL:           strings.TrimRight(getenv("BASE_URL", "http://localhost:8080"), "/"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		SessionSecret:     os.Getenv("SESSION_SECRET"),
		CSRFSecret:        os.Getenv("CSRF_SECRET"),
		CookieSecure:      getenvBool("COOKIE_SECURE", false),
		CookieSameSite:    strings.ToLower(getenv("COOKIE_SAME_SITE", "lax")),
		BootstrapEmail:    getenv("BOOTSTRAP_EMAIL", "patient@example.com"),
		BootstrapPassword: getenv("BOOTSTRAP_PASSWORD", "change-me-now"),
		BootstrapName:     getenv("BOOTSTRAP_NAME", "Primary Patient"),
		SessionTTL:        14 * 24 * time.Hour,
		WebDir:            getenv("WEB_DIR", "web"),
		MigrationsDir:     getenv("MIGRATIONS_DIR", "migrations"),
	}

	var missing []string
	if cfg.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if cfg.SessionSecret == "" || cfg.SessionSecret == "change-me-to-a-long-random-string" {
		if cfg.AppEnv != "development" {
			missing = append(missing, "SESSION_SECRET")
		}
	}
	if cfg.CSRFSecret == "" || cfg.CSRFSecret == "change-me-to-another-long-random-string" {
		if cfg.AppEnv != "development" {
			missing = append(missing, "CSRF_SECRET")
		}
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required env: %s", strings.Join(missing, ", "))
	}
	if cfg.SessionSecret == "" {
		cfg.SessionSecret = "dev-only-session-secret-not-for-prod"
	}
	if cfg.CSRFSecret == "" {
		cfg.CSRFSecret = "dev-only-csrf-secret-not-for-prod"
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
