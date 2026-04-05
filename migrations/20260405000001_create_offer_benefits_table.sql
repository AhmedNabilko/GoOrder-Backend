-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS offer_benefits (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id        UUID         NOT NULL REFERENCES promotion_campaigns(id) ON DELETE CASCADE,
    benefit_type       VARCHAR(30)  NOT NULL,
    benefit_value      DECIMAL(12,2),
    max_discount_cap   DECIMAL(12,2),
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at         TIMESTAMPTZ,
    CONSTRAINT offer_benefits_campaign_unique UNIQUE (campaign_id),
    CONSTRAINT offer_benefits_benefit_value_check CHECK (
        (benefit_type = 'free_shipping' AND benefit_value IS NULL) OR
        (benefit_type IN ('percentage_discount', 'fixed_discount') AND benefit_value IS NOT NULL AND benefit_value > 0)
    ),
    CONSTRAINT offer_benefits_max_cap_check CHECK (max_discount_cap IS NULL OR max_discount_cap >= 0)
);

CREATE INDEX IF NOT EXISTS idx_offer_benefits_campaign_id ON offer_benefits (campaign_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS offer_benefits;

-- +goose StatementEnd
