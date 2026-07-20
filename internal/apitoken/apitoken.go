// Package apitoken issues long-lived bearer tokens for the authenticated
// Delivery API. Tokens are global read-all: a valid, non-revoked token unlocks
// every content-type whose delivery_access is "authenticated". Only the SHA-256
// hash is persisted; the plaintext is shown once at creation.
package apitoken

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("apitoken: not found")

type Token struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
	RevokedAt  *time.Time `json:"revokedAt,omitempty"`
}

type Repository interface {
	Create(ctx context.Context, name, hash string) (*Token, error)
	List(ctx context.Context) ([]Token, error)
	Revoke(ctx context.Context, id string) error
	ExistsActiveByHash(ctx context.Context, hash string) (bool, error)
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

// Create mints a new token, returning the plaintext ONCE (never stored).
func (s *Service) Create(ctx context.Context, name string) (plaintext string, t *Token, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", nil, err
	}
	plaintext = "mcms_" + hex.EncodeToString(buf)
	t, err = s.repo.Create(ctx, name, hashToken(plaintext))
	if err != nil {
		return "", nil, err
	}
	return plaintext, t, nil
}

func (s *Service) List(ctx context.Context) ([]Token, error) { return s.repo.List(ctx) }

func (s *Service) Revoke(ctx context.Context, id string) error { return s.repo.Revoke(ctx, id) }

// Valid reports whether plaintext maps to a live, non-revoked token.
func (s *Service) Valid(ctx context.Context, plaintext string) (bool, error) {
	if plaintext == "" {
		return false, nil
	}
	return s.repo.ExistsActiveByHash(ctx, hashToken(plaintext))
	// ponytail: last_used_at is not bumped — that's a write on the read path.
	// The column exists; wire an async/throttled update if you need "last seen".
}

// hashToken is SHA-256 (not bcrypt): the token is 256 bits of entropy, so a fast
// hash is safe, and it's checked on every delivery request.
func hashToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

type pgRepo struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) Repository { return &pgRepo{pool: pool} }

func (r *pgRepo) Create(ctx context.Context, name, hash string) (*Token, error) {
	var t Token
	t.Name = name
	err := r.pool.QueryRow(ctx,
		`INSERT INTO api_tokens (name, token_hash) VALUES ($1, $2) RETURNING id, created_at`,
		name, hash,
	).Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert api_token: %w", err)
	}
	return &t, nil
}

func (r *pgRepo) List(ctx context.Context) ([]Token, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, created_at, last_used_at, revoked_at
		 FROM api_tokens ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list api_tokens: %w", err)
	}
	defer rows.Close()
	out := []Token{}
	for rows.Next() {
		var t Token
		if err := rows.Scan(&t.ID, &t.Name, &t.CreatedAt, &t.LastUsedAt, &t.RevokedAt); err != nil {
			return nil, fmt.Errorf("scan api_token: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *pgRepo) Revoke(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE api_tokens SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("revoke api_token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgRepo) ExistsActiveByHash(ctx context.Context, hash string) (bool, error) {
	var one int
	err := r.pool.QueryRow(ctx,
		`SELECT 1 FROM api_tokens WHERE token_hash = $1 AND revoked_at IS NULL`, hash,
	).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lookup api_token: %w", err)
	}
	return true, nil
}
