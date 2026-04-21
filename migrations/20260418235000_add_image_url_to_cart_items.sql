-- +goose Up
ALTER TABLE cart_items ADD COLUMN image_url text;

-- +goose Down
ALTER TABLE cart_items DROP COLUMN IF EXISTS image_url;