package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/saintjanney/wolly/backend/go/internal/accounts"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"github.com/saintjanney/wolly/backend/go/internal/publishing"
	"github.com/saintjanney/wolly/backend/go/internal/reading"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

type discardMail struct{}

func (discardMail) Send(context.Context, string, string, string) error { return nil }

type testPublishingIdentity struct{ owner, reader string }

func (i testPublishingIdentity) User(r *http.Request) (publishing.Principal, error) {
	if r.Header.Get("X-Test-Identity") == "reader" {
		return publishing.Principal{}, product.Fail(403, "creator_required", "Creator required.")
	}
	if r.Header.Get("X-Test-Identity") == "foreign" {
		return publishing.Principal{OwnerID: "foreign", Creator: true}, nil
	}
	return publishing.Principal{OwnerID: i.owner, Creator: true}, nil
}
func (i testPublishingIdentity) Staff(r *http.Request) (publishing.Principal, error) {
	if r.Header.Get("X-Test-Identity") != "staff" {
		return publishing.Principal{}, product.Fail(401, "unauthenticated", "Staff required.")
	}
	return publishing.Principal{StaffID: "test-reviewer"}, nil
}
func (i testPublishingIdentity) Reader(r *http.Request) (string, error) { return i.reader, nil }
func TestPublishingLifecycleAndIsolation(t *testing.T) {
	dsn := os.Getenv("WOLLY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx := context.Background()
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = accounts.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = MigratePublishing(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = MigratePublishing(ctx, db); e != nil {
		t.Fatal(e)
	}
	owner, user, reader := product.ID(), product.ID(), product.ID()
	_, e = db.Exec(`INSERT INTO accounts.users(id,first_name,last_name,date_of_birth,email,verified_at) VALUES($1,'Test','Creator','1995-01-01',$2,now());`, user, user+"@example.com")
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(`INSERT INTO accounts.personal_accounts(id,user_id,creator_enabled) VALUES($1,$2,true)`, owner, user)
	if e != nil {
		t.Fatal(e)
	}
	auth, e := accounts.New(db, []byte(strings.Repeat("test", 10)), discardMail{})
	if e != nil {
		t.Fatal(e)
	}
	services := NewPublishing(db, auth, "")
	s := services.Publishing
	_, e = s.Profiles.Save(ctx, owner, publishing.Profile{DisplayName: "Test Author"})
	if e != nil {
		t.Fatal(e)
	}
	series, e := s.Catalog.CreateSeries(ctx, owner, "Journey")
	if e != nil {
		t.Fatal(e)
	}
	d, e := s.Save(ctx, owner, publishing.Draft{Name: "First Book", Author: "Test Author", Description: "A complete first book.", Language: "en", Category: "novel", EditionLabel: "First edition", SeriesID: series.ID, SeriesPosition: 1})
	if e != nil {
		t.Fatal(e)
	}
	if d.ID == d.EditionID || d.EditionID == d.LanguageEditionID || d.DeliveryID == d.LanguageEditionID {
		t.Fatal("hierarchy IDs collapsed")
	}
	if _, e = s.Catalog.Get(ctx, d.ID, "foreign"); e == nil {
		t.Fatal("foreign title visible")
	}
	stale := d
	core, e := s.Catalog.Title(ctx, d.TitleID, owner)
	if e != nil {
		t.Fatal(e)
	}
	core.Name = "Saved title"
	if _, e = s.SaveWork(ctx, owner, core); e != nil {
		t.Fatal(e)
	}
	d, e = s.Catalog.Get(ctx, d.ID, owner)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Save(ctx, owner, stale); e == nil {
		t.Fatal("stale draft overwrote metadata")
	}
	cover := bytes.Buffer{}
	if e = png.Encode(&cover, image.NewRGBA(image.Rect(0, 0, 120, 180))); e != nil {
		t.Fatal(e)
	}
	v, e := s.Upload(ctx, d.ID, owner, "cover.png", "cover", d.Version, cover.Bytes())
	if e != nil {
		t.Fatal(e)
	}
	d = v.Draft
	v, e = s.Upload(ctx, d.ID, owner, "book.pdf", "manuscript", d.Version, []byte("%PDF-test source"))
	if e != nil {
		t.Fatal(e)
	}
	d = v.Draft
	// A deterministic press output isolates workflow tests from Chromium; real conversion is covered in the browser smoke.
	j := v.Job
	pdfID := product.ID()
	_, e = db.Exec(`INSERT INTO media.assets(id,owner_id,kind,filename,mime,sha256,data) VALUES($1,$2,'release','book.pdf','application/pdf','preview-hash',$3)`, pdfID, owner, []byte("%PDF-test"))
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(`UPDATE media.jobs SET status='ready',pdf_id=$2,report='{"pageCount":3,"warnings":[],"sourceFormat":"markdown"}' WHERE id=$1`, j.ID, pdfID)
	if e != nil {
		t.Fatal(e)
	}
	epubID := product.ID()
	_, e = db.Exec(`INSERT INTO media.assets(id,owner_id,kind,filename,mime,sha256,data) VALUES($1,$2,'release','book.epub','application/epub+zip','epub-hash',$3)`, epubID, owner, []byte("EPUB-test"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE media.jobs SET epub_id=$2 WHERE id=$1`, j.ID, epubID); e != nil {
		t.Fatal(e)
	}
	r, _, e := s.Ready(ctx, d.ID, owner)
	if e != nil || !r.Ready {
		t.Fatal("not ready", r, e)
	}
	in := publishing.Submission{Version: r.Version, AgreementVersion: r.AgreementVersion, PreviewHash: r.PreviewHash, RightsConfirmed: true, PreviewConfirmed: true, Offer: "free"}
	bad := in
	bad.Offer = "paid"
	if _, e = s.Submit(ctx, d.ID, owner, bad); e == nil {
		t.Fatal("paid offer accepted")
	}
	bad = in
	bad.PreviewHash = "old"
	if _, e = s.Submit(ctx, d.ID, owner, bad); e == nil {
		t.Fatal("stale preview accepted")
	}
	review, e := s.Submit(ctx, d.ID, owner, in)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Save(ctx, owner, d); e == nil {
		t.Fatal("draft changed during review")
	}
	if _, e = s.Submit(ctx, d.ID, owner, in); e == nil {
		t.Fatal("duplicate pending review")
	}
	mux := http.NewServeMux()
	identity := testPublishingIdentity{owner, reader}
	publishing.Mount(mux, s, identity)
	reading.Mount(mux, services.Reading, identity)
	request := func(method, path, actor string, body any) int {
		var b bytes.Buffer
		if body != nil {
			json.NewEncoder(&b).Encode(body)
		}
		req := httptest.NewRequest(method, "/api/v1/"+path, &b)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-Identity", actor)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w.Code
	}
	if status := request("GET", "staff/publishing/reviews", "reader", nil); status != 401 {
		t.Fatal("reader entered staff review", status)
	}
	if status := request("GET", "creator/titles/"+d.ID, "foreign", nil); status != 404 {
		t.Fatal("foreign title", status)
	}
	if status := request("GET", "creator/titles/"+d.ID+"/preview", "foreign", nil); status != 404 {
		t.Fatal("foreign preview", status)
	}
	if _, e = services.Reading.Add(ctx, reader, d.DeliveryID); e == nil {
		t.Fatal("unapproved draft readable")
	}
	decision := publishing.Decision{Version: review.Version, Action: "approve", Reason: "Checked content, cover and worldwide rights", RightsVerified: true}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for n := 0; n < 2; n++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, e := s.Decide(ctx, review.ID, "test-reviewer", decision); results <- e }()
	}
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatal("concurrent approval must publish once", success)
	}
	b, e := services.Reading.Add(ctx, reader, d.DeliveryID)
	if e != nil || b.Title != "Saved title" {
		t.Fatal(b, e)
	}
	p, e := services.Reading.SaveProgress(ctx, reader, d.DeliveryID, reading.Progress{PublicationID: b.PublicationID, Page: 2})
	if e != nil || p.Version != 1 {
		t.Fatal(p, e)
	}
	if _, e = services.Reading.SaveProgress(ctx, reader, d.DeliveryID, reading.Progress{PublicationID: b.PublicationID, Page: 3}); e == nil {
		t.Fatal("stale progress overwrote saved place")
	}
	reopened, e := services.Reading.Book(ctx, reader, d.DeliveryID)
	if e != nil || reopened.Progress.Page != 2 {
		t.Fatal("progress not persisted", e)
	}
	epubProgress, e := services.Reading.SaveProgress(ctx, reader, d.DeliveryID, reading.Progress{PublicationID: b.PublicationID, Page: 2, Version: p.Version, Format: "epub", Location: "epubcfi(/6/2!/4/2/1:20)", Progression: 4200})
	if e != nil {
		t.Fatal(e)
	}
	restored, e := services.Reading.Book(ctx, reader, d.DeliveryID)
	if e != nil || restored.Progress.Location != epubProgress.Location || restored.Progress.Format != "epub" {
		t.Fatal("EPUB position not persisted", restored, e)
	}
	if len(restored.Book.Formats) != 2 || restored.Book.DefaultFormat != "epub" {
		t.Fatal("EPUB not advertised", restored.Book)
	}
	invalid := epubProgress
	invalid.Location = "<script>alert(1)</script>"
	if _, e = services.Reading.SaveProgress(ctx, reader, d.DeliveryID, invalid); e == nil {
		t.Fatal("invalid EPUB position accepted")
	}
	if status := request("GET", "reading/books/"+d.DeliveryID+"/content?format=epub", "", nil); status != 200 {
		t.Fatal("approved EPUB unavailable", status)
	}
	// Editing a live title leaves the approved snapshot and bytes unchanged; a new press is mandatory.
	d.Description = "Unapproved revision"
	d, e = s.Save(ctx, owner, d)
	if e != nil || d.JobID != "" {
		t.Fatal("metadata did not invalidate conversion", d, e)
	}
	live, e := services.Reading.Publications.Get(ctx, d.DeliveryID)
	if e != nil || live.Title != "Saved title" {
		t.Fatal("draft leaked into publication", live, e)
	}
	pubs, e := s.Publications(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var pub publishing.Publication
	for _, x := range pubs {
		if x.ID == b.PublicationID {
			pub = x
		}
	}
	if _, e = s.Visibility(ctx, pub.ID, "staff", publishing.Decision{Version: pub.Version, Action: "suspend", Reason: "Rights investigation"}); e != nil {
		t.Fatal(e)
	}
	if status := request("GET", "reading/books/"+d.DeliveryID+"/content", "", nil); status != 404 {
		t.Fatal("suspended content served", status)
	}
	if _, e = s.Visibility(ctx, pub.ID, "staff", publishing.Decision{Version: pub.Version + 1, Action: "restore", Reason: "Rights confirmed"}); e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(`UPDATE accounts.personal_accounts SET enabled=false WHERE id=$1`, owner)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = services.Reading.Publications.Get(ctx, d.DeliveryID); e == nil {
		t.Fatal("disabled creator remains distributed")
	}
	var audit int
	if e = db.QueryRow(`SELECT count(*) FROM publishing.audit WHERE target_id=$1 OR target_id=$2`, review.ID, pub.ID).Scan(&audit); e != nil || audit != 3 {
		t.Fatal(fmt.Sprint("missing decision audit: ", audit), e)
	}
}
