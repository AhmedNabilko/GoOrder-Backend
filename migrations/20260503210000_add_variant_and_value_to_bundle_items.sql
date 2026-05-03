-- +goose Up
ALTER TABLE bundle_items ADD COLUMN IF NOT EXISTS variant_id UUID NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE bundle_items ADD COLUMN IF NOT EXISTS value_id UUID NOT NULL DEFAULT gen_random_uuid();

CREATE INDEX IF NOT EXISTS idx_bundle_items_variant_id ON bundle_items(variant_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_bundle_items_value_id ON bundle_items(value_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_bundle_items_value_id;
DROP INDEX IF EXISTS idx_bundle_items_variant_id;
ALTER TABLE bundle_items DROP COLUMN IF EXISTS value_id;
ALTER TABLE bundle_items DROP COLUMN IF EXISTS variant_id;
