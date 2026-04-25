-- +goose Up
ALTER TABLE IF EXISTS offers_coupons ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
CREATE INDEX IF NOT EXISTS idx_offers_coupons_deleted_at ON offers_coupons (deleted_at);

ALTER TABLE IF EXISTS offers_bundles ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
CREATE INDEX IF NOT EXISTS idx_offers_bundles_deleted_at ON offers_bundles (deleted_at);

ALTER TABLE IF EXISTS offers_bundle_products ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
CREATE INDEX IF NOT EXISTS idx_offers_bundle_products_deleted_at ON offers_bundle_products (deleted_at);

-- +goose Down
DROP INDEX IF EXISTS idx_offers_coupons_deleted_at;
ALTER TABLE IF EXISTS offers_coupons DROP COLUMN IF EXISTS deleted_at;

DROP INDEX IF EXISTS idx_offers_bundles_deleted_at;
ALTER TABLE IF EXISTS offers_bundles DROP COLUMN IF EXISTS deleted_at;

DROP INDEX IF EXISTS idx_offers_bundle_products_deleted_at;
ALTER TABLE IF EXISTS offers_bundle_products DROP COLUMN IF EXISTS deleted_at;
