package app

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"github.com/saintjanney/wolly/backend/go/internal/publishing"
	"github.com/saintjanney/wolly/backend/go/internal/reading"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestTitleContentsHierarchy(t *testing.T) {
	svc, db, owner := titleFixture(t)
	s := svc.Publishing
	ctx := context.Background()
	title, e := s.SaveWork(ctx, owner, publishing.CoreTitle{Name: "The Harbour", Description: "Shared title description", Authors: []string{"Ama Mensah", "Kofi Boateng"}, Genre: "Historical fiction"})
	if e != nil {
		t.Fatal(e)
	}
	if title.ID == "" || title.Version != 1 {
		t.Fatal(title)
	}
	en, e := s.AddContent(ctx, title.ID, owner, publishing.ContentRequest{ContentType: "ebook", Language: "en", Description: "English ebook description"})
	if e != nil {
		t.Fatal(e)
	}
	if en.Draft.Name != title.Name || en.Draft.Author != "Ama Mensah, Kofi Boateng" || en.Draft.Genre != title.Genre || en.Draft.Description == title.Description || en.Draft.TitleID != title.ID {
		t.Fatal(en)
	}
	for _, lang := range []string{"EN", "eng", "en-GB", "en-US"} {
		_, e = s.AddContent(ctx, title.ID, owner, publishing.ContentRequest{ContentType: "ebook", Language: lang, Description: "Duplicate"})
		faultCode(t, e, 409, "duplicate_content")
	}
	audio, e := s.AddContent(ctx, title.ID, owner, publishing.ContentRequest{ContentType: "audiobook", Language: "en", Description: "English recording"})
	if e != nil {
		t.Fatal(e)
	}
	fr, e := s.AddContent(ctx, title.ID, owner, publishing.ContentRequest{ContentType: "ebook", Language: "fr", Description: "French ebook"})
	if e != nil {
		t.Fatal(e)
	}
	d := fr.Draft
	d.Language = "en"
	_, e = s.Save(ctx, owner, d)
	faultCode(t, e, 409, "duplicate_content")
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.AddContent(ctx, title.ID, owner, publishing.ContentRequest{ContentType: "audiobook", Language: "fr", Description: "French recording"})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	success, conflicts := 0, 0
	for err := range errs {
		if err == nil {
			success++
		} else {
			faultCode(t, err, 409, "duplicate_content")
			conflicts++
		}
	}
	if success != 1 || conflicts != 1 {
		t.Fatal(success, conflicts)
	}
	_, e = s.Work(ctx, title.ID, "foreign")
	faultCode(t, e, 404, "not_found")
	_, e = s.AddContent(ctx, title.ID, "foreign", publishing.ContentRequest{ContentType: "ebook", Language: "es", Description: "Foreign"})
	faultCode(t, e, 404, "not_found")
	for _, n := range []string{"file.docx", "file.txt", "file.md", "file.mp3"} {
		_, e = s.Upload(ctx, en.Draft.ID, owner, n, "manuscript", en.Draft.Version, []byte("invalid"))
		faultCode(t, e, 422, "unsupported_format")
	}
	_, e = s.Upload(ctx, audio.Draft.ID, owner, "file.pdf", "manuscript", audio.Draft.Version, []byte("%PDF-test"))
	faultCode(t, e, 422, "unsupported_format")
	// Simulate a ready derivative at the media port, exercising real immutable snapshots,
	// audio terms, staff approval, library authorization and per-recording progress.
	var cover bytes.Buffer
	png.Encode(&cover, image.NewRGBA(image.Rect(0, 0, 120, 180)))
	audio, e = s.Upload(ctx, audio.Draft.ID, owner, "cover.png", "cover", audio.Draft.Version, cover.Bytes())
	if e != nil {
		t.Fatal(e)
	}
	audio, e = s.Upload(ctx, audio.Draft.ID, owner, "recording.mp3", "manuscript", audio.Draft.Version, []byte("ID3test recording"))
	if e != nil {
		t.Fatal(e)
	}
	aid := product.ID()
	if _, e = db.Exec(`INSERT INTO media.assets(id,owner_id,kind,filename,mime,sha256,data) VALUES($1,$2,'release','book.mp3','audio/mpeg','audio-hash',$3)`, aid, owner, []byte("ID3release")); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE media.jobs SET status='ready',audio_id=$2,report='{"pageCount":0,"durationSeconds":120,"warnings":[],"sourceFormat":"mp3"}' WHERE id=$1`, audio.Job.ID, aid); e != nil {
		t.Fatal(e)
	}
	ready, snapshot, e := s.Ready(ctx, audio.Draft.ID, owner)
	if e != nil || !ready.Ready || ready.PreviewHash != "audio-hash" || snapshot.AudioHash != "audio-hash" || ready.AgreementVersion != publishing.AudioAgreementVersion {
		t.Fatal(ready, snapshot, e)
	}
	review, e := s.Submit(ctx, audio.Draft.ID, owner, publishing.Submission{Version: ready.Version, AgreementVersion: ready.AgreementVersion, PreviewHash: ready.PreviewHash, RightsConfirmed: true, PreviewConfirmed: true, Offer: "free"})
	if e != nil {
		t.Fatal(e)
	}
	var terms string
	if e = db.QueryRow(`SELECT terms_version FROM rights.declarations WHERE id=$1`, review.RightsID).Scan(&terms); e != nil || terms != publishing.AudioAgreementVersion {
		t.Fatal(terms, e)
	}
	title.Name = "Revised title"
	_, e = s.SaveWork(ctx, owner, title)
	faultCode(t, e, 409, "under_review")
	_, e = s.Decide(ctx, review.ID, "reviewer", publishing.Decision{Version: review.Version, Action: "approve", Reason: "Recording and rights checked", RightsVerified: true})
	if e != nil {
		t.Fatal(e)
	}
	b, e := svc.Reading.Add(ctx, "reader-"+owner, audio.Draft.DeliveryID)
	if e != nil || b.ContentType != "audiobook" || b.DefaultFormat != "audio" || b.DurationSeconds != 120 || len(b.Formats) != 1 {
		t.Fatal(b, e)
	}
	p, e := svc.Reading.SaveProgress(ctx, "reader-"+owner, b.DeliveryID, reading.Progress{PublicationID: b.PublicationID, Format: "audio", PositionSeconds: 42})
	if e != nil || p.Version != 1 || p.Progression != 3500 {
		t.Fatal(p, e)
	}
	p.PositionSeconds = 63
	p, e = svc.Reading.SaveProgress(ctx, "reader-"+owner, b.DeliveryID, p)
	if e != nil || p.Version != 2 {
		t.Fatal(p, e)
	}
	p.PositionSeconds = 121
	_, e = svc.Reading.SaveProgress(ctx, "reader-"+owner, b.DeliveryID, p)
	faultCode(t, e, 422, "invalid_location")
	a, e := svc.Reading.Publications.Asset(ctx, b.DeliveryID, false, "audio")
	if e != nil || a.MIME != "audio/mpeg" {
		t.Fatal(a, e)
	}
	// Metadata changes update all private versions; approval snapshots stay immutable.
	title, e = s.SaveWork(ctx, owner, title)
	if e != nil {
		t.Fatal(e)
	}
	fresh, e := s.Work(ctx, title.ID, owner)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range fresh.Contents {
		if c.Draft.Name != "Revised title" {
			t.Fatal(c.Draft)
		}
	}
	live, e := svc.Reading.Publications.Get(ctx, b.DeliveryID)
	if e != nil || live.Title != "The Harbour" {
		t.Fatal(live, e)
	}
	before := fresh.DeleteToken
	_, e = s.AddContent(ctx, title.ID, owner, publishing.ContentRequest{ContentType: "ebook", Language: "es", Description: "Spanish ebook"})
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.DeleteWork(ctx, title.ID, owner, publishing.WorkDelete{Token: before, Confirmation: "DELETE"})
	faultCode(t, e, 409, "stale_version")
	fresh, e = s.Work(ctx, title.ID, owner)
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.DeleteWork(ctx, title.ID, owner, publishing.WorkDelete{Token: fresh.DeleteToken, Confirmation: "DELETE"})
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.Work(ctx, title.ID, owner)
	faultCode(t, e, 404, "not_found")
	_, e = svc.Reading.Publications.Get(ctx, b.DeliveryID)
	faultCode(t, e, 404, "not_found")
	if _, e = s.Review(ctx, review.ID); e != nil {
		t.Fatal("lost immutable review", e)
	}
}
func TestTitleContentHTTPContract(t *testing.T) {
	svc, _, owner := titleFixture(t)
	mux := http.NewServeMux()
	publishing.Mount(mux, svc.Publishing, testPublishingIdentity{owner: owner, reader: owner})
	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "http://wolly.test/api/v1/creator/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	w := call("POST", "works", `{"id":"ignored","name":"HTTP title","description":"Description","authors":["First Author","Second Author"],"genre":"Fantasy","version":0}`)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var envelope struct {
		Data publishing.CoreTitle `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &envelope)
	id := envelope.Data.ID
	if id == "ignored" || id == "" {
		t.Fatal(envelope)
	}
	w = call("POST", "works/"+id+"/contents", `{"contentType":"audiobook","language":"en","description":"Recording"}`)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call("GET", "works/"+id, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"contentType":"audiobook"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	w = call("POST", "works/"+id+"/contents", `{"contentType":"audiobook","language":"en","description":"Duplicate"}`)
	if w.Code != 409 {
		t.Fatal(w.Code, w.Body.String())
	}
}
func faultCode(t *testing.T, e error, status int, code string) {
	t.Helper()
	f, ok := e.(*product.Fault)
	if !ok || f.Status != status || f.Code != code {
		t.Fatalf("expected %d %s; got %v", status, code, e)
	}
}
