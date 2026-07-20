package content

import (
	"errors"
	"time"

	"github.com/aegis/gocms/internal/platform/httpx"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
)

// Entry is one content record. Scalar field values live in Data (→ JSONB);
// relation field values live in Relations (→ entry_relations junction, aturan #2).
type Entry struct {
	ID            string              `json:"id"`
	ContentTypeID string              `json:"-"`
	Status        string              `json:"status"`
	Data          map[string]any      `json:"data"`
	Relations     map[string][]string `json:"relations,omitempty"`
	CreatedBy     *string             `json:"createdBy,omitempty"`
	CreatedAt     time.Time           `json:"createdAt"`
	UpdatedAt     time.Time           `json:"updatedAt"`
	PublishedAt   *time.Time          `json:"publishedAt,omitempty"`
}

// Version is a past snapshot of an entry (recorded on every update since Fase 2).
// Relations are not snapshotted — revert restores scalar data + status only.
type Version struct {
	ID        string         `json:"id"`
	Data      map[string]any `json:"data"`
	Status    string         `json:"status"`
	CreatedBy *string        `json:"createdBy,omitempty"`
	CreatedAt time.Time      `json:"createdAt"`
}

// Query filters a List. content_type_id is always applied by the repository and
// is not part of this struct.
type Query struct {
	Status      string   // system status filter (empty = any)
	Filters     []Filter // additional field filters
	SortColumn  string   // system column to sort by (whitelisted by repo)
	SortJSONKey string   // custom field key to sort by (validated by caller)
	SortDesc    bool
	Page        int
	PageSize    int
}

// Filter is one WHERE condition. Exactly one of Column / JSONKey is set.
// Column → system column equality. JSONKey → JSONB containment (GIN-indexed).
// The value carried for JSONKey must already be typed (string/json.Number/bool)
// so containment matches the stored JSON type.
type Filter struct {
	Column  string
	JSONKey string
	Value   any
}

var (
	ErrNotFound        = errors.New("content: not found")
	ErrInvalidRelation = errors.New("content: relation target does not exist")
	ErrForbidden       = errors.New("content: forbidden")
)

// ValidationError carries all per-field failures at once (never stop at first).
type ValidationError struct {
	Fields []httpx.FieldError
}

func (e *ValidationError) Error() string { return "validation failed" }
