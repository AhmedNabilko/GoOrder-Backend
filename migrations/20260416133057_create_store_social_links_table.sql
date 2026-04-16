-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS store_social_links (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id    UUID         NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    type        VARCHAR(20)  NOT NULL CHECK (type IN ('facebook', 'instagram', 'tiktok', 'phone', 'custom')),
    value       TEXT         NOT NULL,
    custom_name VARCHAR(100),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_store_social_links_store_id ON store_social_links(store_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_store_social_links_type ON store_social_links(store_id, type) WHERE deleted_at IS NULL;

CREATE OR REPLACE TRIGGER update_store_social_links_updated_at
    BEFORE UPDATE ON store_social_links
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS store_social_links;

-- +goose StatementEnd