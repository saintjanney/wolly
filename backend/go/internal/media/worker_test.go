package media

import (
	"context"
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDurableJobRecoveryAndTerminalFailure(t *testing.T) {
	dsn := os.Getenv("WOLLY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ctx := context.Background()
	if e = Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	owner := product.ID()
	script := filepath.Join(t.TempDir(), "converter.cjs")
	if e = os.WriteFile(script, []byte(`process.stdin.resume();process.stdin.on('end',()=>process.stdout.write(JSON.stringify({error:'Invalid test document.'})));`), 0600); e != nil {
		t.Fatal(e)
	}
	s := Service{DB: db, Converter: script}
	id, e := s.Upload(ctx, owner, "test.txt", "manuscript", []byte("Test content"))
	if e != nil {
		t.Fatal(e)
	}
	j, e := s.Queue(ctx, owner, id, Input{Title: "Test", Author: "Test", Language: "en", BookID: product.ID()})
	if e != nil {
		t.Fatal(e)
	}
	// Isolate from unrelated queued work in the shared test DB by marking this job earliest.
	_, e = db.Exec(`UPDATE media.jobs SET created_at='1900-01-01',status='processing',attempts=1,lease_until=now()-interval '1 minute',lease_token='lost-worker' WHERE id=$1`, j.ID)
	if e != nil {
		t.Fatal(e)
	}
	if ok, e := s.WorkOne(ctx); e != nil || !ok {
		t.Fatal(ok, e)
	}
	j, e = s.Job(ctx, j.ID, owner)
	if e != nil || j.Status != "failed" || j.Error != "Invalid test document." {
		t.Fatal(j, e)
	}
	j2, e := s.Queue(ctx, owner, id, Input{Title: "Test", Author: "Test", Language: "en", BookID: product.ID()})
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(`UPDATE media.jobs SET status='processing',attempts=3,lease_until=now()-interval '1 minute' WHERE id=$1`, j2.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.recoverExhausted(ctx); e != nil {
		t.Fatal(e)
	}
	j2, e = s.Job(ctx, j2.ID, owner)
	if e != nil || j2.Status != "failed" {
		t.Fatal("exhausted lease was not terminal", j2, e)
	}
}

func TestConverterReceivesNoServiceCredentials(t *testing.T) {
	t.Setenv("WOLLY_DATABASE_URL", "private-database")
	t.Setenv("WOLLY_AUTH_SECRET", "private-auth")
	t.Setenv("NODE_OPTIONS", "--require=untrusted.js")
	t.Setenv("PUPPETEER_EXECUTABLE_PATH", "/test/chrome")
	env := strings.Join(converterEnvironment(), "\n")
	if strings.Contains(env, "WOLLY_") || strings.Contains(env, "NODE_OPTIONS") || !strings.Contains(env, "PUPPETEER_EXECUTABLE_PATH=/test/chrome") {
		t.Fatal("unsafe converter environment")
	}
}
