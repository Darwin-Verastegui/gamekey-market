// Command gencovers writes the original placeholder SVG cover art for the
// seed catalog into a directory (by default frontend/public/covers).
//
// The SVGs are committed so the frontend serves them as static files; re-run
// `make covers` after changing the seed catalog and commit the result.
package main

import (
	"flag"
	"log/slog"
	"os"

	"github.com/Darwin-Verastegui/gamekey-market/backend/seed"
)

func main() {
	out := flag.String("out", "../frontend/public/covers", "directory to write SVG files into")
	flag.Parse()

	count, err := seed.WriteCovers(*out)
	if err != nil {
		slog.Error("generate covers failed", "error", err)
		os.Exit(1)
	}

	slog.Info("covers written", "count", count, "dir", *out)
}
