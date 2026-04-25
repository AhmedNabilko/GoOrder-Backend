-- +goose Up
ALTER TABLE IF EXISTS offers_coupons
  ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE IF EXISTS offers_coupons
  ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

ALTER TABLE IF EXISTS offers_bundles
  ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE IF EXISTS offers_bundles
  ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

ALTER TABLE IF EXISTS offers_bundle_products
  ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE IF EXISTS offers_bundle_products
  ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

-- +goose Down
ALTER TABLE IF EXISTS offers_coupons DROP COLUMN IF EXISTS created_at;
ALTER TABLE IF EXISTS offers_coupons DROP COLUMN IF EXISTS updated_at;

ALTER TABLE IF EXISTS offers_bundles DROP COLUMN IF EXISTS created_at;
ALTER TABLE IF EXISTS offers_bundles DROP COLUMN IF EXISTS updated_at;

ALTER TABLE IF EXISTS offers_bundle_products DROP COLUMN IF EXISTS created_at;
ALTER TABLE IF EXISTS offers_bundle_products DROP COLUMN IF EXISTS updated_at;
