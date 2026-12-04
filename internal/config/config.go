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
	// InstallAPIToken, when set, gates /api/* to this MediMinder install only.
	// Does not affect other Magrathea services; empty disables the gate.
	InstallAPIToken string
	SessionTTL      time.Duration
	WebDir          string
	MigrationsDir   string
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
		InstallAPIToken:   strings.TrimSpace(os.Getenv("INSTALL_API_TOKEN")),
		SessionTTL:        14 * 24 * time.Hour,
		WebDir:            getenv("WEB_DIR", "web"),
		MigrationsDir:     getenv("MIGRATIONS_DIR", "migrations"),
	}

	dev := isDevelopment(cfg.AppEnv)
	var problems []string
	if cfg.DatabaseURL == "" {
		problems = append(problems, "DATABASE_URL is required")
	}
	if isWeakSecret(cfg.SessionSecret) {
		if !dev {
			problems = append(problems, "SESSION_SECRET must be a non-default value outside development")
		} else if cfg.SessionSecret == "" {
			cfg.SessionSecret = "dev-only-session-secret-not-for-prod"
		}
	}
	if isWeakSecret(cfg.CSRFSecret) {
		if !dev {
			problems = append(problems, "CSRF_SECRET must be a non-default value outside development")
		} else if cfg.CSRFSecret == "" {
			cfg.CSRFSecret = "dev-only-csrf-secret-not-for-prod"
		}
	}
	if !dev {
		if isWeakBootstrapPassword(cfg.BootstrapPassword) {
			problems = append(problems, "BOOTSTRAP_PASSWORD must not use a known-weak value outside development")
		}
		if !cfg.CookieSecure {
			problems = append(problems, "COOKIE_SECURE must be true outside development")
		}
	}
	if len(problems) > 0 {
		return Config{}, fmt.Errorf("config: %s", strings.Join(problems, "; "))
	}
	return cfg, nil
}

func isDevelopment(env string) bool {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "", "development", "dev", "local":
		return true
	default:
		return false
	}
}

func isWeakSecret(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" {
		return true
	}
	switch v {
	case "change-me-to-a-long-random-string",
		"change-me-to-another-long-random-string",
		"dev-only-session-secret-not-for-prod",
		"dev-only-csrf-secret-not-for-prod",
		"secret", "changeme", "password":
		return true
	}
	return len(v) < 16
}

func isWeakBootstrapPassword(v string) bool {
	switch strings.TrimSpace(v) {
	case "", "change-me-now", "password", "changeme", "mediminder", "admin":
		return true
	default:
		return len(strings.TrimSpace(v)) < 12
	}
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
