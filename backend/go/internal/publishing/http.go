package publishing

import (
	"bytes"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Principal struct {
	OwnerID, ReaderID, StaffID string
	Creator                    bool
}
type Identity interface {
	User(*http.Request) (Principal, error)
	Staff(*http.Request) (Principal, error)
}

func Mount(mux *http.ServeMux, s *Service, identity Identity) {
	creator := func(r *http.Request) (Principal, error) {
		p, e := identity.User(r)
		if e == nil && !p.Creator {
			e = product.Fail(403, "creator_required", "Creator mode must be activated on your account before publishing.")
		}
		return p, e
	}
	mount := func(pattern string, staff bool, f func(http.ResponseWriter, *http.Request, Principal) error) {
		mux.HandleFunc(pattern, product.Wrap(func(w http.ResponseWriter, r *http.Request) error {
			var p Principal
			var e error
			if staff {
				p, e = identity.Staff(r)
			} else {
				p, e = creator(r)
			}
			if e != nil {
				return e
			}
			return f(w, r, p)
		}))
	}
	mount("GET /api/v1/creator/works", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Works(r.Context(), p.OwnerID)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	saveWork := func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var t CoreTitle
		if e := product.Decode(w, r, &t); e != nil {
			return e
		}
		t.ID = r.PathValue("id")
		v, e := s.SaveWork(r.Context(), p.OwnerID, t)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	}
	mount("POST /api/v1/creator/works", false, saveWork)
	mount("POST /api/v1/creator/works/{id}", false, saveWork)
	mount("GET /api/v1/creator/works/{id}", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Work(r.Context(), r.PathValue("id"), p.OwnerID)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("DELETE /api/v1/creator/works/{id}", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var in WorkDelete
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.DeleteWork(r.Context(), r.PathValue("id"), p.OwnerID, in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("POST /api/v1/creator/works/{id}/contents", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var in ContentRequest
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.AddContent(r.Context(), r.PathValue("id"), p.OwnerID, in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})

	mount("GET /api/v1/creator/profile", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Profiles.Get(r.Context(), p.OwnerID)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("POST /api/v1/creator/profile", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var in Profile
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.Profiles.Save(r.Context(), p.OwnerID, in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/creator/series", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Catalog.Series(r.Context(), p.OwnerID)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("POST /api/v1/creator/series", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var in struct {
			Name string `json:"name"`
		}
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.Catalog.CreateSeries(r.Context(), p.OwnerID, in.Name)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/creator/titles", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Titles(r.Context(), p.OwnerID)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	save := func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var body struct {
			Name           string `json:"name"`
			Description    string `json:"description"`
			Author         string `json:"author"`
			Language       string `json:"language"`
			Category       string `json:"category"`
			EditionLabel   string `json:"editionLabel"`
			SeriesID       string `json:"seriesId"`
			SeriesPosition int    `json:"seriesPosition"`
			Version        int    `json:"version"`
		}
		if e := product.Decode(w, r, &body); e != nil {
			return e
		}
		in := Draft{Name: body.Name, Description: body.Description, Author: body.Author, Language: body.Language, Category: body.Category, EditionLabel: body.EditionLabel, SeriesID: body.SeriesID, SeriesPosition: body.SeriesPosition, Version: body.Version}
		in.ID = r.PathValue("id")
		v, e := s.Save(r.Context(), p.OwnerID, in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	}
	mount("POST /api/v1/creator/titles", false, save)
	mount("POST /api/v1/creator/titles/{id}", false, save)
	mount("DELETE /api/v1/creator/titles/{id}", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var in DeleteRequest
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.Delete(r.Context(), r.PathValue("id"), p.OwnerID, in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("POST /api/v1/creator/titles/{id}/review-withdrawals", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var in ReviewWithdrawal
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.WithdrawReview(r.Context(), r.PathValue("id"), p.OwnerID, in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/creator/titles/{id}", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.View(r.Context(), r.PathValue("id"), p.OwnerID)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("POST /api/v1/creator/titles/{id}/uploads", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		version, e := strconv.Atoi(r.Header.Get("X-Draft-Version"))
		if e != nil {
			return product.Fail(422, "invalid_version", "Provide the draft version.")
		}
		filename, e := url.PathUnescape(r.Header.Get("X-Filename"))
		if e != nil {
			return product.Fail(422, "invalid_file", "Invalid filename.")
		}
		data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 50<<20))
		if e != nil {
			return product.Fail(413, "invalid_file", "Maximum upload size is 50 MiB.")
		}
		v, e := s.Upload(r.Context(), r.PathValue("id"), p.OwnerID, filename, r.URL.Query().Get("kind"), version, data)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/creator/titles/{id}/readiness", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, _, e := s.Ready(r.Context(), r.PathValue("id"), p.OwnerID)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("POST /api/v1/creator/titles/{id}/submissions", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var in Submission
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.Submit(r.Context(), r.PathValue("id"), p.OwnerID, in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/creator/titles/{id}/preview", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.View(r.Context(), r.PathValue("id"), p.OwnerID)
		if e != nil {
			return e
		}
		if v.Job == nil || v.Job.Status != "ready" {
			return product.Fail(409, "not_ready", "The preview is not ready.")
		}
		a, e := s.Media.Asset(r.Context(), previewID(*v.Job), p.OwnerID)
		if e == nil {
			serveAsset(w, r, a)
		}
		return e
	})
	mount("GET /api/v1/creator/titles/{id}/cover", false, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.View(r.Context(), r.PathValue("id"), p.OwnerID)
		if e != nil {
			return e
		}
		a, e := s.Media.Asset(r.Context(), v.Draft.CoverID, p.OwnerID)
		if e == nil {
			serveAsset(w, r, a)
		}
		return e
	})
	mount("GET /api/v1/staff/publishing/reviews", true, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Reviews(r.Context())
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/staff/publishing/reviews/{id}", true, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Review(r.Context(), r.PathValue("id"))
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/staff/publishing/reviews/{id}/preview", true, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Review(r.Context(), r.PathValue("id"))
		if e != nil {
			return e
		}
		a, e := s.Media.Asset(r.Context(), previewID(v.Snapshot.Job), v.Snapshot.Draft.OwnerID)
		if e == nil {
			serveAsset(w, r, a)
		}
		return e
	})
	mount("GET /api/v1/staff/publishing/reviews/{id}/cover", true, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Review(r.Context(), r.PathValue("id"))
		if e != nil {
			return e
		}
		a, e := s.Media.Asset(r.Context(), v.Snapshot.Draft.CoverID, v.Snapshot.Draft.OwnerID)
		if e == nil {
			serveAsset(w, r, a)
		}
		return e
	})
	mount("POST /api/v1/staff/publishing/reviews/{id}/decision", true, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var in Decision
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.Decide(r.Context(), r.PathValue("id"), p.StaffID, in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("GET /api/v1/staff/publishing/publications", true, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		v, e := s.Publications(r.Context())
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
	mount("POST /api/v1/staff/publishing/publications/{id}/visibility", true, func(w http.ResponseWriter, r *http.Request, p Principal) error {
		var in Decision
		if e := product.Decode(w, r, &in); e != nil {
			return e
		}
		v, e := s.Visibility(r.Context(), r.PathValue("id"), p.StaffID, in)
		if e == nil {
			product.JSON(w, v)
		}
		return e
	})
}
func serveAsset(w http.ResponseWriter, r *http.Request, a Asset) {
	w.Header().Set("Content-Type", a.MIME)
	name := "book.pdf"
	if a.MIME == "audio/mpeg" {
		name = "book.mp3"
	} else if a.MIME == "audio/mp4" {
		name = "book.m4a"
	}
	if a.MIME == "image/png" {
		name = "cover.png"
	} else if a.MIME == "image/jpeg" {
		name = "cover.jpg"
	}
	w.Header().Set("Content-Disposition", `inline; filename="`+name+`"`)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(a.Data))
}

func previewID(j Job) string {
	if j.AudioID != "" {
		return j.AudioID
	}
	return j.PDFID
}
