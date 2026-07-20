package content

import (
	"encoding/json"
	"regexp"
	"unicode/utf8"

	"github.com/aegis/gocms/internal/platform/httpx"
	"github.com/aegis/gocms/internal/schema"
)

// rules is the subset of a field's validation JSON the validator understands.
type rules struct {
	Required  bool     `json:"required"`
	Min       *float64 `json:"min"`
	Max       *float64 `json:"max"`
	MinLength *int     `json:"minLength"`
	MaxLength *int     `json:"maxLength"`
	Pattern   string   `json:"pattern"`
}

// Validate checks payload against the field definitions. It returns ALL errors,
// not just the first. enforceRequired is true on create, false on partial update.
// Unknown keys are rejected (typo protection).
func Validate(fields []schema.Field, payload map[string]any, enforceRequired bool) []httpx.FieldError {
	byKey := make(map[string]schema.Field, len(fields))
	for _, f := range fields {
		byKey[f.Key] = f
	}

	var errs []httpx.FieldError
	add := func(key, msg string) { errs = append(errs, httpx.FieldError{Field: key, Message: msg}) }

	if enforceRequired {
		for _, f := range fields {
			if _, present := payload[f.Key]; !present && parseRules(f.Validation).Required {
				add(f.Key, "wajib diisi")
			}
		}
	}

	for key, val := range payload {
		f, ok := byKey[key]
		if !ok {
			add(key, "field tidak dikenal")
			continue
		}
		if msg := validateValue(f, val); msg != "" {
			add(key, msg)
		}
	}
	return errs
}

func validateValue(f schema.Field, val any) string {
	r := parseRules(f.Validation)
	switch f.Type {
	case schema.FieldString, schema.FieldRichtext:
		s, ok := val.(string)
		if !ok {
			return "harus berupa teks"
		}
		n := utf8.RuneCountInString(s)
		if r.MinLength != nil && n < *r.MinLength {
			return "terlalu pendek"
		}
		if r.MaxLength != nil && n > *r.MaxLength {
			return "terlalu panjang"
		}
		if r.Pattern != "" {
			if re, err := regexp.Compile(r.Pattern); err == nil && !re.MatchString(s) {
				return "format tidak sesuai"
			}
		}
	case schema.FieldNumber:
		num, ok := val.(json.Number)
		if !ok {
			return "harus berupa angka"
		}
		fv, err := num.Float64()
		if err != nil {
			return "harus berupa angka"
		}
		if r.Min != nil && fv < *r.Min {
			return "kurang dari minimum"
		}
		if r.Max != nil && fv > *r.Max {
			return "lebih dari maksimum"
		}
	case schema.FieldBoolean:
		if _, ok := val.(bool); !ok {
			return "harus true atau false"
		}
	case schema.FieldDropdown:
		s, ok := val.(string)
		if !ok {
			return "harus salah satu opsi"
		}
		opts := parseOptions(f.Config)
		if len(opts) > 0 && !contains(opts, s) {
			return "bukan opsi yang valid"
		}
	case schema.FieldRelation:
		if _, ok := toIDs(val); !ok {
			return "harus id relasi (string atau array string)"
		}
	case schema.FieldMedia:
		if _, ok := val.(string); !ok {
			return "harus id media"
		}
	case schema.FieldJSON:
		// freeform — anything valid JSON is accepted.
	}
	return ""
}

func parseRules(raw json.RawMessage) rules {
	var r rules
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &r)
	}
	return r
}

func parseOptions(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var c struct {
		Options []string `json:"options"`
	}
	_ = json.Unmarshal(raw, &c)
	return c.Options
}

// toIDs normalizes a relation value (single id or array of ids) to []string.
func toIDs(val any) ([]string, bool) {
	switch v := val.(type) {
	case string:
		return []string{v}, true
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	case nil:
		return nil, true
	}
	return nil, false
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
