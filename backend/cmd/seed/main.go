// Command seed loads fictional catalog data into the database.
//
// The actual seed data arrives with the database slice (Step 1). For now it
// is a working placeholder so `make seed` does not fail.
package main

import (
	"log/slog"
)

func main() {
	slog.Info("seed: no seed data yet (arrives with the database slice)")
}
