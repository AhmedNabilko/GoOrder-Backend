-- +goose Up
-- Add has_delivery column and make delivery columns nullable; add non-negative checks
ALTER TABLE stores ADD COLUMN IF NOT EXISTS has_delivery boolean NOT NULL DEFAULT false;

ALTER TABLE stores ALTER COLUMN delivery_fee DROP NOT NULL;
ALTER TABLE stores ALTER COLUMN delivery_fee DROP DEFAULT;

ALTER TABLE stores ALTER COLUMN minimum_order DROP NOT NULL;
ALTER TABLE stores ALTER COLUMN minimum_order DROP DEFAULT;

ALTER TABLE stores ALTER COLUMN estimated_delivery_time_minutes DROP NOT NULL;
ALTER TABLE stores ALTER COLUMN estimated_delivery_time_minutes DROP DEFAULT;

-- Backfill: mark has_delivery=true for stores with non-null/non-zero delivery values
UPDATE stores
SET has_delivery = true
WHERE delivery_fee IS NOT NULL AND minimum_order IS NOT NULL AND estimated_delivery_time_minutes IS NOT NULL;

-- Add CHECK constraints to ensure non-negative values when present
ALTER TABLE stores ADD CONSTRAINT IF NOT EXISTS chk_delivery_fee_non_negative CHECK (delivery_fee IS NULL OR delivery_fee >= 0);
ALTER TABLE stores ADD CONSTRAINT IF NOT EXISTS chk_minimum_order_non_negative CHECK (minimum_order IS NULL OR minimum_order >= 0);
ALTER TABLE stores ADD CONSTRAINT IF NOT EXISTS chk_estimated_delivery_time_non_negative CHECK (estimated_delivery_time_minutes IS NULL OR estimated_delivery_time_minutes >= 0);

-- +goose Down
-- Revert: drop has_delivery and restore NOT NULL/defaults to previous values
ALTER TABLE stores DROP CONSTRAINT IF EXISTS chk_delivery_fee_non_negative;
ALTER TABLE stores DROP CONSTRAINT IF EXISTS chk_minimum_order_non_negative;
ALTER TABLE stores DROP CONSTRAINT IF EXISTS chk_estimated_delivery_time_non_negative;

ALTER TABLE stores ALTER COLUMN delivery_fee SET NOT NULL;
ALTER TABLE stores ALTER COLUMN delivery_fee SET DEFAULT 0.0;

ALTER TABLE stores ALTER COLUMN minimum_order SET NOT NULL;
ALTER TABLE stores ALTER COLUMN minimum_order SET DEFAULT 0.0;

ALTER TABLE stores ALTER COLUMN estimated_delivery_time_minutes SET NOT NULL;
ALTER TABLE stores ALTER COLUMN estimated_delivery_time_minutes SET DEFAULT 30;

ALTER TABLE stores DROP COLUMN IF EXISTS has_delivery;