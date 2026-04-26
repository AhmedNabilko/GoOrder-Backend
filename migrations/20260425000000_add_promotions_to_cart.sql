-- +goose Up
ALTER TABLE carts ADD COLUMN discount_amount decimal(12,2) NOT NULL DEFAULT 0;
ALTER TABLE carts ADD COLUMN free_shipping boolean NOT NULL DEFAULT false;

CREATE TABLE IF NOT EXISTS cart_applied_promotions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    cart_id uuid NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    campaign_id uuid NOT NULL,
    campaign_type varchar(20) NOT NULL,
    campaign_name varchar(120) NOT NULL,
    discount_amount decimal(12,2) NOT NULL DEFAULT 0,
    is_stackable boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW(),
    deleted_at timestamptz
);

CREATE INDEX IF NOT EXISTS idx_cart_applied_promotions_cart_id ON cart_applied_promotions(cart_id);
CREATE INDEX IF NOT EXISTS idx_cart_applied_promotions_campaign_id ON cart_applied_promotions(campaign_id);

-- +goose Down
DROP TABLE IF EXISTS cart_applied_promotions;
ALTER TABLE carts DROP COLUMN IF EXISTS free_shipping;
ALTER TABLE carts DROP COLUMN IF EXISTS discount_amount;
