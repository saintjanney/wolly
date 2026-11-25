package accounts

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"
)

func staffFixture(t *testing.T) (*Service, *testMail) {
	t.Helper()
	s, m := fixture(t)
	// Only the explicit disposable WOLLY_TEST_DATABASE_URL is used by fixture.
	if _, err := s.db.Exec(`TRUNCATE accounts.staff_audit,accounts.staff_email_outbox,accounts.staff_sessions,accounts.staff_challenges,accounts.staff_invitations,accounts.staff_users CASCADE`); err != nil {
		t.Fatal(err)
	}
	if err := s.ConfigureStaffOrigin("http://localhost:3002"); err != nil {
		t.Fatal(err)
	}
	return s, m
}
func staffBody(t *testing.T, s *Service, m *testMail, source string) string {
	t.Helper()
	ctx := context.Background()
	if err := s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := s.db.QueryRow("SELECT id FROM accounts.staff_email_outbox WHERE source_id=$1 ORDER BY created_at DESC LIMIT 1", source).Scan(&id); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	body := m.bodies[id]
	m.mu.Unlock()
	if body == "" {
		t.Fatal("staff email not dispatched")
	}
	return body
}
func inviteSecret(t *testing.T, s *Service, m *testMail, i StaffInvitation) string {
	t.Helper()
	body := staffBody(t, s, m, i.ID)
	match := regexp.MustCompile(`#token=([a-f0-9]{64})`).FindStringSubmatch(body)
	if len(match) != 2 {
		t.Fatal("missing private invitation link")
	}
	return match[1]
}
func staffSetup(token string) StaffSetup {
	return StaffSetup{Token: token, FirstName: "Ama", LastName: "Mensah", PhoneCountryCode: "+233", PhoneNumber: "241234567"}
}
func setupFirstStaff(t *testing.T, s *Service, m *testMail) (StaffInvitation, string) {
	t.Helper()
	i, err := s.BootstrapStaffInvitation(context.Background(), randomID()+"@example.com")
	if err != nil {
		t.Fatal(err)
	}
	token := inviteSecret(t, s, m, i)
	if err = s.AcceptStaffInvitation(context.Background(), staffSetup(token)); err != nil {
		t.Fatal(err)
	}
	return i, token
}
func TestStaffInvitationSetupAndBoundaries(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	if _, err := s.InviteStaff(ctx, "reader-token", "new@example.com", false); err == nil {
		t.Fatal("anonymous staff invitation allowed")
	}
	i, err := s.BootstrapStaffInvitation(ctx, randomID()+"@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.BootstrapStaffInvitation(ctx, randomID()+"@example.com"); err == nil {
		t.Fatal("bootstrap repeated")
	}
	secret := inviteSecret(t, s, m, i)
	inspected, err := s.InspectStaffInvitation(ctx, secret)
	if err != nil || inspected.Email != i.Email {
		t.Fatal("invitation inspection failed", err)
	}
	bad := staffSetup(secret)
	bad.PhoneCountryCode = ""
	assertFault(t, s.AcceptStaffInvitation(ctx, bad), "invalid_phone")
	if err = s.AcceptStaffInvitation(ctx, staffSetup(secret)); err != nil {
		t.Fatal(err)
	}
	assertFault(t, s.AcceptStaffInvitation(ctx, staffSetup(secret)), "invalid_invitation")
	if _, err = s.InspectStaffInvitation(ctx, secret); err == nil {
		t.Fatal("consumed invitation inspected")
	}
	var count int
	if err = s.db.QueryRow("SELECT count(*) FROM accounts.users WHERE email=$1", i.Email).Scan(&count); err != nil || count != 0 {
		t.Fatal("staff setup created a reader or fake date of birth", err)
	}
	// Existing reader cookies/tokens cannot act as staff credentials.
	c, err := s.Register(ctx, registration(), randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	_, readerToken, err := s.Verify(ctx, c.ID, m.code(c.ID))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CurrentStaff(ctx, readerToken); err == nil {
		t.Fatal("reader token accepted by staff session")
	}
}
func TestStaffOTPAndStaffSessions(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	i, _ := setupFirstStaff(t, s, m)
	c, err := s.StaffLogin(ctx, i.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if c.ExpiresIn != 900 {
		t.Fatal("staff OTP must expire in fifteen minutes")
	}
	if _, err = s.ResendStaffOTP(ctx, c.ID, randomID()); err == nil {
		t.Fatal("staff cooldown bypass")
	}
	body := staffBody(t, s, m, c.ID)
	code := regexp.MustCompile(`[0-9]{6}`).FindString(body)
	if !strings.Contains(body, "15 minutes") {
		t.Fatal("incorrect staff email lifetime")
	}
	bad := "000000"
	if code == bad {
		bad = "111111"
	}
	_, _, err = s.VerifyStaff(ctx, c.ID, bad)
	assertFault(t, err, "invalid_otp")
	a, session, err := s.VerifyStaff(ctx, c.ID, code)
	if err != nil {
		t.Fatal(err)
	}
	if a.Email != i.Email || session == "" {
		t.Fatal("staff OTP did not identify invited user")
	}
	if _, err = s.Current(ctx, session); err == nil {
		t.Fatal("staff cookie accepted as reader session")
	}
	_, _, err = s.VerifyStaff(ctx, c.ID, code)
	assertFault(t, err, "invalid_otp")
	verified, err := s.CurrentStaff(ctx, session)
	if err != nil || !verified.EmailVerified || !verified.CanInvite {
		t.Fatal("verified staff session failed", err)
	}
	next, err := s.InviteStaff(ctx, session, randomID()+"@example.com", false)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.InviteStaff(ctx, session, next.Email, false)
	assertFault(t, err, "staff_email_exists")
	if err = s.StaffLogout(ctx, session); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CurrentStaff(ctx, session); err == nil {
		t.Fatal("revoked staff session accepted")
	}
}
func TestExistingReaderCanBeInvitedWithoutSharedIdentity(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	admin, _ := setupFirstStaff(t, s, m)
	c, err := s.StaffLogin(ctx, admin.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	code := regexp.MustCompile(`[0-9]{6}`).FindString(staffBody(t, s, m, c.ID))
	_, adminSession, err := s.VerifyStaff(ctx, c.ID, code)
	if err != nil {
		t.Fatal(err)
	}
	r := registration()
	readerChallenge, err := s.Register(ctx, r, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Dispatch(ctx); err != nil {
		t.Fatal(err)
	}
	reader, readerSession, err := s.Verify(ctx, readerChallenge.ID, m.code(readerChallenge.ID))
	if err != nil {
		t.Fatal(err)
	}
	invited, err := s.InviteStaff(ctx, adminSession, r.Email, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.AcceptStaffInvitation(ctx, staffSetup(inviteSecret(t, s, m, invited))); err != nil {
		t.Fatal(err)
	}
	staffChallenge, err := s.StaffLogin(ctx, r.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	code = regexp.MustCompile(`[0-9]{6}`).FindString(staffBody(t, s, m, staffChallenge.ID))
	staff, staffSession, err := s.VerifyStaff(ctx, staffChallenge.ID, code)
	if err != nil {
		t.Fatal(err)
	}
	if staff.ID == reader.ID || staff.CanInvite || !staff.EmailVerified {
		t.Fatal("incorrect independent staff identity or permissions")
	}
	if _, err = s.InviteStaff(ctx, staffSession, randomID()+"@example.com", true); err == nil {
		t.Fatal("staff without invitation permission invited an administrator")
	}
	if err = s.StaffLogout(ctx, staffSession); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Current(ctx, readerSession); err != nil {
		t.Fatal("staff logout revoked reader session", err)
	}
	if _, err = s.db.Exec("UPDATE accounts.staff_users SET enabled=false WHERE email=$1", admin.Email); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CurrentStaff(ctx, adminSession); err == nil {
		t.Fatal("disabled staff session accepted")
	}
}

func TestStaffExpiryResendAndAttemptLimit(t *testing.T) {
	s, m := staffFixture(t)
	ctx := context.Background()
	i, _ := setupFirstStaff(t, s, m)
	c, err := s.StaffLogin(ctx, i.Email, randomID())
	if err != nil {
		t.Fatal(err)
	}
	code := regexp.MustCompile(`[0-9]{6}`).FindString(staffBody(t, s, m, c.ID))
	if _, err = s.db.Exec("UPDATE accounts.staff_challenges SET expires_at=$2,created_at=$3 WHERE id=$1", c.ID, s.now().Add(-time.Second), s.now().Add(-2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	_, _, err = s.VerifyStaff(ctx, c.ID, code)
	assertFault(t, err, "otp_expired")
	next, err := s.ResendStaffOTP(ctx, c.ID, randomID())
	if err != nil {
		t.Fatal(err)
	}
	if next.ID == c.ID {
		t.Fatal("resend did not rotate challenge")
	}
	code = regexp.MustCompile(`[0-9]{6}`).FindString(staffBody(t, s, m, next.ID))
	bad := "000000"
	if code == bad {
		bad = "111111"
	}
	for n := 0; n < 5; n++ {
		_, _, err = s.VerifyStaff(ctx, next.ID, bad)
		expected := "invalid_otp"
		if n == 4 {
			expected = "otp_attempts_exceeded"
		}
		assertFault(t, err, expected)
	}
	_, _, err = s.VerifyStaff(ctx, next.ID, code)
	assertFault(t, err, "otp_attempts_exceeded")
	unknown, err := s.StaffLogin(ctx, randomID()+"@example.com", randomID())
	if err != nil {
		t.Fatal(err)
	}
	var count int
	if err = s.db.QueryRow("SELECT count(*) FROM accounts.staff_email_outbox WHERE source_id=$1", unknown.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("unknown staff account emailed", err)
	}
}
