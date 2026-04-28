-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS product_discounts (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id   UUID        NOT NULL REFERENCES offers(id) ON DELETE CASCADE,
    product_id UUID        NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    quantity   INTEGER     NOT NULL DEFAULT 1,
    CONSTRAINT chk_product_discounts_quantity_positive CHECK (quantity > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_product_discounts_product_id ON product_discounts (product_id);
-- Unique constraint on (offer_id, product_id) for active rows only (soft-delete aware)
CREATE UNIQUE INDEX IF NOT EXISTS uq_product_discounts_offer_product ON product_discounts (offer_id, product_id) WHERE deleted_at IS NULL;

-- Partial index to optimize queries that filter active (non-deleted) discounts by offer
CREATE INDEX IF NOT EXISTS idx_product_discounts_offer_id_active ON product_discounts (offer_id) WHERE deleted_at IS NULL;

-- Note: this trigger depends on the `update_updated_at_column()` function
-- being defined in a prior migration.
CREATE OR REPLACE TRIGGER update_product_discounts_updated_at
    BEFORE UPDATE ON product_discounts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS product_discounts;
-- +goose StatementEnd
