package delivery

import (
	"errors"
	"testing"

	"github.com/aegis/gocms/internal/schema"
)

func TestAuthorize(t *testing.T) {
	pub := &schema.ContentType{DeliveryAccess: schema.AccessPublic}
	auth := &schema.ContentType{DeliveryAccess: schema.AccessAuthenticated}

	cases := []struct {
		name    string
		ct      *schema.ContentType
		authed  bool
		wantErr bool
	}{
		{"public unauthed ok", pub, false, false},
		{"public authed ok", pub, true, false},
		{"authenticated without token blocked", auth, false, true},
		{"authenticated with token ok", auth, true, false},
	}
	for _, c := range cases {
		err := authorize(c.ct, c.authed)
		if c.wantErr && !errors.Is(err, ErrUnauthorized) {
			t.Errorf("%s: want ErrUnauthorized, got %v", c.name, err)
		}
		if !c.wantErr && err != nil {
			t.Errorf("%s: want nil, got %v", c.name, err)
		}
	}
}
