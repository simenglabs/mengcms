package schema

import (
	"context"
	"encoding/json"
	"regexp"
	"sync"

	"github.com/aegis/gocms/internal/platform/httpx"
)

// ValidationError carries per-field business-rule failures back to the handler.
type ValidationError struct {
	Fields []httpx.FieldError
}

func (e *ValidationError) Error() string { return "validation failed" }

var (
	slugRe = regexp.MustCompile(`^[a-z][a-z0-9]*(?:[-_][a-z0-9]+)*$`)
	keyRe  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

	// reserved keys collide with system columns on entries (Fase 2).
	reserved = map[string]bool{
		"id": true, "status": true, "data": true, "slug": true,
		"created_at": true, "updated_at": true, "published_at": true, "created_by": true,
	}
)

// Service holds meta-layer business rules and an in-memory cache of content-type
// definitions (aturan #5). Other domains read schema through here.
type Service struct {
	repo Repository

	mu    sync.RWMutex
	cache map[string]*ContentType
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, cache: map[string]*ContentType{}}
}

// invalidate flushes the whole cache. Field routes carry no slug, so we cannot
// evict a single entry.
// ponytail: flush-all on write; writes are rare admin ops. Per-slug eviction
// only if schema writes ever get hot.
func (s *Service) invalidate() {
	s.mu.Lock()
	s.cache = map[string]*ContentType{}
	s.mu.Unlock()
}

// GetContentType is the read-through cache used by every request in Fase 2/3.
func (s *Service) GetContentType(ctx context.Context, slug string) (*ContentType, error) {
	s.mu.RLock()
	ct, ok := s.cache[slug]
	s.mu.RUnlock()
	if ok {
		return ct, nil
	}

	ct, err := s.repo.GetContentTypeBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.cache[slug] = ct
	s.mu.Unlock()
	return ct, nil
}

func (s *Service) ListContentTypes(ctx context.Context) ([]ContentType, error) {
	return s.repo.ListContentTypes(ctx)
}

func (s *Service) CreateContentType(ctx context.Context, in *ContentType) (*ContentType, error) {
	var errs []httpx.FieldError
	if !slugRe.MatchString(in.Slug) {
		errs = append(errs, httpx.FieldError{Field: "slug", Message: "harus huruf kecil, tanpa spasi (contoh: blog-post)"})
	}
	if in.Name == "" {
		errs = append(errs, httpx.FieldError{Field: "name", Message: "wajib diisi"})
	}
	if in.DeliveryAccess == "" {
		in.DeliveryAccess = AccessPublic
	} else if !validAccess(in.DeliveryAccess) {
		errs = append(errs, httpx.FieldError{Field: "deliveryAccess", Message: "harus 'public' atau 'authenticated'"})
	}
	if len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}
	if err := s.repo.CreateContentType(ctx, in); err != nil {
		return nil, err
	}
	s.invalidate()
	return in, nil
}

func (s *Service) UpdateContentType(ctx context.Context, slug string, p ContentTypePatch) error {
	if p.Name != nil && *p.Name == "" {
		return &ValidationError{Fields: []httpx.FieldError{{Field: "name", Message: "tidak boleh kosong"}}}
	}
	if p.DeliveryAccess != nil && !validAccess(*p.DeliveryAccess) {
		return &ValidationError{Fields: []httpx.FieldError{{Field: "deliveryAccess", Message: "harus 'public' atau 'authenticated'"}}}
	}
	if err := s.repo.UpdateContentType(ctx, slug, p); err != nil {
		return err
	}
	s.invalidate()
	return nil
}

func (s *Service) CreateField(ctx context.Context, slug string, in *Field) (*Field, error) {
	ct, err := s.GetContentType(ctx, slug)
	if err != nil {
		return nil, err
	}
	if errs := validateField(in); len(errs) > 0 {
		return nil, &ValidationError{Fields: errs}
	}
	if err := s.repo.CreateField(ctx, ct.ID, in); err != nil {
		return nil, err
	}
	s.invalidate()
	return in, nil
}

func (s *Service) UpdateField(ctx context.Context, id string, p FieldPatch) error {
	if p.Label != nil && *p.Label == "" {
		return &ValidationError{Fields: []httpx.FieldError{{Field: "label", Message: "tidak boleh kosong"}}}
	}
	if err := s.repo.UpdateField(ctx, id, p); err != nil {
		return err
	}
	s.invalidate()
	return nil
}

func (s *Service) DeleteField(ctx context.Context, id string) error {
	if err := s.repo.DeleteField(ctx, id); err != nil {
		return err
	}
	s.invalidate()
	return nil
}

func (s *Service) ReorderFields(ctx context.Context, slug string, orderedIDs []string) error {
	ct, err := s.GetContentType(ctx, slug)
	if err != nil {
		return err
	}
	if err := s.repo.ReorderFields(ctx, ct.ID, orderedIDs); err != nil {
		return err
	}
	s.invalidate()
	return nil
}

func validAccess(a string) bool {
	return a == AccessPublic || a == AccessAuthenticated
}

func validateField(f *Field) []httpx.FieldError {
	var errs []httpx.FieldError
	if !keyRe.MatchString(f.Key) {
		errs = append(errs, httpx.FieldError{Field: "key", Message: "harus huruf kecil/angka/underscore, diawali huruf"})
	}
	if reserved[f.Key] {
		errs = append(errs, httpx.FieldError{Field: "key", Message: "kata dipesan sistem, pilih nama lain"})
	}
	if f.Label == "" {
		errs = append(errs, httpx.FieldError{Field: "label", Message: "wajib diisi"})
	}
	if !f.Type.Valid() {
		errs = append(errs, httpx.FieldError{Field: "type", Message: "tipe field tidak dikenal"})
	}
	if f.Type == FieldRelation && configTarget(f.Config) == "" {
		errs = append(errs, httpx.FieldError{Field: "config.target", Message: "field relasi wajib punya target content-type"})
	}
	return errs
}

func configTarget(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var c struct {
		Target string `json:"target"`
	}
	_ = json.Unmarshal(raw, &c)
	return c.Target
}
