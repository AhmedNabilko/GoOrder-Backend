-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS promotion_campaigns (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_type           VARCHAR(20)  NOT NULL,
    owner_type              VARCHAR(20)  NOT NULL,
    owner_id                UUID,
    scope_type              VARCHAR(30)  NOT NULL,
    name                    VARCHAR(120) NOT NULL,
    description             TEXT,
    status                  VARCHAR(20)  NOT NULL DEFAULT 'draft',
    starts_at               TIMESTAMPTZ  NOT NULL,
    ends_at                 TIMESTAMPTZ  NOT NULL,
    is_first_order_only     BOOLEAN      NOT NULL DEFAULT false,
    priority                INTEGER      NOT NULL DEFAULT 0,
    is_stackable            BOOLEAN      NOT NULL DEFAULT false,
    global_usage_limit      INTEGER,
    per_customer_limit      INTEGER,
    per_order_limit         INTEGER,
    budget_cap_amount       DECIMAL(12,2),
    redeemed_count          INTEGER      NOT NULL DEFAULT 0,
    consumed_budget_amount  DECIMAL(12,2) NOT NULL DEFAULT 0,
    created_by              UUID         NOT NULL,
    updated_by              UUID         NOT NULL,
    created_at              TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at              TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at              TIMESTAMPTZ,
    CONSTRAINT promotion_campaigns_scope_owner_check CHECK (
        (owner_type = 'system_admin' AND scope_type = 'application_wide') OR
        (owner_type = 'store_owner' AND scope_type = 'store_scoped')
    ),
    CONSTRAINT promotion_campaigns_date_check CHECK (ends_at > starts_at)
);

CREATE INDEX IF NOT EXISTS idx_promotion_campaigns_status ON promotion_campaigns (status);
CREATE INDEX IF NOT EXISTS idx_promotion_campaigns_owner  ON promotion_campaigns (owner_type, owner_id);

CREATE TABLE IF NOT EXISTS promotion_rule_sets (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id            UUID         NOT NULL REFERENCES promotion_campaigns(id) ON DELETE CASCADE,
    min_order_amount       DECIMAL(12,2),
    eligible_segment       VARCHAR(100),
    eligible_locations     TEXT,
    eligible_channels      TEXT,
    included_item_ids      TEXT,
    excluded_item_ids      TEXT,
    included_category_ids  TEXT,
    excluded_category_ids  TEXT,
    compatibility_mode     VARCHAR(20)  NOT NULL DEFAULT 'exclusive',
    created_at             TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at             TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at             TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_promotion_rule_sets_campaign_id ON promotion_rule_sets (campaign_id);

CREATE TABLE IF NOT EXISTS redemption_records (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id           UUID         NOT NULL REFERENCES promotion_campaigns(id) ON DELETE CASCADE,
    campaign_version      VARCHAR(50)  NOT NULL,
    order_id              UUID         NOT NULL,
    customer_id           UUID         NOT NULL,
    store_id              UUID         NOT NULL,
    voucher_code_id       UUID,
    decision_outcome      VARCHAR(20)  NOT NULL,
    decision_reason       VARCHAR(255) NOT NULL,
    discount_amount       DECIMAL(12,2) NOT NULL DEFAULT 0,
    shipping_discount_amt DECIMAL(12,2) NOT NULL DEFAULT 0,
    idempotency_key       VARCHAR(120) NOT NULL,
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at            TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at            TIMESTAMPTZ,
    CONSTRAINT redemption_records_order_campaign_unique UNIQUE (order_id, campaign_id),
    CONSTRAINT redemption_records_idempotency_unique UNIQUE (order_id, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_redemption_records_campaign_id ON redemption_records (campaign_id);
CREATE INDEX IF NOT EXISTS idx_redemption_records_customer_id ON redemption_records (customer_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS redemption_records;
DROP TABLE IF EXISTS promotion_rule_sets;
DROP TABLE IF EXISTS promotion_campaigns;

-- +goose StatementEnd
