-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS offers (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id      UUID NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    type          VARCHAR(50) NOT NULL,
    discount_type VARCHAR(50) NOT NULL,
    value         NUMERIC NOT NULL DEFAULT 0,
    start_at      TIMESTAMPTZ NOT NULL,
    end_at        TIMESTAMPTZ DEFAULT NULL,
    status        VARCHAR(50) NOT NULL DEFAULT 'active',
    max_of_users  INTEGER DEFAULT NULL,
    created_by    UUID NOT NULL REFERENCES users(id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_offers_store_id ON offers (store_id);


CREATE TABLE IF NOT EXISTS offer_translations (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id   UUID NOT NULL REFERENCES offers(id) ON DELETE CASCADE,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10) NOT NULL,
    value      TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_offer_translations_offer_id ON offer_translations (offer_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS offer_translations;
DROP TABLE IF EXISTS offers;

-- +goose StatementEnd
