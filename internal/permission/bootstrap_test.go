package permission

import (
	"context"
	"errors"
	"testing"
)

// fakeRepo lets us exercise Bootstrap without a database. Only the methods
// Bootstrap touches do anything; the rest satisfy the interface.
type fakeRepo struct {
	count   int
	created *User
}

func (f *fakeRepo) CountUsers(context.Context) (int, error) { return f.count, nil }
func (f *fakeRepo) CreateUser(_ context.Context, u *User, _ string) error {
	u.ID = "u1"
	f.created = u
	f.count++
	return nil
}
func (f *fakeRepo) GetUserByEmail(context.Context, string) (*User, error) {
	if f.created == nil {
		return nil, ErrNotFound
	}
	return &User{ID: f.created.ID, Email: f.created.Email, PasswordHash: f.created.PasswordHash, RoleName: AdminRole}, nil
}
func (f *fakeRepo) ListUsers(context.Context) ([]User, error)                { return nil, nil }
func (f *fakeRepo) UpdateUserRole(context.Context, string, string) error     { return nil }
func (f *fakeRepo) UpdateUserPassword(context.Context, string, string) error { return nil }
func (f *fakeRepo) DeleteUser(context.Context, string) error                 { return nil }
func (f *fakeRepo) CreateRole(context.Context, *Role) error                  { return nil }
func (f *fakeRepo) GetRoleByName(context.Context, string) (*Role, error)     { return nil, ErrNotFound }
func (f *fakeRepo) ListRoles(context.Context) ([]Role, error)                { return nil, nil }
func (f *fakeRepo) UpdateRoleRules(context.Context, string, Rules) error     { return nil }

func TestBootstrap(t *testing.T) {
	ctx := context.Background()

	// Happy path: empty DB → creates admin and returns a token.
	svc := NewService(&fakeRepo{}, "secret")
	token, err := svc.Bootstrap(ctx, "a@b.co", "pw")
	if err != nil || token == "" {
		t.Fatalf("bootstrap on empty: token=%q err=%v", token, err)
	}

	// Edge: a user already exists → registration is closed.
	svc2 := NewService(&fakeRepo{count: 1}, "secret")
	if _, err := svc2.Bootstrap(ctx, "a@b.co", "pw"); !errors.Is(err, ErrSetupClosed) {
		t.Fatalf("expected ErrSetupClosed, got %v", err)
	}
}
