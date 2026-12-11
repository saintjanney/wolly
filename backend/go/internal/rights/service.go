// Package rights records creator assertions, not staff or legal verification.
package rights

import (
	"context"
	"database/sql"
	_ "embed"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
)

//go:embed migrations/001_rights.sql
var schema string

func Migrate(ctx context.Context, db *sql.DB) error {
	return product.Schema(ctx, db, "rights/001", schema)
}

type Service struct{ DB *sql.DB }

func (s Service) Declare(ctx context.Context, owner, delivery, language, sourceHash string, terms ...string) (string, error) {
	version := "free-worldwide-v1"
	if len(terms) > 0 {
		version = terms[0]
	}
	id := product.ID()
	_, e := s.DB.ExecContext(ctx, `INSERT INTO rights.declarations(id,owner_id,delivery_id,language,source_hash,terms_version) VALUES($1,$2,$3,$4,$5,$6)`, id, owner, delivery, language, sourceHash, version)
	return id, e
}
