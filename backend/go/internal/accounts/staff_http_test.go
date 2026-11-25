package accounts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func TestStaffHTTPAuthenticationIsSeparate(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	mux := http.NewServeMux()
	Mount(mux, s, true)
	MountStaff(mux, s, true)
	call := func(method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if call("POST", "staff/invitations", `{"email":"new@example.com"}`).Code != 403 {
		t.Fatal("anonymous staff invite allowed")
	}
	i, err := s.BootstrapStaffInvitation(ctx, randomID()+"@example.com")
	if err != nil {
		t.Fatal(err)
	}
	secret := inviteSecret(t, s, m, i)
	raw, _ := json.Marshal(staffSetup(secret))
	w := call("POST", "staff/invitations/accept", string(raw))
	if w.Code != 200 || len(w.Result().Cookies()) != 0 {
		t.Fatalf("setup must create account without session: %d %s", w.Code, w.Body.String())
	}
	if call("GET", "staff/auth/session", "").Code != 401 {
		t.Fatal("staff setup logged user in without OTP")
	}
	raw, _ = json.Marshal(map[string]string{"email": i.Email})
	w = call("POST", "staff/auth/email-challenges", string(raw))
	if w.Code != 202 {
		t.Fatal(w.Body.String())
	}
	var challenge struct {
		Data Challenge `json:"data"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &challenge); err != nil {
		t.Fatal(err)
	}
	code := regexp.MustCompile(`[0-9]{6}`).FindString(staffBody(t, s, m, challenge.Data.ID))
	raw, _ = json.Marshal(map[string]string{"challengeId": challenge.Data.ID, "code": code})
	w = call("POST", "staff/auth/email-verifications", string(raw))
	if w.Code != 200 {
		t.Fatalf("staff verify %d %s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != StaffCookieName || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("unsafe staff cookie")
	}
	if strings.Contains(w.Body.String(), "sessionToken") {
		t.Fatal("staff session token leaked in JSON")
	}
	if call("GET", "staff/auth/session", "", cookies[0]).Code != 200 {
		t.Fatal("staff cookie rejected")
	}
	if call("GET", "auth/session", "", cookies[0]).Code != 401 {
		t.Fatal("staff session entered reader")
	}
	if call("GET", "staff/auth/session", "", &http.Cookie{Name: "wolly_session", Value: cookies[0].Value}).Code != 401 {
		t.Fatal("reader cookie admitted as staff")
	}
	// Even a correct staff token in an Authorization header is not a browser staff cookie.
	r := httptest.NewRequest("GET", "/api/v1/staff/auth/session", nil)
	r.Header.Set("Authorization", "Bearer "+cookies[0].Value)
	out := httptest.NewRecorder()
	mux.ServeHTTP(out, r)
	if out.Code != 401 {
		t.Fatal("staff bearer unexpectedly accepted")
	}
	r = httptest.NewRequest("POST", "/api/v1/staff/invitations", strings.NewReader(`{"email":"evil@example.com"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "https://evil.example")
	r.AddCookie(cookies[0])
	out = httptest.NewRecorder()
	mux.ServeHTTP(out, r)
	if out.Code != 403 {
		t.Fatal("cross-origin staff invitation allowed")
	}
	if call("POST", "staff/auth/logout", "{}", cookies[0]).Code != 200 {
		t.Fatal("staff logout failed")
	}
	if call("GET", "staff/auth/session", "", cookies[0]).Code != 401 {
		t.Fatal("staff logout did not revoke session")
	}
}
func TestConcurrentStaffInviteAndAcceptance(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	i, _ := setupFirstStaff(t, s, m)
	challenge, err := s.StaffLogin(ctx, i.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	code := regexp.MustCompile(`[0-9]{6}`).FindString(staffBody(t, s, m, challenge.ID))
	_, session, err := s.VerifyStaff(ctx, challenge.ID, code)
	if err != nil {
		t.Fatal(err)
	}
	email := randomID() + "@example.com"
	var wg sync.WaitGroup
	results := make(chan StaffInvitation, 2)
	failures := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inv, err := s.InviteStaff(ctx, session, email, false)
			if err != nil {
				failures <- err
			} else {
				results <- inv
			}
		}()
	}
	wg.Wait()
	close(results)
	close(failures)
	if len(results) != 1 || len(failures) != 1 {
		t.Fatal("concurrent duplicate invitations were not serialized")
	}
	assertFault(t, <-failures, "staff_email_exists")
	inv := <-results
	secret := inviteSecret(t, s, m, inv)
	accepted := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); accepted <- s.AcceptStaffInvitation(ctx, staffSetup(secret)) }()
	}
	wg.Wait()
	close(accepted)
	success := 0
	for err := range accepted {
		if err == nil {
			success++
		} else {
			assertFault(t, err, "invalid_invitation")
		}
	}
	if success != 1 {
		t.Fatal("invitation accepted more than once")
	}
}
