package delivery

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/aegis/gocms/internal/apitoken"
	"github.com/aegis/gocms/internal/media"
	"github.com/aegis/gocms/internal/platform/httpx"
	"github.com/aegis/gocms/internal/setting"
)

type Handler struct {
	svc      *Service
	media    *media.Service
	tokens   *apitoken.Service
	branding *setting.Service
}

func New(svc *Service, mediaSvc *media.Service, tokens *apitoken.Service, branding *setting.Service) *Handler {
	return &Handler{svc: svc, media: mediaSvc, tokens: tokens, branding: branding}
}

// Routes returns the public /api subrouter. Read-only: GET only.
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Use(cacheControl)
	r.Get("/media/{id}", h.serveMedia) // static segment beats {contentType}
	r.Get("/branding", h.getBranding)  // static segment beats {contentType}
	r.Get("/{contentType}", h.list)
	r.Get("/{contentType}/{idOrSlug}", h.getOne)
	return r
}

// getBranding is public so the login/register screen and API consumers can read
// the platform name + logo.
func (h *Handler) getBranding(w http.ResponseWriter, r *http.Request) {
	b, err := h.branding.Get(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	httpx.JSON(w, http.StatusOK, b)
}

// authed reports whether the request carries a valid, non-revoked API token.
func (h *Handler) authed(r *http.Request) (bool, error) {
	tok := ""
	if after, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		tok = strings.TrimSpace(after)
	}
	if tok == "" {
		return false, nil
	}
	return h.tokens.Valid(r.Context(), tok)
}

// serveMedia streams an uploaded file. Public (media is public content).
// ?size=low|medium|high serves a lighter resized variant (falls back to original).
func (h *Handler) serveMedia(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	size := r.URL.Query().Get("size")
	var (
		path, mime string
		err        error
	)
	if size != "" {
		path, mime, err = h.media.OpenVariant(r.Context(), id, size)
	} else {
		path, mime, err = h.media.Open(r.Context(), id)
	}
	if errors.Is(err, media.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "tidak ditemukan")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	w.Header().Set("Content-Type", mime)
	http.ServeFile(w, r, path)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	authed, err := h.authed(r)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	p := parseListParams(r)
	data, total, err := h.svc.List(r.Context(), chi.URLParam(r, "contentType"), p, authed)
	if err != nil {
		respondErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data": data,
		"meta": map[string]any{"page": p.Page, "pageSize": p.PageSize, "total": total},
	})
}

func (h *Handler) getOne(w http.ResponseWriter, r *http.Request) {
	authed, err := h.authed(r)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
		return
	}
	populate := splitCSV(r.URL.Query().Get("populate"))
	obj, err := h.svc.GetOne(r.Context(), chi.URLParam(r, "contentType"), chi.URLParam(r, "idOrSlug"), populate, authed)
	if err != nil {
		respondErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": obj})
}

func parseListParams(r *http.Request) ListParams {
	q := r.URL.Query()
	p := ListParams{
		Filters:  map[string]string{},
		Sort:     q.Get("sort"),
		Page:     atoiDefault(q.Get("page"), 1),
		PageSize: atoiDefault(q.Get("pageSize"), 20),
		Populate: splitCSV(q.Get("populate")),
	}
	// filter[field]=value
	for key, vals := range q {
		if strings.HasPrefix(key, "filter[") && strings.HasSuffix(key, "]") && len(vals) > 0 {
			p.Filters[key[len("filter["):len(key)-1]] = vals[0]
		}
	}
	return p
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := parts[:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

func respondErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "tidak ditemukan")
	case errors.Is(err, ErrUnauthorized):
		httpx.Error(w, http.StatusUnauthorized, "perlu API token yang valid")
	default:
		httpx.Error(w, http.StatusInternalServerError, "kesalahan server")
	}
}

// cacheControl is the caching hook for CDN fronting (task 3.1).
// ponytail: fixed 30s public TTL placeholder; swap for ETag/revalidation when
// a CDN is actually wired up.
func cacheControl(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=30")
		next.ServeHTTP(w, r)
	})
}
