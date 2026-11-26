package main

import (
	"context"
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/saintjanney/wolly/backend/go/internal/media"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if os.Getenv("WOLLY_PUBLISHING_ENABLED") != "1" {
		slog.Info("worker started; publishing disabled")
		<-ctx.Done()
		return
	}
	converter := os.Getenv("WOLLY_CONVERTER_PATH")
	if converter == "" {
		slog.Error("WOLLY_CONVERTER_PATH is required")
		os.Exit(1)
	}
	if _, e := os.Stat(converter); e != nil {
		slog.Error("converter is unavailable")
		os.Exit(1)
	}
	db, e := sql.Open("pgx", os.Getenv("WOLLY_DATABASE_URL"))
	if e != nil {
		slog.Error("database configuration failed")
		os.Exit(1)
	}
	defer db.Close()
	slog.Info("publishing conversion worker started")
	if e = (media.Service{DB: db, Converter: converter}).Run(ctx); e != nil {
		slog.Error("worker failed", "error", e)
		os.Exit(1)
	}
}
