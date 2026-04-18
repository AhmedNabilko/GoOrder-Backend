-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS campaigns (
    id                      UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    status                  VARCHAR(20) NOT NULL DEFAULT 'draft',
    store_id                UUID        NOT NULL,
    owner_id                UUID,
    discount_value          DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    is_discount_percentage  BOOLEAN     NOT NULL DEFAULT false,
    shipping_discount_value DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    is_shipping_percentage  BOOLEAN     NOT NULL DEFAULT false,
    is_code_based           BOOLEAN     NOT NULL DEFAULT false,
    global_limit            INTEGER     NOT NULL DEFAULT 0,
    used_count              INTEGER     NOT NULL DEFAULT 0,
    priority                INTEGER     NOT NULL DEFAULT 0,
    is_stackable            BOOLEAN     NOT NULL DEFAULT false,
    color                   VARCHAR(50),
    image_url               TEXT,
    action                  VARCHAR(255),
    starts_at               TIMESTAMPTZ NOT NULL,
    ends_at                 TIMESTAMPTZ NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at              TIMESTAMPTZ,
    CONSTRAINT campaigns_dates_check CHECK (ends_at > starts_at)
);

CREATE INDEX IF NOT EXISTS idx_campaigns_status    ON campaigns (status);
CREATE INDEX IF NOT EXISTS idx_campaigns_store_id  ON campaigns (store_id);
CREATE INDEX IF NOT EXISTS idx_campaigns_owner_id  ON campaigns (owner_id);
CREATE INDEX IF NOT EXISTS idx_campaigns_dates     ON campaigns (starts_at, ends_at);

CREATE TABLE IF NOT EXISTS campaign_translations (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID        NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    field       VARCHAR(100) NOT NULL,
    lang        VARCHAR(10)  NOT NULL,
    value       TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ,
    CONSTRAINT idx_campaign_trans UNIQUE (campaign_id, field, lang)
);

CREATE INDEX IF NOT EXISTS idx_campaign_trans_value ON campaign_translations (value);

CREATE TABLE IF NOT EXISTS campaign_codes (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID        NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    code        VARCHAR(50) NOT NULL,
    max_uses    INTEGER     NOT NULL DEFAULT 1,
    used_count  INTEGER     NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ,
    CONSTRAINT campaign_codes_code_unique UNIQUE (code)
);

CREATE INDEX IF NOT EXISTS idx_campaign_codes_campaign_id ON campaign_codes (campaign_id);

CREATE TABLE IF NOT EXISTS campaign_items (
    campaign_id  UUID NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    menu_item_id UUID NOT NULL,
    PRIMARY KEY (campaign_id, menu_item_id)
);

CREATE TABLE IF NOT EXISTS campaign_admins (
    campaign_id   UUID NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    admin_user_id UUID NOT NULL,
    PRIMARY KEY (campaign_id),
    CONSTRAINT campaign_admins_admin_user_id_idx UNIQUE (campaign_id, admin_user_id)
);

CREATE INDEX IF NOT EXISTS idx_campaign_admins_admin_user_id ON campaign_admins (admin_user_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS campaign_admins;
DROP TABLE IF EXISTS campaign_items;
DROP TABLE IF EXISTS campaign_codes;
DROP TABLE IF EXISTS campaign_translations;
DROP TABLE IF EXISTS campaigns;

-- +goose StatementEnd
