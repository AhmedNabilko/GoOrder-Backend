-- +goose Up
-- +goose StatementBegin

CREATE INDEX IF NOT EXISTS idx_promotion_campaigns_owner_scope_status
    ON promotion_campaigns (owner_type, scope_type, status);

CREATE INDEX IF NOT EXISTS idx_promotion_campaigns_type_status_priority
    ON promotion_campaigns (campaign_type, status, priority DESC);

CREATE INDEX IF NOT EXISTS idx_redemption_records_order_idempotency
    ON redemption_records (order_id, idempotency_key);

CREATE INDEX IF NOT EXISTS idx_redemption_records_campaign_created
    ON redemption_records (campaign_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_campaign_performance_campaign_date
    ON campaign_performance_snapshots (campaign_id, snapshot_date DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_campaign_performance_campaign_date;
DROP INDEX IF EXISTS idx_redemption_records_campaign_created;
DROP INDEX IF EXISTS idx_redemption_records_order_idempotency;
DROP INDEX IF EXISTS idx_promotion_campaigns_type_status_priority;
DROP INDEX IF EXISTS idx_promotion_campaigns_owner_scope_status;

-- +goose StatementEnd
