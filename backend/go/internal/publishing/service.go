// Package publishing coordinates first ebook publication through consumer-owned ports.
package publishing

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"path"
	"strings"
)

//go:embed migrations/001_publishing.sql
var schema string

//go:embed migrations/002_title_lifecycle.sql
var lifecycleSchema string

//go:embed migrations/003_title_contents.sql
var contentsSchema string

func Migrate(ctx context.Context, db *sql.DB) error {
	if e := product.Schema(ctx, db, "publishing/001", schema); e != nil {
		return e
	}
	if e := product.Schema(ctx, db, "publishing/002", lifecycleSchema); e != nil {
		return e
	}
	return product.Schema(ctx, db, "publishing/003", contentsSchema)
}

const AgreementVersion = "free-worldwide-v1"
const AudioAgreementVersion = "free-audio-worldwide-v1"
const AudioAgreementText = "I confirm I hold worldwide distribution rights for this audiobook recording, language version and cover, including required author, narrator and recording permissions. I grant Wolly a non-exclusive licence to host and distribute this audiobook free of charge until withdrawn. I have listened to the complete preview and approve this exact recording and metadata for staff review. No purchase or subscription offer is created."
const AgreementText = "I confirm I hold the rights to distribute this language edition and its cover worldwide. I grant Wolly a non-exclusive licence to host and distribute this ebook free of charge until withdrawn. I have reviewed the complete preview, including conversion warnings, and approve this exact file and metadata for staff review. No purchase or subscription offer is created."

type Draft struct {
	TitleID           string   `json:"titleId,omitempty"`
	ContentType       string   `json:"contentType,omitempty"`
	Authors           []string `json:"authors,omitempty"`
	Genre             string   `json:"genre,omitempty"`
	ID                string   `json:"id"`
	OwnerID           string   `json:"ownerId"`
	EditionID         string   `json:"editionId"`
	LanguageEditionID string   `json:"languageEditionId"`
	DeliveryID        string   `json:"deliveryId"`
	SeriesID          string   `json:"seriesId"`
	SeriesName        string   `json:"seriesName"`
	SeriesPosition    int      `json:"seriesPosition"`
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Author            string   `json:"author"`
	Language          string   `json:"language"`
	Category          string   `json:"category"`
	EditionLabel      string   `json:"editionLabel"`
	CoverID           string   `json:"coverId"`
	JobID             string   `json:"jobId"`
	Version           int      `json:"version"`
}
type Profile struct {
	DisplayName string `json:"displayName"`
	Bio         string `json:"bio"`
	Version     int    `json:"version"`
}
type Series struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type Input struct {
	ContentType string `json:"contentType,omitempty"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Language    string `json:"language"`
	BookID      string `json:"bookId"`
	Description string `json:"description"`
}
type Report struct {
	DurationSeconds int      `json:"durationSeconds,omitempty"`
	PageCount       int      `json:"pageCount"`
	WordCount       int      `json:"wordCount"`
	ChapterCount    int      `json:"chapterCount"`
	Warnings        []string `json:"warnings"`
	SourceFormat    string   `json:"sourceFormat"`
}
type Job struct {
	AudioID  string `json:"audioId,omitempty"`
	ID       string `json:"id"`
	Status   string `json:"status"`
	SourceID string `json:"sourceId"`
	PDFID    string `json:"pdfId"`
	EPUBID   string `json:"epubId"`
	Error    string `json:"error"`
	Report   Report `json:"report"`
}
type Asset struct {
	ID, OwnerID, Filename, MIME, SHA string
	Data                             []byte
}
type CoreTitle struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Authors     []string `json:"authors"`
	Genre       string   `json:"genre"`
	Version     int      `json:"version"`
}
type Catalog interface {
	Title(context.Context, string, string) (CoreTitle, error)
	TitleList(context.Context, string) ([]CoreTitle, error)
	SaveTitle(context.Context, string, CoreTitle) (CoreTitle, error)
	Contents(context.Context, string, string) ([]Draft, error)
	AddContent(context.Context, string, string, string, string, string) (Draft, error)
	Get(context.Context, string, string) (Draft, error)
	List(context.Context, string, ...string) ([]Draft, error)
	Save(context.Context, string, Draft) (Draft, error)
	Series(context.Context, string) ([]Series, error)
	CreateSeries(context.Context, string, string) (Series, error)
}
type Profiles interface {
	Get(context.Context, string) (Profile, error)
	Save(context.Context, string, Profile) (Profile, error)
}
type Media interface {
	Upload(context.Context, string, string, string, []byte) (string, error)
	Asset(context.Context, string, string) (Asset, error)
	Kind(context.Context, string, string, string) error
	Queue(context.Context, string, string, Input) (Job, error)
	Job(context.Context, string, string) (Job, error)
}
type Rights interface {
	Declare(context.Context, string, string, string, string, ...string) (string, error)
}
type Service struct {
	DB        *sql.DB
	Catalog   Catalog
	Profiles  Profiles
	Media     Media
	Rights    Rights
	Available func(context.Context, string) (bool, error)
}
type Snapshot struct {
	Draft      Draft   `json:"draft"`
	Job        Job     `json:"job"`
	Profile    Profile `json:"profile"`
	SourceHash string  `json:"sourceHash"`
	AudioHash  string  `json:"audioHash,omitempty"`
	PDFHash    string  `json:"pdfHash"`
	CoverHash  string  `json:"coverHash"`
}
type Review struct {
	ID               string   `json:"id"`
	Snapshot         Snapshot `json:"snapshot"`
	RightsID         string   `json:"rightsId"`
	AgreementVersion string   `json:"agreementVersion"`
	AgreementHash    string   `json:"agreementHash"`
	Status           string   `json:"status"`
	Version          int      `json:"version"`
	Reason           string   `json:"reason"`
	ReviewerID       string   `json:"reviewerId"`
	CreatedAt        string   `json:"createdAt"`
}
type Publication struct {
	ID       string   `json:"id"`
	Snapshot Snapshot `json:"snapshot"`
	State    string   `json:"state"`
	Version  int      `json:"version"`
}
type TitleView struct {
	Draft       Draft        `json:"draft"`
	Job         *Job         `json:"job"`
	Review      *Review      `json:"review"`
	Publication *Publication `json:"publication"`
}
type Readiness struct {
	Version          int      `json:"version"`
	Ready            bool     `json:"ready"`
	Issues           []string `json:"issues"`
	Warnings         []string `json:"warnings"`
	PreviewHash      string   `json:"previewHash"`
	AgreementVersion string   `json:"agreementVersion"`
	AgreementText    string   `json:"agreementText"`
}

func (s *Service) lock(ctx context.Context, id string) (func(), error) {
	conn, e := s.DB.Conn(ctx)
	if e != nil {
		return nil, e
	}
	if _, e = conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtextextended($1,78121))`, id); e != nil {
		conn.Close()
		return nil, e
	}
	return func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 3000000000)
		defer cancel()
		_, _ = conn.ExecContext(cleanup, `SELECT pg_advisory_unlock(hashtextextended($1,78121))`, id)
		conn.Close()
	}, nil
}
func (s *Service) editable(ctx context.Context, id string) error {
	if e := s.notDeleted(ctx, id); e != nil {
		return e
	}
	var pending bool
	e := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM publishing.reviews WHERE title_id=$1 AND status='pending')`, id).Scan(&pending)
	if e == nil && pending {
		return product.Fail(409, "under_review", "This title is under review. Withdraw the submission to edit it, or wait for a decision.")
	}
	return e
}
func (s *Service) View(ctx context.Context, id, owner string) (TitleView, error) {
	d, e := s.Catalog.Get(ctx, id, owner)
	v := TitleView{Draft: d}
	if e != nil {
		return v, e
	}
	if e = s.notDeleted(ctx, id); e != nil {
		return v, e
	}
	if d.JobID != "" {
		j, e := s.Media.Job(ctx, d.JobID, owner)
		if e != nil {
			return v, e
		}
		v.Job = &j
	}
	reviews, e := s.reviews(ctx, `WHERE title_id=$1 ORDER BY created_at DESC,id DESC LIMIT 1`, id)
	if e != nil {
		return v, e
	}
	if len(reviews) > 0 {
		v.Review = &reviews[0]
	}
	p, e := s.publications(ctx, `WHERE title_id=$1 AND state IN('published','suspended')`, id)
	if e != nil {
		return v, e
	}
	if len(p) > 0 {
		v.Publication = &p[0]
	}
	return v, nil
}
func (s *Service) Save(ctx context.Context, owner string, d Draft) (Draft, error) {
	if d.ID == "" {
		d.OwnerID = ""
		d.EditionID = ""
		d.LanguageEditionID = ""
		d.DeliveryID = ""
		d.JobID = ""
		d.CoverID = ""
		d.Version = 0
		return s.Catalog.Save(ctx, owner, d)
	}
	unlock, e := s.lock(ctx, d.ID)
	if e != nil {
		return d, e
	}
	defer unlock()
	old, e := s.Catalog.Get(ctx, d.ID, owner)
	if e != nil {
		return d, e
	}
	if e = s.editable(ctx, d.ID); e != nil {
		return d, e
	}
	if old.Version != d.Version {
		return d, product.Fail(409, "stale_version", "This content changed. Reload before saving.")
	}
	if d.Name != old.Name || d.Author != old.Author {
		return d, product.Fail(422, "shared_title_metadata", "Update shared name and authors through title details.")
	}
	if old.Language != d.Language {
		pubs, e := s.publications(ctx, `WHERE title_id=$1 AND state IN('published','suspended')`, d.ID)
		if e != nil {
			return d, e
		}
		if len(pubs) > 0 {
			return d, product.Fail(422, "published_language", "Add a new content version for another language. A published version's language cannot change.")
		}
	}
	if old.Name != d.Name || old.Author != d.Author || old.Language != d.Language || old.Description != d.Description {
		old.JobID = ""
	}
	old.Name = d.Name
	old.Description = d.Description
	old.Author = d.Author
	old.Category = d.Category
	old.Language = d.Language
	old.EditionLabel = d.EditionLabel
	old.SeriesID = d.SeriesID
	old.SeriesPosition = d.SeriesPosition
	old.Version = d.Version
	return s.Catalog.Save(ctx, owner, old)
}
func (s *Service) Upload(ctx context.Context, id, owner, filename, kind string, version int, data []byte) (TitleView, error) {
	unlock, e := s.lock(ctx, id)
	if e != nil {
		return TitleView{}, e
	}
	defer unlock()
	d, e := s.Catalog.Get(ctx, id, owner)
	if e != nil {
		return TitleView{}, e
	}
	if e = s.editable(ctx, id); e != nil {
		return TitleView{}, e
	}
	if d.Version != version {
		return TitleView{}, product.Fail(409, "stale_version", "This draft changed. Reload it before uploading.")
	}
	if kind != "cover" && kind != "manuscript" {
		return TitleView{}, product.Fail(422, "invalid_upload", "Choose manuscript or cover.")
	}
	if kind == "manuscript" {
		ext := strings.ToLower(path.Ext(filename))
		audio := d.ContentType == "audiobook"
		if audio && ext != ".mp3" && ext != ".m4b" || !audio && ext != ".pdf" && ext != ".epub" {
			return TitleView{}, product.Fail(422, "unsupported_format", "Upload PDF or EPUB for ebooks; MP3 or M4B for audiobooks.")
		}
	}
	asset, e := s.Media.Upload(ctx, owner, filename, kind, data)
	if e != nil {
		return TitleView{}, e
	}
	if kind == "cover" {
		d.CoverID = asset
	} else {
		j, e := s.Media.Queue(ctx, owner, asset, Input{ContentType: d.ContentType, Title: d.Name, Author: d.Author, Language: d.Language, BookID: d.DeliveryID, Description: d.Description})
		if e != nil {
			return TitleView{}, e
		}
		d.JobID = j.ID
	}
	if _, e = s.Catalog.Save(ctx, owner, d); e != nil {
		return TitleView{}, e
	}
	return s.View(ctx, id, owner)
}
func (s *Service) Ready(ctx context.Context, id, owner string) (Readiness, Snapshot, error) {
	v, e := s.View(ctx, id, owner)
	r := Readiness{Version: v.Draft.Version, Issues: []string{}, Warnings: []string{}, AgreementVersion: AgreementVersion, AgreementText: AgreementText}
	snapshot := Snapshot{Draft: v.Draft}
	if e != nil {
		return r, snapshot, e
	}
	p, e := s.Profiles.Get(ctx, owner)
	if e != nil {
		return r, snapshot, e
	}
	snapshot.Profile = p
	if p.DisplayName == "" {
		r.Issues = append(r.Issues, "Complete your public creator profile.")
	}
	d := v.Draft
	if d.ContentType == "audiobook" {
		r.AgreementVersion = AudioAgreementVersion
		r.AgreementText = AudioAgreementText
	}
	if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Author) == "" || strings.TrimSpace(d.Description) == "" || d.EditionLabel == "" {
		r.Issues = append(r.Issues, "Provide title, author credit, description and edition label.")
	}
	if d.CoverID == "" {
		r.Issues = append(r.Issues, "Upload a cover.")
	} else {
		a, e := s.Media.Asset(ctx, d.CoverID, owner)
		if e != nil {
			return r, snapshot, e
		}
		snapshot.CoverHash = a.SHA
	}
	if v.Job == nil || v.Job.Status != "ready" {
		r.Issues = append(r.Issues, "Upload a manuscript and wait for successful processing.")
	} else {
		snapshot.Job = *v.Job
		r.Warnings = v.Job.Report.Warnings
		previewID := v.Job.PDFID
		if d.ContentType == "audiobook" {
			previewID = v.Job.AudioID
		}
		a, e := s.Media.Asset(ctx, previewID, owner)
		if e != nil {
			return r, snapshot, e
		}
		if d.ContentType == "audiobook" {
			snapshot.AudioHash = a.SHA
		} else {
			snapshot.PDFHash = a.SHA
		}
		r.PreviewHash = a.SHA
		a, e = s.Media.Asset(ctx, v.Job.SourceID, owner)
		if e != nil {
			return r, snapshot, e
		}
		snapshot.SourceHash = a.SHA
	}
	if v.Review != nil && v.Review.Status == "pending" {
		r.Issues = append(r.Issues, "Already awaiting staff review.")
	}
	r.Ready = len(r.Issues) == 0
	return r, snapshot, nil
}

type Submission struct {
	Version          int    `json:"version"`
	AgreementVersion string `json:"agreementVersion"`
	PreviewHash      string `json:"previewHash"`
	RightsConfirmed  bool   `json:"rightsConfirmed"`
	PreviewConfirmed bool   `json:"previewConfirmed"`
	Offer            string `json:"offer"`
}

func (s *Service) Submit(ctx context.Context, id, owner string, in Submission) (Review, error) {
	unlock, e := s.lock(ctx, id)
	if e != nil {
		return Review{}, e
	}
	defer unlock()
	r, snapshot, e := s.Ready(ctx, id, owner)
	if e != nil {
		return Review{}, e
	}
	if r.Version != in.Version {
		return Review{}, product.Fail(409, "stale_version", "The draft changed. Reload readiness before submitting.")
	}
	if !r.Ready {
		return Review{}, product.Fail(422, "not_ready", strings.Join(r.Issues, " "))
	}
	if in.AgreementVersion != r.AgreementVersion || in.PreviewHash != r.PreviewHash || !in.RightsConfirmed || !in.PreviewConfirmed || in.Offer != "free" {
		return Review{}, product.Fail(422, "invalid_submission", "Accept the current free distribution terms, confirm your rights and review the exact preview. Only free offers are enabled.")
	}
	rights, e := s.Rights.Declare(ctx, owner, snapshot.Draft.DeliveryID, snapshot.Draft.Language, snapshot.SourceHash, r.AgreementVersion)
	if e != nil {
		return Review{}, e
	}
	idReview := product.ID()
	b, _ := json.Marshal(snapshot)
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(r.AgreementText)))
	_, e = s.DB.ExecContext(ctx, `INSERT INTO publishing.reviews(id,title_id,owner_id,snapshot,rights_id,agreement_version,agreement_hash,preview_hash) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, idReview, id, owner, b, rights, r.AgreementVersion, hash, r.PreviewHash)
	if e != nil {
		return Review{}, e
	}
	rows, e := s.reviews(ctx, `WHERE id=$1`, idReview)
	if e != nil {
		return Review{}, e
	}
	return rows[0], nil
}
func (s *Service) reviews(ctx context.Context, clause string, args ...any) ([]Review, error) {
	v := []Review{}
	rows, e := s.DB.QueryContext(ctx, `SELECT id,snapshot,rights_id,agreement_version,agreement_hash,status,version,reason,COALESCE(reviewer_id,''),to_char(created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"') FROM publishing.reviews `+clause, args...)
	if e != nil {
		return v, e
	}
	defer rows.Close()
	for rows.Next() {
		var r Review
		var b []byte
		if e = rows.Scan(&r.ID, &b, &r.RightsID, &r.AgreementVersion, &r.AgreementHash, &r.Status, &r.Version, &r.Reason, &r.ReviewerID, &r.CreatedAt); e != nil {
			return v, e
		}
		if e = json.Unmarshal(b, &r.Snapshot); e != nil {
			return v, e
		}
		v = append(v, r)
	}
	return v, rows.Err()
}
func (s *Service) Reviews(ctx context.Context) ([]Review, error) {
	return s.reviews(ctx, `ORDER BY (status='pending') DESC,created_at DESC LIMIT 500`)
}
func (s *Service) Review(ctx context.Context, id string) (Review, error) {
	r, e := s.reviews(ctx, `WHERE id=$1`, id)
	if e != nil {
		return Review{}, e
	}
	if len(r) == 0 {
		return Review{}, product.Fail(404, "not_found", "Review not found.")
	}
	return r[0], nil
}

type Decision struct {
	Version        int    `json:"version"`
	Action         string `json:"action"`
	Reason         string `json:"reason"`
	RightsVerified bool   `json:"rightsVerified"`
}

func (s *Service) Decide(ctx context.Context, id, actor string, in Decision) (Review, error) {
	r, e := s.Review(ctx, id)
	if e != nil {
		return r, e
	}
	unlock, e := s.lock(ctx, r.Snapshot.Draft.ID)
	if e != nil {
		return r, e
	}
	defer unlock()
	r, e = s.Review(ctx, id)
	if e != nil {
		return r, e
	}
	if in.Version != r.Version || r.Status != "pending" {
		return r, product.Fail(409, "stale_version", "This review has already changed. Reload before deciding.")
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if len(in.Reason) < 3 || len(in.Reason) > 3000 || (in.Action != "approve" && in.Action != "reject") || in.Action == "approve" && !in.RightsVerified {
		return r, product.Fail(422, "invalid_decision", "Provide a review reason and confirm rights checks when approving.")
	}
	if in.Action == "approve" {
		ok, e := s.Available(ctx, r.Snapshot.Draft.OwnerID)
		if e != nil {
			return r, e
		}
		if !ok {
			return r, product.Fail(422, "creator_unavailable", "The creator account must be active before approval.")
		}
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return r, e
	}
	defer tx.Rollback()
	status := "rejected"
	if in.Action == "approve" {
		status = "approved"
		d := r.Snapshot.Draft
		if _, e = tx.ExecContext(ctx, `UPDATE publishing.publications SET state='superseded',version=version+1 WHERE delivery_id=$1 AND state IN('published','suspended')`, d.DeliveryID); e != nil {
			return r, e
		}
		b, _ := json.Marshal(r.Snapshot)
		if _, e = tx.ExecContext(ctx, `INSERT INTO publishing.publications(id,delivery_id,title_id,owner_id,review_id,snapshot) VALUES($1,$2,$3,$4,$5,$6)`, product.ID(), d.DeliveryID, d.ID, d.OwnerID, r.ID, b); e != nil {
			return r, e
		}
	}
	if _, e = tx.ExecContext(ctx, `UPDATE publishing.reviews SET status=$2,version=version+1,reason=$3,reviewer_id=$4,decided_at=now() WHERE id=$1`, id, status, in.Reason, actor); e != nil {
		return r, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO publishing.audit(id,actor_id,action,target_id,reason) VALUES($1,$2,$3,$4,$5)`, product.ID(), actor, in.Action, id, in.Reason); e != nil {
		return r, e
	}
	if e = tx.Commit(); e != nil {
		return r, e
	}
	return s.Review(ctx, id)
}
func (s *Service) publications(ctx context.Context, clause string, args ...any) ([]Publication, error) {
	v := []Publication{}
	rows, e := s.DB.QueryContext(ctx, `SELECT id,snapshot,state,version FROM publishing.publications `+clause, args...)
	if e != nil {
		return v, e
	}
	defer rows.Close()
	for rows.Next() {
		var p Publication
		var b []byte
		if e = rows.Scan(&p.ID, &b, &p.State, &p.Version); e != nil {
			return v, e
		}
		if e = json.Unmarshal(b, &p.Snapshot); e != nil {
			return v, e
		}
		v = append(v, p)
	}
	return v, rows.Err()
}
func (s *Service) Publications(ctx context.Context) ([]Publication, error) {
	return s.publications(ctx, `WHERE state IN('published','suspended') ORDER BY created_at DESC LIMIT 500`)
}
func (s *Service) Publication(ctx context.Context, delivery string) (Publication, error) {
	v, e := s.publications(ctx, `WHERE delivery_id=$1 AND state='published'`, delivery)
	if e != nil {
		return Publication{}, e
	}
	if len(v) == 0 {
		return Publication{}, product.Fail(404, "not_found", "This book is not currently available.")
	}
	ok, e := s.Available(ctx, v[0].Snapshot.Draft.OwnerID)
	if e != nil {
		return Publication{}, e
	}
	if !ok {
		return Publication{}, product.Fail(404, "not_found", "This book is not currently available.")
	}
	return v[0], nil
}
func (s *Service) Visibility(ctx context.Context, id, actor string, in Decision) (Publication, error) {
	v, e := s.publications(ctx, `WHERE id=$1`, id)
	if e != nil {
		return Publication{}, e
	}
	if len(v) == 0 {
		return Publication{}, product.Fail(404, "not_found", "Publication not found.")
	}
	p := v[0]
	unlock, e := s.lock(ctx, p.Snapshot.Draft.ID)
	if e != nil {
		return p, e
	}
	defer unlock()
	if len(strings.TrimSpace(in.Reason)) < 3 || len(in.Reason) > 3000 || (in.Action != "suspend" && in.Action != "restore") {
		return p, product.Fail(422, "invalid_decision", "Choose suspend or restore and provide a reason.")
	}
	state := "published"
	if in.Action == "suspend" {
		state = "suspended"
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return p, e
	}
	defer tx.Rollback()
	e = tx.QueryRowContext(ctx, `UPDATE publishing.publications SET state=$3,version=version+1 WHERE id=$1 AND version=$2 AND state IN('published','suspended') RETURNING version`, id, in.Version, state).Scan(&p.Version)
	if e == sql.ErrNoRows {
		return p, product.Fail(409, "stale_version", "Publication changed. Reload before continuing.")
	}
	if e != nil {
		return p, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO publishing.audit(id,actor_id,action,target_id,reason) VALUES($1,$2,$3,$4,$5)`, product.ID(), actor, in.Action, id, in.Reason); e != nil {
		return p, e
	}
	p.State = state
	return p, tx.Commit()
}
