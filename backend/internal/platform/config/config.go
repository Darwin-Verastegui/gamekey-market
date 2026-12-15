package config

import (
	"os"
	"strings"
)

// Config holds all runtime settings, loaded from environment variables.
// Defaults are tuned for local development so `go run ./cmd/api` works
// without any setup once the Docker Postgres is running.
type Config struct {
	Env         string
	Port        string
	DatabaseURL string
	// CORSAllowedOrigins is the exact list of browser origins allowed to call
	// the API. In development that is the Vite dev server; in production it is
	// the deployed frontend (Vercel). Comma-separated via
	// CORS_ALLOWED_ORIGINS.
	CORSAllowedOrigins []string
	JWTSecret          string
}

func Load() Config {
	return Config{
		Env:                getEnv("APP_ENV", "development"),
		Port:               getEnv("PORT", "8080"),
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://gamekey:gamekey@localhost:5433/gamekey?sslmode=disable"),
		CORSAllowedOrigins: splitList(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		JWTSecret:          getEnv("JWT_SECRET", ""),
	}
}

// getEnv returns the environment variable when it is set and not blank,
// otherwise the fallback. Blank values are treated as "not set" so that an
// empty line in .env does not silently disable a default.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

// splitList turns "https://a.example, https://b.example" into a trimmed,
// empty-free slice. Comma-separated env vars are easier to manage across
// platforms than indexed variables (CORS_ORIGIN_1, CORS_ORIGIN_2, ...).
func splitList(value string) []string {
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}
