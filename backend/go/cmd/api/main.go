package main

import (
	"context"
	"database/sql"
	"errors"
	"github.com/saintjanney/wolly/backend/go/internal/accounts"
	"github.com/saintjanney/wolly/backend/go/internal/app"
	"github.com/saintjanney/wolly/backend/go/internal/folio"
	"github.com/saintjanney/wolly/backend/go/internal/platform/config"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	accountService, closeAccounts, err := accounts.FromEnvironment(ctx)
	if err != nil {
		slog.Error("account service startup failed", "error", err)
		os.Exit(1)
	}
	defer closeAccounts()
	publishing, closePublishing, err := app.PublishingFromEnvironment(ctx, accountService)
	if err != nil {
		slog.Error("publishing startup failed", "error", err)
		os.Exit(1)
	}
	defer closePublishing()
	var stories *folio.Service
	if os.Getenv("WOLLY_FOLIO_ENABLED") == "1" {
		db, err := sql.Open("pgx", os.Getenv("WOLLY_DATABASE_URL"))
		if err != nil {
			slog.Error("invalid Folio database configuration")
			os.Exit(1)
		}
		defer db.Close()
		if _, err = db.ExecContext(ctx, "select 1 from folio.daily_stories limit 0"); err != nil {
			slog.Error("Folio unavailable, check database and migrations")
			os.Exit(1)
		}
		stories = &folio.Service{DB: db}
	}
	server := &http.Server{Addr: cfg.Address, Handler: app.HandlerWithFolio(accountService, os.Getenv("WOLLY_DEV_EMAIL_OUTBOX") == "", publishing, stories), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	done := make(chan error, 1)
	go func() { slog.Info("api listening", "address", cfg.Address); done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("api failed", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			slog.Error("shutdown", "error", err)
			_ = server.Close()
			os.Exit(1)
		}
	}
}
