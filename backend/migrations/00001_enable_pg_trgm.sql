-- +goose Up
-- Search quality (SPEC §8) relies on trigram similarity for typos and
-- partial names. This migration only enables the extension; the trigram
-- index on products.name is added together with the products table.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- +goose Down
-- Extension is intentionally left installed: dropping it would break the
-- trigram index created by later migrations.
