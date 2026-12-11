package profiles

import (
	"context"
	"database/sql"
	_ "embed"
	"github.com/saintjanney/wolly/backend/go/internal/platform/product"
	"strings"
)

//go:embed migrations/001_profiles.sql
var schema string

func Migrate(ctx context.Context, db *sql.DB) error {
	return product.Schema(ctx, db, "profiles/001", schema)
}

type Profile struct {
	DisplayName string `json:"displayName"`
	Bio         string `json:"bio"`
	Version     int    `json:"version"`
}
type Service struct{ DB *sql.DB }

func (s Service) Get(ctx context.Context, owner string) (Profile, error) {
	var p Profile
	e := s.DB.QueryRowContext(ctx, `SELECT display_name,bio,version FROM profiles.creators WHERE owner_id=$1`, owner).Scan(&p.DisplayName, &p.Bio, &p.Version)
	if e == sql.ErrNoRows {
		return p, nil
	}
	return p, e
}
func (s Service) Save(ctx context.Context, owner string, p Profile) (Profile, error) {
	p.DisplayName = strings.TrimSpace(p.DisplayName)
	p.Bio = strings.TrimSpace(p.Bio)
	if p.DisplayName == "" || len(p.DisplayName) > 200 || len(p.Bio) > 3000 {
		return p, product.Fail(422, "invalid_profile", "Enter a public creator name (up to 200 bytes) and biography (up to 3000 bytes).")
	}
	var e error
	if p.Version == 0 {
		e = s.DB.QueryRowContext(ctx, `INSERT INTO profiles.creators(owner_id,display_name,bio,version) VALUES($1,$2,$3,1) ON CONFLICT DO NOTHING RETURNING version`, owner, p.DisplayName, p.Bio).Scan(&p.Version)
	} else {
		e = s.DB.QueryRowContext(ctx, `UPDATE profiles.creators SET display_name=$2,bio=$3,version=version+1 WHERE owner_id=$1 AND version=$4 RETURNING version`, owner, p.DisplayName, p.Bio, p.Version).Scan(&p.Version)
	}
	if e == sql.ErrNoRows {
		e = product.Fail(409, "stale_version", "The creator profile changed. Reload it before saving.")
	}
	return p, e
}
