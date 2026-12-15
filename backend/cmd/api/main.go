package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/config"
	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/db"
	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/health"
	platformmw "github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/middleware"
	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	// SIGTERM is sent by hosting platforms (e.g. Render) during deploys.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var pool *pgxpool.Pool
	if cfg.DatabaseURL != "" {
		p, err := db.NewPool(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer p.Close()
		pool = p
		slog.Info("connected to postgres")
	} else {
		slog.Warn("DATABASE_URL is not set; starting without a database")
	}

	router := chi.NewRouter()
	router.Use(chimw.RequestID, chimw.RealIP, chimw.Logger, chimw.Recoverer)
	router.Use(platformmw.CORS(cfg.CORSAllowedOrigins))

	liveness := health.NewLivenessHandler(pool)
	readiness := health.NewReadinessHandler(pool)

	// Bare /health is for infrastructure checks (Render) and must stay up even
	// when the database is asleep. /api/health is the readiness check used by
	// the frontend and reports 503 when the database is unreachable.
	router.Get("/health", liveness.ServeHTTP)
	router.Route("/api", func(api chi.Router) {
		api.Get("/health", readiness.ServeHTTP)
	})

	// Keep every response — including routing errors — in the standard shape.
	router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		web.WriteError(w, http.StatusNotFound, "not_found", "Resource not found")
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		web.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("api listening", "port", cfg.Port, "env", cfg.Env)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		slog.Info("shutting down api")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
