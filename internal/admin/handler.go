// Package admin exposes the Management API (schema builder + content editing +
// auth). All routes except login require a bearer token (Fase 5).
package admin

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aegis/gocms/internal/apitoken"
	"github.com/aegis/gocms/internal/content"
	"github.com/aegis/gocms/internal/media"
	"github.com/aegis/gocms/internal/permission"
	"github.com/aegis/gocms/internal/platform/httpx"
	"github.com/aegis/gocms/internal/schema"
	"github.com/aegis/gocms/internal/setting"
)

type Handler struct {
	schema  *schema.Service
	content *content.Service
	perm    *permission.Service
	media   *media.Service
	setting *setting.Service
	tokens  *apitoken.Service
}

func New(s *schema.Service, c *content.Service, p *permission.Service, m *media.Service, st *setting.Service, t *apitoken.Service) *Handler {
	return &Handler{schema: s, content: c, perm: p, media: m, setting: st, tokens: t}
}

// Routes returns the /admin subrouter. Login is open; everything else runs
// behind Authenticate. Schema + role management is admin-only; entries are
// governed per-role at the service layer.
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/auth/login", h.login)
	// Public first-run bootstrap: check if any user exists, and register the
	// first super admin while none does. Closes itself once a user exists.
	r.Get("/auth/setup", h.setupStatus)
	r.Post("/auth/register", h.register)

	r.Group(func(r chi.Router) {
		r.Use(h.perm.Authenticate)

		// Any authenticated user: read the current session + read schema
		// definitions (needed to render forms/tables + the sidebar). The list is
		// filtered to content-types the caller may read.
		r.Group(func(r chi.Router) {
			r.Use(permission.RequireAuth)
			r.Get("/me", h.me)
			r.Get("/content-types", h.listContentTypes)
			r.Get("/content-types/{slug}", h.getContentType)
			r.Mount("/entries", h.entryRoutes())
			r.Post("/media", h.uploadMedia)
			r.Get("/media", h.listMedia)
			r.Delete("/media/{id}", h.deleteMedia)
		})

		// Admin-only: define schema + manage roles/users.
		r.Group(func(r chi.Router) {
			r.Use(permission.RequireAdmin)
			r.Post("/content-types", h.createContentType)
			r.Patch("/content-types/{slug}", h.updateContentType)
			r.Post("/content-types/{slug}/fields", h.createField)
			r.Patch("/content-types/{slug}/fields/reorder", h.reorderFields)
			r.Patch("/fields/{id}", h.updateField)
			r.Delete("/fields/{id}", h.deleteField)

			r.Get("/roles", h.listRoles)
			r.Post("/roles", h.createRole)
			r.Patch("/roles/{name}", h.updateRole)
			r.Get("/users", h.listUsers)
			r.Post("/users", h.createUser)
			r.Patch("/users/{id}", h.updateUser)
			r.Delete("/users/{id}", h.deleteUser)

			r.Get("/settings", h.getSettings)
			r.Patch("/settings", h.updateSettings)

			r.Get("/tokens", h.listTokens)
			r.Post("/tokens", h.createToken)
			r.Delete("/tokens/{id}", h.revokeToken)
		})
	})
	return r
}

// me returns the current session: role, admin flag, and the role's rules so the
// UI can hide controls the caller cannot use (the server still enforces).
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	actor, _ := permission.ActorFrom(r.Context()) // RequireAuth guarantees present
	httpx.JSON(w, http.StatusOK, map[string]any{
		"userId":  actor.UserID,
		"role":    actor.Role,
		"isAdmin": actor.Admin,
		"rules":   actor.Rules,
	})
}

func (h *Handler) createContentType(w http.ResponseWriter, r *http.Request) {
	var in schema.ContentType
	if !decode(w, r, &in) {
		return
	}
	ct, err := h.schema.CreateContentType(r.Context(), &in)
	if err != nil {
		respondErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, ct)
}

func (h *Handler) listContentTypes(w http.ResponseWriter, r *http.Request) {
	cts, err := h.schema.ListContentTypes(r.Context())
	if err != nil {
		respondErr(w, err)
		return
	}
	// Non-admins only see content-types their role may read.
	if actor, ok := permission.ActorFrom(r.Context()); ok && !actor.Admin {
		visible := cts[:0]
		for _, ct := range cts {
			if actor.Can(ct.Slug, permission.ActionRead) {
				visible = append(visible, ct)
			}
		}
		cts = visible
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": cts})
}

func (h *Handler) getContentType(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if actor, ok := permission.ActorFrom(r.Context()); ok && !actor.Admin && !actor.Can(slug, permission.ActionRead) {
		httpx.Error(w, http.StatusForbidden, "tidak diizinkan")
		return
	}
	ct, err := h.schema.GetContentType(r.Context(), slug)
	if err != nil {
		respondErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ct)
}

func (h *Handler) updateContentType(w http.ResponseWriter, r *http.Request) {
	var p schema.ContentTypePatch
	if !decode(w, r, &p) {
		return
	}
	if err := h.schema.UpdateContentType(r.Context(), chi.URLParam(r, "slug"), p); err != nil {
		respondErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func (h *Handler) createField(w http.ResponseWriter, r *http.Request) {
	var in schema.Field
	if !decode(w, r, &in) {
		return
	}
	f, err := h.schema.CreateField(r.Context(), chi.URLParam(r, "slug"), &in)
	if err != nil {
		respondErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, f)
}

func (h *Handler) updateField(w http.ResponseWriter, r *http.Request) {
	var p schema.FieldPatch
	if !decode(w, r, &p) {
		return
	}
	if err := h.schema.UpdateField(r.Context(), chi.URLParam(r, "id"), p); err != nil {
		respondErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func (h *Handler) deleteField(w http.ResponseWriter, r *http.Request) {
	if err := h.schema.DeleteField(r.Context(), chi.URLParam(r, "id")); err != nil {
		respondErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func (h *Handler) reorderFields(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Order []string `json:"order"`
	}
	if !decode(w, r, &body) {
		return
	}
	if err := h.schema.ReorderFields(r.Context(), chi.URLParam(r, "slug"), body.Order); err != nil {
		respondErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		httpx.Error(w, http.StatusBadRequest, "body JSON tidak valid")
		return false
	}
	return true
}

func respondErr(w http.ResponseWriter, err error) {
	var ve *schema.ValidationError
	switch {
	case errors.As(err, &ve):
		httpx.ValidationError(w, ve.Fields)
	case errors.Is(err, schema.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "tidak ditemukan")
	case errors.Is(err, schema.ErrConflict):
		httpx.Error(w, http.StatusConflict, "sudah ada (slug/key duplikat)")
	default:
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
	}
}
