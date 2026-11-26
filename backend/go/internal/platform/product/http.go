// Package product provides transport and migration primitives, never business entities.
package product

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/saintjanney/wolly/backend/go/internal/platform/httpapi"
	"io"
	"mime"
	"net/http"
	"net/url"
	"time"
)

type Fault struct {
	Status        int
	Code, Message string
}

func (f *Fault) Error() string                    { return f.Message }
func Fail(status int, code, message string) error { return &Fault{status, code, message} }
func ID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func WriteError(w http.ResponseWriter, e error) {
	var f *Fault
	if errors.As(e, &f) {
		httpapi.Error(w, f.Status, f.Code, f.Message)
		return
	}
	httpapi.Error(w, 503, "service_unavailable", "The service is unavailable. Please retry.")
}
func JSON(w http.ResponseWriter, v any) { httpapi.JSON(w, 200, map[string]any{"data": v}) }
func Wrap(f func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method != "GET" {
			if origin := r.Header.Get("Origin"); origin != "" {
				u, e := url.Parse(origin)
				if e != nil || u.Host != r.Host || (u.Scheme != "http" && u.Scheme != "https") {
					WriteError(w, Fail(403, "invalid_origin", "This origin is not permitted."))
					return
				}
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		if e := f(w, r.WithContext(ctx)); e != nil {
			WriteError(w, e)
		}
	}
}
func Decode(w http.ResponseWriter, r *http.Request, v any) error {
	contentType, _, parseErr := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if parseErr != nil || contentType != "application/json" {
		return Fail(415, "unsupported_media_type", "Use application/json.")
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return Fail(400, "invalid_request", "Invalid JSON request.")
	}
	if d.Decode(new(any)) != io.EOF {
		return Fail(400, "invalid_request", "Send one JSON object.")
	}
	return nil
}
func Schema(ctx context.Context, db *sql.DB, name, ddl string) error {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(78239422)`); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS platform;CREATE TABLE IF NOT EXISTS platform.product_migrations(name text PRIMARY KEY,checksum text NOT NULL,applied_at timestamptz NOT NULL DEFAULT now())`); e != nil {
		return e
	}
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte(ddl)))
	var prior string
	e = tx.QueryRowContext(ctx, `SELECT checksum FROM platform.product_migrations WHERE name=$1`, name).Scan(&prior)
	if e == nil {
		if prior != sum {
			return fmt.Errorf("migration %s checksum differs", name)
		}
		return tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return e
	}
	if _, e = tx.ExecContext(ctx, ddl); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO platform.product_migrations(name,checksum) VALUES($1,$2)`, name, sum); e != nil {
		return e
	}
	return tx.Commit()
}
