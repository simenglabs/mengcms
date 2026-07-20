package admin

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aegis/gocms/internal/permission"
	"github.com/aegis/gocms/internal/platform/httpx"
)

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	token, err := h.perm.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "email atau kata sandi salah")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"token": token})
}

// setupStatus tells the UI whether to show the first-run register form.
func (h *Handler) setupStatus(w http.ResponseWriter, r *http.Request) {
	needs, err := h.perm.NeedsSetup(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"needsSetup": needs})
}

// register creates the first super admin (only while no user exists) and returns
// a session token so the browser is logged in immediately.
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Email == "" || in.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "email dan kata sandi wajib diisi")
		return
	}
	token, err := h.perm.Bootstrap(r.Context(), in.Email, in.Password)
	switch {
	case errors.Is(err, permission.ErrSetupClosed):
		httpx.Error(w, http.StatusForbidden, "registrasi sudah ditutup")
		return
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"token": token})
}

func (h *Handler) listRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.perm.ListRoles(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": roles})
}

func (h *Handler) createRole(w http.ResponseWriter, r *http.Request) {
	var in permission.Role
	if !decode(w, r, &in) {
		return
	}
	if err := h.perm.CreateRole(r.Context(), &in); err != nil {
		respondRoleErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, in)
}

func (h *Handler) updateRole(w http.ResponseWriter, r *http.Request) {
	var rules permission.Rules
	if !decode(w, r, &rules) {
		return
	}
	if err := h.perm.UpdateRoleRules(r.Context(), chi.URLParam(r, "name"), rules); err != nil {
		respondRoleErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if !decode(w, r, &in) {
		return
	}
	u, err := h.perm.CreateUser(r.Context(), in.Email, in.Password, in.Role)
	if err != nil {
		respondRoleErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"id": u.ID, "email": u.Email})
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.perm.ListUsers(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	out := make([]map[string]string, len(users))
	for i, u := range users {
		out[i] = map[string]string{"id": u.ID, "email": u.Email, "role": u.RoleName}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": out})
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var in struct {
		Role     *string `json:"role"`
		Password *string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Role != nil {
		if err := h.perm.UpdateUserRole(r.Context(), id, *in.Role); err != nil {
			respondRoleErr(w, err)
			return
		}
	}
	if in.Password != nil && *in.Password != "" {
		if err := h.perm.ResetPassword(r.Context(), id, *in.Password); err != nil {
			respondRoleErr(w, err)
			return
		}
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	err := h.perm.DeleteUser(r.Context(), chi.URLParam(r, "id"))
	if errors.Is(err, permission.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "tidak ditemukan")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func respondRoleErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, permission.ErrConflict):
		httpx.Error(w, http.StatusConflict, "sudah ada")
	case errors.Is(err, permission.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "tidak ditemukan")
	default:
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
	}
}
