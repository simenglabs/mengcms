package apitoken

import (
	"context"
	"testing"
)

// memRepo stores hashes in memory so we can exercise Create + Valid end to end.
type memRepo struct{ hashes map[string]bool }

func (m *memRepo) Create(_ context.Context, name, hash string) (*Token, error) {
	m.hashes[hash] = true
	return &Token{ID: "t1", Name: name}, nil
}
func (m *memRepo) List(context.Context) ([]Token, error) { return nil, nil }
func (m *memRepo) Revoke(context.Context, string) error  { return nil }
func (m *memRepo) ExistsActiveByHash(_ context.Context, hash string) (bool, error) {
	return m.hashes[hash], nil
}

func TestTokenRoundTrip(t *testing.T) {
	ctx := context.Background()
	svc := NewService(&memRepo{hashes: map[string]bool{}})

	plaintext, _, err := svc.Create(ctx, "ci")
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	ok, err := svc.Valid(ctx, plaintext)
	if err != nil || !ok {
		t.Fatalf("valid on real token: ok=%v err=%v", ok, err)
	}
	if ok, _ := svc.Valid(ctx, "mcms_wrong"); ok {
		t.Fatal("wrong token should not validate")
	}
	if ok, _ := svc.Valid(ctx, ""); ok {
		t.Fatal("empty token should not validate")
	}
}
