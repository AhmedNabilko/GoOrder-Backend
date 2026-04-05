-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS voucher_codes (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id          UUID         NOT NULL REFERENCES promotion_campaigns(id) ON DELETE CASCADE,
    code                 VARCHAR(100) NOT NULL,
    code_normalized      VARCHAR(100) NOT NULL,
    code_type            VARCHAR(20)  NOT NULL,
    assigned_customer_id UUID,
    status               VARCHAR(20)  NOT NULL DEFAULT 'active',
    redeemed_count       INTEGER      NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at           TIMESTAMPTZ,
    CONSTRAINT voucher_codes_campaign_code_unique UNIQUE (campaign_id, code_normalized),
    CONSTRAINT voucher_codes_customer_check CHECK (
        (code_type = 'unique' AND assigned_customer_id IS NOT NULL) OR
        (code_type = 'shared' AND assigned_customer_id IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_voucher_codes_campaign_id ON voucher_codes (campaign_id);
CREATE INDEX IF NOT EXISTS idx_voucher_codes_code_normalized ON voucher_codes (code_normalized);
CREATE INDEX IF NOT EXISTS idx_voucher_codes_assigned_customer ON voucher_codes (assigned_customer_id);
CREATE INDEX IF NOT EXISTS idx_voucher_codes_status ON voucher_codes (status);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS voucher_codes;

-- +goose StatementEnd
