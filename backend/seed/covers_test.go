package seed_test

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/Darwin-Verastegui/gamekey-market/backend/seed"
)

// TestCommittedCoversMatchGenerator guards the static placeholder art:
// every generated SVG must be committed under frontend/public/covers, must be
// well-formed XML, and must match what the generator produces today.
func TestCommittedCoversMatchGenerator(t *testing.T) {
	generatedDir := t.TempDir()
	count, err := seed.WriteCovers(generatedDir)
	if err != nil {
		t.Fatalf("generate covers: %v", err)
	}

	catalog := seed.BuildCatalog()
	wantCount := len(catalog.Products) + len(catalog.Banners)
	if count != wantCount {
		t.Fatalf("generated %d files, want %d (products + banners)", count, wantCount)
	}

	entries, err := os.ReadDir(generatedDir)
	if err != nil {
		t.Fatalf("read generated covers: %v", err)
	}
	if len(entries) != count {
		t.Fatalf("generated directory has %d entries, want %d", len(entries), count)
	}

	committedDir := filepath.Join("..", "..", "frontend", "public", "covers")
	committedEntries, err := os.ReadDir(committedDir)
	if err != nil {
		t.Fatalf("read committed covers from %s (run `make covers`): %v", committedDir, err)
	}
	if len(committedEntries) != count {
		t.Errorf("committed covers count = %d, want %d; run `make covers` and commit the result", len(committedEntries), count)
	}

	for _, entry := range entries {
		name := entry.Name()

		generated, err := os.ReadFile(filepath.Join(generatedDir, name))
		if err != nil {
			t.Fatalf("read generated %s: %v", name, err)
		}
		if !isWellFormedXML(generated) {
			t.Errorf("generated %s is not well-formed XML", name)
		}

		committed, err := os.ReadFile(filepath.Join(committedDir, name))
		if err != nil {
			t.Errorf("missing committed cover %s; run `make covers` and commit frontend/public/covers", name)
			continue
		}
		if !bytes.Equal(generated, committed) {
			t.Errorf("committed cover %s is out of date; run `make covers` and commit the result", name)
		}
	}
}

func isWellFormedXML(data []byte) bool {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := decoder.Token()
		if err == io.EOF {
			return true
		}
		if err != nil {
			return false
		}
	}
}
