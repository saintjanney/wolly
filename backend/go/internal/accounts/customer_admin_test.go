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
	"time"
)

func customerAdminSession(t *testing.T, s *Service, m *testMail) (Staff, string) {
	t.Helper()
	ctx := context.Background()
	i, _ := setupFirstStaff(t, s, m)
	c, err := s.StaffLogin(ctx, i.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	code := regexp.MustCompile(`[0-9]{6}`).FindString(staffBody(t, s, m, c.ID))
	a, token, err := s.VerifyStaff(ctx, c.ID, code)
	if err != nil {
		t.Fatal(err)
	}
	return a, token
}
func createCustomer(t *testing.T, s *Service, m *testMail, email string) (Account, string) {
	t.Helper()
	ctx := context.Background()
	r := registration()
	r.Email = email
	c, err := s.Register(ctx, r, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	a, token, err := s.Verify(ctx, c.ID, m.code(c.ID))
	if err != nil {
		t.Fatal(err)
	}
	return a, token
}
func TestCustomerDirectoryPaginationAndIdentitySeparation(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	staff, token := customerAdminSession(t, s, m)
	_, err := s.ListCustomers(ctx, "reader-token", "", "", 25)
	assertFault(t, err, "unauthenticated")
	empty, err := s.ListCustomers(ctx, token, staff.Email, "", 25)
	if err != nil || len(empty.Users) != 0 {
		t.Fatal("staff identity appeared as a customer", err)
	}
	same, _ := createCustomer(t, s, m, staff.Email)
	page, err := s.ListCustomers(ctx, token, staff.Email, "", 25)
	if err != nil || len(page.Users) != 1 || page.Users[0].ID != same.ID || same.ID == staff.ID {
		t.Fatal("independent same-email customer hidden or merged", err)
	}
	_, err = s.CustomerDetails(ctx, token, staff.ID)
	assertFault(t, err, "user_not_found")
	prefix := "directory-" + randomID()
	for n := 0; n < 3; n++ {
		createCustomer(t, s, m, prefix+randomID()+"@example.com")
	}
	first, err := s.ListCustomers(ctx, token, prefix, "", 2)
	if err != nil || len(first.Users) != 2 || first.NextCursor == "" {
		t.Fatal("bad first customer page", err)
	}
	second, err := s.ListCustomers(ctx, token, prefix, first.NextCursor, 2)
	if err != nil || len(second.Users) != 1 || second.NextCursor != "" {
		t.Fatal("bad final customer page", err)
	}
	for _, u := range first.Users {
		if u.ID == second.Users[0].ID {
			t.Fatal("duplicate pagination result")
		}
	}
	details, err := s.CustomerDetails(ctx, token, same.ID)
	if err != nil || details.DateOfBirth != same.DateOfBirth || details.PhoneNumber != same.PhoneNumber || details.ProfileName != same.FirstName || !details.Enabled || details.Version != 1 {
		t.Fatal("incomplete customer profile", err)
	}
}
func TestCustomerDisableReenableAndCreatorMode(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	staff, token := customerAdminSession(t, s, m)
	customer, readerSession := createCustomer(t, s, m, staff.Email)
	state, err := s.SetCustomerState(ctx, token, customer.ID, true, 1, true, "Creator approved")
	if err != nil || !state.CreatorEnabled || state.Version != 2 {
		t.Fatal("creator activation failed", err)
	}
	current, err := s.Current(ctx, readerSession)
	if err != nil || !current.CreatorEnabled {
		t.Fatal("existing reader session missed creator activation", err)
	}
	_, err = s.SetCustomerState(ctx, token, customer.ID, false, 1, false, "")
	assertFault(t, err, "user_state_conflict")
	if _, err = s.db.Exec("UPDATE accounts.challenges SET created_at=$2 WHERE email=$1", customer.Email, s.now().Add(-2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	pending, err := s.Login(ctx, customer.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	oldCode := m.code(pending.ID)
	state, err = s.SetCustomerState(ctx, token, customer.ID, false, 2, false, "Account suspended")
	if err != nil || state.Enabled || state.Version != 3 {
		t.Fatal("account disable failed", err)
	}
	if _, err = s.Current(ctx, readerSession); err == nil {
		t.Fatal("disabled account retained a session")
	}
	if _, err = s.CurrentStaff(ctx, token); err != nil {
		t.Fatal("customer disable affected independent staff identity", err)
	}
	_, _, err = s.Verify(ctx, pending.ID, oldCode)
	assertFault(t, err, "invalid_otp")
	if _, err = s.db.Exec("UPDATE accounts.challenges SET created_at=$2 WHERE email=$1", customer.Email, s.now().Add(-2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	denied, err := s.Login(ctx, customer.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	var queued int
	if err = s.db.QueryRow("SELECT count(*) FROM accounts.email_outbox WHERE id=$1", denied.ID).Scan(&queued); err != nil || queued != 0 {
		t.Fatal("disabled account got a login email", err)
	}
	state, err = s.SetCustomerState(ctx, token, customer.ID, false, 3, true, "Creator mode removed")
	if err != nil || state.CreatorEnabled || state.Version != 4 {
		t.Fatal("creator deactivation failed", err)
	}
	state, err = s.SetCustomerState(ctx, token, customer.ID, true, 4, false, "Account restored")
	if err != nil || !state.Enabled || state.Version != 5 {
		t.Fatal("account enable failed", err)
	}
	if _, err = s.Current(ctx, readerSession); err == nil {
		t.Fatal("re-enable resurrected an old session")
	}
	_, _, err = s.Verify(ctx, pending.ID, oldCode)
	assertFault(t, err, "invalid_otp")
	var audits int
	if err = s.db.QueryRow("SELECT count(*) FROM accounts.staff_audit WHERE subject_id=$1 AND action LIKE 'customer.%' AND details->>'accountId'=$2", customer.ID, customer.AccountID).Scan(&audits); err != nil || audits != 4 {
		t.Fatal("missing customer change audit", err)
	}
}
func TestCustomerDisableRacesVerificationSafely(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	_, token := customerAdminSession(t, s, m)
	r := registration()
	customer, _ := createCustomer(t, s, m, r.Email)
	if _, err := s.db.Exec("UPDATE accounts.challenges SET created_at=$2 WHERE email=$1", customer.Email, s.now().Add(-2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	c, err := s.Login(ctx, customer.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	code := m.code(c.ID)
	var wg sync.WaitGroup
	var newSession string
	var disableError error
	wg.Add(2)
	go func() { defer wg.Done(); _, newSession, _ = s.Verify(ctx, c.ID, code) }()
	go func() {
		defer wg.Done()
		_, disableError = s.SetCustomerState(ctx, token, customer.ID, false, 1, false, "Race check")
	}()
	wg.Wait()
	if disableError != nil {
		t.Fatal(disableError)
	}
	if newSession != "" {
		if _, err = s.Current(ctx, newSession); err == nil {
			t.Fatal("late verification bypassed account disable")
		}
	}
	var sessions int
	if err = s.db.QueryRow("SELECT count(*) FROM accounts.sessions WHERE user_id=$1", customer.ID).Scan(&sessions); err != nil || sessions != 0 {
		t.Fatal("disabled account has active sessions", err)
	}
}
func TestCustomerAdministrationHTTPPermissionsAndValidation(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	root, token := customerAdminSession(t, s, m)
	customer, readerSession := createCustomer(t, s, m, randomID()+"@example.com")
	// Every active staff member may manage customers; invitation permission is independent.
	if _, err := s.db.Exec("UPDATE accounts.staff_users SET can_invite=false WHERE id=$1", root.ID); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	MountStaff(mux, s, true)
	call := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/v1/staff/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	cookie := &http.Cookie{Name: StaffCookieName, Value: token}
	if call("GET", "users", "", nil).Code != 401 {
		t.Fatal("anonymous user directory exposed")
	}
	if call("GET", "users", "", &http.Cookie{Name: "wolly_session", Value: readerSession}).Code != 401 {
		t.Fatal("reader saw private customer directory")
	}
	if call("GET", "users?q="+customer.Email, "", cookie).Code != 200 {
		t.Fatal("active staff denied user directory")
	}
	raw, _ := json.Marshal(map[string]any{"enabled": false, "expectedVersion": 1, "reason": "Support action"})
	w := call("POST", "users/"+customer.ID+"/status", string(raw), cookie)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if call("POST", "users/"+customer.ID+"/status", string(raw), cookie).Code != 409 {
		t.Fatal("stale update accepted")
	}
	if call("POST", "users/"+customer.ID+"/status", `{"expectedVersion":2}`, cookie).Code != 422 {
		t.Fatal("missing enabled interpreted as disable")
	}
	if call("POST", "users/"+customer.ID+"/creator-mode", `{"enabled":true,"expectedVersion":2,"canInvite":true}`, cookie).Code != 400 {
		t.Fatal("unrelated privilege field accepted")
	}
	r := httptest.NewRequest("POST", "/api/v1/staff/users/"+customer.ID+"/status", strings.NewReader(`{"enabled":true,"expectedVersion":2}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "https://evil.example")
	r.AddCookie(cookie)
	out := httptest.NewRecorder()
	mux.ServeHTTP(out, r)
	if out.Code != 403 {
		t.Fatal("cross-origin account action accepted")
	}
	if call("POST", "users/"+root.ID+"/status", `{"enabled":false,"expectedVersion":1}`, cookie).Code != 404 {
		t.Fatal("customer action modified staff identity")
	}
	if _, err := s.CustomerDetails(ctx, token, customer.ID); err != nil {
		t.Fatal(err)
	}
}
