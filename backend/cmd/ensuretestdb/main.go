// Command ensuretestdb creates the local integration-test database when it
// does not exist yet. `make test` runs it before goose and `go test`.
//
// It refuses any database name that does not end in `_test` so it can never
// touch the development or production database.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const defaultTestDatabaseURL = "postgres://gamekey:gamekey@localhost:5433/gamekey_test?sslmode=disable"

func main() {
	if err := run(); err != nil {
		slog.Error("ensure test database failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	raw := os.Getenv("TEST_DATABASE_URL")
	if strings.TrimSpace(raw) == "" {
		raw = defaultTestDatabaseURL
	}

	cfg, err := pgx.ParseConfig(raw)
	if err != nil {
		return fmt.Errorf("parse TEST_DATABASE_URL: %w", err)
	}
	dbName := cfg.Database
	if !strings.HasSuffix(dbName, "_test") {
		return fmt.Errorf("refusing to manage database %q: TEST_DATABASE_URL database name must end in _test", dbName)
	}

	// Connect to the default maintenance database to ask whether our test
	// database exists. CREATE DATABASE cannot run inside a transaction.
	admin := cfg.Copy()
	admin.Database = "postgres"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.ConnectConfig(ctx, admin)
	if err != nil {
		return fmt.Errorf("connect to postgres (is the database running? try `make db-up`): %w", err)
	}
	defer conn.Close(ctx)

	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, dbName).Scan(&exists); err != nil {
		return fmt.Errorf("check database %q: %w", dbName, err)
	}
	if exists {
		return nil
	}

	// Identifiers cannot be bound as parameters, so quote the validated name
	// with pgx's identifier helper (never string-concatenate raw input).
	createSQL := "CREATE DATABASE " + pgx.Identifier{dbName}.Sanitize()
	if _, err := conn.Exec(ctx, createSQL); err != nil {
		return fmt.Errorf("create database %q: %w", dbName, err)
	}

	slog.Info("created test database", "database", dbName)
	return nil
}
