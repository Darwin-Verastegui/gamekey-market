// Package health exposes the liveness endpoint. It is also used to wake the
// free-tier backend and to check that the database is reachable.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/web"
)

type Handler struct {
	db *pgxpool.Pool
}

// NewHandler accepts a nil pool so the API can start (and tests can run)
// without a database; health then reports "not_configured".
func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

type response struct {
	Status string `json:"status"`
	DB     string `json:"db"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	dbStatus := "not_configured"
	status := http.StatusOK
	overall := "ok"

	if h.db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := h.db.Ping(ctx); err != nil {
			dbStatus = "error"
			status = http.StatusServiceUnavailable
			overall = "degraded"
		} else {
			dbStatus = "ok"
		}
	}

	web.WriteJSON(w, status, response{Status: overall, DB: dbStatus})
}
