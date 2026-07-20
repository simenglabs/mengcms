package schema

import (
	"encoding/json"
	"time"
)

// FieldType is the kind of a field. New types are added here, not hardcoded per
// content-type (that is the whole point of a schema builder).
type FieldType string

const (
	FieldString   FieldType = "string"
	FieldNumber   FieldType = "number"
	FieldRichtext FieldType = "richtext"
	FieldBoolean  FieldType = "boolean"
	FieldRelation FieldType = "relation"
	FieldMedia    FieldType = "media"
	FieldDropdown FieldType = "dropdown"
	FieldJSON     FieldType = "json"
)

func (t FieldType) Valid() bool {
	switch t {
	case FieldString, FieldNumber, FieldRichtext, FieldBoolean,
		FieldRelation, FieldMedia, FieldDropdown, FieldJSON:
		return true
	}
	return false
}

// DeliveryAccess controls who may read a content-type through the Delivery API.
const (
	AccessPublic        = "public"        // open, no auth
	AccessAuthenticated = "authenticated" // requires a valid API token
)

// ContentType is a user-defined content type (the "product", "article", etc).
type ContentType struct {
	ID             string          `json:"id"`
	Slug           string          `json:"slug"`
	Name           string          `json:"name"`
	Icon           string          `json:"icon,omitempty"`
	IsSingle       bool            `json:"isSingle"`
	DeliveryAccess string          `json:"deliveryAccess"` // public | authenticated
	Config         json.RawMessage `json:"config,omitempty"`
	Fields         []Field         `json:"fields"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

// Field is one field definition inside a content type. Config and Validation
// are stored verbatim as JSON and interpreted per-type by the content layer
// (Fase 2) — a fixed struct would fight the dynamic type set.
type Field struct {
	ID         string          `json:"id"`
	Key        string          `json:"key"`
	Label      string          `json:"label"`
	Type       FieldType       `json:"type"`
	Config     json.RawMessage `json:"config,omitempty"`
	Validation json.RawMessage `json:"validation,omitempty"`
	SortOrder  int             `json:"sortOrder"`
}

// ContentTypePatch is a partial update. Nil pointer = field absent = leave as is
// (aturan #6: absent != zero).
type ContentTypePatch struct {
	Name           *string         `json:"name"`
	Icon           *string         `json:"icon"`
	IsSingle       *bool           `json:"isSingle"`
	DeliveryAccess *string         `json:"deliveryAccess"`
	Config         json.RawMessage `json:"config"`
}

// FieldPatch is a partial field update. Type and Key are immutable after
// creation (changing them orphans stored data) — recreate the field instead.
type FieldPatch struct {
	Label      *string         `json:"label"`
	Config     json.RawMessage `json:"config"`
	Validation json.RawMessage `json:"validation"`
}
