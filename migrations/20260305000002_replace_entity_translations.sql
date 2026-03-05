-- +goose Up
-- +goose StatementBegin

-- Drop old polymorphic entity_translations table
DROP TABLE IF EXISTS entity_translations;

-- store_translations: bilingual name/description fields for store entities
CREATE TABLE IF NOT EXISTS store_translations (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id   UUID         NOT NULL,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10)  NOT NULL,
    value      TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT store_translations_unique UNIQUE (store_id, field, lang)
);
CREATE INDEX IF NOT EXISTS idx_store_translations_store   ON store_translations (store_id);
CREATE INDEX IF NOT EXISTS idx_store_translations_search  ON store_translations (field, lang, value);
CREATE INDEX IF NOT EXISTS idx_store_translations_deleted ON store_translations (deleted_at);

-- product_translations: bilingual name/description fields for product entities
CREATE TABLE IF NOT EXISTS product_translations (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID         NOT NULL,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10)  NOT NULL,
    value      TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT product_translations_unique UNIQUE (product_id, field, lang)
);
CREATE INDEX IF NOT EXISTS idx_product_translations_product ON product_translations (product_id);
CREATE INDEX IF NOT EXISTS idx_product_translations_search  ON product_translations (field, lang, value);
CREATE INDEX IF NOT EXISTS idx_product_translations_deleted ON product_translations (deleted_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS product_translations;
DROP TABLE IF EXISTS store_translations;

-- Restore old polymorphic entity_translations table
CREATE TABLE entity_translations (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id   UUID         NOT NULL,
    entity_type VARCHAR(50)  NOT NULL,
    field       VARCHAR(100) NOT NULL,
    lang        VARCHAR(10)  NOT NULL,
    value       TEXT         NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ,
    CONSTRAINT entity_translations_unique UNIQUE (entity_id, entity_type, field, lang)
);
CREATE INDEX idx_entity_translations_entity     ON entity_translations (entity_type, entity_id);
CREATE INDEX idx_entity_translations_search     ON entity_translations (entity_type, field, lang, value);
CREATE INDEX idx_entity_translations_deleted_at ON entity_translations (deleted_at);
-- +goose StatementEnd
