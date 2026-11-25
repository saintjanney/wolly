package accounts

import (
	"context"
	"github.com/saintjanney/wolly/backend/go/internal/platform/httpapi"
	"net/http"
	"strings"
	"time"
)

func Mount(mux *http.ServeMux, s *Service, secure bool) {
	wrap := wrapAccountHTTP
	decode := decodeAccountHTTP
	ip := directPeerIP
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
