package permission

import (
	"context"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrBadCredentials = errors.New("permission: bad credentials")
	ErrSetupClosed    = errors.New("permission: setup already completed")
)

type Service struct {
	repo   Repository
	secret string
	ttl    time.Duration
	now    func() time.Time
}

func NewService(repo Repository, secret string) *Service {
	return &Service{repo: repo, secret: secret, ttl: 24 * time.Hour, now: time.Now}
}

// Login verifies the password and returns a signed JWT.
func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.repo.GetUserByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		return "", ErrBadCredentials
	}
	if err != nil {
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return "", ErrBadCredentials
	}
	return IssueToken(s.secret, u.ID, u.RoleName, s.ttl, s.now())
}

// ResolveActor turns a bearer token into an Actor, loading fresh role rules.
func (s *Service) ResolveActor(ctx context.Context, token string) (*Actor, error) {
	userID, roleName, err := ParseToken(s.secret, token)
	if err != nil {
		return nil, err
	}
	a := &Actor{UserID: userID, Role: roleName, Admin: roleName == AdminRole}
	if !a.Admin && roleName != "" {
		role, err := s.repo.GetRoleByName(ctx, roleName)
		if err == nil {
			a.Rules = role.Rules
		} else if !errors.Is(err, ErrNotFound) {
			return nil, err
		}
	}
	return a, nil
}

func (s *Service) ListRoles(ctx context.Context) ([]Role, error) { return s.repo.ListRoles(ctx) }

func (s *Service) CreateRole(ctx context.Context, r *Role) error { return s.repo.CreateRole(ctx, r) }

func (s *Service) UpdateRoleRules(ctx context.Context, name string, rules Rules) error {
	return s.repo.UpdateRoleRules(ctx, name, rules)
}

// CreateUser hashes the password and creates the user with the named role.
func (s *Service) CreateUser(ctx context.Context, email, password, roleName string) (*User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &User{Email: email, PasswordHash: string(hash)}
	if err := s.repo.CreateUser(ctx, u, roleName); err != nil {
		return nil, err
	}
	return u, nil
}

// NeedsSetup reports whether no user exists yet — i.e. the first-run register
// screen should be shown instead of login.
func (s *Service) NeedsSetup(ctx context.Context) (bool, error) {
	n, err := s.repo.CountUsers(ctx)
	if err != nil {
		return false, err
	}
	return n == 0, nil
}

// Bootstrap creates the first super admin, but only while no user exists, and
// returns a session token so the UI can log in immediately. Once any user
// exists it fails with ErrSetupClosed (public registration is never open).
func (s *Service) Bootstrap(ctx context.Context, email, password string) (string, error) {
	n, err := s.repo.CountUsers(ctx)
	if err != nil {
		return "", err
	}
	if n > 0 {
		return "", ErrSetupClosed
	}
	if err := s.SeedAdmin(ctx, email, password); err != nil {
		return "", err
	}
	// ponytail: tiny TOCTOU window if two first-registers race; fine for a
	// one-time bootstrap. Add an advisory lock if it ever matters.
	return s.Login(ctx, email, password)
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) { return s.repo.ListUsers(ctx) }

func (s *Service) UpdateUserRole(ctx context.Context, id, roleName string) error {
	return s.repo.UpdateUserRole(ctx, id, roleName)
}

// ResetPassword hashes and sets a new password for a user.
func (s *Service) ResetPassword(ctx context.Context, id, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.UpdateUserPassword(ctx, id, string(hash))
}

func (s *Service) DeleteUser(ctx context.Context, id string) error {
	return s.repo.DeleteUser(ctx, id)
}

// SeedAdmin ensures an admin role and one admin user exist (idempotent-ish:
// ignores "already exists").
func (s *Service) SeedAdmin(ctx context.Context, email, password string) error {
	if err := s.repo.CreateRole(ctx, &Role{Name: AdminRole}); err != nil && !errors.Is(err, ErrConflict) {
		return err
	}
	if _, err := s.CreateUser(ctx, email, password, AdminRole); err != nil && !errors.Is(err, ErrConflict) {
		return err
	}
	return nil
}
