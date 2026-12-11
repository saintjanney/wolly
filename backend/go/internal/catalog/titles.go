package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"golang.org/x/text/language"
	"strings"
)

type Title struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Authors     []string `json:"authors"`
	Genre       string   `json:"genre"`
	Version     int      `json:"version"`
}

func (s Service) Title(ctx context.Context, id, owner string) (Title, error) {
	var t Title
	var b []byte
	var v int
	e := s.DB.QueryRowContext(ctx, `SELECT body,version FROM catalog.titles WHERE id=$1 AND owner_id=$2`, id, owner).Scan(&b, &v)
	if e == sql.ErrNoRows {
		return t, product.Fail(404, "not_found", "Title not found.")
	}
	if e != nil {
		return t, e
	}
	e = json.Unmarshal(b, &t)
	t.Version = v
	return t, e
}
func (s Service) TitleList(ctx context.Context, owner string) ([]Title, error) {
	v := []Title{}
	rows, e := s.DB.QueryContext(ctx, `SELECT body,version FROM catalog.titles WHERE owner_id=$1 ORDER BY created_at DESC,id LIMIT 500`, owner)
	if e != nil {
		return v, e
	}
	defer rows.Close()
	for rows.Next() {
		var t Title
		var b []byte
		var n int
		if e = rows.Scan(&b, &n); e != nil {
			return v, e
		}
		if e = json.Unmarshal(b, &t); e != nil {
			return v, e
		}
		t.Version = n
		v = append(v, t)
	}
	return v, rows.Err()
}
func validateTitle(t *Title) error {
	t.Name = strings.TrimSpace(t.Name)
	t.Description = strings.TrimSpace(t.Description)
	t.Genre = strings.TrimSpace(t.Genre)
	if t.Name == "" || len(t.Name) > 300 || t.Description == "" || len(t.Description) > 10000 || t.Genre == "" || len(t.Genre) > 100 || len(t.Authors) < 1 || len(t.Authors) > 20 {
		return product.Fail(422, "invalid_title", "Provide a title name, description, genre and one to twenty authors.")
	}
	for i, a := range t.Authors {
		t.Authors[i] = strings.TrimSpace(a)
		if t.Authors[i] == "" || len(t.Authors[i]) > 200 {
			return product.Fail(422, "invalid_author", "Provide each author's name (up to 200 bytes).")
		}
	}
	return nil
}
func (s Service) SaveTitle(ctx context.Context, owner string, t Title) (Title, error) {
	if e := validateTitle(&t); e != nil {
		return t, e
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return t, e
	}
	defer tx.Rollback()
	if t.ID == "" {
		t.ID = product.ID()
		t.Version = 1
		b, _ := json.Marshal(t)
		_, e = tx.ExecContext(ctx, `INSERT INTO catalog.titles(id,owner_id,body) VALUES($1,$2,$3)`, t.ID, owner, b)
	} else {
		b, _ := json.Marshal(t)
		e = tx.QueryRowContext(ctx, `UPDATE catalog.titles SET body=$3,version=version+1 WHERE id=$1 AND owner_id=$2 AND version=$4 RETURNING version`, t.ID, owner, b, t.Version).Scan(&t.Version)
		if e == sql.ErrNoRows {
			return t, product.Fail(409, "stale_version", "This title changed. Reload before saving.")
		}
		if e == nil {
			_, e = tx.ExecContext(ctx, `UPDATE catalog.drafts SET body=body || jsonb_build_object('name',$2::text,'author',$3::text,'authors',$4::jsonb,'genre',$5::text,'jobId',CASE WHEN body->>'name'=$2 AND body->>'author'=$3 THEN body->>'jobId' ELSE '' END),version=version+1 WHERE title_id=$1`, t.ID, t.Name, strings.Join(t.Authors, ", "), mustJSON(t.Authors), t.Genre)
		}
	}
	if e != nil {
		return t, e
	}
	return t, tx.Commit()
}
func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
func (s Service) Contents(ctx context.Context, id, owner string) ([]Draft, error) {
	v := []Draft{}
	rows, e := s.DB.QueryContext(ctx, `SELECT body,version FROM catalog.drafts WHERE title_id=$1 AND owner_id=$2 ORDER BY content_type,language_key,id`, id, owner)
	if e != nil {
		return v, e
	}
	defer rows.Close()
	for rows.Next() {
		var d Draft
		var b []byte
		var n int
		if e = rows.Scan(&b, &n); e != nil {
			return v, e
		}
		if e = json.Unmarshal(b, &d); e != nil {
			return v, e
		}
		d.Version = n
		v = append(v, d)
	}
	return v, rows.Err()
}
func normalizeLanguage(v string) (string, string, error) {
	if len(v) > 35 {
		return "", "", product.Fail(422, "invalid_language", "Use a language code up to 35 bytes.")
	}
	tag, e := language.Parse(strings.TrimSpace(v))
	if e != nil || tag == language.Und {
		return "", "", product.Fail(422, "invalid_language", "Enter a valid language code, such as en, fr or tw.")
	}
	base, _ := tag.Base()
	if base.String() == "und" {
		return "", "", product.Fail(422, "invalid_language", "Choose a specific language for this content.")
	}
	return tag.String(), base.String(), nil
}
func contentError(e error) error {
	var p *pgconn.PgError
	if errors.As(e, &p) && p.Code == "23505" && p.ConstraintName == "content_language" {
		return product.Fail(409, "duplicate_content", "This title already has this content type in that language.")
	}
	return e
}
func (s Service) AddContent(ctx context.Context, id, owner, kind, lang, description string) (Draft, error) {
	t, e := s.Title(ctx, id, owner)
	if e != nil {
		return Draft{}, e
	}
	if kind != "ebook" && kind != "audiobook" {
		return Draft{}, product.Fail(422, "invalid_content_type", "Choose ebook or audiobook.")
	}
	lang, key, e := normalizeLanguage(lang)
	if e != nil {
		return Draft{}, e
	}
	description = strings.TrimSpace(description)
	if description == "" || len(description) > 10000 {
		return Draft{}, product.Fail(422, "invalid_description", "Provide a content description (up to 10,000 bytes).")
	}
	d := Draft{ID: product.ID(), TitleID: id, ContentType: kind, OwnerID: owner, EditionID: product.ID(), LanguageEditionID: product.ID(), DeliveryID: product.ID(), Name: t.Name, Author: strings.Join(t.Authors, ", "), Authors: t.Authors, Genre: t.Genre, Description: description, Language: lang, Category: "novel", EditionLabel: "First edition", Version: 1}
	b, _ := json.Marshal(d)
	_, e = s.DB.ExecContext(ctx, `INSERT INTO catalog.drafts(id,owner_id,edition_id,language_edition_id,delivery_id,body,version,title_id,content_type,language_key) VALUES($1,$2,$3,$4,$5,$6,1,$7,$8,$9)`, d.ID, owner, d.EditionID, d.LanguageEditionID, d.DeliveryID, b, id, kind, key)
	return d, contentError(e)
}
