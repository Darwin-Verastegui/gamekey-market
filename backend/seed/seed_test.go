package seed_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Darwin-Verastegui/gamekey-market/backend/internal/testutil"
	"github.com/Darwin-Verastegui/gamekey-market/backend/seed"
)

type tableCounts struct {
	platforms int
	regions   int
	sellers   int
	products  int
	offers    int
	banners   int
	keys      int
}

func countRows(t *testing.T, pool *pgxpool.Pool) tableCounts {
	t.Helper()

	ctx := context.Background()
	counts := tableCounts{}

	queries := []struct {
		label string
		query string
		dest  *int
	}{
		{"platforms", `SELECT count(*) FROM platforms`, &counts.platforms},
		{"regions", `SELECT count(*) FROM regions`, &counts.regions},
		{"sellers", `SELECT count(*) FROM sellers`, &counts.sellers},
		{"products", `SELECT count(*) FROM products`, &counts.products},
		{"offers", `SELECT count(*) FROM offers`, &counts.offers},
		{"banners", `SELECT count(*) FROM banners`, &counts.banners},
		{"game_keys", `SELECT count(*) FROM game_keys`, &counts.keys},
	}

	for _, q := range queries {
		if err := pool.QueryRow(ctx, q.query).Scan(q.dest); err != nil {
			t.Fatalf("count %s: %v", q.label, err)
		}
	}

	return counts
}

func TestSeedIsIdempotent(t *testing.T) {
	pool := testutil.OpenPool(t)
	testutil.Reset(t, pool)
	ctx := context.Background()

	first, err := seed.Run(ctx, pool)
	if err != nil {
		t.Fatalf("first seed run: %v", err)
	}
	if first.KeysInserted <= 0 {
		t.Fatalf("first seed inserted %d keys, want > 0", first.KeysInserted)
	}
	firstCounts := countRows(t, pool)

	second, err := seed.Run(ctx, pool)
	if err != nil {
		t.Fatalf("second seed run: %v", err)
	}
	if second.KeysInserted != 0 {
		t.Errorf("second seed inserted %d keys, want 0", second.KeysInserted)
	}

	secondCounts := countRows(t, pool)
	if secondCounts != firstCounts {
		t.Errorf("row counts changed on second seed: first=%+v second=%+v", firstCounts, secondCounts)
	}
}

func TestSeedMeetsCatalogRequirements(t *testing.T) {
	pool := testutil.OpenPool(t)
	testutil.Reset(t, pool)
	ctx := context.Background()

	if _, err := seed.Run(ctx, pool); err != nil {
		t.Fatalf("seed run: %v", err)
	}

	counts := countRows(t, pool)
	if counts.products < 60 || counts.products > 100 {
		t.Errorf("products = %d, want between 60 and 100", counts.products)
	}
	if counts.banners < 3 || counts.banners > 5 {
		t.Errorf("banners = %d, want between 3 and 5", counts.banners)
	}
	if counts.platforms != 4 || counts.regions != 3 || counts.sellers != 5 {
		t.Errorf("reference data = %d platforms, %d regions, %d sellers; want 4, 3, 5",
			counts.platforms, counts.regions, counts.sellers)
	}

	// Every product must have between 2 and 5 offers (SPEC §6).
	var minOffers, maxOffers int
	err := pool.QueryRow(ctx, `
		SELECT COALESCE(MIN(offer_count), 0), COALESCE(MAX(offer_count), 0)
		FROM (
			SELECT count(o.id) AS offer_count
			FROM products p
			LEFT JOIN offers o ON o.product_id = p.id
			GROUP BY p.id
		) per_product`).Scan(&minOffers, &maxOffers)
	if err != nil {
		t.Fatalf("count offers per product: %v", err)
	}
	if minOffers < 2 || maxOffers > 5 {
		t.Errorf("offers per product range = %d..%d, want 2..5", minOffers, maxOffers)
	}

	// Every offer needs stock: at least 4 available keys in the seed.
	var offersWithoutStock int
	err = pool.QueryRow(ctx, `
		SELECT count(*)
		FROM offers o
		WHERE (
			SELECT count(*)
			FROM game_keys k
			WHERE k.offer_id = o.id AND k.status = 'available'
		) < 4`).Scan(&offersWithoutStock)
	if err != nil {
		t.Fatalf("count offers without stock: %v", err)
	}
	if offersWithoutStock != 0 {
		t.Errorf("%d offers have fewer than 4 available keys", offersWithoutStock)
	}

	// "Frostbound Kingdoms" is the example title used in SPEC §4.3 / §8.
	var hasFrostbound bool
	err = pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM products WHERE name = $1)`, "Frostbound Kingdoms").Scan(&hasFrostbound)
	if err != nil {
		t.Fatalf("check Frostbound Kingdoms: %v", err)
	}
	if !hasFrostbound {
		t.Error("seed catalog does not contain Frostbound Kingdoms")
	}

	// pg_trgm must be installed and usable (SPEC §8).
	var similarity float64
	err = pool.QueryRow(ctx, `SELECT similarity('Frostbound Kingdoms', 'Frostbound Kingdm')`).Scan(&similarity)
	if err != nil {
		t.Fatalf("pg_trgm similarity query failed: %v", err)
	}
	if similarity <= 0.3 {
		t.Errorf("similarity = %v, want > 0.3", similarity)
	}
}

func TestSchemaHasRLSAndRequiredIndexes(t *testing.T) {
	pool := testutil.OpenPool(t)
	ctx := context.Background()

	tables := []string{
		"users", "platforms", "regions", "products", "sellers",
		"offers", "game_keys", "banners", "orders", "order_items",
	}
	for _, table := range tables {
		var enabled bool
		err := pool.QueryRow(ctx, `
			SELECT relrowsecurity
			FROM pg_class
			WHERE relname = $1 AND relnamespace = 'public'::regnamespace`,
			table).Scan(&enabled)
		if err != nil {
			t.Fatalf("check RLS on %s: %v", table, err)
		}
		if !enabled {
			t.Errorf("row level security is not enabled on %s", table)
		}
	}

	indexes := []string{
		"products_name_trgm_idx",
		"products_platform_region_idx",
		"offers_product_price_idx",
		"game_keys_offer_status_idx",
		"orders_user_created_idx",
	}
	for _, index := range indexes {
		var exists bool
		err := pool.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, "public."+index).Scan(&exists)
		if err != nil {
			t.Fatalf("check index %s: %v", index, err)
		}
		if !exists {
			t.Errorf("required index %s is missing", index)
		}
	}
}
