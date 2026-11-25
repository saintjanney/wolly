package accounts

import (
	"context"
	"database/sql"
	"errors"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log/slog"
	"os"
	"time"
)

// FromEnvironment never migrates implicitly. Apply cmd/migrate before enabling accounts.
func FromEnvironment(ctx context.Context) (*Service, func(), error) {
	dsn := os.Getenv("WOLLY_DATABASE_URL")
	if dsn == "" {
		return nil, func() {}, nil
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(3)
	db.SetConnMaxLifetime(30 * time.Minute)
	closeDB := func() { _ = db.Close() }
	var sender Sender
	dev := os.Getenv("WOLLY_DEV_EMAIL_OUTBOX")
	if dev != "" {
		sender = DirectorySender{dev}
	} else {
		if os.Getenv("WOLLY_SMTP_ADDRESS") == "" || os.Getenv("WOLLY_EMAIL_FROM") == "" {
			closeDB()
			return nil, nil, errors.New("configure SMTP delivery or an explicit development email outbox")
		}
		sender = SMTPSender{os.Getenv("WOLLY_SMTP_ADDRESS"), os.Getenv("WOLLY_SMTP_USERNAME"), os.Getenv("WOLLY_SMTP_PASSWORD"), os.Getenv("WOLLY_EMAIL_FROM")}
	}
	s, err := New(db, []byte(os.Getenv("WOLLY_AUTH_SECRET")), sender)
	if err != nil {
		closeDB()
		return nil, nil, err
	}
	origin := os.Getenv("WOLLY_BACKOFFICE_ORIGIN")
	if origin == "" && dev != "" {
		origin = "http://localhost:3002"
	}
	if origin != "" {
		if err = s.ConfigureStaffOrigin(origin); err != nil {
			closeDB()
			return nil, nil, err
		}
	}
	probe, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var ready bool
	if err = db.QueryRowContext(probe, "SELECT to_regclass('accounts.email_outbox') IS NOT NULL AND to_regclass('accounts.staff_email_outbox') IS NOT NULL AND EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='accounts' AND table_name='personal_accounts' AND column_name='management_version')").Scan(&ready); err != nil || !ready {
		closeDB()
		return nil, nil, errors.New("accounts database unavailable or migrations not applied")
	}
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				delivery, cancel := context.WithTimeout(ctx, 30*time.Second)
				if err := s.Dispatch(delivery); err != nil {
					slog.Warn("verification email delivery failed; retry will follow")
				}
				cancel()
			}
		}
	}()
	return s, closeDB, nil
}
