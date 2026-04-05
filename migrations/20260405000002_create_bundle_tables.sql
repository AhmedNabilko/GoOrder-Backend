-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS bundle_definitions (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id          UUID         NOT NULL REFERENCES promotion_campaigns(id) ON DELETE CASCADE,
    bundle_type          VARCHAR(30)  NOT NULL,
    pricing_mode         VARCHAR(30)  NOT NULL,
    pricing_value        DECIMAL(12,2) NOT NULL,
    min_selection_count  INTEGER,
    max_selection_count  INTEGER,
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at           TIMESTAMPTZ,
    CONSTRAINT bundle_definitions_campaign_unique UNIQUE (campaign_id),
    CONSTRAINT bundle_definitions_pricing_value_check CHECK (pricing_value > 0),
    CONSTRAINT bundle_definitions_selection_count_check CHECK (
        min_selection_count IS NULL OR max_selection_count IS NULL OR min_selection_count <= max_selection_count
    )
);

CREATE INDEX IF NOT EXISTS idx_bundle_definitions_campaign_id ON bundle_definitions (campaign_id);

CREATE TABLE IF NOT EXISTS bundle_items (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bundle_id    UUID         NOT NULL REFERENCES bundle_definitions(id) ON DELETE CASCADE,
    item_id      UUID,
    category_id  UUID,
    quantity     INTEGER      NOT NULL DEFAULT 1,
    is_required  BOOLEAN      NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at   TIMESTAMPTZ,
    CONSTRAINT bundle_items_quantity_check CHECK (quantity >= 1),
    CONSTRAINT bundle_items_item_or_category_check CHECK (item_id IS NOT NULL OR category_id IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_bundle_items_bundle_id ON bundle_items (bundle_id);
CREATE INDEX IF NOT EXISTS idx_bundle_items_item_id ON bundle_items (item_id);
CREATE INDEX IF NOT EXISTS idx_bundle_items_category_id ON bundle_items (category_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS bundle_items;
DROP TABLE IF EXISTS bundle_definitions;

-- +goose StatementEnd
