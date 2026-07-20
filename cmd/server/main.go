package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // registers pgx5:// driver
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"golang.org/x/sync/errgroup"

	"github.com/aegis/gocms/internal/admin"
	"github.com/aegis/gocms/internal/apitoken"
	"github.com/aegis/gocms/internal/content"
	"github.com/aegis/gocms/internal/delivery"
	"github.com/aegis/gocms/internal/media"
	"github.com/aegis/gocms/internal/permission"
	"github.com/aegis/gocms/internal/platform/config"
	"github.com/aegis/gocms/internal/platform/database"
	"github.com/aegis/gocms/internal/platform/httpx"
	"github.com/aegis/gocms/internal/schema"
	"github.com/aegis/gocms/internal/setting"
	"github.com/aegis/gocms/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Subcommand: `go run ./cmd/server migrate up|down`
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		dir := "up"
		if len(os.Args) > 2 {
			dir = os.Args[2]
		}
		if err := runMigrate(cfg.DatabaseURL, dir); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		log.Printf("migrate %s: ok", dir)
		return
	}

	// Subcommand: `server seed-admin` (reads ADMIN_EMAIL / ADMIN_PASSWORD)
	if len(os.Args) > 1 && os.Args[1] == "seed-admin" {
		if err := runSeedAdmin(cfg); err != nil {
			log.Fatalf("seed-admin: %v", err)
		}
		log.Print("seed-admin: ok")
		return
	}

	if err := runServer(cfg); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func runSeedAdmin(cfg config.Config) error {
	email := os.Getenv("ADMIN_EMAIL")
	password := os.Getenv("ADMIN_PASSWORD")
	if email == "" || password == "" {
		return fmt.Errorf("ADMIN_EMAIL and ADMIN_PASSWORD are required")
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	permSvc := permission.NewService(permission.NewPostgresRepository(pool), cfg.JWTSecret)
	return permSvc.SeedAdmin(ctx, email, password)
}

func runServer(cfg config.Config) error {
	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	entryRepo := content.NewPostgresRepository(pool)
	schemaSvc := schema.NewService(schema.NewPostgresRepository(pool))
	contentSvc := content.NewService(entryRepo, schemaSvc)
	permSvc := permission.NewService(permission.NewPostgresRepository(pool), cfg.JWTSecret)
	mediaSvc, err := media.NewService(media.NewPostgresRepository(pool), cfg.MediaDir)
	if err != nil {
		return err
	}
	settingSvc := setting.NewService(setting.NewPostgresRepository(pool))
	tokenSvc := apitoken.NewService(apitoken.NewPostgresRepository(pool))
	adminH := admin.New(schemaSvc, contentSvc, permSvc, mediaSvc, settingSvc, tokenSvc)
	deliveryH := delivery.New(delivery.NewService(entryRepo, schemaSvc), mediaSvc, tokenSvc, settingSvc)

	// Management API — auth-guarded from Fase 5.
	mgmt := chi.NewRouter()
	mgmt.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)
	mgmt.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mgmt.Mount("/admin", adminH.Routes())

	// Delivery API — public, read-only, on its own port for CDN fronting (aturan #7).
	pub := chi.NewRouter()
	pub.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)
	pub.Mount("/api", deliveryH.Routes())

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error { return serve(gctx, "management", cfg.Port, mgmt) })
	g.Go(func() error { return serve(gctx, "delivery", cfg.DeliveryPort, pub) })
	return g.Wait()
}

func serve(ctx context.Context, name, port string, h http.Handler) error {
	srv := &http.Server{Addr: ":" + port, Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	log.Printf("%s API listening on :%s", name, port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("%s server: %w", name, err)
	}
	return nil
}

func runMigrate(dbURL, dir string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("open migration source: %w", err)
	}

	// The pgx/v5 migrate driver registers the pgx5:// scheme.
	dsn := "pgx5://" + strings.TrimPrefix(strings.TrimPrefix(dbURL, "postgres://"), "postgresql://")
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		return fmt.Errorf("init migrate: %w", err)
	}
	defer m.Close()

	switch dir {
	case "up":
		err = m.Up()
	case "down":
		err = m.Down()
	default:
		return fmt.Errorf("unknown direction %q (use up|down)", dir)
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
