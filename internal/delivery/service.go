// Package delivery is the read-only public API. It reads content through the
// content repository and shapes responses from the schema (aturan #7).
package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/aegis/gocms/internal/content"
	"github.com/aegis/gocms/internal/schema"
)

var (
	ErrNotFound     = errors.New("delivery: not found")
	ErrUnauthorized = errors.New("delivery: valid API token required")
)

// systemSortColumns maps a public sort key to its physical column.
var systemSortColumns = map[string]string{
	"createdAt": "created_at", "updatedAt": "updated_at",
	"publishedAt": "published_at", "slug": "slug",
}

type Service struct {
	entries content.Repository
	schema  *schema.Service
}

func NewService(entries content.Repository, schemaSvc *schema.Service) *Service {
	return &Service{entries: entries, schema: schemaSvc}
}

// ListParams is the parsed public query string.
type ListParams struct {
	Filters  map[string]string
	Sort     string
	Page     int
	PageSize int
	Populate []string
}

func (s *Service) List(ctx context.Context, slug string, p ListParams, authed bool) ([]map[string]any, int, error) {
	ct, err := s.contentType(ctx, slug)
	if err != nil {
		return nil, 0, err
	}
	if err := authorize(ct, authed); err != nil {
		return nil, 0, err
	}

	q := content.Query{
		Status:   content.StatusPublished, // delivery is published-only
		Page:     clampPage(p.Page),
		PageSize: clampSize(p.PageSize),
	}
	fieldTypes := fieldTypeMap(ct)
	for key, raw := range p.Filters {
		if key == "status" {
			continue // public cannot request drafts
		}
		if t, ok := fieldTypes[key]; ok {
			if t == schema.FieldRelation {
				continue // relation filtering needs a junction join — not yet
			}
			q.Filters = append(q.Filters, content.Filter{JSONKey: key, Value: typedValue(t, raw)})
		} else if key == "slug" {
			q.Filters = append(q.Filters, content.Filter{Column: "slug", Value: raw})
		}
		// unknown filter keys are ignored
	}
	applySort(&q, p.Sort, fieldTypes)

	entries, total, err := s.entries.List(ctx, ct.ID, q)
	if err != nil {
		return nil, 0, err
	}
	ptrs := make([]*content.Entry, len(entries))
	for i := range entries {
		ptrs[i] = &entries[i]
	}
	out, err := s.render(ctx, ct, ptrs, p.Populate)
	return out, total, err
}

func (s *Service) GetOne(ctx context.Context, slug, idOrSlug string, populate []string, authed bool) (map[string]any, error) {
	ct, err := s.contentType(ctx, slug)
	if err != nil {
		return nil, err
	}
	if err := authorize(ct, authed); err != nil {
		return nil, err
	}
	var e *content.Entry
	if isUUID(idOrSlug) {
		e, err = s.entries.GetByID(ctx, ct.ID, idOrSlug)
	} else {
		e, err = s.entries.GetBySlug(ctx, ct.ID, idOrSlug)
	}
	if errors.Is(err, content.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if e.Status != content.StatusPublished {
		return nil, ErrNotFound // never expose drafts publicly
	}
	rendered, err := s.render(ctx, ct, []*content.Entry{e}, populate)
	if err != nil {
		return nil, err
	}
	return rendered[0], nil
}

// authorize enforces delivery_access at the service layer (aturan #3):
// "authenticated" content-types require a valid API token.
func authorize(ct *schema.ContentType, authed bool) error {
	if ct.DeliveryAccess == schema.AccessAuthenticated && !authed {
		return ErrUnauthorized
	}
	return nil
}

func (s *Service) contentType(ctx context.Context, slug string) (*schema.ContentType, error) {
	ct, err := s.schema.GetContentType(ctx, slug)
	if errors.Is(err, schema.ErrNotFound) {
		return nil, ErrNotFound
	}
	return ct, err
}

// render flattens entries and resolves relations. Populate uses at most two
// batch queries total (relations, then targets) — never per-item (aturan 3.4).
func (s *Service) render(ctx context.Context, ct *schema.ContentType, entries []*content.Entry, populate []string) ([]map[string]any, error) {
	relFields := relationFields(ct)
	out := make([]map[string]any, len(entries))
	for i, e := range entries {
		out[i] = flatten(e)
	}
	if len(relFields) == 0 || len(entries) == 0 {
		return out, nil
	}

	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
	}
	rels, err := s.entries.RelationsForEntries(ctx, ids)
	if err != nil {
		return nil, err
	}

	populateSet := map[string]bool{}
	for _, p := range populate {
		if relFields[p] {
			populateSet[p] = true
		}
	}

	// Collect target ids only for populated fields, then one batch fetch.
	targetIndex := map[string]map[string]any{}
	if len(populateSet) > 0 {
		var targetIDs []string
		seen := map[string]bool{}
		for _, fromRels := range rels {
			for key, tos := range fromRels {
				if !populateSet[key] {
					continue
				}
				for _, to := range tos {
					if !seen[to] {
						seen[to] = true
						targetIDs = append(targetIDs, to)
					}
				}
			}
		}
		targets, err := s.entries.ListByIDs(ctx, targetIDs)
		if err != nil {
			return nil, err
		}
		for i := range targets {
			t := &targets[i]
			if t.Status == content.StatusPublished { // only expose published targets
				targetIndex[t.ID] = flatten(t)
			}
		}
	}

	for i, e := range entries {
		for key := range relFields {
			tos := rels[e.ID][key]
			if populateSet[key] {
				objs := make([]map[string]any, 0, len(tos))
				for _, to := range tos {
					if obj, ok := targetIndex[to]; ok {
						objs = append(objs, obj)
					}
				}
				out[i][key] = objs
			} else {
				out[i][key] = tos // array of ids
			}
		}
	}
	return out, nil
}

func flatten(e *content.Entry) map[string]any {
	out := map[string]any{}
	for k, v := range e.Data {
		out[k] = v
	}
	out["id"] = e.ID
	out["status"] = e.Status
	out["createdAt"] = e.CreatedAt
	out["updatedAt"] = e.UpdatedAt
	if e.PublishedAt != nil {
		out["publishedAt"] = e.PublishedAt
	}
	return out
}

func fieldTypeMap(ct *schema.ContentType) map[string]schema.FieldType {
	m := map[string]schema.FieldType{}
	for _, f := range ct.Fields {
		m[f.Key] = f.Type
	}
	return m
}

func relationFields(ct *schema.ContentType) map[string]bool {
	m := map[string]bool{}
	for _, f := range ct.Fields {
		if f.Type == schema.FieldRelation {
			m[f.Key] = true
		}
	}
	return m
}

// typedValue coerces a query-string value to the JSON type of the field so
// containment matches the stored value.
func typedValue(t schema.FieldType, raw string) any {
	switch t {
	case schema.FieldNumber:
		if _, err := strconv.ParseFloat(raw, 64); err == nil {
			return json.Number(raw)
		}
		return raw
	case schema.FieldBoolean:
		return raw == "true"
	default:
		return raw
	}
}

func applySort(q *content.Query, sort string, fieldTypes map[string]schema.FieldType) {
	if sort == "" {
		return
	}
	desc := strings.HasPrefix(sort, "-")
	key := strings.TrimPrefix(sort, "-")
	if col, ok := systemSortColumns[key]; ok {
		q.SortColumn = col
		q.SortDesc = desc
	} else if _, ok := fieldTypes[key]; ok {
		q.SortJSONKey = key
		q.SortDesc = desc
	}
}

func clampPage(p int) int {
	if p < 1 {
		return 1
	}
	return p
}

func clampSize(s int) int {
	if s < 1 || s > 100 {
		return 20
	}
	return s
}

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
