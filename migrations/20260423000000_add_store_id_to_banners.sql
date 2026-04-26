-- +goose Up
ALTER TABLE banners ADD COLUMN store_id UUID REFERENCES stores(id) ON DELETE SET NULL;
CREATE INDEX idx_banners_store_id ON banners (store_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_banners_store_id;
ALTER TABLE banners DROP COLUMN store_id;
