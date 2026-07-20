package admin

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aegis/gocms/internal/media"
	"github.com/aegis/gocms/internal/platform/httpx"
)

func (h *Handler) uploadMedia(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, media.MaxSize+1<<20) // + multipart overhead
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "file tidak ditemukan (form field 'file')")
		return
	}
	defer file.Close()

	m, err := h.media.Upload(r.Context(), header.Filename, file)
	switch {
	case errors.Is(err, media.ErrUnsupportedType):
		httpx.Error(w, http.StatusUnsupportedMediaType, "tipe file tidak didukung")
		return
	case errors.Is(err, media.ErrTooLarge):
		httpx.Error(w, http.StatusRequestEntityTooLarge, "file terlalu besar (maks 10 MB)")
		return
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "gagal mengunggah")
		return
	}
	httpx.JSON(w, http.StatusCreated, m)
}

func (h *Handler) deleteMedia(w http.ResponseWriter, r *http.Request) {
	err := h.media.Delete(r.Context(), chi.URLParam(r, "id"))
	switch {
	case errors.Is(err, media.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "tidak ditemukan")
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
	default:
		httpx.JSON(w, http.StatusNoContent, nil)
	}
}

func (h *Handler) listMedia(w http.ResponseWriter, r *http.Request) {
	list, err := h.media.List(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": list})
}
