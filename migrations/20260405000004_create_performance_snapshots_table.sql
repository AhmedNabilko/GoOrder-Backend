-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS campaign_performance_snapshots (
    id                         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id                UUID         NOT NULL REFERENCES promotion_campaigns(id) ON DELETE CASCADE,
    snapshot_date              DATE         NOT NULL,
    redemption_count           INTEGER      NOT NULL DEFAULT 0,
    invalid_attempt_count      INTEGER      NOT NULL DEFAULT 0,
    discount_spend_amount      DECIMAL(12,2) NOT NULL DEFAULT 0,
    attributable_revenue_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    abuse_flag_count           INTEGER      NOT NULL DEFAULT 0,
    created_at                 TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at                 TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at                 TIMESTAMPTZ,
    CONSTRAINT campaign_performance_snapshots_unique UNIQUE (campaign_id, snapshot_date)
);

CREATE INDEX IF NOT EXISTS idx_campaign_performance_campaign_id ON campaign_performance_snapshots (campaign_id);
CREATE INDEX IF NOT EXISTS idx_campaign_performance_snapshot_date ON campaign_performance_snapshots (snapshot_date);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS campaign_performance_snapshots;

-- +goose StatementEnd
