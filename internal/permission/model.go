// Package permission handles auth (JWT) and granular access control enforced at
// the service layer (CLAUDE.md aturan #3). Rules are stored as data (JSONB).
package permission

import "context"

// Action names, matched against a role's per-content-type permissions.
const (
	ActionCreate  = "create"
	ActionRead    = "read"
	ActionUpdate  = "update"
	ActionDelete  = "delete"
	ActionPublish = "publish" // change status only (publish/unpublish), no field edits
)

// AdminRole bypasses all checks. Seeded once via `server seed-admin`.
const AdminRole = "admin"

// FieldPerm overrides read/update for a single field. nil pointer = inherit
// (allowed); explicit false = denied.
type FieldPerm struct {
	Read   *bool `json:"read,omitempty"`
	Update *bool `json:"update,omitempty"`
}

// ActionPerm is a role's permission for one content-type.
type ActionPerm struct {
	Create           bool                 `json:"create"`
	Read             bool                 `json:"read"`
	Update           bool                 `json:"update"`
	Delete           bool                 `json:"delete"`
	Publish          bool                 `json:"publish"` // change status only
	FieldPermissions map[string]FieldPerm `json:"field_permissions,omitempty"`
	// RowFilter values may be "$currentUser". Only the created_by key is honored
	// so far (owner-scoping); arbitrary columns/fields come later.
	RowFilter map[string]string `json:"row_filter,omitempty"`
}

// Rules maps content-type slug → permission.
type Rules map[string]ActionPerm

type Role struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Rules Rules  `json:"rules"`
}

type User struct {
	ID           string
	Email        string
	PasswordHash string
	RoleID       *string
	RoleName     string
}

// Actor is the authenticated caller, resolved from the JWT and stored in context.
type Actor struct {
	UserID string
	Role   string
	Rules  Rules
	Admin  bool
}

type ctxKey struct{}

func WithActor(ctx context.Context, a *Actor) context.Context {
	return context.WithValue(ctx, ctxKey{}, a)
}

// ActorFrom returns the caller, or (nil, false) if the request is unauthenticated.
func ActorFrom(ctx context.Context) (*Actor, bool) {
	a, ok := ctx.Value(ctxKey{}).(*Actor)
	return a, ok && a != nil
}
