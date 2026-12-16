-- +goose Up
-- Catalog tables: platforms, regions, sellers, products, offers, banners.
-- Orders, users and keys live in 00003_users_orders_keys.sql.

CREATE TABLE platforms (
    id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text NOT NULL UNIQUE,
    name text NOT NULL
);

CREATE TABLE regions (
    id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text NOT NULL UNIQUE,
    name text NOT NULL
);

CREATE TABLE sellers (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL UNIQUE,
    rating     numeric(2, 1) NOT NULL CHECK (rating >= 0 AND rating <= 5),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- A product is a specific title on a platform in a region.
CREATE TABLE products (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug             text NOT NULL UNIQUE,
    name             text NOT NULL,
    description      text NOT NULL,
    type             text NOT NULL CHECK (type IN ('game', 'dlc', 'bundle')),
    genre            text NOT NULL CHECK (genre IN (
                         'Action', 'Adventure', 'RPG', 'Strategy',
                         'Simulation', 'Horror', 'Sports'
                     )),
    cover_url        text NOT NULL,
    platform_id      uuid NOT NULL REFERENCES platforms(id),
    region_id        uuid NOT NULL REFERENCES regions(id),
    release_date     date NOT NULL,
    list_price_cents integer NOT NULL CHECK (list_price_cents > 0),
    sales_count      integer NOT NULL DEFAULT 0 CHECK (sales_count >= 0),
    created_at       timestamptz NOT NULL DEFAULT now()
);

-- Trigram index for typo-tolerant and partial-name search (SPEC §8).
CREATE INDEX products_name_trgm_idx ON products USING gin (name gin_trgm_ops);
-- Filter index for the store (platform + region filters, SPEC §4.1).
CREATE INDEX products_platform_region_idx ON products (platform_id, region_id);

-- One seller's offer for a product. Stock is derived from game_keys.
CREATE TABLE offers (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id  uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    seller_id   uuid NOT NULL REFERENCES sellers(id),
    price_cents integer NOT NULL CHECK (price_cents > 0),
    active      boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (product_id, seller_id)
);

CREATE INDEX offers_product_price_idx ON offers (product_id, price_cents);

CREATE TABLE banners (
    id        uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title     text NOT NULL,
    subtitle  text NOT NULL DEFAULT '',
    image_url text NOT NULL,
    link_url  text NOT NULL,
    position  integer NOT NULL DEFAULT 0,
    active    boolean NOT NULL DEFAULT true,
    starts_at timestamptz,
    ends_at   timestamptz,
    CHECK (starts_at IS NULL OR ends_at IS NULL OR ends_at > starts_at)
);

-- The app never uses Supabase's auto-generated REST API; all access goes
-- through the Go API as the table owner. RLS with no policies therefore
-- blocks the public anon/authenticated roles completely (SPEC D15).
ALTER TABLE platforms ENABLE ROW LEVEL SECURITY;
ALTER TABLE regions ENABLE ROW LEVEL SECURITY;
ALTER TABLE sellers ENABLE ROW LEVEL SECURITY;
ALTER TABLE products ENABLE ROW LEVEL SECURITY;
ALTER TABLE offers ENABLE ROW LEVEL SECURITY;
ALTER TABLE banners ENABLE ROW LEVEL SECURITY;

-- +goose Down
DROP TABLE IF EXISTS banners;
DROP TABLE IF EXISTS offers;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS sellers;
DROP TABLE IF EXISTS regions;
DROP TABLE IF EXISTS platforms;
