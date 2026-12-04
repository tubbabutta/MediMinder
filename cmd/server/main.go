package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tubbabutta/MediMinder/internal/config"
	"github.com/tubbabutta/MediMinder/internal/csrf"
	"github.com/tubbabutta/MediMinder/internal/db"
	"github.com/tubbabutta/MediMinder/internal/handlers"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer store.Close()

	if err := store.Migrate(ctx, cfg.MigrationsDir); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := store.EnsureBootstrapUser(ctx, cfg.BootstrapEmail, cfg.BootstrapPassword, cfg.BootstrapName); err != nil {
		log.Fatalf("bootstrap user: %v", err)
	}

	csrfP := csrf.New(cfg.CSRFSecret, cfg.CookieSecure)
	srv, err := handlers.New(cfg, store, csrfP)
	if err != nil {
		log.Fatalf("handlers: %v", err)
	}

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("MediMinder listening on %s (%s)", cfg.HTTPAddr, cfg.AppEnv)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
