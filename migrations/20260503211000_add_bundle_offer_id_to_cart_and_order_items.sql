-- +goose Up
ALTER TABLE cart_items ADD COLUMN IF NOT EXISTS bundle_offer_id UUID REFERENCES offers(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_cart_items_bundle_offer_id ON cart_items(bundle_offer_id) WHERE deleted_at IS NULL;

ALTER TABLE order_items ADD COLUMN IF NOT EXISTS bundle_offer_id UUID REFERENCES offers(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_order_items_bundle_offer_id ON order_items(bundle_offer_id) WHERE deleted_at IS NULL;

ALTER TABLE cart_items ALTER COLUMN menu_item_id DROP NOT NULL;
ALTER TABLE order_items ALTER COLUMN menu_item_id DROP NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_order_items_bundle_offer_id;
DROP INDEX IF EXISTS idx_cart_items_bundle_offer_id;
ALTER TABLE order_items DROP COLUMN IF EXISTS bundle_offer_id;
ALTER TABLE cart_items DROP COLUMN IF EXISTS bundle_offer_id;
