package accounts

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"time"
)

func (s *Service) StaffLogin(ctx context.Context, email, ip string) (Challenge, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return Challenge{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Challenge{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "staff-ip:"+ip); err != nil {
		return Challenge{}, err
	}
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "staff-email:"+email); err != nil {
		return Challenge{}, err
	}
	var recent, emailCount, ipCount int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE email=$1 AND created_at>$3::timestamptz-interval '60 seconds'),count(*) FILTER(WHERE email=$1),count(*) FILTER(WHERE source_ip=$2) FROM accounts.staff_challenges WHERE created_at>$3::timestamptz-interval '1 hour'`, email, ip, s.now()).Scan(&recent, &emailCount, &ipCount)
	if err != nil {
		return Challenge{}, err
	}
	if recent > 0 || emailCount >= 5 || ipCount >= 30 {
		return Challenge{}, fail(429, "rate_limited", "Wait before requesting another back-office code.")
	}
	var eligible bool
	if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM accounts.staff_users WHERE email=$1 AND enabled AND email_verified_at IS NOT NULL)", email).Scan(&eligible); err != nil {
		return Challenge{}, err
	}
	id := randomID()
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return Challenge{}, err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	created := s.now()
	expiry := created.Add(15 * time.Minute)
	if _, err = tx.ExecContext(ctx, "UPDATE accounts.staff_challenges SET consumed=true WHERE email=$1 AND NOT consumed", email); err != nil {
		return Challenge{}, err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO accounts.staff_challenges(id,email,digest,expires_at,created_at,source_ip,consumed) VALUES($1,$2,$3,$4,$5,$6,$7)", id, email, s.digest("staff-otp:"+id+":"+code), expiry, created, ip, !eligible)
	if err != nil {
		return Challenge{}, err
	}
	if eligible {
		if err = s.staffMail(ctx, tx, email, "otp", id, "Your Wolly Back Office sign-in code is "+code+". It expires in 15 minutes. Use only the latest code. If you did not request this, ignore this email.", created, expiry); err != nil {
			return Challenge{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Challenge{}, err
	}
	return Challenge{id, 900}, nil
}
func (s *Service) ResendStaffOTP(ctx context.Context, id, ip string) (Challenge, error) {
	var email string
	err := s.db.QueryRowContext(ctx, "SELECT email FROM accounts.staff_challenges WHERE id=$1", id).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return Challenge{}, invalidOTP
	}
	if err != nil {
		return Challenge{}, err
	}
	return s.StaffLogin(ctx, email, ip)
}

// VerifyStaff consumes an OTP once. Authorization is handled separately from proof of the code.
func (s *Service) VerifyStaff(ctx context.Context, id, code string) (Staff, string, error) {
	if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(code) {
		return Staff{}, "", invalidOTP
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Staff{}, "", err
	}
	defer tx.Rollback()
	var email, digest string
	var expires time.Time
	var consumed bool
	var attempts int
	err = tx.QueryRowContext(ctx, "SELECT email,digest,expires_at,consumed,attempts FROM accounts.staff_challenges WHERE id=$1 FOR UPDATE", id).Scan(&email, &digest, &expires, &consumed, &attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return Staff{}, "", invalidOTP
	}
	if err != nil {
		return Staff{}, "", err
	}
	if !expires.After(s.now()) {
		return Staff{}, "", fail(422, "otp_expired", "Your back-office code has expired. Request a new code for the same email.")
	}
	if attempts >= 5 {
		return Staff{}, "", fail(422, "otp_attempts_exceeded", "Too many incorrect codes. Request a new code.")
	}
	if consumed || !hmac.Equal([]byte(digest), []byte(s.digest("staff-otp:"+id+":"+code))) {
		if _, err = tx.ExecContext(ctx, "UPDATE accounts.staff_challenges SET attempts=attempts+1 WHERE id=$1", id); err != nil {
			return Staff{}, "", err
		}
		if err = tx.Commit(); err != nil {
			return Staff{}, "", err
		}
		if attempts+1 >= 5 {
			return Staff{}, "", fail(422, "otp_attempts_exceeded", "Too many incorrect codes. Request a new code.")
		}
		return Staff{}, "", invalidOTP
	}
	var staffID string
	err = tx.QueryRowContext(ctx, "SELECT id FROM accounts.staff_users WHERE email=$1 AND enabled AND email_verified_at IS NOT NULL FOR UPDATE", email).Scan(&staffID)
	if errors.Is(err, sql.ErrNoRows) {
		return Staff{}, "", invalidOTP
	}
	if err != nil {
		return Staff{}, "", err
	}
	token := randomID()
	if _, err = tx.ExecContext(ctx, "INSERT INTO accounts.staff_sessions(digest,staff_id,expires_at) VALUES($1,$2,$3)", s.digest("staff-session:"+token), staffID, s.now().Add(8*time.Hour)); err != nil {
		return Staff{}, "", err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE accounts.staff_challenges SET consumed=true WHERE id=$1", id); err != nil {
		return Staff{}, "", err
	}
	if err = s.staffAudit(ctx, tx, staffID, "staff.otp_confirmed", staffID); err != nil {
		return Staff{}, "", err
	}
	if err = tx.Commit(); err != nil {
		return Staff{}, "", err
	}
	a, err := s.CurrentStaff(ctx, token)
	return a, token, err
}
