-- +goose Up
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS is_active boolean NOT NULL DEFAULT true;

CREATE UNIQUE INDEX IF NOT EXISTS unique_products_name_lower
    ON products (lower(name))
    WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS unique_products_name_lower;
ALTER TABLE products DROP COLUMN IF EXISTS is_active;