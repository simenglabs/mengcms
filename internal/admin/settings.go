package admin

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aegis/gocms/internal/apitoken"
	"github.com/aegis/gocms/internal/platform/httpx"
	"github.com/aegis/gocms/internal/setting"
)

func (h *Handler) getSettings(w http.ResponseWriter, r *http.Request) {
	b, err := h.setting.Get(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusOK, b)
}

func (h *Handler) updateSettings(w http.ResponseWriter, r *http.Request) {
	var in setting.Branding
	if !decode(w, r, &in) {
		return
	}
	if err := h.setting.Update(r.Context(), in); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusOK, in)
}

func (h *Handler) listTokens(w http.ResponseWriter, r *http.Request) {
	tokens, err := h.tokens.List(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": tokens})
}

func (h *Handler) createToken(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Name == "" {
		httpx.Error(w, http.StatusBadRequest, "nama token wajib diisi")
		return
	}
	plaintext, t, err := h.tokens.Create(r.Context(), in.Name)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	// token is returned ONCE; it is stored only as a hash.
	httpx.JSON(w, http.StatusCreated, map[string]any{"token": plaintext, "meta": t})
}

func (h *Handler) revokeToken(w http.ResponseWriter, r *http.Request) {
	err := h.tokens.Revoke(r.Context(), chi.URLParam(r, "id"))
	if errors.Is(err, apitoken.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "tidak ditemukan")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}
