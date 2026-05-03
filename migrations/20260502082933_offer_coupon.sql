-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS offer_coupons (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id   UUID NOT NULL REFERENCES offers(id) ON DELETE CASCADE,
    code       VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_offer_coupons_offer_id ON offer_coupons (offer_id);
CREATE INDEX IF NOT EXISTS idx_offer_coupons_code ON offer_coupons (code);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS offer_coupons;

-- +goose StatementEnd
