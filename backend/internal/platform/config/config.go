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
	CORSOrigin  string
	JWTSecret   string
}

func Load() Config {
	return Config{
		Env:         getEnv("APP_ENV", "development"),
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://gamekey:gamekey@localhost:5433/gamekey?sslmode=disable"),
		CORSOrigin:  getEnv("CORS_ORIGIN", "http://localhost:5173"),
		JWTSecret:   getEnv("JWT_SECRET", ""),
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
