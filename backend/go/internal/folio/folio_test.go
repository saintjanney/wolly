package folio

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestSchedule(t *testing.T) {
	counts := map[string]int{}
	for minute := 0; minute < 1440; minute++ {
		for _, job := range due(time.Date(2026, 1, 1, 0, minute, 1, 0, time.UTC)) {
			counts[job.job]++
		}
	}
	expected := map[string]int{
		"ingest:myjoyonline":  48,
		"ingest:citinewsroom": 48,
		"ingest:peacefm":      48,
		"ingest:graphic":      24,
		"ingest:bft":          24,
		"ingest:fourthestate": 4,
		"generate:kids":       1,
		"generate:teens":      1,
		"generate:adults":     1,
		"retention":           1,
	}
	if len(counts) != len(expected) {
		t.Fatal(counts)
	}
	for name, n := range expected {
		if counts[name] != n {
			t.Errorf("%s: got %d, want %d", name, counts[name], n)
		}
	}
}

func TestInvalidRequests(t *testing.T) {
	mux := http.NewServeMux()
	Mount(mux, nil)
	for _, test := range []struct {
		path, body string
		code       int
	}{
		{"stories?date=2026-02-29", "", 400},
		{"stories", "", 503},
		{"likes", `{"audience":"kids","visitor":"12345678","storyDate":"2026-01-01","likeCount":90}`, 400},
		{"likes", `{"audience":"staff","visitor":"12345678","storyDate":"2026-01-01"}`, 400},
	} {
		method := "GET"
		if test.body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, "/api/v1/folio/"+test.path, strings.NewReader(test.body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != test.code {
			t.Fatalf("%s: %d", test.path, rec.Code)
		}
	}
}

func TestPipeline(t *testing.T) {
	dsn := os.Getenv("WOLLY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("use a disposable WOLLY_TEST_DATABASE_URL")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	var existing bool
	if err = db.QueryRowContext(ctx, "select to_regnamespace('folio') is not null").Scan(&existing); err != nil {
		t.Fatal(err)
	}
	if existing {
		t.Skip("use a fresh disposable database for the Folio integration test")
	}
	for range 2 {
		if err = Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GROQ_API_KEY", "fixture")
	w := Worker{DB: db, Processor: "../../../../services/folio/test-fixture.mjs"}
	now := time.Now().UTC().Truncate(time.Minute)
	date := now.Format(time.DateOnly)
	ingest := task{"ingest:myjoyonline", "myjoyonline", now}
	story := task{"generate:kids", "", now}
	for _, job := range []task{
		ingest, ingest,
		{"ingest:myjoyonline", "myjoyonline", now.Add(time.Minute)},
		story, story,
		{"generate:kids", "", now.Add(time.Minute)},
		{"generate:teens", "", now},
		{"generate:adults", "", now},
		{"retention", "", now},
	} {
		if err = w.run(ctx, job); err != nil {
			t.Fatalf("%s: %v", job.job, err)
		}
	}
	sources := map[string]bool{}
	for minute := range 1440 {
		for _, event := range due(now.Truncate(24 * time.Hour).Add(time.Duration(minute) * time.Minute)) {
			if event.source != "" {
				sources[event.source] = true
			}
		}
	}
	for source := range sources {
		var active bool
		if err = db.QueryRowContext(ctx, "select exists(select 1 from folio.sources where id=$1 and enabled)", source).Scan(&active); err != nil || !active {
			t.Fatalf("missing scheduled source %s: %v", source, err)
		}
	}
	var articles, runs int
	if err = db.QueryRowContext(ctx, `select (select count(*) from folio.articles),(select count(*) from folio.job_runs)`).Scan(&articles, &runs); err != nil || articles != 16 || runs != 7 {
		t.Fatalf("articles=%d jobs=%d err=%v", articles, runs, err)
	}
	mux := http.NewServeMux()
	Mount(mux, &Service{DB: db})
	call := func(path, body string) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, "/api/v1/folio/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("%s: %s", path, rec.Body.String())
		}
		return rec.Body.String()
	}
	for _, path := range []string{"stories", "stories?date=" + date, "archive"} {
		response := call(path, "")
		if strings.Count(response, "The quiet market") != 3 || strings.Contains(response, "source_article_ids") || strings.Contains(response, "model") || strings.Contains(response, `"body"`) == (path == "archive") {
			t.Fatalf("unexpected %s: %.190s", path, response)
		}
	}
	if got := call("stories?date=2001-01-01", ""); !strings.Contains(got, `"data":[]`) {
		t.Fatal("unpublished date leaked")
	}
	for range 2 {
		if !strings.Contains(call("likes", `{"audience":"kids","visitor":"fixture-browser","storyDate":"`+date+`"}`), `"likeCount":1`) {
			t.Fatal("like count drifted")
		}
	}
}
