package accounts

import "context"

// DistributionEnabled exposes account eligibility without leaking accounts storage to publishing.
func (s *Service) DistributionEnabled(ctx context.Context, id string) (bool, error) {
	var ok bool
	e := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM accounts.personal_accounts WHERE id=$1 AND enabled AND creator_enabled)`, id).Scan(&ok)
	return ok, e
}
