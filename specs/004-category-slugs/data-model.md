# Data Model: Immutable Category Slugs

**Feature**: 004-category-slugs
**Date**: 2026-03-29

## Entity Changes

### Category (Modified)

Extends existing `categories` table with a `slug` column.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK, auto-generated | Existing field |
| **slug** | VARCHAR(255) | UNIQUE (partial), NOT NULL | **NEW** - URL-safe identifier |
| parent_id | UUID | FK → categories(id), nullable | Existing field |
| image_url | TEXT | nullable | Existing field |
| href | TEXT | nullable | Existing field |
| color | VARCHAR(50) | nullable | Existing field |
| is_new | BOOLEAN | NOT NULL, default false | Existing field |
| is_coming_soon | BOOLEAN | NOT NULL, default false | Existing field |
| is_published | BOOLEAN | NOT NULL, default true | Existing field |
| sort_order | INTEGER | NOT NULL, default 0 | Existing field |
| created_at | TIMESTAMPTZ | NOT NULL | Existing field |
| updated_at | TIMESTAMPTZ | NOT NULL | Existing field |
| deleted_at | TIMESTAMPTZ | nullable (soft delete) | Existing field |

#### Indexes

| Index Name | Columns | Type | Purpose |
|------------|---------|------|---------|
| idx_categories_slug | slug | UNIQUE (WHERE deleted_at IS NULL) | Fast slug lookup; partial unique to allow reuse after soft-delete |

#### Validation Rules

- `slug`: lowercase alphanumeric + hyphens only, no leading/trailing hyphens, 1-255 chars
- `slug`: must be unique among non-deleted categories
- `slug`: immutable after creation (never updated)
- If English name produces empty slug after sanitization → reject with 400, require manual slug
- If generated slug exceeds 255 chars → truncate at nearest hyphen boundary
- Multiple consecutive hyphens collapsed to single hyphen during generation

### CategoryTranslation (Unchanged)

No changes to the EAV translation table. The English "name" translation is used as the source for auto-generated slugs.

## DTO Changes

### CreateCategoryRequest (Modified)

Add optional `Slug` field:

```
Slug *string `json:"slug" validate:"omitempty,slug,min=1,max=255"`
```

### UpdateCategoryRequest (Unchanged)

No `Slug` field. Immutability enforced by exclusion from update payload.

### CategoryResponse (Modified)

Add `Slug` field:

```
Slug string `json:"slug" example:"electronics"`
```

## Database Migration

### Migration: add_slug_to_categories.sql

Three-phase safe migration:

1. **Phase 1**: Add nullable `slug` column
2. **Phase 2**: Populate slugs from English translations (JOIN with category_translations where lang='en' and field='name')
3. **Phase 3**: Alter to NOT NULL, add partial unique index

```sql
-- +goose Up
-- +goose StatementBegin

-- Phase 1: Add nullable column
ALTER TABLE categories ADD COLUMN slug VARCHAR(255);

-- Phase 2: Populate from English translations
UPDATE categories c
SET slug = sub.slug
FROM (
    SELECT
        category_id,
        LOWER(
            TRIM(BOTH '-' FROM
                REGEXP_REPLACE(
                    REGEXP_REPLACE(
                        LOWER(TRIM(value)),
                        '[^a-z0-9\s-]', '', 'g'
                    ),
                    '\s+', '-', 'g'
                )
            )
        ) AS slug
    FROM category_translations
    WHERE field = 'name' AND lang = 'en'
) sub
WHERE c.id = sub.category_id;

-- Phase 3: Add constraints
ALTER TABLE categories ALTER COLUMN slug SET NOT NULL;
CREATE UNIQUE INDEX idx_categories_slug ON categories (slug) WHERE deleted_at IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_categories_slug;
ALTER TABLE categories DROP COLUMN IF EXISTS slug;
-- +goose StatementEnd
```
