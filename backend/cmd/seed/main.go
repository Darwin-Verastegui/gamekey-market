// Command seed loads the fictional demo catalog into the database.
// It is idempotent: running it again keeps the catalog in sync and never
// duplicates rows or resurrects keys.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/config"
	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/platform/db"
	"github.com/Darwin-Verastegui/gamekey-market/backend/seed"
)

func main() {
	if err := run(); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	summary, err := seed.Run(ctx, pool)
	if err != nil {
		return err
	}

	slog.Info("seed complete",
		"platforms", summary.Platforms,
		"regions", summary.Regions,
		"sellers", summary.Sellers,
		"products", summary.Products,
		"offers", summary.Offers,
		"banners", summary.Banners,
		"keys_inserted", summary.KeysInserted,
	)
	return nil
}
