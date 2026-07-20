package content

import (
	"encoding/json"
	"testing"

	"github.com/aegis/gocms/internal/schema"
)

func num(s string) json.Number { return json.Number(s) }

var productFields = []schema.Field{
	{Key: "title", Type: schema.FieldString, Validation: json.RawMessage(`{"required":true}`)},
	{Key: "price", Type: schema.FieldNumber, Validation: json.RawMessage(`{"required":true,"min":0}`)},
}

func TestValidate_HappyPath(t *testing.T) {
	errs := Validate(productFields, map[string]any{"title": "Kaos", "price": num("100")}, true)
	if len(errs) != 0 {
		t.Fatalf("expected no errors, got %+v", errs)
	}
}

func TestValidate_MissingRequiredTitle(t *testing.T) {
	errs := Validate(productFields, map[string]any{"price": num("100")}, true)
	if len(errs) != 1 || errs[0].Field != "title" {
		t.Fatalf("expected required error on title, got %+v", errs)
	}
}

func TestValidate_NegativePriceRejected(t *testing.T) {
	errs := Validate(productFields, map[string]any{"title": "Kaos", "price": num("-5")}, true)
	if len(errs) != 1 || errs[0].Field != "price" {
		t.Fatalf("expected min error on price, got %+v", errs)
	}
}

func TestValidate_UnknownKeyRejected(t *testing.T) {
	errs := Validate(productFields, map[string]any{"title": "X", "price": num("1"), "bogus": "y"}, true)
	if len(errs) != 1 || errs[0].Field != "bogus" {
		t.Fatalf("expected unknown-key error, got %+v", errs)
	}
}

func TestValidate_PartialSkipsRequired(t *testing.T) {
	// On update (enforceRequired=false), a partial payload with only price is fine.
	errs := Validate(productFields, map[string]any{"price": num("50")}, false)
	if len(errs) != 0 {
		t.Fatalf("partial update should not enforce required, got %+v", errs)
	}
}
