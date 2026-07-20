package permission

import (
	"net/http"
	"strings"

	"github.com/aegis/gocms/internal/platform/httpx"
)

// Authenticate resolves a bearer token into an Actor and puts it in the request
// context. No token → request continues unauthenticated (the service layer
// denies). An invalid/expired token → 401.
func (s *Service) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearer(r)
		if token == "" {
			next.ServeHTTP(w, r)
			return
		}
		actor, err := s.ResolveActor(r.Context(), token)
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "token tidak valid")
			return
		}
		next.ServeHTTP(w, r.WithContext(WithActor(r.Context(), actor)))
	})
}

// RequireAuth gates routes that any authenticated user may use but that have no
// deeper service-layer permission check of their own (e.g. media upload).
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := ActorFrom(r.Context()); !ok {
			httpx.Error(w, http.StatusUnauthorized, "perlu login")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAdmin gates routes that only the admin role may touch (schema + roles).
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, ok := ActorFrom(r.Context())
		if !ok {
			httpx.Error(w, http.StatusUnauthorized, "perlu login")
			return
		}
		if !a.Admin {
			httpx.Error(w, http.StatusForbidden, "hanya admin")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if after, ok := strings.CutPrefix(h, "Bearer "); ok {
		return strings.TrimSpace(after)
	}
	return ""
}
