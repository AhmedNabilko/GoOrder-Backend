-- +goose Up
-- +goose StatementBegin

-- Phase 1: Add nullable slug column
ALTER TABLE categories ADD COLUMN slug VARCHAR(255);

-- Phase 2: Populate slugs from English translations
UPDATE categories c
SET slug = sub.generated_slug
FROM (
    SELECT
        category_id,
        TRIM(BOTH '-' FROM
            REGEXP_REPLACE(
                REGEXP_REPLACE(
                    LOWER(TRIM(value)),
                    '[^a-z0-9\s-]', '', 'g'
                ),
                '\s+', '-', 'g'
            )
        ) AS generated_slug
    FROM category_translations
    WHERE field = 'name' AND lang = 'en'
) sub
WHERE c.id = sub.category_id
  AND sub.generated_slug != '';

-- Phase 3: Add NOT NULL constraint and partial unique index
-- Only enforce uniqueness for non-deleted records to allow slug reuse after soft-delete
ALTER TABLE categories ALTER COLUMN slug SET NOT NULL;
CREATE UNIQUE INDEX idx_categories_slug ON categories (slug) WHERE deleted_at IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_categories_slug;
ALTER TABLE categories DROP COLUMN IF EXISTS slug;
-- +goose StatementEnd
