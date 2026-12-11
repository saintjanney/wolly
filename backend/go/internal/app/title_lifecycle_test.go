package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/saintjanney/wolly/backend/go/internal/accounts"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"github.com/saintjanney/wolly/backend/go/internal/publishing"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func titleFixture(t *testing.T) (*PublishingServices, *sql.DB, string) {
	t.Helper()
	dsn := os.Getenv("WOLLY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	if e = accounts.Migrate(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = MigratePublishing(ctx, db); e != nil {
		t.Fatal(e)
	}
	owner, user := product.ID(), product.ID()
	if _, e = db.Exec(`INSERT INTO accounts.users(id,first_name,last_name,date_of_birth,email,verified_at) VALUES($1,'Test','Creator','1995-01-01',$2,now())`, user, user+"@example.com"); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`INSERT INTO accounts.personal_accounts(id,user_id,creator_enabled) VALUES($1,$2,true)`, owner, user); e != nil {
		t.Fatal(e)
	}
	auth, e := accounts.New(db, []byte(strings.Repeat("test", 10)), discardMail{})
	if e != nil {
		t.Fatal(e)
	}
	services := NewPublishing(db, auth, "")
	if _, e = services.Publishing.Profiles.Save(ctx, owner, publishing.Profile{DisplayName: "Lifecycle author"}); e != nil {
		t.Fatal(e)
	}
	return services, db, owner
}
func lifecycleDraft(t *testing.T, s *publishing.Service, owner string) publishing.Draft {
	t.Helper()
	d, e := s.Save(context.Background(), owner, publishing.Draft{Name: "Lifecycle title", Description: "A title for lifecycle tests", Author: "Test author", Language: "en", Category: "novel", EditionLabel: "First edition"})
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func readyLifecycleDraft(t *testing.T, s *publishing.Service, db *sql.DB, owner string) publishing.Draft {
	t.Helper()
	ctx := context.Background()
	d := lifecycleDraft(t, s, owner)
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 120, 180)))
	v, e := s.Upload(ctx, d.ID, owner, "cover.png", "cover", d.Version, b.Bytes())
	if e != nil {
		t.Fatal(e)
	}
	v, e = s.Upload(ctx, d.ID, owner, "source.pdf", "manuscript", v.Draft.Version, []byte("%PDF-test source"))
	if e != nil {
		t.Fatal(e)
	}
	pdf := product.ID()
	if _, e = db.Exec(`INSERT INTO media.assets(id,owner_id,kind,filename,mime,sha256,data) VALUES($1,$2,'release','book.pdf','application/pdf','lifecycle-preview',$3)`, pdf, owner, []byte("%PDF-test")); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE media.jobs SET status='ready',pdf_id=$2,report='{"pageCount":3,"warnings":[],"sourceFormat":"text"}' WHERE id=$1`, v.Job.ID, pdf); e != nil {
		t.Fatal(e)
	}
	return v.Draft
}
func lifecycleSubmission(t *testing.T, s *publishing.Service, d publishing.Draft, owner string) publishing.Review {
	t.Helper()
	r, _, e := s.Ready(context.Background(), d.ID, owner)
	if e != nil || !r.Ready {
		t.Fatal(r, e)
	}
	v, e := s.Submit(context.Background(), d.ID, owner, publishing.Submission{Version: r.Version, AgreementVersion: r.AgreementVersion, PreviewHash: r.PreviewHash, RightsConfirmed: true, PreviewConfirmed: true, Offer: "free"})
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func lifecycleDelete(v publishing.TitleView) publishing.DeleteRequest {
	r := publishing.DeleteRequest{Version: v.Draft.Version, Confirmation: "DELETE"}
	if v.Review != nil {
		r.ReviewID = v.Review.ID
		r.ReviewVersion = v.Review.Version
	}
	if v.Publication != nil {
		r.PublicationID = v.Publication.ID
		r.PublicationVersion = v.Publication.Version
	}
	return r
}
func lifecycleFault(t *testing.T, e error, status int) {
	t.Helper()
	var f *product.Fault
	if !errors.As(e, &f) || f.Status != status {
		t.Fatalf("expected %d fault, got %v", status, e)
	}
}
func TestTitleUpdateAndDelete(t *testing.T) {
	services, db, owner := titleFixture(t)
	s := services.Publishing
	ctx := context.Background()
	d := lifecycleDraft(t, s, owner)
	old := d
	core, e := s.Catalog.Title(ctx, d.TitleID, owner)
	if e != nil {
		t.Fatal(e)
	}
	core.Name = "Updated title"
	if _, e = s.SaveWork(ctx, owner, core); e != nil {
		t.Fatal(e)
	}
	d, e = s.Catalog.Get(ctx, d.ID, owner)
	if e != nil {
		t.Fatal(e)
	}
	d.Description = "An updated description"
	d, e = s.Save(ctx, owner, d)
	if e != nil {
		t.Fatal(e)
	}
	v, e := s.View(ctx, d.ID, owner)
	if e != nil || v.Draft.Name != "Updated title" || v.Draft.Description != d.Description {
		t.Fatal("update did not persist", v, e)
	}
	_, e = s.Save(ctx, owner, old)
	lifecycleFault(t, e, 409)
	in := lifecycleDelete(v)
	_, e = s.Delete(ctx, d.ID, "foreign", in)
	lifecycleFault(t, e, 404)
	bad := in
	bad.Confirmation = ""
	_, e = s.Delete(ctx, d.ID, owner, bad)
	lifecycleFault(t, e, 422)
	bad = in
	bad.Version = old.Version
	_, e = s.Delete(ctx, d.ID, owner, bad)
	lifecycleFault(t, e, 409)
	mux := http.NewServeMux()
	publishing.Mount(mux, s, testPublishingIdentity{owner: owner})
	request := func(actor, origin string) int {
		b, _ := json.Marshal(in)
		r := httptest.NewRequest("DELETE", "/api/v1/creator/titles/"+d.ID, bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Test-Identity", actor)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Code
	}
	if request("reader", "") != 403 || request("foreign", "") != 404 || request("", "https://foreign.example") != 403 {
		t.Fatal("delete authorization/origin boundary failed")
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for n := 0; n < 2; n++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, e := s.Delete(ctx, d.ID, owner, in); results <- e }()
	}
	wg.Wait()
	close(results)
	for e := range results {
		if e != nil {
			t.Fatal("idempotent deletion failed", e)
		}
	}
	if request("", "") != 200 {
		t.Fatal("HTTP delete retry failed")
	}
	_, e = s.View(ctx, d.ID, owner)
	lifecycleFault(t, e, 404)
	_, e = s.Save(ctx, owner, d)
	lifecycleFault(t, e, 404)
	_, e = s.Upload(ctx, d.ID, owner, "new.txt", "manuscript", d.Version, []byte("new"))
	lifecycleFault(t, e, 404)
	list, e := s.Titles(ctx, owner)
	if e != nil || len(list) != 0 {
		t.Fatal("deleted title still listed", list, e)
	}
	var count int
	db.QueryRow(`SELECT count(*) FROM publishing.audit WHERE target_id=$1 AND action='delete_title' AND actor_type='creator'`, d.ID).Scan(&count)
	if count != 1 {
		t.Fatal("delete audit duplicated", count)
	}
}
func TestWithdrawReviewEditAndDeleteLiveTitle(t *testing.T) {
	services, db, owner := titleFixture(t)
	s := services.Publishing
	ctx := context.Background()
	d := readyLifecycleDraft(t, s, db, owner)
	review := lifecycleSubmission(t, s, d, owner)
	v, _ := s.View(ctx, d.ID, owner)
	stale := lifecycleDelete(v)
	v, e := s.WithdrawReview(ctx, d.ID, owner, publishing.ReviewWithdrawal{Version: d.Version, ReviewID: review.ID, ReviewVersion: review.Version})
	if e != nil || v.Review.Status != "withdrawn" {
		t.Fatal(v, e)
	}
	decision := publishing.Decision{Version: review.Version, Action: "approve", Reason: "Test approval", RightsVerified: true}
	_, e = s.Decide(ctx, review.ID, "staff", decision)
	lifecycleFault(t, e, 409)
	d.EditionLabel = "Updated edition"
	d, e = s.Save(ctx, owner, d)
	if e != nil {
		t.Fatal("withdraw did not unlock editing", e)
	}
	review = lifecycleSubmission(t, s, d, owner)
	_, e = s.Delete(ctx, d.ID, owner, stale)
	lifecycleFault(t, e, 409)
	v, _ = s.View(ctx, d.ID, owner)
	stale = lifecycleDelete(v)
	decision.Version = review.Version
	if _, e = s.Decide(ctx, review.ID, "staff", decision); e != nil {
		t.Fatal(e)
	}
	_, e = s.Delete(ctx, d.ID, owner, stale)
	lifecycleFault(t, e, 409)
	reader := product.ID()
	book, e := services.Reading.Add(ctx, reader, d.DeliveryID)
	if e != nil {
		t.Fatal(e)
	}
	d.EditionLabel = "Next correction"
	d, e = s.Save(ctx, owner, d)
	if e != nil {
		t.Fatal(e)
	}
	pending := lifecycleSubmission(t, s, d, owner)
	v, _ = s.View(ctx, d.ID, owner)
	pub := *v.Publication
	if _, e = s.Delete(ctx, d.ID, owner, lifecycleDelete(v)); e != nil {
		t.Fatal(e)
	}
	_, e = s.Publication(ctx, d.DeliveryID)
	lifecycleFault(t, e, 404)
	library, e := services.Reading.Library(ctx, reader)
	if e != nil || len(library) != 1 || library[0].Book.Available || library[0].Book.PublicationID != book.PublicationID {
		t.Fatal("reader history was lost or remains readable", library, e)
	}
	_, e = s.Visibility(ctx, pub.ID, "staff", publishing.Decision{Version: pub.Version + 1, Action: "restore", Reason: "Cannot restore deleted title"})
	lifecycleFault(t, e, 409)
	_, e = s.Decide(ctx, pending.ID, "staff", publishing.Decision{Version: pending.Version, Action: "approve", Reason: "Cannot approve deleted title", RightsVerified: true})
	lifecycleFault(t, e, 409)
	retained, e := s.Review(ctx, pending.ID)
	if e != nil || retained.Status != "withdrawn" || retained.Snapshot.SourceHash == "" {
		t.Fatal("immutable evidence lost", retained, e)
	}
	mux := http.NewServeMux()
	publishing.Mount(mux, s, testPublishingIdentity{owner: owner})
	for _, path := range []string{"cover", "preview", "readiness"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/creator/titles/"+d.ID+"/"+path, nil))
		if w.Code != 404 {
			t.Fatalf("deleted title %s exposed: %d", path, w.Code)
		}
	}
}
