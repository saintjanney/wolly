package accounts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPVerificationCookieAndAuthorization(t *testing.T) {
	s, m := fixture(t)
	mux := http.NewServeMux()
	Mount(mux, s, true)
	call := func(path, body, origin string, cookie *http.Cookie) *httptest.ResponseRecorder {
		method := "POST"
		if body == "" {
			method = "GET"
		}
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	r := registration()
	raw, _ := json.Marshal(r)
	w := call("/api/v1/auth/registrations", string(raw), "https://evil.example", nil)
	if w.Code != 403 {
		t.Fatal("cross-origin registration allowed")
	}
	w = call("/api/v1/auth/registrations", string(raw), "", nil)
	if w.Code != 202 {
		t.Fatalf("register %d %s", w.Code, w.Body.String())
	}
	var challenge struct {
		Data Challenge `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &challenge)
	if err := s.Dispatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	body := `{"challengeId":"` + challenge.Data.ID + `","code":"` + m.code(challenge.Data.ID) + `","client":"web"}`
	w = call("/api/v1/auth/email-verifications", body, "", nil)
	if w.Code != 200 {
		t.Fatalf("verify %d %s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("unsafe session cookie")
	}
	if strings.Contains(w.Body.String(), "sessionToken") {
		t.Fatal("browser token leaked")
	}
	if call("/api/v1/auth/session", "", "", nil).Code != 401 {
		t.Fatal("anonymous session allowed")
	}
	if call("/api/v1/auth/session", "", "", cookies[0]).Code != 200 {
		t.Fatal("valid cookie rejected")
	}
	if call("/api/v1/auth/logout", "{}", "", cookies[0]).Code != 200 {
		t.Fatal("logout failed")
	}
	if call("/api/v1/auth/session", "", "", cookies[0]).Code != 401 {
		t.Fatal("logout did not revoke")
	}
	raw = []byte(`{"email":"valid@example.com","creatorEnabled":true}`)
	if call("/api/v1/auth/registrations", string(raw), "", nil).Code != 400 {
		t.Fatal("privilege field accepted")
	}
}
