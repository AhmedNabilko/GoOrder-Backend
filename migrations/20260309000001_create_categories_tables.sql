-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS categories (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id     UUID        REFERENCES categories(id) ON DELETE SET NULL,
    image_url     TEXT,
    is_new        BOOLEAN     NOT NULL DEFAULT false,
    is_coming_soon BOOLEAN    NOT NULL DEFAULT false,
    is_published  BOOLEAN     NOT NULL DEFAULT true,
    sort_order    INTEGER     NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_categories_parent_id    ON categories (parent_id);
CREATE INDEX IF NOT EXISTS idx_categories_is_published ON categories (is_published) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_categories_sort_order   ON categories (parent_id, sort_order);
CREATE INDEX IF NOT EXISTS idx_categories_deleted_at   ON categories (deleted_at);

CREATE OR REPLACE TRIGGER update_categories_updated_at
    BEFORE UPDATE ON categories
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- EAV translation table — matches store_translations / product_translations pattern
CREATE TABLE IF NOT EXISTS category_translations (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID         NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    field       VARCHAR(100) NOT NULL,
    lang        VARCHAR(10)  NOT NULL,
    value       TEXT         NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ,
    CONSTRAINT category_translations_unique UNIQUE (category_id, field, lang)
);

CREATE INDEX IF NOT EXISTS idx_category_translations_category ON category_translations (category_id);
CREATE INDEX IF NOT EXISTS idx_category_translations_search   ON category_translations (lang, field, value);
CREATE INDEX IF NOT EXISTS idx_category_translations_deleted  ON category_translations (deleted_at);

CREATE OR REPLACE TRIGGER update_category_translations_updated_at
    BEFORE UPDATE ON category_translations
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS category_translations;
DROP TABLE IF EXISTS categories;
-- +goose StatementEnd
