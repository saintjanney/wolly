package accounts

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/saintjanney/wolly/backend/go/internal/platform/httpapi"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func Mount(mux *http.ServeMux, s *Service, secure bool) {
	errorResponse := func(w http.ResponseWriter, err error) {
		var fault *Fault
		if errors.As(err, &fault) {
			httpapi.Error(w, fault.Status, fault.Code, fault.Message)
		} else {
			httpapi.Error(w, 503, "service_unavailable", "Account services are unavailable. Please retry later.")
		}
	}
	wrap := func(handler func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := contextTimeout(r)
			defer cancel()
			r = r.WithContext(ctx)
			if r.Method == "POST" {
				if origin := r.Header.Get("Origin"); origin != "" {
					u, err := url.Parse(origin)
					if err != nil || u.Host != r.Host || (u.Scheme != "https" && u.Scheme != "http") {
						httpapi.Error(w, 403, "invalid_origin", "This origin is not permitted.")
						return
					}
				}
				if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
					httpapi.Error(w, 415, "unsupported_media_type", "Use application/json.")
					return
				}
			}
			if err := handler(w, r); err != nil {
				errorResponse(w, err)
			}
		}
	}
	decode := func(w http.ResponseWriter, r *http.Request, value any) error {
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		d.DisallowUnknownFields()
		if err := d.Decode(value); err != nil {
			return fail(400, "invalid_request", "The request body is invalid.")
		}
		var extra any
		if err := d.Decode(&extra); err != io.EOF {
			return fail(400, "invalid_request", "Send one JSON object.")
		}
		return nil
	}
	ip := func(r *http.Request) string {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return r.RemoteAddr
		}
		return host
	}
	token := func(r *http.Request) string {
		if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
			return strings.TrimPrefix(h, "Bearer ")
		}
		if c, err := r.Cookie("wolly_session"); err == nil {
			return c.Value
		}
		return ""
	}
	mux.HandleFunc("POST /api/v1/auth/registrations", wrap(func(w http.ResponseWriter, r *http.Request) error {
		var body Registration
		if err := decode(w, r, &body); err != nil {
			return err
		}
		c, err := s.Register(r.Context(), body, ip(r))
		if err != nil {
			return err
		}
		httpapi.JSON(w, 202, map[string]any{"data": c})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/auth/email-challenges", wrap(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			Email string `json:"email"`
		}
		if err := decode(w, r, &body); err != nil {
			return err
		}
		c, err := s.Login(r.Context(), body.Email, ip(r))
		if err != nil {
			return err
		}
		httpapi.JSON(w, 202, map[string]any{"data": c})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/auth/email-resends", wrap(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			ID string `json:"challengeId"`
		}
		if err := decode(w, r, &body); err != nil {
			return err
		}
		c, err := s.Resend(r.Context(), body.ID, ip(r))
		if err != nil {
			return err
		}
		httpapi.JSON(w, 202, map[string]any{"data": c})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/auth/email-verifications", wrap(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			ID     string `json:"challengeId"`
			Code   string `json:"code"`
			Client string `json:"client"`
		}
		if err := decode(w, r, &body); err != nil {
			return err
		}
		if body.Client != "" && body.Client != "web" && body.Client != "mobile" {
			return fail(422, "invalid_client", "Choose web or mobile.")
		}
		if body.Client == "mobile" && r.Header.Get("Origin") != "" {
			return fail(403, "invalid_client", "Browser requests must use cookie sessions.")
		}
		a, t, err := s.Verify(r.Context(), body.ID, body.Code)
		if err != nil {
			return err
		}
		response := map[string]any{"account": a, "expiresInSeconds": 28800}
		if body.Client == "mobile" {
			response["sessionToken"] = t
		} else {
			http.SetCookie(w, &http.Cookie{Name: "wolly_session", Value: t, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode, MaxAge: 28800})
		}
		httpapi.JSON(w, 200, map[string]any{"data": response})
		return nil
	}))
	mux.HandleFunc("GET /api/v1/auth/session", wrap(func(w http.ResponseWriter, r *http.Request) error {
		a, err := s.Current(r.Context(), token(r))
		if err != nil {
			return err
		}
		httpapi.JSON(w, 200, map[string]any{"data": a})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/auth/logout", wrap(func(w http.ResponseWriter, r *http.Request) error {
		if err := s.Logout(r.Context(), token(r)); err != nil {
			return err
		}
		http.SetCookie(w, &http.Cookie{Name: "wolly_session", Path: "/", MaxAge: -1, HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode})
		httpapi.JSON(w, 200, map[string]any{"data": map[string]bool{"signedOut": true}})
		return nil
	}))
}
func contextTimeout(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 10*time.Second)
}
