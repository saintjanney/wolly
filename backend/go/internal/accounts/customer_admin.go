package accounts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
)

type CustomerSummary struct {
	ID             string    `json:"id"`
	FirstName      string    `json:"firstName"`
	LastName       string    `json:"lastName"`
	Email          string    `json:"email"`
	Enabled        bool      `json:"enabled"`
	CreatorEnabled bool      `json:"creatorEnabled"`
	JoinedAt       time.Time `json:"joinedAt"`
	Version        int64     `json:"version"`
}
type CustomerDetails struct {
	Account
	Enabled     bool      `json:"enabled"`
	ProfileName string    `json:"profileName"`
	JoinedAt    time.Time `json:"joinedAt"`
	Version     int64     `json:"version"`
}
type CustomerPage struct {
	Users      []CustomerSummary
	NextCursor string
}

var customerIDPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// Only customer identity tables are queried, never staff principals or invitations.
func (s *Service) ListCustomers(ctx context.Context, token, search, cursor string, limit int) (CustomerPage, error) {
	if _, err := s.CurrentStaff(ctx, token); err != nil {
		return CustomerPage{}, err
	}
	search = strings.TrimSpace(search)
	if len(search) > 200 || (cursor != "" && !customerIDPattern.MatchString(cursor)) || limit < 1 || limit > 100 {
		return CustomerPage{}, fail(422, "invalid_query", "Use a search of at most 200 bytes, a valid cursor and a page size from 1 to 100.")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT u.id,u.first_name,u.last_name,u.email,a.enabled,a.creator_enabled,u.verified_at,a.management_version FROM accounts.users u JOIN accounts.personal_accounts a ON a.user_id=u.id WHERE ($2='' OR u.id>$2) AND strpos(lower(u.email||' '||u.first_name||' '||u.last_name),lower($1))>0 ORDER BY u.id LIMIT $3`, search, cursor, limit+1)
	if err != nil {
		return CustomerPage{}, err
	}
	defer rows.Close()
	result := CustomerPage{Users: []CustomerSummary{}}
	for rows.Next() {
		var u CustomerSummary
		if err = rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Enabled, &u.CreatorEnabled, &u.JoinedAt, &u.Version); err != nil {
			return CustomerPage{}, err
		}
		result.Users = append(result.Users, u)
	}
	if err = rows.Err(); err != nil {
		return CustomerPage{}, err
	}
	if len(result.Users) > limit {
		result.Users = result.Users[:limit]
		result.NextCursor = result.Users[len(result.Users)-1].ID
	}
	return result, nil
}
func (s *Service) customerDetails(ctx context.Context, query interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, id string) (CustomerDetails, error) {
	var u CustomerDetails
	err := query.QueryRowContext(ctx, `SELECT u.id,u.first_name,u.last_name,to_char(u.date_of_birth,'YYYY-MM-DD'),u.email,u.phone_number,u.phone_country,a.id,p.id,a.creator_enabled,a.enabled,p.display_name,u.verified_at,a.management_version FROM accounts.users u JOIN accounts.personal_accounts a ON a.user_id=u.id JOIN accounts.reader_profiles p ON p.account_id=a.id WHERE u.id=$1`, id).Scan(&u.ID, &u.FirstName, &u.LastName, &u.DateOfBirth, &u.Email, &u.PhoneNumber, &u.PhoneCountry, &u.AccountID, &u.ReaderProfileID, &u.CreatorEnabled, &u.Enabled, &u.ProfileName, &u.JoinedAt, &u.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return u, fail(404, "user_not_found", "This customer account could not be found.")
	}
	u.EmailVerified = err == nil
	return u, err
}
func (s *Service) CustomerDetails(ctx context.Context, token, id string) (CustomerDetails, error) {
	if _, err := s.CurrentStaff(ctx, token); err != nil {
		return CustomerDetails{}, err
	}
	return s.customerDetails(ctx, s.db, id)
}
func (s *Service) staffActor(ctx context.Context, tx *sql.Tx, token string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT u.id FROM accounts.staff_sessions s JOIN accounts.staff_users u ON u.id=s.staff_id WHERE s.digest=$1 AND s.expires_at>$2 AND u.enabled AND u.email_verified_at IS NOT NULL FOR SHARE OF u,s`, s.digest("staff-session:"+token), s.now()).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fail(401, "unauthenticated", "Sign in with your back-office account.")
	}
	return id, err
}

// Changes use expected versions so a stale browser cannot overwrite another staff member's action.
func (s *Service) SetCustomerState(ctx context.Context, token, id string, enabled bool, expected int64, creator bool, reason string) (CustomerDetails, error) {
	reason = strings.TrimSpace(reason)
	if expected < 1 || len(reason) > 500 {
		return CustomerDetails{}, fail(422, "invalid_request", "Provide the current version and a reason of at most 500 bytes.")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CustomerDetails{}, err
	}
	defer tx.Rollback()
	actor, err := s.staffActor(ctx, tx, token)
	if err != nil {
		return CustomerDetails{}, err
	}
	var email string
	err = tx.QueryRowContext(ctx, "SELECT email FROM accounts.users WHERE id=$1", id).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return CustomerDetails{}, fail(404, "user_not_found", "This customer account could not be found.")
	}
	if err != nil {
		return CustomerDetails{}, err
	}
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "email:"+email); err != nil {
		return CustomerDetails{}, err
	}
	var accountID string
	var beforeEnabled, beforeCreator bool
	var version int64
	err = tx.QueryRowContext(ctx, "SELECT id,enabled,creator_enabled,management_version FROM accounts.personal_accounts WHERE user_id=$1 FOR UPDATE", id).Scan(&accountID, &beforeEnabled, &beforeCreator, &version)
	if err != nil {
		return CustomerDetails{}, err
	}
	if version != expected {
		return CustomerDetails{}, fail(409, "user_state_conflict", "This account changed since you opened it. Reload its details before making another change.")
	}
	changed := (creator && beforeCreator != enabled) || (!creator && beforeEnabled != enabled)
	if changed {
		action := "customer.account_disabled"
		afterEnabled, afterCreator := beforeEnabled, beforeCreator
		if creator {
			afterCreator = enabled
			action = "customer.creator_deactivated"
			if enabled {
				action = "customer.creator_activated"
			}
		} else {
			afterEnabled = enabled
			if enabled {
				action = "customer.account_enabled"
			}
		}
		if _, err = tx.ExecContext(ctx, "UPDATE accounts.personal_accounts SET enabled=$2,creator_enabled=$3,management_version=management_version+1 WHERE id=$1", accountID, afterEnabled, afterCreator); err != nil {
			return CustomerDetails{}, err
		}
		if !creator && !enabled {
			if _, err = tx.ExecContext(ctx, "DELETE FROM accounts.sessions WHERE user_id=$1", id); err != nil {
				return CustomerDetails{}, err
			}
			if _, err = tx.ExecContext(ctx, "UPDATE accounts.challenges SET consumed=true WHERE email=$1 AND NOT consumed", email); err != nil {
				return CustomerDetails{}, err
			}
		}
		details, _ := json.Marshal(map[string]any{"accountId": accountID, "enabledBefore": beforeEnabled, "enabledAfter": afterEnabled, "creatorBefore": beforeCreator, "creatorAfter": afterCreator, "reason": reason})
		if _, err = tx.ExecContext(ctx, "INSERT INTO accounts.staff_audit(id,actor_id,action,subject_id,created_at,details) VALUES($1,$2,$3,$4,$5,$6)", randomID(), actor, action, id, s.now(), string(details)); err != nil {
			return CustomerDetails{}, err
		}
	}
	result, err := s.customerDetails(ctx, tx, id)
	if err != nil {
		return CustomerDetails{}, err
	}
	if err = tx.Commit(); err != nil {
		return CustomerDetails{}, err
	}
	return result, nil
}
