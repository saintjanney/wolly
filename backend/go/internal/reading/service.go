// Package reading owns reader libraries and progress; publication eligibility is a port.
package reading

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"net/http"
	"strings"
	"time"
)

//go:embed migrations/001_reading.sql
var schema string

//go:embed migrations/002_epub_progress.sql
var epubSchema string

//go:embed migrations/003_audio_progress.sql
var audioSchema string

func Migrate(ctx context.Context, db *sql.DB) error {
	if err := product.Schema(ctx, db, "reading/001", schema); err != nil {
		return err
	}
	if e := product.Schema(ctx, db, "reading/002", epubSchema); e != nil {
		return e
	}
	return product.Schema(ctx, db, "reading/003", audioSchema)
}

type Book struct {
	TitleID         string   `json:"titleId,omitempty"`
	ContentType     string   `json:"contentType,omitempty"`
	Genre           string   `json:"genre,omitempty"`
	Authors         []string `json:"authors,omitempty"`
	DurationSeconds int      `json:"durationSeconds,omitempty"`
	DeliveryID      string   `json:"deliveryId"`
	PublicationID   string   `json:"publicationId"`
	Title           string   `json:"title"`
	Author          string   `json:"author"`
	Description     string   `json:"description"`
	Language        string   `json:"language"`
	Category        string   `json:"category"`
	SeriesName      string   `json:"seriesName"`
	SeriesPosition  int      `json:"seriesPosition"`
	EditionLabel    string   `json:"editionLabel"`
	Creator         string   `json:"creator"`
	PageCount       int      `json:"pageCount"`
	Offer           string   `json:"offer"`
	Available       bool     `json:"available"`
	Formats         []string `json:"formats"`
	DefaultFormat   string   `json:"defaultFormat"`
}
type Progress struct {
	PositionSeconds int    `json:"positionSeconds,omitempty"`
	Format          string `json:"format"`
	Location        string `json:"location"`
	Progression     int    `json:"progression"`
	PublicationID   string `json:"publicationId"`
	Page            int    `json:"page"`
	Version         int    `json:"version"`
}
type Entry struct {
	Book     Book     `json:"book"`
	Progress Progress `json:"progress"`
}
type Asset struct {
	Data []byte
	MIME string
}
type Publications interface {
	List(context.Context) ([]Book, error)
	Get(context.Context, string) (Book, error)
	Asset(context.Context, string, bool, string) (Asset, error)
}
type Identity interface {
	Reader(*http.Request) (string, error)
}
type Service struct {
	DB           *sql.DB
	Publications Publications
}

func (s Service) member(ctx context.Context, reader, delivery string) error {
	var ok bool
	e := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM reading.library WHERE reader_id=$1 AND delivery_id=$2)`, reader, delivery).Scan(&ok)
	if e == nil && !ok {
		return product.Fail(403, "library_required", "Add this free book to your library before reading.")
	}
	return e
}
func (s Service) Add(ctx context.Context, reader, delivery string) (Book, error) {
	b, e := s.Publications.Get(ctx, delivery)
	if e != nil {
		return b, e
	}
	data, _ := json.Marshal(b)
	_, e = s.DB.ExecContext(ctx, `INSERT INTO reading.library(reader_id,delivery_id,summary) VALUES($1,$2,$3) ON CONFLICT(reader_id,delivery_id) DO NOTHING`, reader, delivery, data)
	return b, e
}
func (s Service) progress(ctx context.Context, reader string, b Book) (Progress, error) {
	p := Progress{PublicationID: b.PublicationID, Page: 1, Format: b.DefaultFormat}
	e := s.DB.QueryRowContext(ctx, `SELECT page,version,format,location,progression,position_seconds FROM reading.progress WHERE reader_id=$1 AND delivery_id=$2 AND publication_id=$3`, reader, b.DeliveryID, b.PublicationID).Scan(&p.Page, &p.Version, &p.Format, &p.Location, &p.Progression, &p.PositionSeconds)
	if e == sql.ErrNoRows {
		e = nil
	}
	return p, e
}
func (s Service) Library(ctx context.Context, reader string) ([]Entry, error) {
	v := []Entry{}
	rows, e := s.DB.QueryContext(ctx, `SELECT summary FROM reading.library WHERE reader_id=$1 ORDER BY created_at DESC LIMIT 500`, reader)
	if e != nil {
		return v, e
	}
	var summaries [][]byte
	for rows.Next() {
		var b []byte
		if e = rows.Scan(&b); e != nil {
			rows.Close()
			return v, e
		}
		summaries = append(summaries, b)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return v, e
	}
	for _, data := range summaries {
		var b Book
		if e = json.Unmarshal(data, &b); e != nil {
			return v, e
		}
		if len(b.Formats) == 0 {
			b.Formats = []string{"pdf"}
			b.DefaultFormat = "pdf"
		}
		live, err := s.Publications.Get(ctx, b.DeliveryID)
		if err != nil {
			f, ok := err.(*product.Fault)
			if !ok || f.Status != 404 {
				return v, err
			}
			b.Available = false
		} else {
			b = live
		}
		p, e := s.progress(ctx, reader, b)
		if e != nil {
			return v, e
		}
		v = append(v, Entry{b, p})
	}
	return v, nil
}
func (s Service) Book(ctx context.Context, reader, delivery string) (Entry, error) {
	if e := s.member(ctx, reader, delivery); e != nil {
		return Entry{}, e
	}
	b, e := s.Publications.Get(ctx, delivery)
	if e != nil {
		return Entry{}, e
	}
	p, e := s.progress(ctx, reader, b)
	return Entry{b, p}, e
}
func (s Service) SaveProgress(ctx context.Context, reader, delivery string, p Progress) (Progress, error) {
	entry, e := s.Book(ctx, reader, delivery)
	if e != nil {
		return p, e
	}
	if p.PublicationID != entry.Book.PublicationID {
		return p, product.Fail(409, "publication_changed", "A new edition revision is available. Reopen this book.")
	}
	if p.Format == "" {
		p.Format = "pdf"
	}
	if p.Format != "pdf" && p.Format != "epub" && p.Format != "audio" {
		return p, product.Fail(422, "invalid_location", "Unsupported reading format.")
	}
	supported := false
	for _, f := range entry.Book.Formats {
		if f == p.Format {
			supported = true
		}
	}
	if !supported {
		return p, product.Fail(422, "invalid_location", "Unsupported format for this content.")
	}
	if p.Format == "audio" {
		if p.PositionSeconds < 0 || p.PositionSeconds > entry.Book.DurationSeconds {
			return p, product.Fail(422, "invalid_location", "Choose a position within this recording.")
		}
		p.Page = 1
		p.Location = ""
		p.Progression = p.PositionSeconds * 10000 / entry.Book.DurationSeconds
	} else if p.Format == "epub" {
		supported := false
		for _, f := range entry.Book.Formats {
			if f == "epub" {
				supported = true
			}
		}
		if !supported || len(p.Location) > 2048 || !strings.HasPrefix(p.Location, "epubcfi(") || !strings.HasSuffix(p.Location, ")") || strings.ContainsAny(p.Location, "<>\"\r\n") || p.Progression < 0 || p.Progression > 10000 {
			return p, product.Fail(422, "invalid_location", "Choose a valid EPUB reading position.")
		}
	} else {
		p.Location = ""
		p.Progression = 0
		if entry.Book.PageCount > 1 {
			p.Progression = (p.Page - 1) * 10000 / (entry.Book.PageCount - 1)
		}
	}
	if p.Format != "audio" && (p.Page < 1 || p.Page > entry.Book.PageCount) {
		return p, product.Fail(422, "invalid_page", "Choose a page within the book.")
	}
	if p.Version == 0 {
		e = s.DB.QueryRowContext(ctx, `INSERT INTO reading.progress(reader_id,delivery_id,publication_id,page,version,format,location,progression,position_seconds) VALUES($1,$2,$3,$4,1,$5,$6,$7,$8) ON CONFLICT(reader_id,delivery_id,publication_id) DO NOTHING RETURNING version`, reader, delivery, p.PublicationID, p.Page, p.Format, p.Location, p.Progression, p.PositionSeconds).Scan(&p.Version)
	} else {
		e = s.DB.QueryRowContext(ctx, `UPDATE reading.progress SET page=$4,format=$6,location=$7,progression=$8,position_seconds=$9,version=version+1,updated_at=now() WHERE reader_id=$1 AND delivery_id=$2 AND publication_id=$3 AND version=$5 RETURNING version`, reader, delivery, p.PublicationID, p.Page, p.Version, p.Format, p.Location, p.Progression, p.PositionSeconds).Scan(&p.Version)
	}
	if e == sql.ErrNoRows {
		e = product.Fail(409, "stale_version", "Reading progress changed on another screen. Reopen the book.")
	}
	return p, e
}
func Mount(mux *http.ServeMux, s Service, identity Identity) {
	mount := func(pattern string, f func(http.ResponseWriter, *http.Request, string) error) {
		mux.HandleFunc(pattern, product.Wrap(func(w http.ResponseWriter, r *http.Request) error {
			id, e := identity.Reader(r)
			if e != nil {
				return e
			}
			return f(w, r, id)
		}))
	}
	mount("GET /api/v1/reading/store", func(w http.ResponseWriter, r *http.Request, id string) error {
		v, e := s.Publications.List(r.Context())
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/reading/library", func(w http.ResponseWriter, r *http.Request, id string) error {
		v, e := s.Library(r.Context(), id)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("POST /api/v1/reading/library", func(w http.ResponseWriter, r *http.Request, id string) error {
		var in struct {
			DeliveryID string `json:"deliveryId"`
		}
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.Add(r.Context(), id, in.DeliveryID)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/reading/books/{id}", func(w http.ResponseWriter, r *http.Request, id string) error {
		v, e := s.Book(r.Context(), id, r.PathValue("id"))
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("POST /api/v1/reading/books/{id}/progress", func(w http.ResponseWriter, r *http.Request, id string) error {
		var in Progress
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.SaveProgress(r.Context(), id, r.PathValue("id"), in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	for _, kind := range []string{"content", "cover"} {
		mount("GET /api/v1/reading/books/{id}/"+kind, func(w http.ResponseWriter, r *http.Request, id string) error {
			cover := kind == "cover"
			if !cover {
				if _, e := s.Book(r.Context(), id, r.PathValue("id")); e != nil {
					return e
				}
			}
			a, e := s.Publications.Asset(r.Context(), r.PathValue("id"), cover, r.URL.Query().Get("format"))
			if e != nil {
				return e
			}
			w.Header().Set("Content-Type", a.MIME)
			filename := "book.pdf"
			if a.MIME == "audio/mpeg" {
				filename = "book.mp3"
			} else if a.MIME == "audio/mp4" {
				filename = "book.m4a"
			}
			if a.MIME == "application/epub+zip" {
				filename = "book.epub"
			}
			w.Header().Set("Content-Disposition", `inline; filename="`+filename+`"`)
			w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
			http.ServeContent(w, r, "book", time.Time{}, bytes.NewReader(a.Data))
			return nil
		})
	}
}
