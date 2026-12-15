// Package health exposes liveness and readiness endpoints. They are also used
// to wake the free-tier backend and to check that the database is reachable.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/web"
)

type Handler struct {
	db             *pgxpool.Pool
	failWhenDBDown bool
}

// NewLivenessHandler reports whether the API process is running. It always
// answers 200 (the body still includes the database status) and is the right
// target for platform health checks: a sleeping free-tier database must not
// cause the service to be restarted.
func NewLivenessHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

// NewReadinessHandler reports whether the API can serve real traffic. It
// answers 503 when the database is unreachable, so the frontend can show an
// honest error instead of a false "ok".
func NewReadinessHandler(db *pgxpool.Pool) *Handler {
	return &Handler{db: db, failWhenDBDown: true}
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
			overall = "degraded"
			if h.failWhenDBDown {
				status = http.StatusServiceUnavailable
			}
		} else {
			dbStatus = "ok"
		}
	}

	web.WriteJSON(w, status, response{Status: overall, DB: dbStatus})
}
