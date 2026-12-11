package publishing

import (
	"context"
	"database/sql"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
)

type DeleteRequest struct {
	Version            int    `json:"version"`
	ReviewID           string `json:"reviewId"`
	ReviewVersion      int    `json:"reviewVersion"`
	PublicationID      string `json:"publicationId"`
	PublicationVersion int    `json:"publicationVersion"`
	Confirmation       string `json:"confirmation"`
}
type DeleteResult struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}
type ReviewWithdrawal struct {
	Version       int    `json:"version"`
	ReviewID      string `json:"reviewId"`
	ReviewVersion int    `json:"reviewVersion"`
}

func (s *Service) notDeleted(ctx context.Context, id string) error {
	var deleted bool
	e := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM publishing.deleted_titles WHERE title_id=$1)`, id).Scan(&deleted)
	if e == nil && deleted {
		return product.Fail(404, "not_found", "Title not found.")
	}
	return e
}
func (s *Service) Titles(ctx context.Context, owner string) ([]Draft, error) {
	ids := []string{}
	rows, e := s.DB.QueryContext(ctx, `SELECT title_id FROM publishing.deleted_titles WHERE owner_id=$1`, owner)
	if e != nil {
		return nil, e
	}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return nil, e
		}
		ids = append(ids, id)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	return s.Catalog.List(ctx, owner, ids...)
}

// Delete retires creator access and current publications atomically. Immutable
// submitted metadata, rights evidence, assets and reader history remain auditable.
func (s *Service) Delete(ctx context.Context, id, owner string, in DeleteRequest) (DeleteResult, error) {
	result := DeleteResult{ID: id, Deleted: true}
	unlock, e := s.lock(ctx, id)
	if e != nil {
		return result, e
	}
	defer unlock()
	d, e := s.Catalog.Get(ctx, id, owner)
	if e != nil {
		return result, e
	}
	if in.Confirmation != "DELETE" {
		return result, product.Fail(422, "confirmation_required", "Type DELETE to confirm removing this title.")
	}
	var priorVersion int
	e = s.DB.QueryRowContext(ctx, `SELECT metadata_version FROM publishing.deleted_titles WHERE title_id=$1 AND owner_id=$2`, id, owner).Scan(&priorVersion)
	if e == nil {
		if in.Version != priorVersion {
			return result, product.Fail(409, "stale_version", "This title has already been deleted.")
		}
		return result, nil
	}
	if e != sql.ErrNoRows {
		return result, e
	}
	if d.Version != in.Version {
		return result, product.Fail(409, "stale_version", "The title changed. Reload the deletion details before confirming.")
	}
	v, e := s.View(ctx, id, owner)
	if e != nil {
		return result, e
	}
	reviewID, reviewVersion, pubID, pubVersion := "", 0, "", 0
	if v.Review != nil {
		reviewID = v.Review.ID
		reviewVersion = v.Review.Version
	}
	if v.Publication != nil {
		pubID = v.Publication.ID
		pubVersion = v.Publication.Version
	}
	if reviewID != in.ReviewID || reviewVersion != in.ReviewVersion || pubID != in.PublicationID || pubVersion != in.PublicationVersion {
		return result, product.Fail(409, "stale_version", "Review or publication status changed. Reload the deletion details before confirming.")
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return result, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `INSERT INTO publishing.deleted_titles(title_id,owner_id,metadata_version,review_id,publication_id) VALUES($1,$2,$3,$4,$5)`, id, owner, d.Version, reviewID, pubID); e != nil {
		return result, e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE publishing.reviews SET status='withdrawn',reason='Title deleted by the creator before review completed.',reviewer_id=NULL,decided_at=now(),version=version+1 WHERE title_id=$1 AND status='pending'`, id); e != nil {
		return result, e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE publishing.publications SET state='withdrawn',version=version+1 WHERE title_id=$1 AND state IN('published','suspended')`, id); e != nil {
		return result, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO publishing.audit(id,actor_id,actor_type,action,target_id,reason) VALUES($1,$2,'creator','delete_title',$3,'Title deleted by creator; current publications withdrawn and pending reviews cancelled.')`, product.ID(), owner, id); e != nil {
		return result, e
	}
	return result, tx.Commit()
}
func (s *Service) WithdrawReview(ctx context.Context, id, owner string, in ReviewWithdrawal) (TitleView, error) {
	unlock, e := s.lock(ctx, id)
	if e != nil {
		return TitleView{}, e
	}
	defer unlock()
	v, e := s.View(ctx, id, owner)
	if e != nil {
		return v, e
	}
	if v.Draft.Version != in.Version || v.Review == nil || v.Review.ID != in.ReviewID || v.Review.Version != in.ReviewVersion || v.Review.Status != "pending" {
		return v, product.Fail(409, "stale_version", "The submission changed. Reload the title before withdrawing it.")
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return v, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `UPDATE publishing.reviews SET status='withdrawn',reason='Creator withdrew the submission to edit the title.',reviewer_id=NULL,decided_at=now(),version=version+1 WHERE id=$1`, in.ReviewID); e != nil {
		return v, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO publishing.audit(id,actor_id,actor_type,action,target_id,reason) VALUES($1,$2,'creator','withdraw_submission',$3,'Creator withdrew the submission to edit the title.')`, product.ID(), owner, in.ReviewID); e != nil {
		return v, e
	}
	if e = tx.Commit(); e != nil {
		return v, e
	}
	return s.View(ctx, id, owner)
}
