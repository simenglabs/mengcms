package schema

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

// fakeRepo is an in-memory Repository for service-layer tests (no DB).
type fakeRepo struct {
	cts    map[string]*ContentType // by slug
	fields map[string][]Field      // by content-type id
	nextID int
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{cts: map[string]*ContentType{}, fields: map[string][]Field{}}
}

func (r *fakeRepo) id() string {
	r.nextID++
	return string(rune('a' + r.nextID))
}

func (r *fakeRepo) CreateContentType(_ context.Context, ct *ContentType) error {
	if _, ok := r.cts[ct.Slug]; ok {
		return ErrConflict
	}
	ct.ID = r.id()
	r.cts[ct.Slug] = ct
	return nil
}

func (r *fakeRepo) GetContentTypeBySlug(_ context.Context, slug string) (*ContentType, error) {
	ct, ok := r.cts[slug]
	if !ok {
		return nil, ErrNotFound
	}
	ct.Fields = r.fields[ct.ID]
	return ct, nil
}

func (r *fakeRepo) ListContentTypes(context.Context) ([]ContentType, error) { return nil, nil }
func (r *fakeRepo) UpdateContentType(context.Context, string, ContentTypePatch) error {
	return nil
}

func (r *fakeRepo) CreateField(_ context.Context, ctID string, f *Field) error {
	for _, ex := range r.fields[ctID] {
		if ex.Key == f.Key {
			return ErrConflict
		}
	}
	f.ID = r.id()
	f.SortOrder = len(r.fields[ctID])
	r.fields[ctID] = append(r.fields[ctID], *f)
	return nil
}

func (r *fakeRepo) UpdateField(context.Context, string, FieldPatch) error   { return nil }
func (r *fakeRepo) DeleteField(context.Context, string) error               { return nil }
func (r *fakeRepo) ReorderFields(context.Context, string, []string) error   { return nil }

func TestCreateContentTypeAndField_HappyPath(t *testing.T) {
	svc := NewService(newFakeRepo())
	ctx := context.Background()

	if _, err := svc.CreateContentType(ctx, &ContentType{Slug: "product", Name: "Product"}); err != nil {
		t.Fatalf("create content-type: %v", err)
	}
	if _, err := svc.CreateField(ctx, "product", &Field{Key: "title", Label: "Title", Type: FieldString}); err != nil {
		t.Fatalf("create field: %v", err)
	}
	ct, err := svc.GetContentType(ctx, "product")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(ct.Fields) != 1 || ct.Fields[0].Key != "title" {
		t.Fatalf("expected 1 field 'title', got %+v", ct.Fields)
	}
}

func TestCreateContentType_BadSlugRejected(t *testing.T) {
	svc := NewService(newFakeRepo())
	_, err := svc.CreateContentType(context.Background(), &ContentType{Slug: "Product Line", Name: "X"})
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected ValidationError, got %v", err)
	}
}

func TestCreateField_ReservedKeyAndBadTypeAndRelationTarget(t *testing.T) {
	svc := NewService(newFakeRepo())
	ctx := context.Background()
	_, _ = svc.CreateContentType(ctx, &ContentType{Slug: "product", Name: "Product"})

	cases := []struct {
		name string
		f    *Field
	}{
		{"reserved key", &Field{Key: "status", Label: "S", Type: FieldString}},
		{"bad type", &Field{Key: "foo", Label: "F", Type: FieldType("banana")}},
		{"relation no target", &Field{Key: "cat", Label: "Cat", Type: FieldRelation}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateField(ctx, "product", tc.f)
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("expected ValidationError, got %v", err)
			}
		})
	}

	// relation WITH target passes validation.
	_, err := svc.CreateField(ctx, "product", &Field{
		Key: "cat", Label: "Cat", Type: FieldRelation,
		Config: json.RawMessage(`{"target":"category"}`),
	})
	if err != nil {
		t.Fatalf("relation with target should pass: %v", err)
	}
}
