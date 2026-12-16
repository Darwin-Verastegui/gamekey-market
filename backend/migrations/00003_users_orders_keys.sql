-- +goose Up
-- Accounts, orders and the key inventory.
-- Created after the catalog because order_items and game_keys reference
-- offers/products.

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Emails are stored lowercase; the CHECK makes that rule hold even if a
    -- future code path forgets to normalize. UNIQUE gives case-insensitive
    -- uniqueness because every stored value is already lowercase.
    email         text NOT NULL UNIQUE CHECK (email = lower(email)),
    password_hash text NOT NULL,
    display_name  text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE orders (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid NOT NULL REFERENCES users(id),
    status          text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'paid', 'failed', 'fulfilled')),
    total_cents     integer NOT NULL DEFAULT 0 CHECK (total_cents >= 0),
    payment_ref     text,
    idempotency_key text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, idempotency_key)
);

CREATE INDEX orders_user_created_idx ON orders (user_id, created_at);

-- Product name and price are snapshots so order history survives catalog
-- changes (SPEC §6).
CREATE TABLE order_items (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id         uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    offer_id         uuid NOT NULL REFERENCES offers(id),
    product_id       uuid NOT NULL REFERENCES products(id),
    product_name     text NOT NULL,
    unit_price_cents integer NOT NULL CHECK (unit_price_cents > 0),
    quantity         integer NOT NULL CHECK (quantity > 0)
);

CREATE TABLE game_keys (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id       uuid NOT NULL REFERENCES offers(id) ON DELETE CASCADE,
    key_value      text NOT NULL UNIQUE,
    status         text NOT NULL DEFAULT 'available'
                   CHECK (status IN ('available', 'reserved', 'sold')),
    reserved_until timestamptz,
    order_item_id  uuid REFERENCES order_items(id) ON DELETE SET NULL,
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX game_keys_offer_status_idx ON game_keys (offer_id, status);

ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE game_keys ENABLE ROW LEVEL SECURITY;

-- +goose Down
DROP TABLE IF EXISTS game_keys;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS users;
