-- +goose Up
DROP TABLE IF EXISTS discount_products;

CREATE TABLE IF NOT EXISTS discount_products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id UUID NOT NULL,
    menu_item_id UUID NOT NULL,
    variant_id UUID NOT NULL,
    value_id UUID NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    item_name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT fk_discount_products_offer_id FOREIGN KEY (offer_id) REFERENCES offers(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_discount_products_offer_id ON discount_products(offer_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_discount_products_menu_item_id ON discount_products(menu_item_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_discount_products_variant_id ON discount_products(variant_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_discount_products_value_id ON discount_products(value_id) WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_discount_products_value_id;
DROP INDEX IF EXISTS idx_discount_products_variant_id;
DROP INDEX IF EXISTS idx_discount_products_menu_item_id;
DROP INDEX IF EXISTS idx_discount_products_offer_id;
DROP TABLE IF EXISTS discount_products;
