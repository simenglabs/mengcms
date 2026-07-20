package permission

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("permission: not found")
	ErrConflict = errors.New("permission: already exists")
)

type Repository interface {
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	CreateUser(ctx context.Context, u *User, roleName string) error
	CountUsers(ctx context.Context) (int, error)
	ListUsers(ctx context.Context) ([]User, error)
	UpdateUserRole(ctx context.Context, id, roleName string) error
	UpdateUserPassword(ctx context.Context, id, hash string) error
	DeleteUser(ctx context.Context, id string) error

	GetRoleByName(ctx context.Context, name string) (*Role, error)
	ListRoles(ctx context.Context) ([]Role, error)
	CreateRole(ctx context.Context, r *Role) error
	UpdateRoleRules(ctx context.Context, name string, rules Rules) error
}

type pgRepo struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) Repository { return &pgRepo{pool: pool} }

func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

func (r *pgRepo) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := r.pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.password_hash, u.role_id, COALESCE(r.name, '')
		 FROM users u LEFT JOIN roles r ON r.id = u.role_id WHERE u.email = $1`, email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.RoleID, &u.RoleName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}

func (r *pgRepo) CountUsers(ctx context.Context) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return n, nil
}

func (r *pgRepo) CreateUser(ctx context.Context, u *User, roleName string) error {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role_id)
		 VALUES ($1, $2, (SELECT id FROM roles WHERE name = $3))
		 RETURNING id`, u.Email, u.PasswordHash, roleName,
	).Scan(&u.ID)
	if isUnique(err) {
		return ErrConflict
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *pgRepo) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT u.id, u.email, COALESCE(r.name, '')
		 FROM users u LEFT JOIN roles r ON r.id = u.role_id
		 ORDER BY u.email`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Email, &u.RoleName); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *pgRepo) UpdateUserRole(ctx context.Context, id, roleName string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE users SET role_id = (SELECT id FROM roles WHERE name = $1) WHERE id = $2`,
		roleName, id)
	if err != nil {
		return fmt.Errorf("update user role: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgRepo) UpdateUserPassword(ctx context.Context, id, hash string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, hash, id)
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgRepo) DeleteUser(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanRole(row pgx.Row) (*Role, error) {
	var role Role
	var rulesB []byte
	if err := row.Scan(&role.ID, &role.Name, &rulesB); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(rulesB, &role.Rules); err != nil {
		return nil, fmt.Errorf("decode rules: %w", err)
	}
	return &role, nil
}

func (r *pgRepo) GetRoleByName(ctx context.Context, name string) (*Role, error) {
	role, err := scanRole(r.pool.QueryRow(ctx,
		`SELECT id, name, rules FROM roles WHERE name = $1`, name))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get role: %w", err)
	}
	return role, nil
}

func (r *pgRepo) ListRoles(ctx context.Context) ([]Role, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, rules FROM roles ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()
	out := []Role{}
	for rows.Next() {
		role, err := scanRole(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *role)
	}
	return out, rows.Err()
}

func (r *pgRepo) CreateRole(ctx context.Context, role *Role) error {
	rulesB, err := json.Marshal(role.Rules)
	if err != nil {
		return fmt.Errorf("encode rules: %w", err)
	}
	if len(role.Rules) == 0 {
		rulesB = []byte("{}")
	}
	err = r.pool.QueryRow(ctx,
		`INSERT INTO roles (name, rules) VALUES ($1, $2) RETURNING id`, role.Name, rulesB,
	).Scan(&role.ID)
	if isUnique(err) {
		return ErrConflict
	}
	if err != nil {
		return fmt.Errorf("create role: %w", err)
	}
	return nil
}

func (r *pgRepo) UpdateRoleRules(ctx context.Context, name string, rules Rules) error {
	rulesB, err := json.Marshal(rules)
	if err != nil {
		return fmt.Errorf("encode rules: %w", err)
	}
	tag, err := r.pool.Exec(ctx, `UPDATE roles SET rules = $1 WHERE name = $2`, rulesB, name)
	if err != nil {
		return fmt.Errorf("update role: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
