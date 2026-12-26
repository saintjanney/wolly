package main

import (
	"context"
	"database/sql"
	"flag"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/saintjanney/wolly/backend/go/internal/folio"
	"github.com/saintjanney/wolly/backend/go/internal/media"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	once := flag.String("folio-once", "", "run one Folio stage (ingest or generate) then exit")
	flag.Parse()
	if *once != "" && os.Getenv("WOLLY_FOLIO_ENABLED") != "1" {
		slog.Error("set WOLLY_FOLIO_ENABLED=1 to run Folio jobs")
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	publishing := *once == "" && os.Getenv("WOLLY_PUBLISHING_ENABLED") == "1"
	stories := os.Getenv("WOLLY_FOLIO_ENABLED") == "1"
	if !publishing && !stories {
		slog.Info("worker started; publishing and Folio disabled")
		<-ctx.Done()
		return
	}
	converter := os.Getenv("WOLLY_CONVERTER_PATH")
	if publishing {
		if _, err := os.Stat(converter); err != nil {
			slog.Error("WOLLY_CONVERTER_PATH must point to the converter")
			os.Exit(1)
		}
	}
	processor := os.Getenv("WOLLY_FOLIO_PROCESSOR")
	if stories {
		if _, err := exec.LookPath("node"); err != nil {
			slog.Error("Folio requires Node.js 22.18 or newer")
			os.Exit(1)
		}
		if processor == "" {
			processor = "../../services/folio/process.ts"
		}
		if _, err := os.Stat(processor); err != nil {
			slog.Error("Folio processor unavailable")
			os.Exit(1)
		}
	}
	db, e := sql.Open("pgx", os.Getenv("WOLLY_DATABASE_URL"))
	if e != nil {
		slog.Error("database configuration failed")
		os.Exit(1)
	}
	defer db.Close()
	if *once != "" {
		if err := (folio.Worker{DB: db, Processor: processor}).RunOnce(ctx, *once); err != nil {
			slog.Error("Folio run failed", "error", err)
			os.Exit(1)
		}
		return
	}
	var wg sync.WaitGroup
	failures := make(chan error, 2)
	start := func(run func(context.Context) error) {
		wg.Go(func() {
			if err := run(ctx); err != nil && ctx.Err() == nil {
				failures <- err
			}
			stop()
		})
	}
	if stories {
		start((folio.Worker{DB: db, Processor: processor}).Run)
	}
	if publishing {
		start((media.Service{DB: db, Converter: converter}).Run)
	}
	wg.Wait()
	close(failures)
	if len(failures) > 0 {
		slog.Error("worker failed", "error", <-failures)
		os.Exit(1)
	}
}
