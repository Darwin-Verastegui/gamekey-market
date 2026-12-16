package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Summary reports what the seed wrote. KeysInserted only counts rows that
// were actually new, which is how tests prove idempotency.
type Summary struct {
	Platforms    int
	Regions      int
	Sellers      int
	Products     int
	Offers       int
	Banners      int
	KeysInserted int64
}

// Run loads the fictional catalog in a single transaction.
//
// It is idempotent:
//   - catalog rows (platforms, regions, sellers, products, offers, banners)
//     are upserted by their natural keys, so re-running keeps them in sync;
//   - game keys are inserted with ON CONFLICT DO NOTHING on the deterministic
//     key_value, so re-running never duplicates or resurrects sold keys.
func Run(ctx context.Context, pool *pgxpool.Pool) (Summary, error) {
	catalog := BuildCatalog()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return Summary{}, fmt.Errorf("begin seed transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op after a successful commit

	platformIDs, err := upsertPlatforms(ctx, tx, catalog.Platforms)
	if err != nil {
		return Summary{}, err
	}
	regionIDs, err := upsertRegions(ctx, tx, catalog.Regions)
	if err != nil {
		return Summary{}, err
	}
	sellerIDs, err := upsertSellers(ctx, tx, catalog.Sellers)
	if err != nil {
		return Summary{}, err
	}
	if err := upsertBanners(ctx, tx, catalog.Banners); err != nil {
		return Summary{}, err
	}

	summary := Summary{
		Platforms: len(catalog.Platforms),
		Regions:   len(catalog.Regions),
		Sellers:   len(catalog.Sellers),
		Banners:   len(catalog.Banners),
	}

	offerIDs := make([]string, 0, len(catalog.Products)*3)
	keyValues := make([]string, 0, len(catalog.Products)*30)

	for _, product := range catalog.Products {
		productID, err := upsertProduct(ctx, tx, product, platformIDs[product.PlatformSlug], regionIDs[product.RegionCode])
		if err != nil {
			return Summary{}, fmt.Errorf("upsert product %q: %w", product.Slug, err)
		}
		summary.Products++

		for _, offer := range product.Offers {
			offerID, err := upsertOffer(ctx, tx, productID, sellerIDs[offer.SellerName], offer.PriceCents)
			if err != nil {
				return Summary{}, fmt.Errorf("upsert offer for %q from %q: %w", product.Slug, offer.SellerName, err)
			}
			summary.Offers++

			for _, key := range offer.Keys {
				offerIDs = append(offerIDs, offerID)
				keyValues = append(keyValues, key.Value)
			}
		}
	}

	keysInserted, err := insertKeys(ctx, tx, offerIDs, keyValues)
	if err != nil {
		return Summary{}, err
	}
	summary.KeysInserted = keysInserted

	if err := tx.Commit(ctx); err != nil {
		return Summary{}, fmt.Errorf("commit seed transaction: %w", err)
	}

	return summary, nil
}

func upsertPlatforms(ctx context.Context, tx pgx.Tx, platforms []Platform) (map[string]string, error) {
	ids := make(map[string]string, len(platforms))
	for _, p := range platforms {
		var id string
		err := tx.QueryRow(ctx, `
			INSERT INTO platforms (slug, name)
			VALUES ($1, $2)
			ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
			RETURNING id::text`,
			p.Slug, p.Name).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("upsert platform %q: %w", p.Slug, err)
		}
		ids[p.Slug] = id
	}
	return ids, nil
}

func upsertRegions(ctx context.Context, tx pgx.Tx, regions []Region) (map[string]string, error) {
	ids := make(map[string]string, len(regions))
	for _, r := range regions {
		var id string
		err := tx.QueryRow(ctx, `
			INSERT INTO regions (code, name)
			VALUES ($1, $2)
			ON CONFLICT (code) DO UPDATE SET name = EXCLUDED.name
			RETURNING id::text`,
			r.Code, r.Name).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("upsert region %q: %w", r.Code, err)
		}
		ids[r.Code] = id
	}
	return ids, nil
}

func upsertSellers(ctx context.Context, tx pgx.Tx, sellers []Seller) (map[string]string, error) {
	ids := make(map[string]string, len(sellers))
	for _, s := range sellers {
		var id string
		err := tx.QueryRow(ctx, `
			INSERT INTO sellers (name, rating)
			VALUES ($1, $2::numeric)
			ON CONFLICT (name) DO UPDATE SET rating = EXCLUDED.rating
			RETURNING id::text`,
			s.Name, s.Rating).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("upsert seller %q: %w", s.Name, err)
		}
		ids[s.Name] = id
	}
	return ids, nil
}

func upsertBanners(ctx context.Context, tx pgx.Tx, banners []Banner) error {
	for _, b := range banners {
		_, err := tx.Exec(ctx, `
			INSERT INTO banners (id, title, subtitle, image_url, link_url, position, active, starts_at, ends_at)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, true, NULL, NULL)
			ON CONFLICT (id) DO UPDATE SET
				title = EXCLUDED.title,
				subtitle = EXCLUDED.subtitle,
				image_url = EXCLUDED.image_url,
				link_url = EXCLUDED.link_url,
				position = EXCLUDED.position,
				active = EXCLUDED.active,
				starts_at = EXCLUDED.starts_at,
				ends_at = EXCLUDED.ends_at`,
			b.ID, b.Title, b.Subtitle, b.ImageURL, b.LinkURL, b.Position)
		if err != nil {
			return fmt.Errorf("upsert banner %q: %w", b.Title, err)
		}
	}
	return nil
}

func upsertProduct(ctx context.Context, tx pgx.Tx, p Product, platformID, regionID string) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO products (
			slug, name, description, type, genre, cover_url,
			platform_id, region_id, release_date, list_price_cents, sales_count
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7::uuid, $8::uuid, $9::date, $10, $11)
		ON CONFLICT (slug) DO UPDATE SET
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			type = EXCLUDED.type,
			genre = EXCLUDED.genre,
			cover_url = EXCLUDED.cover_url,
			platform_id = EXCLUDED.platform_id,
			region_id = EXCLUDED.region_id,
			release_date = EXCLUDED.release_date,
			list_price_cents = EXCLUDED.list_price_cents,
			sales_count = EXCLUDED.sales_count
		RETURNING id::text`,
		p.Slug, p.Name, p.Description, p.Type, p.Genre, p.CoverURL,
		platformID, regionID, p.ReleaseDate, p.ListPriceCents, p.SalesCount,
	).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func upsertOffer(ctx context.Context, tx pgx.Tx, productID, sellerID string, priceCents int) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO offers (product_id, seller_id, price_cents, active)
		VALUES ($1::uuid, $2::uuid, $3, true)
		ON CONFLICT (product_id, seller_id) DO UPDATE SET
			price_cents = EXCLUDED.price_cents,
			active = EXCLUDED.active
		RETURNING id::text`,
		productID, sellerID, priceCents).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

// insertKeys writes all keys in one statement using unnest, which keeps the
// round trips low against the hosted database. Existing key_values are
// ignored so re-running the seed never duplicates or resurrects keys.
func insertKeys(ctx context.Context, tx pgx.Tx, offerIDs, keyValues []string) (int64, error) {
	if len(offerIDs) == 0 {
		return 0, nil
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO game_keys (offer_id, key_value)
		SELECT offer_id::uuid, key_value
		FROM unnest($1::text[], $2::text[]) AS t(offer_id, key_value)
		ON CONFLICT (key_value) DO NOTHING`,
		offerIDs, keyValues)
	if err != nil {
		return 0, fmt.Errorf("insert game keys: %w", err)
	}
	return tag.RowsAffected(), nil
}
