package accounts

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

type testMail struct {
	mu     sync.Mutex
	bodies map[string]string
}

func (m *testMail) Send(_ context.Context, id, email, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bodies[id] = body
	return nil
}
func (m *testMail) code(id string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return regexp.MustCompile(`[0-9]{6}`).FindString(m.bodies[id])
}
func fixture(t *testing.T) (*Service, *testMail) {
	t.Helper()
	dsn := os.Getenv("WOLLY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set WOLLY_TEST_DATABASE_URL to an isolated PostgreSQL database")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	if err = Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err = Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	m := &testMail{bodies: map[string]string{}}
	s, err := New(db, []byte(strings.Repeat("test-key-", 5)), m)
	if err != nil {
		t.Fatal(err)
	}
	return s, m
}
func registration() Registration {
	return Registration{FirstName: "Ama", LastName: "Mensah", DateOfBirth: "1995-04-12", Email: randomID() + "@example.com", PhoneNumber: "+233241234567", PhoneCountry: "GH"}
}
func TestRegistrationValidation(t *testing.T) {
	s := &Service{now: time.Now}
	for _, change := range []func(*Registration){func(r *Registration) { r.FirstName = " " }, func(r *Registration) { r.DateOfBirth = "2099-01-01" }, func(r *Registration) { r.Email = "invalid" }, func(r *Registration) { r.PhoneCountry = "XX" }, func(r *Registration) { r.PhoneNumber = "" }} {
		r := registration()
		change(&r)
		if s.validate(&r) == nil {
			t.Fatal("invalid registration accepted")
		}
	}
	r := registration()
	r.PhoneNumber = ""
	r.PhoneCountry = ""
	if err := s.validate(&r); err != nil {
		t.Fatal(err)
	}
}
func TestRegistrationVerificationLoginAndRevocation(t *testing.T) {
	s, m := fixture(t)
	ctx := context.Background()
	r := registration()
	c, err := s.Register(ctx, r, randomID())
	if err != nil {
		t.Fatal(err)
	}
	var users int
	if err = s.db.QueryRow("SELECT count(*) FROM accounts.users WHERE email=$1", r.Email).Scan(&users); err != nil || users != 0 {
		t.Fatal("unverified registration created a user", err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	code := m.code(c.ID)
	if len(code) != 6 {
		t.Fatal("OTP not delivered")
	}
	if _, _, err = s.Verify(ctx, c.ID, "wrong"); err == nil {
		t.Fatal("invalid OTP accepted")
	}
	a, token, err := s.Verify(ctx, c.ID, code)
	if err != nil {
		t.Fatal(err)
	}
	if !a.EmailVerified || a.CreatorEnabled || a.AccountID == "" || a.ReaderProfileID == "" || a.DateOfBirth != r.DateOfBirth {
		t.Fatalf("bad account: %+v", a)
	}
	if _, _, err = s.Verify(ctx, c.ID, code); err == nil {
		t.Fatal("OTP replay accepted")
	}
	// New service instance reads persisted account/session state.
	reopened, _ := New(s.db, s.key, m)
	if _, err = reopened.Current(ctx, token); err != nil {
		t.Fatal(err)
	}
	if err = s.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Current(ctx, token); err == nil {
		t.Fatal("revoked session accepted")
	}
	_, _ = s.db.Exec("UPDATE accounts.challenges SET created_at=now()-interval '2 minutes' WHERE id=$1", c.ID)
	login, err := s.Login(ctx, r.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.Verify(ctx, login.ID, m.code(login.ID)); err != nil {
		t.Fatal(err)
	}
}
func TestLimitsExpiryAndResend(t *testing.T) {
	s, m := fixture(t)
	ctx := context.Background()
	r := registration()
	ip := randomID()
	c, err := s.Register(ctx, r, ip)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Resend(ctx, c.ID, ip); err == nil {
		t.Fatal("cooldown bypass")
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	_, _ = s.db.Exec("UPDATE accounts.challenges SET created_at=now()-interval '2 minutes' WHERE id=$1", c.ID)
	next, err := s.Resend(ctx, c.ID, ip)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.Verify(ctx, c.ID, m.code(c.ID)); err == nil {
		t.Fatal("old OTP accepted after resend")
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	code := m.code(next.ID)
	bad := "000000"
	if code == bad {
		bad = "111111"
	}
	for range 5 {
		if _, _, err = s.Verify(ctx, next.ID, bad); err == nil {
			t.Fatal("bad OTP accepted")
		}
	}
	if _, _, err = s.Verify(ctx, next.ID, code); err == nil {
		t.Fatal("attempt limit bypass")
	}
	r = registration()
	c, err = s.Register(ctx, r, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	_, _ = s.db.Exec("UPDATE accounts.challenges SET expires_at=now()-interval '1 minute' WHERE id=$1", c.ID)
	if _, _, err = s.Verify(ctx, c.ID, m.code(c.ID)); err == nil {
		t.Fatal("expired OTP accepted")
	}
}
func TestConcurrentVerificationIssuesOneAccountAndSession(t *testing.T) {
	s, m := fixture(t)
	ctx := context.Background()
	c, err := s.Register(ctx, registration(), randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	code := m.code(c.ID)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); _, _, err := s.Verify(ctx, c.ID, code); results <- err }()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("successes=%d", success)
	}
}

func assertFault(t *testing.T, err error, code string) {
	t.Helper()
	var f *Fault
	if !errors.As(err, &f) || f.Code != code {
		t.Fatalf("expected %s, got %v", code, err)
	}
}

func TestSignInRecoveryAndEmailIsolation(t *testing.T) {
	s, m := fixture(t)
	ctx := context.Background()
	// Real registration establishes two independent verified identities.
	register := func() Account {
		t.Helper()
		c, err := s.Register(ctx, registration(), randomID())
		if err != nil {
			t.Fatal(err)
		}
		if err = s.Dispatch(ctx); err != nil {
			t.Fatal(err)
		}
		a, _, err := s.Verify(ctx, c.ID, m.code(c.ID))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.db.Exec("UPDATE accounts.challenges SET created_at=now()-interval '2 minutes' WHERE id=$1", c.ID); err != nil {
			t.Fatal(err)
		}
		return a
	}
	alice, bob := register(), register()
	if _, err := s.Login(ctx, "not an email", randomID()); err == nil {
		t.Fatal("invalid email accepted")
	}
	// Unknown accounts get the same response but no email or session.
	unknown, err := s.Login(ctx, randomID()+"@example.com", randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	if m.code(unknown.ID) != "" {
		t.Fatal("unknown account emailed")
	}
	_, _, err = s.Verify(ctx, unknown.ID, "123456")
	assertFault(t, err, "invalid_otp")
	first, err := s.Login(ctx, "  "+strings.ToUpper(alice.Email)+"  ", randomID())
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.Login(ctx, bob.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	code := m.code(first.ID)
	// Make the other challenge's code deterministically different, even on random collision.
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	if _, err = s.db.Exec("UPDATE accounts.challenges SET digest=$1 WHERE id=$2", s.digest("otp:"+other.ID+":"+wrong), other.ID); err != nil {
		t.Fatal(err)
	}
	_, _, err = s.Verify(ctx, other.ID, code)
	assertFault(t, err, "invalid_otp")
	_, _, err = s.Verify(ctx, first.ID, wrong)
	assertFault(t, err, "invalid_otp")
	if _, err = s.db.Exec("UPDATE accounts.challenges SET expires_at=now()-interval '1 second',created_at=now()-interval '2 minutes' WHERE id=$1", first.ID); err != nil {
		t.Fatal(err)
	}
	_, _, err = s.Verify(ctx, first.ID, code)
	assertFault(t, err, "otp_expired")
	next, err := s.Resend(ctx, first.ID, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if next.ID == first.ID {
		t.Fatal("resend reused challenge")
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	_, _, err = s.Verify(ctx, first.ID, code)
	assertFault(t, err, "otp_expired")
	logged, token, err := s.Verify(ctx, next.ID, m.code(next.ID))
	if err != nil {
		t.Fatal(err)
	}
	if logged.ID != alice.ID || logged.AccountID != alice.AccountID || logged.ReaderProfileID != alice.ReaderProfileID {
		t.Fatal("sign in changed identity")
	}
	if _, err = s.Current(ctx, token); err != nil {
		t.Fatal(err)
	}
	_, _, err = s.Verify(ctx, next.ID, m.code(next.ID))
	assertFault(t, err, "invalid_otp")
	// Exhaustion is reported on the fifth failure, and a correct code cannot bypass it.
	for i := 0; i < 5; i++ {
		_, _, err = s.Verify(ctx, other.ID, code)
		expected := "invalid_otp"
		if i >= 3 {
			expected = "otp_attempts_exceeded"
		}
		assertFault(t, err, expected)
		_, _, unknownErr := s.Verify(ctx, unknown.ID, code)
		assertFault(t, unknownErr, expected)
		if err.Error() != unknownErr.Error() {
			t.Fatal("recovery error reveals whether an email is registered")
		}
	}
	_, _, err = s.Verify(ctx, other.ID, wrong)
	assertFault(t, err, "otp_attempts_exceeded")
}
