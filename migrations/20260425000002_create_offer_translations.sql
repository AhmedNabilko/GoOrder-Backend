-- +goose Up

CREATE TABLE IF NOT EXISTS offer_translations (
    id UUID PRIMARY KEY,
    offer_id UUID NOT NULL,
    field VARCHAR(100) NOT NULL,
    lang VARCHAR(10) NOT NULL,
    value TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

ALTER TABLE offer_translations
    ADD CONSTRAINT fk_offer_translations_offer FOREIGN KEY (offer_id) REFERENCES offers(id) ON DELETE CASCADE;

CREATE UNIQUE INDEX IF NOT EXISTS idx_offer_translations_offer_field_lang ON offer_translations(offer_id, field, lang);
CREATE INDEX IF NOT EXISTS idx_offer_translations_offer ON offer_translations(offer_id);

-- +goose Down

DROP INDEX IF EXISTS idx_offer_translations_offer;
DROP INDEX IF EXISTS idx_offer_translations_offer_field_lang;
ALTER TABLE IF EXISTS offer_translations DROP CONSTRAINT IF EXISTS fk_offer_translations_offer;
DROP TABLE IF EXISTS offer_translations;
