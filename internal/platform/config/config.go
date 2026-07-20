package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Config holds runtime configuration read from the environment.
type Config struct {
	DatabaseURL  string
	Port         string // Management API (/admin)
	DeliveryPort string // public read-only Delivery API (/api) — separate port (aturan #7)
	JWTSecret    string // unused until Fase 5 (auth); read now so wiring is stable.
	MediaDir     string // local storage dir for uploaded files (Fase 6)
}

// Load reads config from env. DATABASE_URL is required; the rest have defaults.
func Load() (Config, error) {
	loadDotenv(".env") // ponytail: real env vars win; .env is only a fallback for local dev
	c := Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		Port:         getenv("PORT", "8080"),
		DeliveryPort: getenv("DELIVERY_PORT", "8081"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		MediaDir:     getenv("MEDIA_DIR", "./media-store"),
	}
	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	return c, nil
}

// loadDotenv reads KEY=value lines from path into the environment without
// overriding vars already set. Missing file is not an error. Handles comments,
// blank lines, optional `export`, and surrounding single/double quotes.
func loadDotenv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') && val[len(val)-1] == val[0] {
			val = val[1 : len(val)-1]
		}
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, val)
		}
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
