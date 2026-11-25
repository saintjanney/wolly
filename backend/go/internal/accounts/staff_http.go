package accounts

import (
	"github.com/saintjanney/wolly/backend/go/internal/platform/httpapi"
	"net/http"
	"strconv"
)

const StaffCookieName = "wolly_staff_session"

func staffCookie(r *http.Request) string {
	if c, err := r.Cookie(StaffCookieName); err == nil {
		return c.Value
	}
	return ""
}
func MountStaff(mux *http.ServeMux, s *Service, secure bool) {
	mux.HandleFunc("GET /api/v1/staff/users", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		limit := 25
		if raw := r.URL.Query().Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil {
				return fail(422, "invalid_query", "Page size must be a number.")
			}
			limit = parsed
		}
		result, err := s.ListCustomers(r.Context(), staffCookie(r), r.URL.Query().Get("q"), r.URL.Query().Get("cursor"), limit)
		if err != nil {
			return err
		}
		httpapi.JSON(w, 200, map[string]any{"data": result.Users, "page": map[string]string{"nextCursor": result.NextCursor}})
		return nil
	}))
	mux.HandleFunc("GET /api/v1/staff/users/{userId}", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		u, err := s.CustomerDetails(r.Context(), staffCookie(r), r.PathValue("userId"))
		if err != nil {
			return err
		}
		httpapi.JSON(w, 200, map[string]any{"data": u})
		return nil
	}))
	for _, kind := range []string{"status", "creator-mode"} {
		mux.HandleFunc("POST /api/v1/staff/users/{userId}/"+kind, wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
			var body struct {
				Enabled         *bool  `json:"enabled"`
				ExpectedVersion int64  `json:"expectedVersion"`
				Reason          string `json:"reason"`
			}
			if err := decodeAccountHTTP(w, r, &body); err != nil {
				return err
			}
			if body.Enabled == nil {
				return fail(422, "invalid_request", "Specify enabled as true or false.")
			}
			u, err := s.SetCustomerState(r.Context(), staffCookie(r), r.PathValue("userId"), *body.Enabled, body.ExpectedVersion, kind == "creator-mode", body.Reason)
			if err != nil {
				return err
			}
			httpapi.JSON(w, 200, map[string]any{"data": u})
			return nil
		}))
	}

	mux.HandleFunc("POST /api/v1/staff/invitations", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			Email     string `json:"email"`
			CanInvite bool   `json:"canInvite"`
		}
		if err := decodeAccountHTTP(w, r, &body); err != nil {
			return err
		}
		i, err := s.InviteStaff(r.Context(), staffCookie(r), body.Email, body.CanInvite)
		if err != nil {
			return err
		}
		httpapi.JSON(w, 202, map[string]any{"data": i})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/staff/invitations/inspect", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			Token string `json:"token"`
		}
		if err := decodeAccountHTTP(w, r, &body); err != nil {
			return err
		}
		i, err := s.InspectStaffInvitation(r.Context(), body.Token)
		if err != nil {
			return err
		}
		httpapi.JSON(w, 200, map[string]any{"data": i})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/staff/invitations/accept", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		var body StaffSetup
		if err := decodeAccountHTTP(w, r, &body); err != nil {
			return err
		}
		if err := s.AcceptStaffInvitation(r.Context(), body); err != nil {
			return err
		}
		httpapi.JSON(w, 200, map[string]any{"data": map[string]bool{"accountCreated": true}})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/staff/auth/email-challenges", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			Email string `json:"email"`
		}
		if err := decodeAccountHTTP(w, r, &body); err != nil {
			return err
		}
		c, err := s.StaffLogin(r.Context(), body.Email, directPeerIP(r))
		if err != nil {
			return err
		}
		httpapi.JSON(w, 202, map[string]any{"data": c})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/staff/auth/email-resends", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			ID string `json:"challengeId"`
		}
		if err := decodeAccountHTTP(w, r, &body); err != nil {
			return err
		}
		c, err := s.ResendStaffOTP(r.Context(), body.ID, directPeerIP(r))
		if err != nil {
			return err
		}
		httpapi.JSON(w, 202, map[string]any{"data": c})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/staff/auth/email-verifications", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			ID   string `json:"challengeId"`
			Code string `json:"code"`
		}
		if err := decodeAccountHTTP(w, r, &body); err != nil {
			return err
		}
		a, token, err := s.VerifyStaff(r.Context(), body.ID, body.Code)
		if err != nil {
			return err
		}
		http.SetCookie(w, &http.Cookie{Name: StaffCookieName, Value: token, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode, MaxAge: 28800})
		httpapi.JSON(w, 200, map[string]any{"data": map[string]any{"staff": a, "expiresInSeconds": 28800}})
		return nil
	}))
	mux.HandleFunc("GET /api/v1/staff/auth/session", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		a, err := s.CurrentStaff(r.Context(), staffCookie(r))
		if err != nil {
			return err
		}
		httpapi.JSON(w, 200, map[string]any{"data": a})
		return nil
	}))
	mux.HandleFunc("POST /api/v1/staff/auth/logout", wrapAccountHTTP(func(w http.ResponseWriter, r *http.Request) error {
		if err := s.StaffLogout(r.Context(), staffCookie(r)); err != nil {
			return err
		}
		http.SetCookie(w, &http.Cookie{Name: StaffCookieName, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode, MaxAge: -1})
		httpapi.JSON(w, 200, map[string]any{"data": map[string]bool{"signedOut": true}})
		return nil
	}))
}
