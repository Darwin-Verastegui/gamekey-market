// Package seed builds the fictional demo catalog and loads it into Postgres.
package seed

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

type Platform struct {
	Slug string
	Name string
}

type Region struct {
	Code string
	Name string
}

type Seller struct {
	Name   string
	Rating string // numeric(2,1) passed as text, e.g. "4.8"
}

type Key struct {
	Value string
}

type Offer struct {
	SellerName string
	PriceCents int
	Keys       []Key
}

type Product struct {
	Slug           string
	Name           string
	Description    string
	Type           string
	Genre          string
	CoverURL       string
	PlatformSlug   string
	RegionCode     string
	ReleaseDate    string // YYYY-MM-DD
	ListPriceCents int
	SalesCount     int
	Offers         []Offer
}

type Banner struct {
	ID       string
	Title    string
	Subtitle string
	ImageURL string
	LinkURL  string
	Position int
}

type Catalog struct {
	Platforms []Platform
	Regions   []Region
	Sellers   []Seller
	Products  []Product
	Banners   []Banner
}

type titleSeed struct {
	name        string
	genre       string
	productType string
	basePrice   int // cents
	tagline     string
}

// titleSeeds are original fictional titles (no third-party IP). Each title
// is expanded into three products: one per region on rotating platforms.
var titleSeeds = []titleSeed{
	{"Frostbound Kingdoms", "RPG", "game", 5999, "Reclaim a frozen realm in this sprawling role-playing adventure"},
	{"Neon Drift Racers", "Sports", "game", 3999, "Race glowing supercars through rain-slick city circuits"},
	{"Shadowglass Manor", "Horror", "game", 4999, "Survive a night inside a mansion of mirrors and secrets"},
	{"Starforge Tactics", "Strategy", "game", 2999, "Command a fleet of orbital shipyards in turn-based battles"},
	{"Emberfall Chronicles", "RPG", "game", 5499, "Gather a band of wanderers to relight a dying kingdom"},
	{"Pixel Pioneers", "Simulation", "game", 2499, "Build a cozy settlement one tiny block at a time"},
	{"Hollow Tide", "Horror", "game", 4499, "Explore a flooded town where the water remembers everything"},
	{"Skyward Aces", "Action", "game", 3499, "Dogfight through floating islands in fast arcade combat"},
	{"Verdant Realms", "Adventure", "game", 4599, "Chart forgotten forests and befriend the creatures within"},
	{"Ironclad Arena", "Action", "game", 2999, "Forge a champion and battle in mechanical colosseums"},
	{"Quantum Heist", "Strategy", "game", 3999, "Plan impossible robberies across shifting timelines"},
	{"Moonlit Harbor", "Adventure", "game", 2799, "Solve seaside mysteries under a silver moon"},
	{"Riftwalkers", "RPG", "game", 5299, "Jump between fractured worlds and rewrite their fate"},
	{"Solar Circuit", "Simulation", "game", 3299, "Design and manage a bustling orbital station"},
	{"Crimson Bastion", "Strategy", "game", 3599, "Defend a mountain fortress against relentless sieges"},
	{"Echoes of Arcadia", "Adventure", "game", 4799, "Uncover the songs of a vanished civilisation"},
	{"Turbo Sprout", "Sports", "game", 1999, "Race pint-sized karts across garden-sized tracks"},
	{"Dreadwood Hollow", "Horror", "game", 4299, "Follow lanterns into a forest that whispers your name"},
	{"Aether Smith", "Simulation", "game", 2899, "Craft enchanted tools for a village of inventors"},
	{"Bladestorm Legends", "Action", "game", 3999, "Master fluid swordplay in a mythic tournament"},
	{"Frostbound Kingdoms: Northern Keep", "RPG", "dlc", 1999, "Expand the saga with snowy strongholds and new allies"},
	{"Neon Drift Racers: Midnight Circuit", "Sports", "dlc", 1499, "Add night-time circuits and neon liveries to your garage"},
	{"Starter Adventures Bundle", "Adventure", "bundle", 6999, "Three hand-picked adventure worlds for new explorers"},
	{"Strategy Master Collection", "Strategy", "bundle", 7999, "A treasury of tactics, builders and grand campaigns"},
}

// BuildCatalog returns the same catalog every time it is called: all values
// are derived from index arithmetic or hashes, never from random numbers.
// That is what makes the seed idempotent.
func BuildCatalog() Catalog {
	platforms := []Platform{
		{Slug: "pc", Name: "PC"},
		{Slug: "xbox", Name: "Xbox"},
		{Slug: "playstation", Name: "PlayStation"},
		{Slug: "switch", Name: "Switch"},
	}
	regions := []Region{
		{Code: "GLOBAL", Name: "Global"},
		{Code: "EU", Name: "Europe"},
		{Code: "US", Name: "United States"},
	}
	sellers := []Seller{
		{Name: "KeyVault", Rating: "4.8"},
		{Name: "PixelDeals", Rating: "4.5"},
		{Name: "Nova Keys", Rating: "4.6"},
		{Name: "Arcade Box", Rating: "4.2"},
		{Name: "LootLine", Rating: "4.7"},
	}

	catalog := Catalog{
		Platforms: platforms,
		Regions:   regions,
		Sellers:   sellers,
		Banners:   banners(),
	}

	startDate := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	for i, title := range titleSeeds {
		baseSlug := slugify(title.name)
		// Three regional/platform variants per title: 24 * 3 = 72 products.
		for v := 0; v < 3; v++ {
			platform := platforms[(i+v)%len(platforms)]
			region := regions[v]
			slug := baseSlug + "-" + platform.Slug + "-" + strings.ToLower(region.Code)

			product := Product{
				Slug:           slug,
				Name:           title.name,
				Description:    fmt.Sprintf("%s. A fictional %s %s created for the gamekey-market demo.", title.tagline, strings.ToLower(title.genre), title.productType),
				Type:           title.productType,
				Genre:          title.genre,
				CoverURL:       "/covers/" + slug + ".svg",
				PlatformSlug:   platform.Slug,
				RegionCode:     region.Code,
				ReleaseDate:    startDate.AddDate(0, 0, i*19+v*7).Format("2006-01-02"),
				ListPriceCents: title.basePrice,
				SalesCount:     40 + (i*137+v*89)%4000,
			}

			offerCount := 2 + (i+v)%4 // 2..5 offers per product
			for j := 0; j < offerCount; j++ {
				seller := sellers[(i+v+j)%len(sellers)]
				discountPct := 60 + (i*7+v*13+j*11)%36 // 60..95% of list price
				price := title.basePrice * discountPct / 100
				price = price - price%100 + 99 // end in .99
				if price >= title.basePrice {
					price -= 100
				}

				keyCount := 4 + (i*3+v*5+j*7)%7 // 4..10 keys per offer
				keys := make([]Key, 0, keyCount)
				for k := 0; k < keyCount; k++ {
					keys = append(keys, Key{Value: keyValue(slug, seller.Name, k)})
				}

				product.Offers = append(product.Offers, Offer{
					SellerName: seller.Name,
					PriceCents: price,
					Keys:       keys,
				})
			}

			catalog.Products = append(catalog.Products, product)
		}
	}

	return catalog
}

// banners use fixed UUIDs because the table has no natural unique key.
func banners() []Banner {
	return []Banner{
		{
			ID:       "9b0d6c2a-0001-4a01-8a01-000000000001",
			Title:    "Winter Game Fest",
			Subtitle: "Up to 45% off frozen favourites",
			ImageURL: "/covers/banner-winter-game-fest.svg",
			LinkURL:  "/products",
			Position: 1,
		},
		{
			ID:       "9b0d6c2a-0002-4a01-8a01-000000000002",
			Title:    "New Arrivals",
			Subtitle: "Fresh worlds just landed in the store",
			ImageURL: "/covers/banner-new-arrivals.svg",
			LinkURL:  "/products?sort=newest",
			Position: 2,
		},
		{
			ID:       "9b0d6c2a-0003-4a01-8a01-000000000003",
			Title:    "RPG Quests",
			Subtitle: "Epic journeys await at tiny prices",
			ImageURL: "/covers/banner-rpg-quests.svg",
			LinkURL:  "/products?type=game",
			Position: 3,
		},
		{
			ID:       "9b0d6c2a-0004-4a01-8a01-000000000004",
			Title:    "Weekend Deals",
			Subtitle: "Grab the biggest discounts before Monday",
			ImageURL: "/covers/banner-weekend-deals.svg",
			LinkURL:  "/products",
			Position: 4,
		},
	}
}

// keyValue produces a deterministic, unique-looking demo key in the familiar
// XXXXX-XXXXX-XXXXX-XXXXX format (prefixed with GKM-).
func keyValue(slug, seller string, index int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d", slug, seller, index)))
	h := strings.ToUpper(hex.EncodeToString(sum[:]))[:20]
	return "GKM-" + h[0:5] + "-" + h[5:10] + "-" + h[10:15] + "-" + h[15:20]
}

// slugify lowercases text and replaces any run of non-alphanumeric characters
// with a single dash.
func slugify(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.TrimRight(b.String(), "-")
}
