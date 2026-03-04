-- +goose Up
-- +goose StatementBegin

-- user_preferences: per-user language, timezone, currency
CREATE TABLE user_preferences (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    language   VARCHAR(10) NOT NULL DEFAULT 'en',
    timezone   VARCHAR(50) NOT NULL DEFAULT 'UTC',
    currency   VARCHAR(10) NOT NULL DEFAULT 'USD',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT user_preferences_user_id_unique UNIQUE (user_id)
);
CREATE INDEX idx_user_preferences_deleted_at ON user_preferences (deleted_at);

-- translations: static system message keys (errors, validation, notifications)
CREATE TABLE translations (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    key        VARCHAR(255) NOT NULL,
    en         TEXT         NOT NULL,
    ar         TEXT         NOT NULL,
    category   VARCHAR(50),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT translations_key_unique UNIQUE (key)
);
CREATE INDEX idx_translations_category   ON translations (category);
CREATE INDEX idx_translations_deleted_at ON translations (deleted_at);

-- entity_translations: polymorphic bilingual fields for store/product entities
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
CREATE INDEX idx_entity_translations_entity      ON entity_translations (entity_type, entity_id);
CREATE INDEX idx_entity_translations_search      ON entity_translations (entity_type, field, lang, value);
CREATE INDEX idx_entity_translations_deleted_at  ON entity_translations (deleted_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS entity_translations;
DROP TABLE IF EXISTS translations;
DROP TABLE IF EXISTS user_preferences;
-- +goose StatementEnd
