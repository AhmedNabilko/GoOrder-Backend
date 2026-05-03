-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS offer_usages (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id   UUID NOT NULL REFERENCES offers(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users(id),
    order_id   UUID NOT NULL REFERENCES orders(id),
    used_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

ALTER TABLE offer_usages
    ADD CONSTRAINT offer_usages_offer_user_order_unique UNIQUE (offer_id, user_id, order_id);

CREATE INDEX IF NOT EXISTS idx_offer_usages_offer_user ON offer_usages (offer_id, user_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS offer_usages;

-- +goose StatementEnd
