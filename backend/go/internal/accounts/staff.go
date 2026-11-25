package accounts

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Staff struct {
	ID               string `json:"id"`
	Email            string `json:"email"`
	FirstName        string `json:"firstName"`
	LastName         string `json:"lastName"`
	PhoneCountryCode string `json:"phoneCountryCode"`
	PhoneNumber      string `json:"phoneNumber"`
	EmailVerified    bool   `json:"emailVerified"`
	CanInvite        bool   `json:"canInvite"`
}
type StaffSetup struct {
	Token            string `json:"token"`
	FirstName        string `json:"firstName"`
	LastName         string `json:"lastName"`
	PhoneCountryCode string `json:"phoneCountryCode"`
	PhoneNumber      string `json:"phoneNumber"`
}
type StaffInvitation struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (s *Service) ConfigureStaffOrigin(origin string) error {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
		return errors.New("WOLLY_BACKOFFICE_ORIGIN must be an HTTPS origin (local HTTP is development-only)")
	}
	s.staffOrigin = strings.TrimSuffix(origin, "/")
	return nil
}
func (s *Service) StaffConfigured() bool { return s.staffOrigin != "" }
func (s *Service) staffMail(ctx context.Context, tx *sql.Tx, email, kind, sourceID, body string, created, expiry time.Time) error {
	encrypted, err := s.encrypt(emailWithCreationTime(body, created, expiry))
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO accounts.staff_email_outbox(id,email,kind,source_id,encrypted_body,created_at,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, randomID(), email, kind, sourceID, encrypted, created, expiry)
	return err
}
func (s *Service) staffAudit(ctx context.Context, tx *sql.Tx, actor any, action, id string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO accounts.staff_audit(id,actor_id,action,subject_id,created_at) VALUES($1,$2,$3,$4,$5)`, randomID(), actor, action, id, s.now())
	return err
}
func (s *Service) CurrentStaff(ctx context.Context, token string) (Staff, error) {
	var a Staff
	err := s.db.QueryRowContext(ctx, `SELECT u.id,u.email,u.first_name,u.last_name,u.phone_country_code,u.phone_number,u.email_verified_at IS NOT NULL,u.can_invite FROM accounts.staff_sessions s JOIN accounts.staff_users u ON u.id=s.staff_id WHERE s.digest=$1 AND s.expires_at>$2 AND u.enabled`, s.digest("staff-session:"+token), s.now()).Scan(&a.ID, &a.Email, &a.FirstName, &a.LastName, &a.PhoneCountryCode, &a.PhoneNumber, &a.EmailVerified, &a.CanInvite)
	if errors.Is(err, sql.ErrNoRows) {
		return Staff{}, fail(401, "unauthenticated", "Sign in with your back-office account.")
	}
	if err != nil {
		return Staff{}, err
	}
	if !a.EmailVerified {
		return Staff{}, fail(403, "staff_verification_required", "Verify your staff email before accessing the back office.")
	}
	return a, nil
}
func (s *Service) StaffLogout(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM accounts.staff_sessions WHERE digest=$1", s.digest("staff-session:"+token))
	return err
}

// Bootstrap is deliberately a local operator command, never an HTTP endpoint.
func (s *Service) BootstrapStaffInvitation(ctx context.Context, email string) (StaffInvitation, error) {
	return s.inviteStaff(ctx, "", email, true, true)
}
func (s *Service) InviteStaff(ctx context.Context, token, email string, canInvite bool) (StaffInvitation, error) {
	return s.inviteStaff(ctx, token, email, canInvite, false)
}
func (s *Service) inviteStaff(ctx context.Context, token, email string, canInvite, bootstrap bool) (StaffInvitation, error) {
	if !s.StaffConfigured() {
		return StaffInvitation{}, fail(503, "staff_unavailable", "Back-office email links are not configured.")
	}
	email, err := normalizeEmail(email)
	if err != nil {
		return StaffInvitation{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return StaffInvitation{}, err
	}
	defer tx.Rollback()
	var actor any
	if bootstrap {
		if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(78239422)"); err != nil {
			return StaffInvitation{}, err
		}
		var exists bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM accounts.staff_users) OR EXISTS(SELECT 1 FROM accounts.staff_invitations WHERE consumed_at IS NULL AND expires_at>$1)`, s.now()).Scan(&exists)
		if err != nil {
			return StaffInvitation{}, err
		}
		if exists {
			return StaffInvitation{}, fail(409, "bootstrap_unavailable", "A staff account or first invitation already exists. Use an authorised staff account.")
		}
	} else {
		var id string
		// Lock the authority record so permission withdrawal cannot race invitation creation.
		err = tx.QueryRowContext(ctx, `SELECT u.id FROM accounts.staff_sessions s JOIN accounts.staff_users u ON u.id=s.staff_id WHERE s.digest=$1 AND s.expires_at>$2 AND u.enabled AND u.can_invite AND u.email_verified_at IS NOT NULL FOR SHARE OF u,s`, s.digest("staff-session:"+token), s.now()).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return StaffInvitation{}, fail(403, "staff_invite_forbidden", "An authorised staff administrator must send this invitation.")
		}
		if err != nil {
			return StaffInvitation{}, err
		}
		actor = id
		if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "staff-inviter:"+id); err != nil {
			return StaffInvitation{}, err
		}
	}
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "email:"+email); err != nil {
		return StaffInvitation{}, err
	}
	var exists bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM accounts.staff_users WHERE email=$1) OR EXISTS(SELECT 1 FROM accounts.staff_invitations WHERE email=$1 AND consumed_at IS NULL AND expires_at>$2)`, email, s.now()).Scan(&exists)
	if err != nil {
		return StaffInvitation{}, err
	}
	if exists {
		return StaffInvitation{}, fail(409, "staff_email_exists", "This email already has a staff account or pending invitation.")
	}
	// Expired invitations can be replaced; their tokens remain unusable.
	if _, err = tx.ExecContext(ctx, "UPDATE accounts.staff_invitations SET consumed_at=$2 WHERE email=$1 AND consumed_at IS NULL", email, s.now()); err != nil {
		return StaffInvitation{}, err
	}
	var count int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM accounts.staff_invitations WHERE invited_by IS NOT DISTINCT FROM $1::text AND created_at>$2::timestamptz-interval '1 hour'", actor, s.now()).Scan(&count); err != nil {
		return StaffInvitation{}, err
	}
	if count >= 30 {
		return StaffInvitation{}, fail(429, "rate_limited", "Too many staff invitations. Please try again later.")
	}
	id, secret := randomID(), randomID()
	created := s.now()
	expiry := created.Add(48 * time.Hour)
	_, err = tx.ExecContext(ctx, `INSERT INTO accounts.staff_invitations(id,email,digest,can_invite,invited_by,created_at,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, id, email, s.digest("staff-invite:"+secret), canInvite, actor, created, expiry)
	if err != nil {
		return StaffInvitation{}, err
	}
	err = s.staffMail(ctx, tx, email, "invitation", id, "You have been invited to Wolly Back Office. Set up your staff account using this link:\n"+s.staffOrigin+"/accept-invitation#token="+secret+"\nThis invitation expires in 48 hours. If this was unexpected, ignore this email.", created, expiry)
	if err != nil {
		return StaffInvitation{}, err
	}
	if err = s.staffAudit(ctx, tx, actor, "staff.invited", id); err != nil {
		return StaffInvitation{}, err
	}
	if err = tx.Commit(); err != nil {
		return StaffInvitation{}, err
	}
	return StaffInvitation{id, email, expiry}, nil
}

var invalidInvitation = &Fault{422, "invalid_invitation", "This invitation is invalid, expired or has already been accepted. Ask an administrator for a new invitation."}

func (s *Service) InspectStaffInvitation(ctx context.Context, token string) (StaffInvitation, error) {
	var i StaffInvitation
	err := s.db.QueryRowContext(ctx, `SELECT id,email,expires_at FROM accounts.staff_invitations WHERE digest=$1 AND consumed_at IS NULL AND expires_at>$2`, s.digest("staff-invite:"+token), s.now()).Scan(&i.ID, &i.Email, &i.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return i, invalidInvitation
	}
	return i, err
}
func (s *Service) AcceptStaffInvitation(ctx context.Context, input StaffSetup) error {
	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)
	if input.FirstName == "" || input.LastName == "" || len(input.FirstName) > 200 || len(input.LastName) > 200 {
		return fail(422, "invalid_name", "First and last name are required (maximum 200 bytes each).")
	}
	input.PhoneCountryCode = strings.TrimSpace(input.PhoneCountryCode)
	input.PhoneNumber = strings.TrimSpace(input.PhoneNumber)
	if !regexp.MustCompile(`^\+[1-9][0-9]{0,2}$`).MatchString(input.PhoneCountryCode) || !regexp.MustCompile(`^[0-9]{4,14}$`).MatchString(input.PhoneNumber) || len(input.PhoneCountryCode)+len(input.PhoneNumber) > 16 {
		return fail(422, "invalid_phone", "Enter a calling code such as +233 and the national phone number, using at most 15 digits in total.")
	}
	invite, err := s.InspectStaffInvitation(ctx, input.Token)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "email:"+invite.Email); err != nil {
		return err
	}
	var canInvite bool
	err = tx.QueryRowContext(ctx, "SELECT can_invite FROM accounts.staff_invitations WHERE id=$1 AND consumed_at IS NULL AND expires_at>$2 FOR UPDATE", invite.ID, s.now()).Scan(&canInvite)
	if errors.Is(err, sql.ErrNoRows) {
		return invalidInvitation
	}
	if err != nil {
		return err
	}
	id := randomID()
	_, err = tx.ExecContext(ctx, `INSERT INTO accounts.staff_users(id,email,first_name,last_name,phone_country_code,phone_number,can_invite,created_at,email_verified_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$8)`, id, invite.Email, input.FirstName, input.LastName, input.PhoneCountryCode, input.PhoneNumber, canInvite, s.now())
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE accounts.staff_invitations SET consumed_at=$2 WHERE id=$1", invite.ID, s.now()); err != nil {
		return err
	}
	if err = s.staffAudit(ctx, tx, id, "staff.invitation_accepted", invite.ID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) dispatchStaff(ctx context.Context) error {
	var id, email string
	var encrypted []byte
	err := s.db.QueryRowContext(ctx, `UPDATE accounts.staff_email_outbox SET lease_until=now()+interval '60 seconds',attempts=attempts+1 WHERE id=(SELECT o.id FROM accounts.staff_email_outbox o WHERE NOT o.delivered AND o.expires_at>now() AND o.attempts<5 AND (o.lease_until IS NULL OR o.lease_until<now()) AND (
 (o.kind='invitation' AND EXISTS(SELECT 1 FROM accounts.staff_invitations i WHERE i.id=o.source_id AND i.consumed_at IS NULL AND i.expires_at>now())) OR
 (o.kind='otp' AND EXISTS(SELECT 1 FROM accounts.staff_challenges c WHERE c.id=o.source_id AND NOT c.consumed AND c.expires_at>now()))
 ) ORDER BY o.created_at FOR UPDATE OF o SKIP LOCKED LIMIT 1) RETURNING id,email,encrypted_body`).Scan(&id, &email, &encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	body, err := s.decrypt(encrypted)
	if err != nil {
		return err
	}
	if err = s.sender.Send(ctx, id, email, body); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE accounts.staff_email_outbox SET delivered=true,encrypted_body='' WHERE id=$1", id)
	return err
}
