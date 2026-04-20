-- +goose Up

CREATE TABLE banner_translations (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    banner_id  UUID         NOT NULL REFERENCES banners(id) ON DELETE CASCADE,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10)  NOT NULL,
    value      TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_banner_translations UNIQUE (banner_id, field, lang)
);

CREATE INDEX idx_banner_translations_banner_id ON banner_translations (banner_id);
CREATE INDEX idx_banner_translations_field_lang ON banner_translations (field, lang);
CREATE INDEX idx_banner_translations_deleted_at ON banner_translations (deleted_at);

INSERT INTO banner_translations (banner_id, field, lang, value)
SELECT id, 'heading', 'en', heading
FROM banners
WHERE heading IS NOT NULL AND heading <> ''
ON CONFLICT (banner_id, field, lang) DO NOTHING;

INSERT INTO banner_translations (banner_id, field, lang, value)
SELECT id, 'description', 'en', description
FROM banners
WHERE description IS NOT NULL AND description <> ''
ON CONFLICT (banner_id, field, lang) DO NOTHING;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_banner_translations_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_banner_translations_updated_at
BEFORE UPDATE ON banner_translations
FOR EACH ROW EXECUTE FUNCTION update_banner_translations_updated_at();

-- +goose Down

DROP TRIGGER IF EXISTS trg_banner_translations_updated_at ON banner_translations;
DROP FUNCTION IF EXISTS update_banner_translations_updated_at();
DROP TABLE IF EXISTS banner_translations;
