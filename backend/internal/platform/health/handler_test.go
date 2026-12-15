package health_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/health"
)

type healthBody struct {
	Status string `json:"status"`
	DB     string `json:"db"`
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) healthBody {
	t.Helper()
	var body healthBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body
}

func TestLivenessWithoutDatabase(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	health.NewLivenessHandler(nil).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := decodeBody(t, rec); body.DB != "not_configured" {
		t.Errorf("db = %q, want %q", body.DB, "not_configured")
	}
}

func TestReadinessWithoutDatabase(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)

	health.NewReadinessHandler(nil).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := decodeBody(t, rec); body.DB != "not_configured" {
		t.Errorf("db = %q, want %q", body.DB, "not_configured")
	}
}

func TestLivenessStaysUpWhenDatabaseIsDown(t *testing.T) {
	pool := unreachablePool(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	health.NewLivenessHandler(pool).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("liveness status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := decodeBody(t, rec)
	if body.Status != "degraded" || body.DB != "error" {
		t.Errorf("body = %+v, want status=degraded db=error", body)
	}
}

func TestReadinessFailsWhenDatabaseIsDown(t *testing.T) {
	pool := unreachablePool(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	health.NewReadinessHandler(pool).ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	body := decodeBody(t, rec)
	if body.Status != "degraded" || body.DB != "error" {
		t.Errorf("body = %+v, want status=degraded db=error", body)
	}
}

// unreachablePool returns a lazy pool pointing at a closed local port, so
// Ping fails quickly without needing a real database.
func unreachablePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), "postgres://user:pass@127.0.0.1:1/db?sslmode=disable")
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}
