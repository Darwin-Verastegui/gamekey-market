package seed

import (
	"crypto/sha256"
	"fmt"
	"html"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type coverPalette struct {
	from   string
	to     string
	accent string
}

// genrePalettes give each genre a recognisable colour pair. They are original
// placeholder art colours, not taken from any real game or brand.
var genrePalettes = map[string]coverPalette{
	"Action":     {from: "#1b2340", to: "#8f2d56", accent: "#ffb703"},
	"Adventure":  {from: "#0f3d3e", to: "#2a7f62", accent: "#ffd166"},
	"RPG":        {from: "#24104a", to: "#6d28d9", accent: "#f4c95d"},
	"Strategy":   {from: "#0b2545", to: "#1d4e89", accent: "#7bdff2"},
	"Simulation": {from: "#1f3b2c", to: "#4f772d", accent: "#e9c46a"},
	"Horror":     {from: "#151515", to: "#4a1c40", accent: "#e63946"},
	"Sports":     {from: "#0b132b", to: "#1c5d99", accent: "#ff9f1c"},
}

var defaultPalette = coverPalette{from: "#1b2340", to: "#374785", accent: "#ffd166"}

var bannerPalettes = []coverPalette{
	{from: "#0b2545", to: "#1d4e89", accent: "#ffd166"},
	{from: "#2b1b4d", to: "#b33a62", accent: "#ffb703"},
	{from: "#0f3d3e", to: "#2a7f62", accent: "#ffd166"},
	{from: "#1a1423", to: "#6d28d9", accent: "#7bdff2"},
}

// WriteCovers generates the static SVG placeholder art for every product and
// banner in the catalog into dir. It returns the number of files written.
//
// The output is deterministic (colours and shapes are derived from the slug
// and a hash), so re-running it produces identical files. The generated SVGs
// are committed under frontend/public/covers so no image service is needed.
func WriteCovers(dir string) (int, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, fmt.Errorf("create covers directory: %w", err)
	}

	catalog := BuildCatalog()
	written := 0

	for _, product := range catalog.Products {
		file := product.Slug + ".svg"
		content := productCoverSVG(product)
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
			return written, fmt.Errorf("write cover %q: %w", file, err)
		}
		written++
	}

	for _, banner := range catalog.Banners {
		file := path.Base(banner.ImageURL)
		if !strings.HasSuffix(file, ".svg") {
			return written, fmt.Errorf("banner %q image must be an .svg file, got %q", banner.Title, banner.ImageURL)
		}
		content := bannerSVG(banner)
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
			return written, fmt.Errorf("write banner %q: %w", file, err)
		}
		written++
	}

	return written, nil
}

// productCoverSVG returns a 600x800 portrait SVG: a gradient background with
// a couple of geometric accents, the title and its genre/platform/region.
func productCoverSVG(p Product) string {
	palette, ok := genrePalettes[p.Genre]
	if !ok {
		palette = defaultPalette
	}

	h := sha256.Sum256([]byte(p.Slug))
	cx1 := 120 + int(h[0])%360
	cy1 := 90 + int(h[1])%230
	r1 := 110 + int(h[2])%90
	cx2 := 60 + int(h[3])%480
	cy2 := 80 + int(h[4])%240
	r2 := 50 + int(h[5])%70

	titleLines := wrapTitle(p.Name, 14)
	fontSize := 48
	if len(titleLines) >= 3 {
		fontSize = 38
	}
	lineHeight := fontSize + 10
	firstLineY := 580
	if len(titleLines) >= 3 {
		firstLineY = 556
	}

	title := html.EscapeString(p.Name)
	var b strings.Builder

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="600" height="800" viewBox="0 0 600 800" role="img" aria-label="%s">`+"\n", title)
	fmt.Fprintf(&b, "  <defs>\n")
	fmt.Fprintf(&b, `    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">`+"\n")
	fmt.Fprintf(&b, `      <stop offset="0" stop-color="%s"/>`+"\n", palette.from)
	fmt.Fprintf(&b, `      <stop offset="1" stop-color="%s"/>`+"\n", palette.to)
	fmt.Fprintf(&b, "    </linearGradient>\n")
	fmt.Fprintf(&b, "  </defs>\n")
	fmt.Fprintf(&b, `  <rect width="600" height="800" fill="url(#bg)"/>`+"\n")
	fmt.Fprintf(&b, `  <circle cx="%d" cy="%d" r="%d" fill="%s" opacity="0.28"/>`+"\n", cx1, cy1, r1, palette.accent)
	fmt.Fprintf(&b, `  <circle cx="%d" cy="%d" r="%d" fill="#ffffff" opacity="0.08"/>`+"\n", cx2, cy2, r2)
	fmt.Fprintf(&b, `  <polygon points="0,400 600,250 600,440 0,560" fill="#ffffff" opacity="0.06"/>`+"\n")
	fmt.Fprintf(&b, `  <rect x="0" y="440" width="600" height="360" fill="#0b0d17" opacity="0.62"/>`+"\n")
	fmt.Fprintf(&b, `  <text x="48" y="500" font-family="Segoe UI, Arial, sans-serif" font-size="20" font-weight="700" letter-spacing="3" fill="%s">%s</text>`+"\n",
		palette.accent, html.EscapeString(strings.ToUpper(p.Genre)))
	for i, line := range titleLines {
		fmt.Fprintf(&b, `  <text x="48" y="%d" font-family="Segoe UI, Arial, sans-serif" font-size="%d" font-weight="800" fill="#ffffff">%s</text>`+"\n",
			firstLineY+i*lineHeight, fontSize, html.EscapeString(line))
	}
	fmt.Fprintf(&b, `  <text x="48" y="754" font-family="Segoe UI, Arial, sans-serif" font-size="18" letter-spacing="1" fill="#d7dbe7">%s · %s</text>`+"\n",
		html.EscapeString(strings.ToUpper(p.PlatformSlug)), html.EscapeString(p.RegionCode))
	b.WriteString("</svg>\n")

	return b.String()
}

// bannerSVG returns a 1600x500 landscape SVG for a homepage banner.
func bannerSVG(banner Banner) string {
	h := sha256.Sum256([]byte(banner.Title))
	palette := bannerPalettes[int(h[0])%len(bannerPalettes)]
	cx := 1100 + int(h[1])%300
	cy := 120 + int(h[2])%260
	r := 180 + int(h[3])%120

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="500" viewBox="0 0 1600 500" role="img" aria-label="%s">`+"\n", html.EscapeString(banner.Title))
	b.WriteString("  <defs>\n")
	b.WriteString(`    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">` + "\n")
	fmt.Fprintf(&b, `      <stop offset="0" stop-color="%s"/>`+"\n", palette.from)
	fmt.Fprintf(&b, `      <stop offset="1" stop-color="%s"/>`+"\n", palette.to)
	b.WriteString("    </linearGradient>\n")
	b.WriteString("  </defs>\n")
	b.WriteString(`  <rect width="1600" height="500" fill="url(#bg)"/>` + "\n")
	fmt.Fprintf(&b, `  <circle cx="%d" cy="%d" r="%d" fill="%s" opacity="0.3"/>`+"\n", cx, cy, r, palette.accent)
	fmt.Fprintf(&b, `  <circle cx="%d" cy="%d" r="%d" fill="#ffffff" opacity="0.08"/>`+"\n", 1450, 80, 140)
	b.WriteString(`  <polygon points="900,500 1600,120 1600,500" fill="#ffffff" opacity="0.06"/>` + "\n")
	fmt.Fprintf(&b, `  <text x="96" y="240" font-family="Segoe UI, Arial, sans-serif" font-size="72" font-weight="800" fill="#ffffff">%s</text>`+"\n",
		html.EscapeString(banner.Title))
	fmt.Fprintf(&b, `  <text x="96" y="312" font-family="Segoe UI, Arial, sans-serif" font-size="30" fill="#e5e7f0">%s</text>`+"\n",
		html.EscapeString(banner.Subtitle))
	b.WriteString("</svg>\n")

	return b.String()
}

// wrapTitle breaks a name into lines of at most maxChars characters without
// splitting words. A single word longer than maxChars gets its own line.
func wrapTitle(name string, maxChars int) []string {
	words := strings.Fields(name)
	lines := make([]string, 0, len(words))
	current := ""

	for _, word := range words {
		switch {
		case current == "":
			current = word
		case len(current)+1+len(word) <= maxChars:
			current += " " + word
		default:
			lines = append(lines, current)
			current = word
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}
