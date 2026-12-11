// Package media owns private immutable originals, derivatives and durable conversion jobs.
package media

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"strings"
)

//go:embed migrations/001_media.sql
var schema string

func Migrate(ctx context.Context, db *sql.DB) error {
	if e := product.Schema(ctx, db, "media/001", schema); e != nil {
		return e
	}
	return product.Schema(ctx, db, "media/002", audioSchema)
}

//go:embed migrations/002_audio.sql
var audioSchema string

type Service struct {
	DB        *sql.DB
	Converter string
}
type Input struct {
	ContentType string `json:"contentType,omitempty"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Language    string `json:"language"`
	BookID      string `json:"bookId"`
	Description string `json:"description"`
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
type Report struct {
	DurationSeconds int      `json:"durationSeconds,omitempty"`
	PageCount       int      `json:"pageCount"`
	WordCount       int      `json:"wordCount"`
	ChapterCount    int      `json:"chapterCount"`
	Warnings        []string `json:"warnings"`
	SourceFormat    string   `json:"sourceFormat"`
}
type Asset struct {
	ID, OwnerID, Filename, MIME, SHA string
	Data                             []byte
}

func ValidateArchive(data []byte, kind string) error {
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return product.Fail(422, "invalid_file", "The document archive is invalid.")
	}
	if len(z.File) > 1000 {
		return product.Fail(422, "invalid_file", "The document has too many archive entries.")
	}
	total := uint64(0)
	seen := map[string]bool{}
	for _, f := range z.File {
		n := f.Name
		if strings.Contains(n, `\`) || strings.HasPrefix(n, "/") || path.Clean(n) != strings.TrimSuffix(n, "/") || strings.HasPrefix(n, "../") || seen[n] || f.Flags&1 != 0 {
			return product.Fail(422, "invalid_file", "Unsafe or encrypted document archive.")
		}
		seen[n] = true
		total += f.UncompressedSize64
		if total > 100<<20 || f.UncompressedSize64 > 30<<20 {
			return product.Fail(422, "invalid_file", "Expanded document exceeds the processing limit.")
		}
	}
	if kind == ".epub" {
		if !seen["META-INF/container.xml"] || !seen["mimetype"] || seen["META-INF/encryption.xml"] {
			return product.Fail(422, "invalid_file", "Upload a DRM-free EPUB with a valid container.")
		}
		f, e := z.Open("mimetype")
		if e != nil {
			return e
		}
		defer f.Close()
		b, _ := io.ReadAll(io.LimitReader(f, 100))
		if string(b) != "application/epub+zip" {
			return product.Fail(422, "invalid_file", "Invalid EPUB mimetype.")
		}
	} else if !seen["word/document.xml"] {
		return product.Fail(422, "invalid_file", "This is not a DOCX document.")
	}
	return nil
}
func (s Service) Upload(ctx context.Context, owner, filename, kind string, data []byte) (string, error) {
	filename = path.Base(strings.ReplaceAll(filename, `\`, "/"))
	if len(filename) > 200 || len(data) == 0 || len(data) > 50<<20 {
		return "", product.Fail(413, "invalid_file", "Upload a non-empty document up to 50 MiB.")
	}
	mime := ""
	ext := strings.ToLower(path.Ext(filename))
	if kind == "cover" {
		if len(data) > 10<<20 {
			return "", product.Fail(413, "invalid_file", "Cover images must be at most 10 MiB.")
		}
		c, format, e := image.DecodeConfig(bytes.NewReader(data))
		if e != nil || c.Width < 100 || c.Height < 100 || c.Width > 10000 || c.Height > 10000 || int64(c.Width)*int64(c.Height) > 40000000 {
			return "", product.Fail(422, "invalid_file", "Use a PNG or JPEG cover between 100 and 10,000 pixels, up to 40 megapixels.")
		}
		if format != "png" && format != "jpeg" {
			return "", product.Fail(422, "invalid_file", "Use a PNG or JPEG cover.")
		}
		mime = "image/" + format
	} else {
		switch ext {
		case ".docx", ".epub":
			if e := ValidateArchive(data, ext); e != nil {
				return "", e
			}
			mime = "application/octet-stream"
		case ".pdf":
			if !bytes.HasPrefix(data, []byte("%PDF-")) {
				return "", product.Fail(422, "invalid_file", "Invalid PDF signature.")
			}
			mime = "application/pdf"
		case ".mp3":
			if !bytes.HasPrefix(data, []byte("ID3")) && (len(data) < 2 || data[0] != 0xff || data[1]&0xe0 != 0xe0) {
				return "", product.Fail(422, "invalid_file", "Invalid MP3 signature.")
			}
			mime = "audio/mpeg"
		case ".m4b":
			if len(data) < 12 || string(data[4:8]) != "ftyp" {
				return "", product.Fail(422, "invalid_file", "Invalid M4B container.")
			}
			mime = "audio/mp4"
		case ".md", ".markdown", ".txt":
			mime = "text/plain"
		default:
			return "", product.Fail(422, "unsupported_format", "Upload DOCX, Markdown, plain text, PDF or EPUB.")
		}
	}
	id := product.ID()
	_, e := s.DB.ExecContext(ctx, `INSERT INTO media.assets(id,owner_id,kind,filename,mime,sha256,data) VALUES($1,$2,$3,$4,$5,$6,$7)`, id, owner, kind, filename, mime, fmt.Sprintf("%x", sha256.Sum256(data)), data)
	return id, e
}
func (s Service) Asset(ctx context.Context, id, owner string) (Asset, error) {
	var a Asset
	e := s.DB.QueryRowContext(ctx, `SELECT id,owner_id,filename,mime,sha256,data FROM media.assets WHERE id=$1 AND owner_id=$2`, id, owner).Scan(&a.ID, &a.OwnerID, &a.Filename, &a.MIME, &a.SHA, &a.Data)
	if e == sql.ErrNoRows {
		e = product.Fail(404, "not_found", "Asset not found.")
	}
	return a, e
}
func (s Service) Kind(ctx context.Context, id, owner, kind string) error {
	var ok bool
	e := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM media.assets WHERE id=$1 AND owner_id=$2 AND kind=$3)`, id, owner, kind).Scan(&ok)
	if e == nil && !ok {
		return product.Fail(422, "invalid_asset", "Select an uploaded asset belonging to this creator.")
	}
	return e
}
func (s Service) Queue(ctx context.Context, owner, source string, in Input) (Job, error) {
	if e := s.Kind(ctx, source, owner, "manuscript"); e != nil {
		return Job{}, e
	}
	b, _ := json.Marshal(in)
	j := Job{ID: product.ID(), Status: "queued", SourceID: source}
	_, e := s.DB.ExecContext(ctx, `INSERT INTO media.jobs(id,owner_id,source_id,input) VALUES($1,$2,$3,$4)`, j.ID, owner, source, b)
	return j, e
}
func (s Service) Job(ctx context.Context, id, owner string) (Job, error) {
	var j Job
	var b []byte
	e := s.DB.QueryRowContext(ctx, `SELECT id,status,source_id,COALESCE(pdf_id,''),COALESCE(epub_id,''),COALESCE(audio_id,''),error,report FROM media.jobs WHERE id=$1 AND owner_id=$2`, id, owner).Scan(&j.ID, &j.Status, &j.SourceID, &j.PDFID, &j.EPUBID, &j.AudioID, &j.Error, &b)
	if e == sql.ErrNoRows {
		e = product.Fail(404, "not_found", "Conversion not found.")
	}
	if e != nil {
		return j, e
	}
	e = json.Unmarshal(b, &j.Report)
	if j.Report.Warnings == nil {
		j.Report.Warnings = []string{}
	}
	return j, e
}
