package main

import (
	"context"
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/saintjanney/wolly/backend/go/internal/accounts"
	"github.com/saintjanney/wolly/backend/go/internal/app"
	"github.com/saintjanney/wolly/backend/go/internal/folio"
	"log"
	"os"
	"time"
)

func main() {
	dsn := os.Getenv("WOLLY_DATABASE_URL")
	if dsn == "" {
		log.Fatal("WOLLY_DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("database configuration failed")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = accounts.Migrate(ctx, db); err != nil {
		log.Fatal("accounts migration failed: ", err)
	}
	if err = app.MigratePublishing(ctx, db); err != nil {
		log.Fatal("publishing migration failed: ", err)
	}
	if err = folio.Migrate(ctx, db); err != nil {
		log.Fatal("folio migration failed: ", err)
	}
	log.Print("account, publishing and folio schemas ready")
}
