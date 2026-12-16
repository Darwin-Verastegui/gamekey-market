// Package testutil contains helpers shared by integration tests.
//
// Every helper reads TEST_DATABASE_URL and refuses any database whose name
// does not end in `_test`, so a test run can never truncate the development or
// production database even if an environment variable is misconfigured.
package testutil

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/db"
)

const defaultTestDatabaseURL = "postgres://gamekey:gamekey@localhost:5433/gamekey_test?sslmode=disable"

// OpenPool connects to the test database and closes the pool when the test
// finishes. `make test` creates the database and applies migrations first.
func OpenPool(t testing.TB) *pgxpool.Pool {
	t.Helper()

	raw := os.Getenv("TEST_DATABASE_URL")
	if strings.TrimSpace(raw) == "" {
		raw = defaultTestDatabaseURL
	}

	cfg, err := pgx.ParseConfig(raw)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	if !strings.HasSuffix(cfg.Database, "_test") {
		t.Fatalf("refusing to run integration tests against database %q: TEST_DATABASE_URL must end in _test", cfg.Database)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.NewPool(ctx, raw)
	if err != nil {
		t.Fatalf("connect to test database (start Postgres with `make db-up`, then run tests via `make test`): %v", err)
	}
	t.Cleanup(pool.Close)

	return pool
}

// Reset empties every application table between tests. goose_db_version is
// left untouched so migrations stay applied.
func Reset(t testing.TB, pool *pgxpool.Pool) {
	t.Helper()

	// The table list is hardcoded on purpose; tests never build SQL from input.
	const truncateSQL = `
		TRUNCATE TABLE
			order_items, game_keys, orders, offers, products,
			sellers, platforms, banners, users
		RESTART IDENTITY CASCADE`

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if _, err := pool.Exec(ctx, truncateSQL); err != nil {
		t.Fatalf("reset test database: %v", err)
	}
}
