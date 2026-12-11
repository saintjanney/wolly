package publishing

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"time"
)

type WorkView struct {
	Title       CoreTitle   `json:"title"`
	Contents    []TitleView `json:"contents"`
	DeleteToken string      `json:"deleteToken"`
}
type ContentRequest struct {
	ContentType string `json:"contentType"`
	Language    string `json:"language"`
	Description string `json:"description"`
}
type WorkDelete struct {
	Token        string `json:"token"`
	Confirmation string `json:"confirmation"`
}

func (s *Service) workVisible(ctx context.Context, id string) error {
	var gone bool
	e := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM publishing.deleted_works WHERE title_id=$1)`, id).Scan(&gone)
	if e == nil && gone {
		return product.Fail(404, "not_found", "Title not found.")
	}
	return e
}
func (s *Service) Works(ctx context.Context, owner string) ([]CoreTitle, error) {
	v, e := s.Catalog.TitleList(ctx, owner)
	r := []CoreTitle{}
	if e != nil {
		return r, e
	}
	for _, t := range v {
		if e = s.workVisible(ctx, t.ID); e == nil {
			r = append(r, t)
		} else if f, ok := e.(*product.Fault); !ok || f.Status != 404 {
			return r, e
		}
	}
	return r, nil
}
func (s *Service) Work(ctx context.Context, id, owner string) (WorkView, error) {
	v := WorkView{Contents: []TitleView{}}
	t, e := s.Catalog.Title(ctx, id, owner)
	if e != nil {
		return v, e
	}
	if e = s.workVisible(ctx, id); e != nil {
		return v, e
	}
	v.Title = t
	ds, e := s.Catalog.Contents(ctx, id, owner)
	if e != nil {
		return v, e
	}
	for _, d := range ds {
		x, e := s.View(ctx, d.ID, owner)
		if e != nil {
			if f, ok := e.(*product.Fault); ok && f.Status == 404 {
				continue
			}
			return v, e
		}
		v.Contents = append(v.Contents, x)
	}
	b, _ := json.Marshal(v)
	v.DeleteToken = fmt.Sprintf("%x", sha256.Sum256(b))
	return v, nil
}

// A parent lock serializes content additions and aggregate edits/deletions. Child
// locks use the same order as Contents and exclude upload, submit and staff races.
func (s *Service) lockWork(ctx context.Context, id, owner string) (func(), error) {
	conn, e := s.DB.Conn(ctx)
	if e != nil {
		return nil, e
	}
	keys := []string{}
	release := func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		for i := len(keys) - 1; i >= 0; i-- {
			_, _ = conn.ExecContext(cleanup, `SELECT pg_advisory_unlock(hashtextextended($1,78121))`, keys[i])
		}
		conn.Close()
	}
	acquire := func(key string) error {
		if _, e := conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtextextended($1,78121))`, key); e != nil {
			return e
		}
		keys = append(keys, key)
		return nil
	}
	if e = acquire("work:" + id); e != nil {
		release()
		return nil, e
	}
	ds, e := s.Catalog.Contents(ctx, id, owner)
	if e != nil {
		release()
		return nil, e
	}
	for _, d := range ds {
		if e = acquire(d.ID); e != nil {
			release()
			return nil, e
		}
	}
	return release, nil
}

func (s *Service) SaveWork(ctx context.Context, owner string, t CoreTitle) (CoreTitle, error) {
	if t.ID == "" {
		return s.Catalog.SaveTitle(ctx, owner, t)
	}
	unlock, e := s.lockWork(ctx, t.ID, owner)
	if e != nil {
		return t, e
	}
	defer unlock()
	v, e := s.Work(ctx, t.ID, owner)
	if e != nil {
		return t, e
	}
	for _, c := range v.Contents {
		if c.Review != nil && c.Review.Status == "pending" {
			return t, product.Fail(409, "under_review", "Withdraw pending content submissions before changing title details.")
		}
	}
	return s.Catalog.SaveTitle(ctx, owner, t)
}
func (s *Service) AddContent(ctx context.Context, id, owner string, in ContentRequest) (TitleView, error) {
	u, e := s.lock(ctx, "work:"+id)
	if e != nil {
		return TitleView{}, e
	}
	defer u()
	if _, e = s.Work(ctx, id, owner); e != nil {
		return TitleView{}, e
	}
	d, e := s.Catalog.AddContent(ctx, id, owner, in.ContentType, in.Language, in.Description)
	if e != nil {
		return TitleView{}, e
	}
	return s.View(ctx, d.ID, owner)
}
func (s *Service) DeleteWork(ctx context.Context, id, owner string, in WorkDelete) (DeleteResult, error) {
	r := DeleteResult{ID: id, Deleted: true}
	u, e := s.lockWork(ctx, id, owner)
	if e != nil {
		return r, e
	}
	defer u()
	v, e := s.Work(ctx, id, owner)
	if e != nil {
		return r, e
	}
	if in.Confirmation != "DELETE" {
		return r, product.Fail(422, "confirmation_required", "Type DELETE to remove this title and all its content.")
	}
	if in.Token != v.DeleteToken {
		return r, product.Fail(409, "stale_version", "This title or its content changed. Reload deletion details.")
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return r, e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `INSERT INTO publishing.deleted_works(title_id,owner_id) VALUES($1,$2)`, id, owner); e != nil {
		return r, e
	}
	for _, c := range v.Contents {
		d := c.Draft
		if _, e = tx.ExecContext(ctx, `INSERT INTO publishing.deleted_titles(title_id,owner_id,metadata_version,review_id,publication_id) VALUES($1,$2,$3,'','') ON CONFLICT DO NOTHING`, d.ID, owner, d.Version); e != nil {
			return r, e
		}
		if _, e = tx.ExecContext(ctx, `UPDATE publishing.reviews SET status='withdrawn',version=version+1,reason='Creator deleted the title.',decided_at=now() WHERE title_id=$1 AND status='pending'`, d.ID); e != nil {
			return r, e
		}
		if _, e = tx.ExecContext(ctx, `UPDATE publishing.publications SET state='withdrawn',version=version+1 WHERE title_id=$1 AND state IN('published','suspended')`, d.ID); e != nil {
			return r, e
		}
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO publishing.audit(id,actor_id,actor_type,action,target_id,reason) VALUES($1,$2,'creator','delete_title',$3,'Creator deleted title and withdrew all content versions.')`, product.ID(), owner, id)
	if e != nil {
		return r, e
	}
	return r, tx.Commit()
}
