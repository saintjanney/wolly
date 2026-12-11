package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/saintjanney/wolly/backend/go/internal/accounts"
	"github.com/saintjanney/wolly/backend/go/internal/catalog"
	"github.com/saintjanney/wolly/backend/go/internal/media"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"github.com/saintjanney/wolly/backend/go/internal/profiles"
	"github.com/saintjanney/wolly/backend/go/internal/publishing"
	"github.com/saintjanney/wolly/backend/go/internal/reading"
	"github.com/saintjanney/wolly/backend/go/internal/rights"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func MigratePublishing(ctx context.Context, db *sql.DB) error {
	for _, fn := range []func(context.Context, *sql.DB) error{profiles.Migrate, catalog.Migrate, media.Migrate, rights.Migrate, publishing.Migrate, reading.Migrate} {
		if e := fn(ctx, db); e != nil {
			return e
		}
	}
	return nil
}

type PublishingServices struct {
	Publishing *publishing.Service
	Reading    reading.Service
	Media      media.Service
	Identity   identityAdapter
}

func NewPublishing(db *sql.DB, a *accounts.Service, converter string) *PublishingServices {
	m := media.Service{DB: db, Converter: converter}
	p := &publishing.Service{DB: db, Catalog: catalogAdapter{catalog.Service{DB: db}}, Profiles: profileAdapter{profiles.Service{DB: db}}, Media: mediaAdapter{m}, Rights: rights.Service{DB: db}, Available: a.DistributionEnabled}
	return &PublishingServices{p, reading.Service{DB: db, Publications: publicationAdapter{p}}, m, identityAdapter{a}}
}
func PublishingFromEnvironment(ctx context.Context, a *accounts.Service) (*PublishingServices, func(), error) {
	noop := func() {}
	if os.Getenv("WOLLY_PUBLISHING_ENABLED") != "1" {
		return nil, noop, nil
	}
	if a == nil {
		return nil, noop, errors.New("publishing requires configured account authentication")
	}
	db, e := sql.Open("pgx", os.Getenv("WOLLY_DATABASE_URL"))
	if e != nil {
		return nil, noop, e
	}
	closeDB := func() { db.Close() }
	var ready bool
	e = db.QueryRowContext(ctx, `SELECT to_regclass('publishing.publications') IS NOT NULL AND to_regclass('publishing.deleted_titles') IS NOT NULL AND to_regclass('publishing.deleted_works') IS NOT NULL AND to_regclass('catalog.titles') IS NOT NULL AND EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='media' AND table_name='jobs' AND column_name='audio_id') AND to_regclass('reading.progress') IS NOT NULL`).Scan(&ready)
	if e != nil || !ready {
		closeDB()
		return nil, noop, errors.New("run migrations before enabling publishing")
	}
	converter := os.Getenv("WOLLY_CONVERTER_PATH")
	if converter == "" {
		closeDB()
		return nil, noop, errors.New("WOLLY_CONVERTER_PATH must name the built converter CLI")
	}
	converter, e = filepath.Abs(converter)
	if e != nil {
		return nil, closeDB, e
	}
	if _, e = os.Stat(converter); e != nil {
		return nil, closeDB, fmt.Errorf("converter unavailable: %w", e)
	}
	return NewPublishing(db, a, converter), closeDB, nil
}
func MountPublishing(mux *http.ServeMux, s *PublishingServices) {
	if s == nil {
		return
	}
	publishing.Mount(mux, s.Publishing, s.Identity)
	reading.Mount(mux, s.Reading, s.Identity)
}

type identityAdapter struct{ accounts *accounts.Service }

func authError(e error) error {
	var f *accounts.Fault
	if errors.As(e, &f) {
		return product.Fail(f.Status, f.Code, f.Message)
	}
	return e
}
func (i identityAdapter) User(r *http.Request) (publishing.Principal, error) {
	token := ""
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		token = strings.TrimPrefix(h, "Bearer ")
	} else if c, e := r.Cookie("wolly_session"); e == nil {
		token = c.Value
	}
	a, e := i.accounts.Current(r.Context(), token)
	return publishing.Principal{OwnerID: a.AccountID, ReaderID: a.ReaderProfileID, Creator: a.CreatorEnabled}, authError(e)
}
func (i identityAdapter) Staff(r *http.Request) (publishing.Principal, error) {
	token := ""
	if c, e := r.Cookie("wolly_staff_session"); e == nil {
		token = c.Value
	}
	a, e := i.accounts.CurrentStaff(r.Context(), token)
	return publishing.Principal{StaffID: a.ID}, authError(e)
}
func (i identityAdapter) Reader(r *http.Request) (string, error) {
	a, e := i.User(r)
	return a.ReaderID, e
}

type catalogAdapter struct{ s catalog.Service }

func (a catalogAdapter) Get(c context.Context, id, owner string) (publishing.Draft, error) {
	d, e := a.s.Get(c, id, owner)
	return publishing.Draft(d), e
}
func (a catalogAdapter) List(c context.Context, owner string, excluded ...string) ([]publishing.Draft, error) {
	v, e := a.s.List(c, owner, excluded...)
	r := []publishing.Draft{}
	for _, d := range v {
		r = append(r, publishing.Draft(d))
	}
	return r, e
}
func (a catalogAdapter) Save(c context.Context, owner string, d publishing.Draft) (publishing.Draft, error) {
	v, e := a.s.Save(c, owner, catalog.Draft(d))
	return publishing.Draft(v), e
}
func (a catalogAdapter) Series(c context.Context, owner string) ([]publishing.Series, error) {
	v, e := a.s.Series(c, owner)
	r := []publishing.Series{}
	for _, d := range v {
		r = append(r, publishing.Series(d))
	}
	return r, e
}
func (a catalogAdapter) CreateSeries(c context.Context, owner, name string) (publishing.Series, error) {
	d, e := a.s.CreateSeries(c, owner, name)
	return publishing.Series(d), e
}

type profileAdapter struct{ s profiles.Service }

func (a profileAdapter) Get(c context.Context, owner string) (publishing.Profile, error) {
	v, e := a.s.Get(c, owner)
	return publishing.Profile(v), e
}
func (a profileAdapter) Save(c context.Context, owner string, p publishing.Profile) (publishing.Profile, error) {
	v, e := a.s.Save(c, owner, profiles.Profile(p))
	return publishing.Profile(v), e
}

type mediaAdapter struct{ s media.Service }

func (a mediaAdapter) Upload(c context.Context, owner, name, kind string, b []byte) (string, error) {
	return a.s.Upload(c, owner, name, kind, b)
}
func (a mediaAdapter) Asset(c context.Context, id, owner string) (publishing.Asset, error) {
	v, e := a.s.Asset(c, id, owner)
	return publishing.Asset(v), e
}
func (a mediaAdapter) Kind(c context.Context, id, owner, kind string) error {
	return a.s.Kind(c, id, owner, kind)
}
func job(v media.Job) publishing.Job {
	return publishing.Job{ID: v.ID, Status: v.Status, SourceID: v.SourceID, PDFID: v.PDFID, EPUBID: v.EPUBID, AudioID: v.AudioID, Error: v.Error, Report: publishing.Report(v.Report)}
}
func (a mediaAdapter) Queue(c context.Context, owner, source string, in publishing.Input) (publishing.Job, error) {
	v, e := a.s.Queue(c, owner, source, media.Input(in))
	return job(v), e
}
func (a mediaAdapter) Job(c context.Context, id, owner string) (publishing.Job, error) {
	v, e := a.s.Job(c, id, owner)
	return job(v), e
}

type publicationAdapter struct{ s *publishing.Service }

func book(p publishing.Publication) reading.Book {
	d := p.Snapshot.Draft
	if d.TitleID == "" {
		d.TitleID = d.ID
	}
	if d.ContentType == "" {
		d.ContentType = "ebook"
	}
	if len(d.Authors) == 0 {
		d.Authors = []string{d.Author}
	}
	if d.Genre == "" {
		d.Genre = d.Category
	}
	formats := []string{"pdf"}
	preferred := "pdf"
	if p.Snapshot.Job.EPUBID != "" {
		formats = append(formats, "epub")
		preferred = "epub"
	}
	if d.ContentType == "audiobook" {
		formats = []string{"audio"}
		preferred = "audio"
	}
	return reading.Book{TitleID: d.TitleID, ContentType: d.ContentType, Genre: d.Genre, Authors: d.Authors, DurationSeconds: p.Snapshot.Job.Report.DurationSeconds, Formats: formats, DefaultFormat: preferred, DeliveryID: d.DeliveryID, PublicationID: p.ID, Title: d.Name, Author: d.Author, Description: d.Description, Language: d.Language, Category: d.Category, SeriesName: d.SeriesName, SeriesPosition: d.SeriesPosition, EditionLabel: d.EditionLabel, Creator: p.Snapshot.Profile.DisplayName, PageCount: p.Snapshot.Job.Report.PageCount, Offer: "free", Available: true}
}
func (a publicationAdapter) Get(c context.Context, id string) (reading.Book, error) {
	p, e := a.s.Publication(c, id)
	return book(p), e
}
func (a publicationAdapter) List(c context.Context) ([]reading.Book, error) {
	p, e := a.s.Publications(c)
	if e != nil {
		return nil, e
	}
	v := []reading.Book{}
	for _, x := range p {
		if x.State != "published" {
			continue
		}
		ok, e := a.s.Available(c, x.Snapshot.Draft.OwnerID)
		if e != nil {
			return nil, e
		}
		if ok {
			v = append(v, book(x))
		}
	}
	return v, nil
}
func (a publicationAdapter) Asset(c context.Context, id string, cover bool, format string) (reading.Asset, error) {
	p, e := a.s.Publication(c, id)
	if e != nil {
		return reading.Asset{}, e
	}
	if format != "" && format != "pdf" && format != "epub" && format != "audio" {
		return reading.Asset{}, product.Fail(422, "unsupported_format", "Choose EPUB or PDF.")
	}
	asset := p.Snapshot.Job.PDFID
	if !cover && (format == "audio" || format == "" && p.Snapshot.Draft.ContentType == "audiobook") {
		asset = p.Snapshot.Job.AudioID
	}
	if !cover && format != "" {
		found := false
		for _, f := range book(p).Formats {
			if f == format {
				found = true
			}
		}
		if !found {
			return reading.Asset{}, product.Fail(422, "unsupported_format", "This format is not available for this content.")
		}
	}
	if !cover && format == "epub" {
		asset = p.Snapshot.Job.EPUBID
		if asset == "" {
			return reading.Asset{}, product.Fail(422, "unsupported_format", "This edition is available as PDF only.")
		}
	}
	if cover {
		asset = p.Snapshot.Draft.CoverID
	}
	v, e := a.s.Media.Asset(c, asset, p.Snapshot.Draft.OwnerID)
	return reading.Asset{Data: v.Data, MIME: v.MIME}, e
}

func (a catalogAdapter) Title(c context.Context, id, owner string) (publishing.CoreTitle, error) {
	v, e := a.s.Title(c, id, owner)
	return publishing.CoreTitle(v), e
}
func (a catalogAdapter) TitleList(c context.Context, owner string) ([]publishing.CoreTitle, error) {
	v, e := a.s.TitleList(c, owner)
	r := []publishing.CoreTitle{}
	for _, t := range v {
		r = append(r, publishing.CoreTitle(t))
	}
	return r, e
}
func (a catalogAdapter) SaveTitle(c context.Context, owner string, t publishing.CoreTitle) (publishing.CoreTitle, error) {
	v, e := a.s.SaveTitle(c, owner, catalog.Title(t))
	return publishing.CoreTitle(v), e
}
func (a catalogAdapter) Contents(c context.Context, id, owner string) ([]publishing.Draft, error) {
	v, e := a.s.Contents(c, id, owner)
	r := []publishing.Draft{}
	for _, d := range v {
		r = append(r, publishing.Draft(d))
	}
	return r, e
}
func (a catalogAdapter) AddContent(c context.Context, id, owner, kind, lang, description string) (publishing.Draft, error) {
	v, e := a.s.AddContent(c, id, owner, kind, lang, description)
	return publishing.Draft(v), e
}
