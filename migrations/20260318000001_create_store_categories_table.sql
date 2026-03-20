-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS store_categories (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       VARCHAR(50)  NOT NULL UNIQUE,
    name_en    VARCHAR(100) NOT NULL,
    name_ar    VARCHAR(100) NOT NULL,
    icon_url   TEXT,
    sort_order INT          NOT NULL DEFAULT 0,
    is_active  BOOLEAN      NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_store_categories_is_active ON store_categories (is_active) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_store_categories_sort_order ON store_categories (sort_order) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_store_categories_deleted_at ON store_categories (deleted_at);

CREATE OR REPLACE TRIGGER update_store_categories_updated_at
    BEFORE UPDATE ON store_categories
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS store_categories;
-- +goose StatementEnd
