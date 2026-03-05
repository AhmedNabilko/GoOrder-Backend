-- +goose Up
-- +goose StatementBegin

-- Fix search index column order on store_translations:
-- Old: (field, lang, value) — lang is never selective enough as 3rd column
-- New: (lang, field, value) — every search is scoped to a single lang first,
--      then field, leaving value as the range/prefix scan target.
DROP INDEX IF EXISTS idx_store_translations_search;
CREATE INDEX idx_store_translations_search ON store_translations (lang, field, value);

-- Fix search index column order on product_translations (same reasoning).
DROP INDEX IF EXISTS idx_product_translations_search;
CREATE INDEX idx_product_translations_search ON product_translations (lang, field, value);

-- Add generated tsvector columns for full-text search on store_translations.
-- Each row carries exactly one lang, so the CASE guard keeps the column sparse:
-- non-matching lang rows produce an empty tsvector, not a wasted index entry.
ALTER TABLE store_translations
  ADD COLUMN IF NOT EXISTS tsv_en tsvector
    GENERATED ALWAYS AS (
      to_tsvector('english', CASE WHEN lang = 'en' THEN value ELSE '' END)
    ) STORED,
  ADD COLUMN IF NOT EXISTS tsv_ar tsvector
    GENERATED ALWAYS AS (
      to_tsvector('arabic', CASE WHEN lang = 'ar' THEN value ELSE '' END)
    ) STORED;

CREATE INDEX idx_store_translations_fts_en ON store_translations USING GIN (tsv_en);
CREATE INDEX idx_store_translations_fts_ar ON store_translations USING GIN (tsv_ar);

-- Add generated tsvector columns for full-text search on product_translations.
ALTER TABLE product_translations
  ADD COLUMN IF NOT EXISTS tsv_en tsvector
    GENERATED ALWAYS AS (
      to_tsvector('english', CASE WHEN lang = 'en' THEN value ELSE '' END)
    ) STORED,
  ADD COLUMN IF NOT EXISTS tsv_ar tsvector
    GENERATED ALWAYS AS (
      to_tsvector('arabic', CASE WHEN lang = 'ar' THEN value ELSE '' END)
    ) STORED;

CREATE INDEX idx_product_translations_fts_en ON product_translations USING GIN (tsv_en);
CREATE INDEX idx_product_translations_fts_ar ON product_translations USING GIN (tsv_ar);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_store_translations_fts_en;
DROP INDEX IF EXISTS idx_store_translations_fts_ar;
ALTER TABLE store_translations DROP COLUMN IF EXISTS tsv_en;
ALTER TABLE store_translations DROP COLUMN IF EXISTS tsv_ar;
DROP INDEX IF EXISTS idx_store_translations_search;
CREATE INDEX idx_store_translations_search ON store_translations (field, lang, value);

DROP INDEX IF EXISTS idx_product_translations_fts_en;
DROP INDEX IF EXISTS idx_product_translations_fts_ar;
ALTER TABLE product_translations DROP COLUMN IF EXISTS tsv_en;
ALTER TABLE product_translations DROP COLUMN IF EXISTS tsv_ar;
DROP INDEX IF EXISTS idx_product_translations_search;
CREATE INDEX idx_product_translations_search ON product_translations (field, lang, value);

-- +goose StatementEnd
