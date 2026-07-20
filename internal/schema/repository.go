package schema

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("schema: not found")
	ErrConflict = errors.New("schema: already exists")
)

// Repository is the only door to meta-layer storage. Service/handler never
// touch the DB directly (CLAUDE.md aturan #1).
type Repository interface {
	CreateContentType(ctx context.Context, ct *ContentType) error
	GetContentTypeBySlug(ctx context.Context, slug string) (*ContentType, error)
	ListContentTypes(ctx context.Context) ([]ContentType, error)
	UpdateContentType(ctx context.Context, slug string, p ContentTypePatch) error

	CreateField(ctx context.Context, contentTypeID string, f *Field) error
	UpdateField(ctx context.Context, id string, p FieldPatch) error
	DeleteField(ctx context.Context, id string) error
	ReorderFields(ctx context.Context, contentTypeID string, orderedIDs []string) error
}

type pgRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) Repository {
	return &pgRepo{pool: pool}
}

func jsonbArg(raw json.RawMessage) []byte {
	if len(raw) == 0 || string(raw) == "null" {
		return []byte("{}")
	}
	return raw
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *pgRepo) CreateContentType(ctx context.Context, ct *ContentType) error {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO content_types (slug, name, icon, is_single, delivery_access, config)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 RETURNING id, created_at, updated_at`,
		ct.Slug, ct.Name, nullStr(ct.Icon), ct.IsSingle, ct.DeliveryAccess, jsonbArg(ct.Config),
	).Scan(&ct.ID, &ct.CreatedAt, &ct.UpdatedAt)
	if isUniqueViolation(err) {
		return ErrConflict
	}
	if err != nil {
		return fmt.Errorf("insert content_type: %w", err)
	}
	return nil
}

func (r *pgRepo) GetContentTypeBySlug(ctx context.Context, slug string) (*ContentType, error) {
	var ct ContentType
	var icon *string
	var cfg []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, slug, name, icon, is_single, delivery_access, config, created_at, updated_at
		 FROM content_types WHERE slug = $1`, slug,
	).Scan(&ct.ID, &ct.Slug, &ct.Name, &icon, &ct.IsSingle, &ct.DeliveryAccess, &cfg, &ct.CreatedAt, &ct.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get content_type: %w", err)
	}
	if icon != nil {
		ct.Icon = *icon
	}
	ct.Config = cfg

	rows, err := r.pool.Query(ctx,
		`SELECT id, key, label, type, config, validation, sort_order
		 FROM fields WHERE content_type_id = $1 ORDER BY sort_order, key`, ct.ID)
	if err != nil {
		return nil, fmt.Errorf("list fields: %w", err)
	}
	defer rows.Close()
	ct.Fields = []Field{}
	for rows.Next() {
		var f Field
		var fcfg, fval []byte
		if err := rows.Scan(&f.ID, &f.Key, &f.Label, &f.Type, &fcfg, &fval, &f.SortOrder); err != nil {
			return nil, fmt.Errorf("scan field: %w", err)
		}
		f.Config, f.Validation = fcfg, fval
		ct.Fields = append(ct.Fields, f)
	}
	return &ct, rows.Err()
}

func (r *pgRepo) ListContentTypes(ctx context.Context) ([]ContentType, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, slug, name, icon, is_single, delivery_access, created_at, updated_at
		 FROM content_types ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list content_types: %w", err)
	}
	defer rows.Close()
	out := []ContentType{}
	for rows.Next() {
		var ct ContentType
		var icon *string
		if err := rows.Scan(&ct.ID, &ct.Slug, &ct.Name, &icon, &ct.IsSingle, &ct.DeliveryAccess, &ct.CreatedAt, &ct.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan content_type: %w", err)
		}
		if icon != nil {
			ct.Icon = *icon
		}
		out = append(out, ct)
	}
	return out, rows.Err()
}

func (r *pgRepo) UpdateContentType(ctx context.Context, slug string, p ContentTypePatch) error {
	set := []string{"updated_at = now()"}
	args := []any{}
	i := 1
	if p.Name != nil {
		set = append(set, fmt.Sprintf("name = $%d", i))
		args = append(args, *p.Name)
		i++
	}
	if p.Icon != nil {
		set = append(set, fmt.Sprintf("icon = $%d", i))
		args = append(args, nullStr(*p.Icon))
		i++
	}
	if p.IsSingle != nil {
		set = append(set, fmt.Sprintf("is_single = $%d", i))
		args = append(args, *p.IsSingle)
		i++
	}
	if p.DeliveryAccess != nil {
		set = append(set, fmt.Sprintf("delivery_access = $%d", i))
		args = append(args, *p.DeliveryAccess)
		i++
	}
	if len(p.Config) > 0 && string(p.Config) != "null" {
		set = append(set, fmt.Sprintf("config = $%d", i))
		args = append(args, []byte(p.Config))
		i++
	}
	args = append(args, slug)
	q := fmt.Sprintf("UPDATE content_types SET %s WHERE slug = $%d", strings.Join(set, ", "), i)
	tag, err := r.pool.Exec(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("update content_type: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgRepo) CreateField(ctx context.Context, contentTypeID string, f *Field) error {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO fields (content_type_id, key, label, type, config, validation, sort_order)
		 VALUES ($1,$2,$3,$4,$5,$6,
		         COALESCE((SELECT MAX(sort_order)+1 FROM fields WHERE content_type_id=$1), 0))
		 RETURNING id, sort_order`,
		contentTypeID, f.Key, f.Label, string(f.Type), jsonbArg(f.Config), jsonbArg(f.Validation),
	).Scan(&f.ID, &f.SortOrder)
	if isUniqueViolation(err) {
		return ErrConflict
	}
	if err != nil {
		return fmt.Errorf("insert field: %w", err)
	}
	return nil
}

func (r *pgRepo) UpdateField(ctx context.Context, id string, p FieldPatch) error {
	set := []string{}
	args := []any{}
	i := 1
	if p.Label != nil {
		set = append(set, fmt.Sprintf("label = $%d", i))
		args = append(args, *p.Label)
		i++
	}
	if len(p.Config) > 0 && string(p.Config) != "null" {
		set = append(set, fmt.Sprintf("config = $%d", i))
		args = append(args, []byte(p.Config))
		i++
	}
	if len(p.Validation) > 0 && string(p.Validation) != "null" {
		set = append(set, fmt.Sprintf("validation = $%d", i))
		args = append(args, []byte(p.Validation))
		i++
	}
	if len(set) == 0 {
		return nil // nothing to update
	}
	args = append(args, id)
	q := fmt.Sprintf("UPDATE fields SET %s WHERE id = $%d", strings.Join(set, ", "), i)
	tag, err := r.pool.Exec(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("update field: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgRepo) DeleteField(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM fields WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete field: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgRepo) ReorderFields(ctx context.Context, contentTypeID string, orderedIDs []string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		for pos, id := range orderedIDs {
			_, err := tx.Exec(ctx,
				`UPDATE fields SET sort_order = $1 WHERE id = $2 AND content_type_id = $3`,
				pos, id, contentTypeID)
			if err != nil {
				return fmt.Errorf("reorder field %s: %w", id, err)
			}
		}
		return nil
	})
}

func nullStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
