-- +goose Up
ALTER TABLE cart_items
    ADD COLUMN IF NOT EXISTS selection_key varchar(128) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS selection_snapshot jsonb NOT NULL DEFAULT '[]';

ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS selection_snapshot jsonb NOT NULL DEFAULT '[]';

DROP INDEX IF EXISTS idx_cart_items_cart_id_menu_item_id;
CREATE UNIQUE INDEX idx_cart_items_cart_id_menu_item_selection
    ON cart_items(cart_id, menu_item_id, selection_key);

-- +goose Down
DROP INDEX IF EXISTS idx_cart_items_cart_id_menu_item_selection;
CREATE UNIQUE INDEX idx_cart_items_cart_id_menu_item_id
    ON cart_items(cart_id, menu_item_id);

ALTER TABLE order_items DROP COLUMN IF EXISTS selection_snapshot;
ALTER TABLE cart_items DROP COLUMN IF EXISTS selection_snapshot;
ALTER TABLE cart_items DROP COLUMN IF EXISTS selection_key;