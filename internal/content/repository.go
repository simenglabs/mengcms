package content

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository is the only door to content storage (aturan #1). Every method is
// scoped by content_type_id — no query ever scans entries unfiltered (aturan #4).
type Repository interface {
	Create(ctx context.Context, e *Entry) error
	GetByID(ctx context.Context, contentTypeID, id string) (*Entry, error)
	GetBySlug(ctx context.Context, contentTypeID, slug string) (*Entry, error)
	List(ctx context.Context, contentTypeID string, q Query) ([]Entry, int, error)
	Update(ctx context.Context, contentTypeID, id string, e *Entry) error
	Delete(ctx context.Context, contentTypeID, id string) error

	// Batch reads for delivery populate (no N+1).
	ListByIDs(ctx context.Context, ids []string) ([]Entry, error)
	RelationsForEntries(ctx context.Context, fromIDs []string) (map[string]map[string][]string, error)

	// Versioning (Fase 6).
	ListVersions(ctx context.Context, entryID string) ([]Version, error)
	GetVersion(ctx context.Context, entryID, versionID string) (*Version, error)
}

// filterColumns are the only system columns allowed in a Filter.Column (defense
// against a caller passing an arbitrary identifier).
var filterColumns = map[string]bool{"status": true, "slug": true, "created_by": true}

// sortColumns are the only system columns allowed for ORDER BY.
var sortColumns = map[string]bool{
	"created_at": true, "updated_at": true, "published_at": true, "status": true, "slug": true,
}

var identRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type pgRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) Repository {
	return &pgRepo{pool: pool}
}

// decodeJSONB unmarshals a JSONB column into a map, keeping numbers as
// json.Number (aturan #6: no float64 precision loss).
func decodeJSONB(b []byte) (map[string]any, error) {
	m := map[string]any{}
	if len(b) == 0 {
		return m, nil
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	return m, nil
}

func isFKViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

func (r *pgRepo) Create(ctx context.Context, e *Entry) error {
	dataB, err := json.Marshal(e.Data)
	if err != nil {
		return fmt.Errorf("marshal data: %w", err)
	}
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO entries (content_type_id, status, data, created_by, published_at)
			 VALUES ($1,$2,$3,$4,$5)
			 RETURNING id, created_at, updated_at`,
			e.ContentTypeID, e.Status, dataB, e.CreatedBy, e.PublishedAt,
		).Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return fmt.Errorf("insert entry: %w", err)
		}
		return insertRelations(ctx, tx, e.ID, e.Relations)
	})
	if isFKViolation(err) {
		return ErrInvalidRelation
	}
	return err
}

func (r *pgRepo) GetByID(ctx context.Context, contentTypeID, id string) (*Entry, error) {
	var e Entry
	var dataB []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, status, data, created_by, created_at, updated_at, published_at
		 FROM entries WHERE id = $1 AND content_type_id = $2`, id, contentTypeID,
	).Scan(&e.ID, &e.Status, &dataB, &e.CreatedBy, &e.CreatedAt, &e.UpdatedAt, &e.PublishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get entry: %w", err)
	}
	if e.Data, err = decodeJSONB(dataB); err != nil {
		return nil, err
	}
	e.ContentTypeID = contentTypeID

	rels, err := loadRelations(ctx, r.pool, id)
	if err != nil {
		return nil, err
	}
	e.Relations = rels
	return &e, nil
}

func (r *pgRepo) List(ctx context.Context, contentTypeID string, q Query) ([]Entry, int, error) {
	conds := []string{"content_type_id = $1"}
	args := []any{contentTypeID}
	add := func(cond string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	if q.Status != "" {
		add("status = $%d", q.Status)
	}
	for _, f := range q.Filters {
		switch {
		case f.Column != "" && filterColumns[f.Column]:
			add(f.Column+" = $%d", f.Value)
		case f.JSONKey != "":
			b, err := json.Marshal(map[string]any{f.JSONKey: f.Value})
			if err != nil {
				return nil, 0, fmt.Errorf("marshal filter: %w", err)
			}
			add("data @> $%d::jsonb", b)
		}
	}
	where := strings.Join(conds, " AND ")

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM entries WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count entries: %w", err)
	}

	dir := "ASC"
	if q.SortDesc {
		dir = "DESC"
	}
	orderBy := "created_at DESC"
	switch {
	case q.SortColumn != "" && sortColumns[q.SortColumn]:
		orderBy = q.SortColumn + " " + dir
	case q.SortJSONKey != "" && identRe.MatchString(q.SortJSONKey):
		orderBy = "data->>'" + q.SortJSONKey + "' " + dir
	}

	args = append(args, q.PageSize, (q.Page-1)*q.PageSize)
	rows, err := r.pool.Query(ctx,
		fmt.Sprintf(`SELECT id, status, data, created_by, created_at, updated_at, published_at
		 FROM entries WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d`,
			where, orderBy, len(args)-1, len(args)),
		args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()

	out, err := scanEntries(rows, contentTypeID)
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r *pgRepo) GetBySlug(ctx context.Context, contentTypeID, slug string) (*Entry, error) {
	var e Entry
	var dataB []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, status, data, created_by, created_at, updated_at, published_at
		 FROM entries WHERE content_type_id = $1 AND slug = $2`, contentTypeID, slug,
	).Scan(&e.ID, &e.Status, &dataB, &e.CreatedBy, &e.CreatedAt, &e.UpdatedAt, &e.PublishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get entry by slug: %w", err)
	}
	if e.Data, err = decodeJSONB(dataB); err != nil {
		return nil, err
	}
	e.ContentTypeID = contentTypeID

	rels, err := loadRelations(ctx, r.pool, e.ID)
	if err != nil {
		return nil, err
	}
	e.Relations = rels
	return &e, nil
}

// ListByIDs fetches entries by id regardless of content type (populate targets).
func (r *pgRepo) ListByIDs(ctx context.Context, ids []string) ([]Entry, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, status, data, created_by, created_at, updated_at, published_at
		 FROM entries WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, fmt.Errorf("list by ids: %w", err)
	}
	defer rows.Close()
	return scanEntries(rows, "")
}

// RelationsForEntries loads relations for many source entries in one query.
func (r *pgRepo) RelationsForEntries(ctx context.Context, fromIDs []string) (map[string]map[string][]string, error) {
	out := map[string]map[string][]string{}
	if len(fromIDs) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT from_entry_id, field_key, to_entry_id FROM entry_relations
		 WHERE from_entry_id = ANY($1) ORDER BY field_key, sort_order`, fromIDs)
	if err != nil {
		return nil, fmt.Errorf("batch relations: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var from, key, to string
		if err := rows.Scan(&from, &key, &to); err != nil {
			return nil, err
		}
		if out[from] == nil {
			out[from] = map[string][]string{}
		}
		out[from][key] = append(out[from][key], to)
	}
	return out, rows.Err()
}

func (r *pgRepo) ListVersions(ctx context.Context, entryID string) ([]Version, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, data, status, created_by, created_at FROM entry_versions
		 WHERE entry_id = $1 ORDER BY created_at DESC`, entryID)
	if err != nil {
		return nil, fmt.Errorf("list versions: %w", err)
	}
	defer rows.Close()
	out := []Version{}
	for rows.Next() {
		var v Version
		var dataB []byte
		if err := rows.Scan(&v.ID, &dataB, &v.Status, &v.CreatedBy, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan version: %w", err)
		}
		if v.Data, err = decodeJSONB(dataB); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *pgRepo) GetVersion(ctx context.Context, entryID, versionID string) (*Version, error) {
	var v Version
	var dataB []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, data, status, created_by, created_at FROM entry_versions
		 WHERE id = $1 AND entry_id = $2`, versionID, entryID,
	).Scan(&v.ID, &dataB, &v.Status, &v.CreatedBy, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get version: %w", err)
	}
	if v.Data, err = decodeJSONB(dataB); err != nil {
		return nil, err
	}
	return &v, nil
}

func scanEntries(rows pgx.Rows, contentTypeID string) ([]Entry, error) {
	out := []Entry{}
	for rows.Next() {
		var e Entry
		var dataB []byte
		if err := rows.Scan(&e.ID, &e.Status, &dataB, &e.CreatedBy, &e.CreatedAt, &e.UpdatedAt, &e.PublishedAt); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		data, err := decodeJSONB(dataB)
		if err != nil {
			return nil, err
		}
		e.Data = data
		e.ContentTypeID = contentTypeID
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *pgRepo) Update(ctx context.Context, contentTypeID, id string, e *Entry) error {
	dataB, err := json.Marshal(e.Data)
	if err != nil {
		return fmt.Errorf("marshal data: %w", err)
	}
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Snapshot the current row into entry_versions before overwriting (2.6).
		var curData []byte
		var curStatus string
		err := tx.QueryRow(ctx,
			`SELECT data, status FROM entries WHERE id = $1 AND content_type_id = $2 FOR UPDATE`,
			id, contentTypeID).Scan(&curData, &curStatus)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock entry: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO entry_versions (entry_id, data, status, created_by)
			 VALUES ($1,$2,$3,$4)`, id, curData, curStatus, e.CreatedBy); err != nil {
			return fmt.Errorf("snapshot version: %w", err)
		}

		if err := tx.QueryRow(ctx,
			`UPDATE entries SET data = $1, status = $2, published_at = $3, updated_at = now()
			 WHERE id = $4 RETURNING created_at, updated_at`,
			dataB, e.Status, e.PublishedAt, id).Scan(&e.CreatedAt, &e.UpdatedAt); err != nil {
			return fmt.Errorf("update entry: %w", err)
		}

		// Replace this entry's relations wholesale with the merged set.
		if _, err := tx.Exec(ctx, `DELETE FROM entry_relations WHERE from_entry_id = $1`, id); err != nil {
			return fmt.Errorf("clear relations: %w", err)
		}
		return insertRelations(ctx, tx, id, e.Relations)
	})
	if isFKViolation(err) {
		return ErrInvalidRelation
	}
	if err != nil {
		return err
	}
	e.ID = id
	e.ContentTypeID = contentTypeID
	return nil
}

func (r *pgRepo) Delete(ctx context.Context, contentTypeID, id string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM entries WHERE id = $1 AND content_type_id = $2`, id, contentTypeID)
	if err != nil {
		return fmt.Errorf("delete entry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// insertRelations writes junction rows. tx is a pgx.Tx or pool — both satisfy this.
func insertRelations(ctx context.Context, tx interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}, fromID string, rels map[string][]string) error {
	for fieldKey, ids := range rels {
		for pos, toID := range ids {
			if _, err := tx.Exec(ctx,
				`INSERT INTO entry_relations (from_entry_id, to_entry_id, field_key, sort_order)
				 VALUES ($1,$2,$3,$4)`, fromID, toID, fieldKey, pos); err != nil {
				return fmt.Errorf("insert relation: %w", err)
			}
		}
	}
	return nil
}

func loadRelations(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, fromID string) (map[string][]string, error) {
	rows, err := q.Query(ctx,
		`SELECT field_key, to_entry_id FROM entry_relations
		 WHERE from_entry_id = $1 ORDER BY field_key, sort_order`, fromID)
	if err != nil {
		return nil, fmt.Errorf("load relations: %w", err)
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var key, to string
		if err := rows.Scan(&key, &to); err != nil {
			return nil, err
		}
		out[key] = append(out[key], to)
	}
	if len(out) == 0 {
		return nil, rows.Err()
	}
	return out, rows.Err()
}
