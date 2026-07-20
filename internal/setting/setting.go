// Package setting stores platform-wide settings (branding) as a single JSONB
// row. Read via the Delivery API (public) so the login screen and API consumers
// can show the platform name/logo; written by admins only.
package setting

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Branding is the settings payload. LogoMediaID references a media id served at
// /api/media/{id}; empty means "use the default mark".
type Branding struct {
	PlatformName string `json:"platformName"`
	LogoMediaID  string `json:"logoMediaId"`
}

type Repository interface {
	Get(ctx context.Context) (Branding, error)
	Update(ctx context.Context, b Branding) error
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Get(ctx context.Context) (Branding, error) { return s.repo.Get(ctx) }

func (s *Service) Update(ctx context.Context, b Branding) error {
	return s.repo.Update(ctx, b)
	// ponytail: no in-memory cache — one indexed singleton row, and delivery is
	// CDN-frontable. Add a cached copy with invalidation here if it turns hot.
}

type pgRepo struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) Repository { return &pgRepo{pool: pool} }

func (r *pgRepo) Get(ctx context.Context) (Branding, error) {
	var data []byte
	if err := r.pool.QueryRow(ctx, `SELECT data FROM settings WHERE id = true`).Scan(&data); err != nil {
		return Branding{}, fmt.Errorf("get settings: %w", err)
	}
	var b Branding
	if len(data) > 0 {
		_ = json.Unmarshal(data, &b)
	}
	return b, nil
}

func (r *pgRepo) Update(ctx context.Context, b Branding) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `UPDATE settings SET data = $1, updated_at = now() WHERE id = true`, data)
	if err != nil {
		return fmt.Errorf("update settings: %w", err)
	}
	return nil
}
