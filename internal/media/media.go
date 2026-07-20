// Package media handles file uploads: local-disk storage now, S3-compatible
// later (aturan #1 keeps that swap behind the repository/service).
package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp" // register webp decoder for imaging.Decode

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// variantSizes are the max widths generated on upload so consumers can fetch a
// lighter image. "high" is a capped copy; the untouched original is also kept.
var variantSizes = map[string]int{"low": 400, "medium": 1024, "high": 1920}

// MaxSize caps a single upload. ponytail: fixed 10 MiB; make per-field-config
// if real uploads need bigger.
const MaxSize = 10 << 20

var (
	ErrNotFound        = errors.New("media: not found")
	ErrUnsupportedType = errors.New("media: unsupported type")
	ErrTooLarge        = errors.New("media: file too large")
)

// allowed maps a detected MIME type to its file extension. Detection uses
// http.DetectContentType (content sniffing), not the client-supplied name — a
// trust-boundary check, not to be skipped.
var allowed = map[string]string{
	"image/png":       ".png",
	"image/jpeg":      ".jpg",
	"image/gif":       ".gif",
	"image/webp":      ".webp",
	"application/pdf": ".pdf",
}

type Media struct {
	ID        string            `json:"id"`
	Filename  string            `json:"filename"`
	Mime      string            `json:"mime"`
	Size      int64             `json:"size"`
	URL       string            `json:"url"`             // original
	Sizes     map[string]string `json:"sizes,omitempty"` // low/medium/high (images only)
	CreatedAt time.Time         `json:"createdAt"`
}

type Repository interface {
	Create(ctx context.Context, m *Media) error
	GetByID(ctx context.Context, id string) (*Media, error)
	List(ctx context.Context) ([]Media, error)
	Delete(ctx context.Context, id string) error
}

type Service struct {
	repo Repository
	dir  string
}

func NewService(repo Repository, dir string) (*Service, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create media dir: %w", err)
	}
	return &Service{repo: repo, dir: dir}, nil
}

func publicURL(id string) string { return "/api/media/" + id }

func isImage(mime string) bool { return strings.HasPrefix(mime, "image/") }

// variantExt keeps PNG variants as PNG (preserve transparency); everything else
// becomes a lightweight JPEG.
func variantExt(mime string) string {
	if mime == "image/png" {
		return ".png"
	}
	return ".jpg"
}

func (s *Service) variantPath(id, size, ext string) string {
	return filepath.Join(s.dir, id+"_"+size+ext)
}

// decorate fills the public URL(s). Images get size variants; other files just
// the original URL.
func decorate(m *Media) {
	m.URL = publicURL(m.ID)
	if isImage(m.Mime) {
		m.Sizes = map[string]string{
			"low":    publicURL(m.ID) + "?size=low",
			"medium": publicURL(m.ID) + "?size=medium",
			"high":   publicURL(m.ID) + "?size=high",
		}
	}
}

// makeVariants generates the resized copies. Best-effort: failures leave only
// the original (which is always served as a fallback).
// ponytail: JPEG variants for non-PNG lose alpha; use the original for those.
func (s *Service) makeVariants(id string, buf []byte, mime string) {
	if !isImage(mime) {
		return
	}
	img, err := imaging.Decode(bytes.NewReader(buf), imaging.AutoOrientation(true))
	if err != nil {
		return
	}
	ext := variantExt(mime)
	for size, w := range variantSizes {
		v := img
		if img.Bounds().Dx() > w {
			v = imaging.Resize(img, w, 0, imaging.Lanczos)
		}
		_ = imaging.Save(v, s.variantPath(id, size, ext), imaging.JPEGQuality(80))
	}
}

// Upload sniffs the content type, validates it, stores the bytes on disk, and
// records the row. filename is the original client name (label only).
func (s *Service) Upload(ctx context.Context, filename string, r io.Reader) (*Media, error) {
	buf, err := io.ReadAll(io.LimitReader(r, MaxSize+1))
	if err != nil {
		return nil, fmt.Errorf("read upload: %w", err)
	}
	if len(buf) > MaxSize {
		return nil, ErrTooLarge
	}

	mime := http.DetectContentType(buf)
	if _, ok := allowed[mime]; !ok {
		return nil, ErrUnsupportedType
	}

	m := &Media{Filename: filename, Mime: mime, Size: int64(len(buf))}
	if err := s.repo.Create(ctx, m); err != nil {
		return nil, err
	}
	if err := os.WriteFile(s.diskPath(m.ID, mime), buf, 0o644); err != nil {
		_ = s.repo.Delete(ctx, m.ID) // avoid an orphan row on write failure
		return nil, fmt.Errorf("write file: %w", err)
	}
	s.makeVariants(m.ID, buf, mime)
	decorate(m)
	return m, nil
}

func (s *Service) List(ctx context.Context) ([]Media, error) {
	list, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		decorate(&list[i])
	}
	return list, nil
}

// Delete removes the media row and its on-disk file. Missing file is ignored
// (the row is the source of truth). ponytail: does not check whether the media
// is still referenced by content — deleting an in-use image leaves a broken URL.
func (s *Service) Delete(ctx context.Context, id string) error {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err // ErrNotFound propagates
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	_ = os.Remove(s.diskPath(id, m.Mime))
	if isImage(m.Mime) {
		ext := variantExt(m.Mime)
		for size := range variantSizes {
			_ = os.Remove(s.variantPath(id, size, ext))
		}
	}
	return nil
}

// Open returns the on-disk path and MIME for serving the original file.
func (s *Service) Open(ctx context.Context, id string) (string, string, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return "", "", err
	}
	return s.diskPath(id, m.Mime), m.Mime, nil
}

// OpenVariant returns a resized variant's path/MIME, falling back to the
// original if the size is unknown or the variant file is missing.
func (s *Service) OpenVariant(ctx context.Context, id, size string) (string, string, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return "", "", err
	}
	if _, ok := variantSizes[size]; ok && isImage(m.Mime) {
		ext := variantExt(m.Mime)
		p := s.variantPath(id, size, ext)
		if _, statErr := os.Stat(p); statErr == nil {
			mime := "image/jpeg"
			if ext == ".png" {
				mime = "image/png"
			}
			return p, mime, nil
		}
	}
	return s.diskPath(id, m.Mime), m.Mime, nil
}

func (s *Service) diskPath(id, mime string) string {
	return filepath.Join(s.dir, id+allowed[mime])
}

// --- Postgres repository ---

type pgRepo struct{ pool *pgxpool.Pool }

func NewPostgresRepository(pool *pgxpool.Pool) Repository { return &pgRepo{pool: pool} }

func (r *pgRepo) Create(ctx context.Context, m *Media) error {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO media (filename, mime, size) VALUES ($1,$2,$3)
		 RETURNING id, created_at`, m.Filename, m.Mime, m.Size,
	).Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert media: %w", err)
	}
	return nil
}

func (r *pgRepo) GetByID(ctx context.Context, id string) (*Media, error) {
	var m Media
	err := r.pool.QueryRow(ctx,
		`SELECT id, filename, mime, size, created_at FROM media WHERE id = $1`, id,
	).Scan(&m.ID, &m.Filename, &m.Mime, &m.Size, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get media: %w", err)
	}
	return &m, nil
}

func (r *pgRepo) List(ctx context.Context) ([]Media, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, filename, mime, size, created_at FROM media ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list media: %w", err)
	}
	defer rows.Close()
	out := []Media{}
	for rows.Next() {
		var m Media
		if err := rows.Scan(&m.ID, &m.Filename, &m.Mime, &m.Size, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan media: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *pgRepo) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM media WHERE id = $1`, id)
	return err
}
