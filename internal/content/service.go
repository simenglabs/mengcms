package content

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aegis/gocms/internal/permission"
	"github.com/aegis/gocms/internal/platform/httpx"
	"github.com/aegis/gocms/internal/schema"
)

// Service turns dynamic payloads into stored entries: one generic path for every
// content-type, driven by the schema (no per-type code — task 2.5). Permission
// is enforced here, at the service layer, so no internal caller can bypass it
// (aturan #3).
type Service struct {
	repo   Repository
	schema *schema.Service
}

func NewService(repo Repository, schemaSvc *schema.Service) *Service {
	return &Service{repo: repo, schema: schemaSvc}
}

func (s *Service) contentType(ctx context.Context, slug string) (*schema.ContentType, error) {
	ct, err := s.schema.GetContentType(ctx, slug)
	if errors.Is(err, schema.ErrNotFound) {
		return nil, ErrNotFound // unknown content-type → 404, same as unknown entry
	}
	return ct, err
}

// authorize fetches the actor and checks the action. Returns ErrForbidden for
// unauthenticated or denied callers.
func (s *Service) authorize(ctx context.Context, slug, action string) (*permission.Actor, error) {
	actor, err := s.requireActor(ctx)
	if err != nil {
		return nil, err
	}
	if !actor.Can(slug, action) {
		return nil, ErrForbidden
	}
	return actor, nil
}

func (s *Service) requireActor(ctx context.Context) (*permission.Actor, error) {
	actor, ok := permission.ActorFrom(ctx)
	if !ok {
		return nil, ErrForbidden
	}
	return actor, nil
}

func (s *Service) Create(ctx context.Context, slug string, payload map[string]any) (*Entry, error) {
	actor, err := s.authorize(ctx, slug, permission.ActionCreate)
	if err != nil {
		return nil, err
	}
	ct, err := s.contentType(ctx, slug)
	if err != nil {
		return nil, err
	}
	status, err := popStatus(payload, StatusDraft)
	if err != nil {
		return nil, err
	}
	actor.StripUnwritable(slug, payload)
	if errs := Validate(ct.Fields, payload, true); len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	data, rels := split(ct.Fields, payload)
	e := &Entry{ContentTypeID: ct.ID, Status: status, Data: data, Relations: rels}
	if actor.UserID != "" {
		e.CreatedBy = &actor.UserID
	}
	if status == StatusPublished {
		now := time.Now()
		e.PublishedAt = &now
	}
	if err := s.repo.Create(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) Get(ctx context.Context, slug, id string) (*Entry, error) {
	actor, err := s.authorize(ctx, slug, permission.ActionRead)
	if err != nil {
		return nil, err
	}
	ct, err := s.contentType(ctx, slug)
	if err != nil {
		return nil, err
	}
	e, err := s.repo.GetByID(ctx, ct.ID, id)
	if err != nil {
		return nil, err
	}
	if !ownsRow(actor, slug, e) {
		return nil, ErrNotFound // hide rows the caller may not see
	}
	actor.FilterRead(slug, e.Data)
	return e, nil
}

func (s *Service) List(ctx context.Context, slug string, q Query) ([]Entry, int, error) {
	actor, err := s.authorize(ctx, slug, permission.ActionRead)
	if err != nil {
		return nil, 0, err
	}
	ct, err := s.contentType(ctx, slug)
	if err != nil {
		return nil, 0, err
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 20
	}
	// Row filter becomes a WHERE clause, never an in-memory scan (aturan #4).
	if actor.OwnerScoped(slug) {
		q.Filters = append(q.Filters, Filter{Column: "created_by", Value: actor.UserID})
	}
	entries, total, err := s.repo.List(ctx, ct.ID, q)
	if err != nil {
		return nil, 0, err
	}
	for i := range entries {
		actor.FilterRead(slug, entries[i].Data)
	}
	return entries, total, nil
}

func (s *Service) Update(ctx context.Context, slug, id string, payload map[string]any) (*Entry, error) {
	actor, err := s.requireActor(ctx)
	if err != nil {
		return nil, err
	}
	ct, err := s.contentType(ctx, slug)
	if err != nil {
		return nil, err
	}
	cur, err := s.repo.GetByID(ctx, ct.ID, id)
	if err != nil {
		return nil, err
	}
	if !ownsRow(actor, slug, cur) {
		return nil, ErrNotFound
	}
	status, err := popStatus(payload, cur.Status)
	if err != nil {
		return nil, err
	}
	actor.StripUnwritable(slug, payload)

	// Authorization depends on what changed: editing fields needs `update`;
	// a status-only change needs `update` OR `publish`.
	if len(payload) > 0 {
		if !actor.Can(slug, permission.ActionUpdate) {
			return nil, ErrForbidden
		}
	} else if !actor.Can(slug, permission.ActionUpdate) && !actor.Can(slug, permission.ActionPublish) {
		return nil, ErrForbidden
	}

	if errs := Validate(ct.Fields, payload, false); len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}

	dataPatch, relsPatch := split(ct.Fields, payload)
	for k, v := range dataPatch {
		cur.Data[k] = v
	}
	if cur.Relations == nil && len(relsPatch) > 0 {
		cur.Relations = map[string][]string{}
	}
	for k, v := range relsPatch {
		cur.Relations[k] = v
	}

	cur.Status = status
	if status == StatusPublished && cur.PublishedAt == nil {
		now := time.Now()
		cur.PublishedAt = &now
	}
	if err := s.repo.Update(ctx, ct.ID, id, cur); err != nil {
		return nil, err
	}
	return cur, nil
}

func (s *Service) Delete(ctx context.Context, slug, id string) error {
	actor, err := s.authorize(ctx, slug, permission.ActionDelete)
	if err != nil {
		return err
	}
	ct, err := s.contentType(ctx, slug)
	if err != nil {
		return err
	}
	if actor.OwnerScoped(slug) {
		cur, err := s.repo.GetByID(ctx, ct.ID, id)
		if err != nil {
			return err
		}
		if !ownsRow(actor, slug, cur) {
			return ErrNotFound
		}
	}
	return s.repo.Delete(ctx, ct.ID, id)
}

// ListVersions returns an entry's history (task 6.1). Same read permission as
// the entry itself, including owner-scoping and field hiding.
func (s *Service) ListVersions(ctx context.Context, slug, id string) ([]Version, error) {
	actor, err := s.authorize(ctx, slug, permission.ActionRead)
	if err != nil {
		return nil, err
	}
	ct, err := s.contentType(ctx, slug)
	if err != nil {
		return nil, err
	}
	cur, err := s.repo.GetByID(ctx, ct.ID, id)
	if err != nil {
		return nil, err
	}
	if !ownsRow(actor, slug, cur) {
		return nil, ErrNotFound
	}
	versions, err := s.repo.ListVersions(ctx, id)
	if err != nil {
		return nil, err
	}
	for i := range versions {
		actor.FilterRead(slug, versions[i].Data)
	}
	return versions, nil
}

// Revert restores a past version. It is an update: the current state is first
// snapshotted (by repo.Update), then the version's data + status are written.
// Relations are left as-is (they are not versioned).
func (s *Service) Revert(ctx context.Context, slug, id, versionID string) (*Entry, error) {
	actor, err := s.authorize(ctx, slug, permission.ActionUpdate)
	if err != nil {
		return nil, err
	}
	ct, err := s.contentType(ctx, slug)
	if err != nil {
		return nil, err
	}
	cur, err := s.repo.GetByID(ctx, ct.ID, id)
	if err != nil {
		return nil, err
	}
	if !ownsRow(actor, slug, cur) {
		return nil, ErrNotFound
	}
	v, err := s.repo.GetVersion(ctx, id, versionID)
	if err != nil {
		return nil, err
	}
	cur.Data = v.Data
	cur.Status = v.Status
	if v.Status == StatusPublished && cur.PublishedAt == nil {
		now := time.Now()
		cur.PublishedAt = &now
	}
	if err := s.repo.Update(ctx, ct.ID, id, cur); err != nil {
		return nil, err
	}
	actor.FilterRead(slug, cur.Data)
	return cur, nil
}

// ownsRow enforces owner-scoping for single-row access. For non-scoped roles it
// is always true.
func ownsRow(actor *permission.Actor, slug string, e *Entry) bool {
	if !actor.OwnerScoped(slug) {
		return true
	}
	return e.CreatedBy != nil && *e.CreatedBy == actor.UserID
}

// split routes each payload key to Data (scalar) or Relations (junction) based
// on the field type. Relation values are normalized to []string of ids.
func split(fields []schema.Field, payload map[string]any) (map[string]any, map[string][]string) {
	relKeys := map[string]bool{}
	for _, f := range fields {
		if f.Type == schema.FieldRelation {
			relKeys[f.Key] = true
		}
	}
	data := map[string]any{}
	rels := map[string][]string{}
	for k, v := range payload {
		if relKeys[k] {
			ids, _ := toIDs(v) // already shape-validated
			rels[k] = ids
		} else {
			data[k] = v
		}
	}
	return data, rels
}

// popStatus removes and validates the "status" control key. "status" is a
// reserved key, so it can never be a real field.
func popStatus(payload map[string]any, def string) (string, error) {
	raw, ok := payload["status"]
	if !ok {
		return def, nil
	}
	delete(payload, "status")
	s, ok := raw.(string)
	if !ok || (s != StatusDraft && s != StatusPublished) {
		return "", &ValidationError{Fields: []httpx.FieldError{
			{Field: "status", Message: fmt.Sprintf("harus %q atau %q", StatusDraft, StatusPublished)},
		}}
	}
	return s, nil
}
