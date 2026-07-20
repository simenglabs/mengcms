package admin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/aegis/gocms/internal/content"
	"github.com/aegis/gocms/internal/platform/httpx"
	"github.com/aegis/gocms/internal/schema"
)

// entryRoutes returns the generic content-editing subrouter. One handler set
// serves every content-type — no per-type code (task 2.5).
func (h *Handler) entryRoutes() chi.Router {
	r := chi.NewRouter()
	r.Post("/{contentType}", h.createEntry)
	r.Get("/{contentType}", h.listEntries)
	r.Get("/{contentType}/{id}", h.getEntry)
	r.Patch("/{contentType}/{id}", h.updateEntry)
	r.Delete("/{contentType}/{id}", h.deleteEntry)
	r.Get("/{contentType}/{id}/versions", h.listVersions)
	r.Post("/{contentType}/{id}/revert/{versionId}", h.revertEntry)
	return r
}

func (h *Handler) listVersions(w http.ResponseWriter, r *http.Request) {
	versions, err := h.content.ListVersions(r.Context(), chi.URLParam(r, "contentType"), chi.URLParam(r, "id"))
	if err != nil {
		respondEntryErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": versions})
}

func (h *Handler) revertEntry(w http.ResponseWriter, r *http.Request) {
	e, err := h.content.Revert(r.Context(),
		chi.URLParam(r, "contentType"), chi.URLParam(r, "id"), chi.URLParam(r, "versionId"))
	if err != nil {
		respondEntryErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, e)
}

func (h *Handler) createEntry(w http.ResponseWriter, r *http.Request) {
	payload, ok := decodeMap(w, r)
	if !ok {
		return
	}
	e, err := h.content.Create(r.Context(), chi.URLParam(r, "contentType"), payload)
	if err != nil {
		respondEntryErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, e)
}

func (h *Handler) listEntries(w http.ResponseWriter, r *http.Request) {
	q := content.Query{
		Status:   r.URL.Query().Get("status"),
		Page:     atoiDefault(r.URL.Query().Get("page"), 1),
		PageSize: atoiDefault(r.URL.Query().Get("pageSize"), 20),
	}
	entries, total, err := h.content.List(r.Context(), chi.URLParam(r, "contentType"), q)
	if err != nil {
		respondEntryErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data": entries,
		"meta": map[string]any{"page": q.Page, "pageSize": q.PageSize, "total": total},
	})
}

func (h *Handler) getEntry(w http.ResponseWriter, r *http.Request) {
	e, err := h.content.Get(r.Context(), chi.URLParam(r, "contentType"), chi.URLParam(r, "id"))
	if err != nil {
		respondEntryErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, e)
}

func (h *Handler) updateEntry(w http.ResponseWriter, r *http.Request) {
	payload, ok := decodeMap(w, r)
	if !ok {
		return
	}
	e, err := h.content.Update(r.Context(), chi.URLParam(r, "contentType"), chi.URLParam(r, "id"), payload)
	if err != nil {
		respondEntryErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, e)
}

func (h *Handler) deleteEntry(w http.ResponseWriter, r *http.Request) {
	if err := h.content.Delete(r.Context(), chi.URLParam(r, "contentType"), chi.URLParam(r, "id")); err != nil {
		respondEntryErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

// decodeMap parses the body into a map with UseNumber() so large integers keep
// precision (aturan #6).
func decodeMap(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		httpx.Error(w, http.StatusBadRequest, "body JSON tidak valid")
		return nil, false
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, true
}

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

func respondEntryErr(w http.ResponseWriter, err error) {
	var ve *content.ValidationError
	switch {
	case errors.As(err, &ve):
		httpx.ValidationError(w, ve.Fields)
	case errors.Is(err, content.ErrInvalidRelation):
		httpx.ValidationError(w, []httpx.FieldError{{Field: "relations", Message: "target relasi tidak ditemukan"}})
	case errors.Is(err, content.ErrForbidden):
		httpx.Error(w, http.StatusForbidden, "tidak diizinkan")
	case errors.Is(err, content.ErrNotFound), errors.Is(err, schema.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "tidak ditemukan")
	default:
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
	}
}
