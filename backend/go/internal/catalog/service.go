package catalog

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"regexp"
	"strings"
)

//go:embed migrations/001_catalog.sql
var schema string

func Migrate(ctx context.Context, db *sql.DB) error {
	if e := product.Schema(ctx, db, "catalog/001", schema); e != nil {
		return e
	}
	return product.Schema(ctx, db, "catalog/002", titlesSchema)
}

// Draft identifies a work separately from its editorial edition, translation and delivery.
// The first milestone creates a single default ebook delivery per title. IDs survive revisions.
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
type Series struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

//go:embed migrations/002_titles.sql
var titlesSchema string

type Service struct{ DB *sql.DB }

func (s Service) Series(ctx context.Context, owner string) ([]Series, error) {
	v := []Series{}
	rows, e := s.DB.QueryContext(ctx, `SELECT id,name FROM catalog.series WHERE owner_id=$1 ORDER BY name,id`, owner)
	if e != nil {
		return v, e
	}
	defer rows.Close()
	for rows.Next() {
		var x Series
		if e = rows.Scan(&x.ID, &x.Name); e != nil {
			return v, e
		}
		v = append(v, x)
	}
	return v, rows.Err()
}
func (s Service) CreateSeries(ctx context.Context, owner, name string) (Series, error) {
	v := Series{product.ID(), strings.TrimSpace(name)}
	if v.Name == "" || len(v.Name) > 200 {
		return v, product.Fail(422, "invalid_series", "Enter a series name (up to 200 bytes).")
	}
	_, e := s.DB.ExecContext(ctx, `INSERT INTO catalog.series(id,owner_id,name) VALUES($1,$2,$3)`, v.ID, owner, v.Name)
	return v, e
}
func (s Service) List(ctx context.Context, owner string, excluded ...string) ([]Draft, error) {
	v := []Draft{}
	rows, e := s.DB.QueryContext(ctx, `SELECT body,version FROM catalog.drafts WHERE owner_id=$1 AND ($2::text[] IS NULL OR id <> ALL($2::text[])) ORDER BY created_at DESC,id LIMIT 500`, owner, excluded)
	if e != nil {
		return v, e
	}
	defer rows.Close()
	for rows.Next() {
		var x Draft
		var b []byte
		if e = rows.Scan(&b, &x.Version); e != nil {
			return v, e
		}
		version := x.Version
		if e = json.Unmarshal(b, &x); e != nil {
			return v, e
		}
		x.Version = version
		v = append(v, x)
	}
	return v, rows.Err()
}
func (s Service) Get(ctx context.Context, id, owner string) (Draft, error) {
	var d Draft
	var b []byte
	var version int
	e := s.DB.QueryRowContext(ctx, `SELECT body,version FROM catalog.drafts WHERE id=$1 AND owner_id=$2`, id, owner).Scan(&b, &version)
	if e == sql.ErrNoRows {
		return d, product.Fail(404, "not_found", "Title not found.")
	}
	if e != nil {
		return d, e
	}
	e = json.Unmarshal(b, &d)
	d.Version = version
	return d, contentError(e)
}
func (s Service) Save(ctx context.Context, owner string, d Draft) (Draft, error) {
	d.Name = strings.TrimSpace(d.Name)
	if d.ID != "" && d.TitleID != "" {
		t, e := s.Title(ctx, d.TitleID, owner)
		if e != nil {
			return d, e
		}
		d.Name = t.Name
		d.Author = strings.Join(t.Authors, ", ")
		d.Authors = t.Authors
		d.Genre = t.Genre
	}
	lang, key, e := normalizeLanguage(d.Language)
	if e != nil {
		return d, e
	}
	d.Language = lang
	d.Description = strings.TrimSpace(d.Description)
	d.Author = strings.TrimSpace(d.Author)
	if len(d.Name) > 300 || len(d.Description) > 10000 || len(d.Author) > 4200 || len(d.EditionLabel) > 100 || len(d.Language) > 35 || !regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})*$`).MatchString(d.Language) {
		return d, product.Fail(422, "invalid_metadata", "Use a valid language code and respect field limits.")
	}
	validCategory := map[string]bool{"novel": true, "textbook": true, "monograph": true, "reference": true, "anthology": true, "short_story": true}
	if !validCategory[d.Category] {
		return d, product.Fail(422, "invalid_category", "Choose a supported book category.")
	}
	d.SeriesName = ""
	if d.SeriesID != "" {
		e := s.DB.QueryRowContext(ctx, `SELECT name FROM catalog.series WHERE id=$1 AND owner_id=$2`, d.SeriesID, owner).Scan(&d.SeriesName)
		if e == sql.ErrNoRows {
			return d, product.Fail(422, "invalid_series", "Select one of your series.")
		}
		if e != nil {
			return d, e
		}
		if d.SeriesPosition < 1 {
			return d, product.Fail(422, "invalid_series", "Series position must be positive.")
		}
	} else {
		d.SeriesPosition = 0
	}
	if d.ID == "" {
		d.ID = product.ID()
		d.OwnerID = owner
		d.EditionID = product.ID()
		d.LanguageEditionID = product.ID()
		d.DeliveryID = product.ID()
		d.Version = 1
		d.TitleID = d.ID
		d.ContentType = "ebook"
		d.Authors = []string{d.Author}
		d.Genre = d.Category
		tx, e := s.DB.BeginTx(ctx, nil)
		if e != nil {
			return d, e
		}
		defer tx.Rollback()
		t := Title{ID: d.ID, Name: d.Name, Description: d.Description, Authors: d.Authors, Genre: d.Genre, Version: 1}
		tb, _ := json.Marshal(t)
		if _, e = tx.ExecContext(ctx, `INSERT INTO catalog.titles(id,owner_id,body) VALUES($1,$2,$3)`, t.ID, owner, tb); e != nil {
			return d, e
		}
		b, _ := json.Marshal(d)
		_, e = tx.ExecContext(ctx, `INSERT INTO catalog.drafts(id,owner_id,edition_id,language_edition_id,delivery_id,body,version,title_id,content_type,language_key) VALUES($1,$2,$3,$4,$5,$6,1,$1,'ebook',$7)`, d.ID, owner, d.EditionID, d.LanguageEditionID, d.DeliveryID, b, key)
		if e != nil {
			return d, contentError(e)
		}
		return d, tx.Commit()
	}
	b, _ := json.Marshal(d)
	e = s.DB.QueryRowContext(ctx, `UPDATE catalog.drafts SET body=$3,version=version+1,language_key=$5 WHERE id=$1 AND owner_id=$2 AND version=$4 RETURNING version`, d.ID, owner, b, d.Version, key).Scan(&d.Version)
	if e == sql.ErrNoRows {
		e = product.Fail(409, "stale_version", "This draft changed. Reload it before continuing.")
	}
	return d, contentError(e)
}
