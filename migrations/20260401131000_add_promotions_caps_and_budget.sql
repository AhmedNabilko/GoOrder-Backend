-- +goose Up
-- +goose StatementBegin

ALTER TABLE promotion_campaigns
    ADD COLUMN IF NOT EXISTS invalid_attempt_count INTEGER NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS promotion_abuse_flags (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id    UUID         NOT NULL REFERENCES promotion_campaigns(id) ON DELETE CASCADE,
    customer_id    UUID,
    store_id       UUID,
    reason         VARCHAR(255) NOT NULL,
    score          INTEGER      NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_promotion_abuse_flags_campaign_id ON promotion_abuse_flags (campaign_id);
CREATE INDEX IF NOT EXISTS idx_promotion_abuse_flags_customer_id ON promotion_abuse_flags (customer_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS promotion_abuse_flags;
ALTER TABLE promotion_campaigns DROP COLUMN IF EXISTS invalid_attempt_count;

-- +goose StatementEnd
