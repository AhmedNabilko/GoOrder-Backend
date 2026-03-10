# Research: Categories Module

**Branch**: `001-categories-module` | **Date**: 2026-03-09

---

## Decision 1: Parent/Child Hierarchy Strategy

**Decision**: Self-referential foreign key (`parent_id UUID REFERENCES categories(id)`) on the `categories` table.

**Rationale**: The simplest approach for a finite-depth tree (product categories rarely exceed 3 levels). Avoids complexity of closure tables or nested sets. GORM handles self-referential associations natively via `BelongsTo` and `HasMany`. A single recursive query or preload fetches the full tree.

**Alternatives Considered**:
- *Closure table*: Best for arbitrary-depth trees with frequent ancestor queries — overkill for categories.
- *Nested sets (MPTT)*: Efficient reads but complex writes — not needed at this scale.
- *Materialized path*: Good middle ground but adds string manipulation — unnecessary here.

**Constraint**: Root categories have `parent_id = NULL`. Circular references prevented at service layer (a category's `parent_id` must not point to itself or any of its descendants).

---

## Decision 2: Translation Storage — Dedicated `category_translations` Table

**Decision**: A dedicated `category_translations` table with `(category_id, language_code)` unique composite key, NOT using the general `translations` i18n string store.

**Rationale**: Per the spec clarification and existing pattern (`store_translations`, `product_translations` tables already exist in migration 20260305000001), entity-specific translations belong in their own table. This keeps category data self-contained and avoids key-naming collisions in the global string table.

**Schema** — EAV, matching `store_translations` and `product_translations`:
```
category_translations(id, category_id, field VARCHAR(100), lang VARCHAR(10), value TEXT, created_at, updated_at, deleted_at)
UNIQUE(category_id, field, lang)
```

Each translatable field is its own row:
```
category_id | field       | lang | value
cat-uuid    | name        | en   | Beverages
cat-uuid    | name        | ar   | مشروبات
cat-uuid    | description | en   | Hot and cold drinks
```

**Name Uniqueness**: No DB-level unique index on value (EAV makes expression indexes complex across rows). Enforced at service layer: query `WHERE field='name' AND lang=? AND LOWER(value)=LOWER(?) AND deleted_at IS NULL` before insert, returning `AppError` with code `category.name_conflict` if found.

---

## Decision 3: Create/Update in One Endpoint (Upsert Pattern)

**Decision**: Separate `POST /categories` (create) and `PUT /categories/:id` (update) endpoints — but both accept translations inline in the request body. No dedicated `POST /categories/:id/translations` endpoint.

**Rationale**: User explicitly requested "create/update a category in one endpoint, no separate endpoint for translations." Inline translations in create/update requests matches the mental model of a category as an atomic unit. On create: all supported languages required. On update: only provided languages are updated (partial patch semantics for translations).

---

## Decision 4: Image URL (No Upload)

**Decision**: `image_url TEXT` column, optional (`*string` in Go). Caller passes a URL string. No S3 upload or presigned URL logic in this module.

**Rationale**: User explicitly deferred image uploads. The field is optional to allow creating categories without an image.

---

## Decision 5: Category Flags

**Decision**: Boolean flags stored directly on the `categories` table:
- `is_new BOOLEAN DEFAULT false` — marks recently added categories
- `is_coming_soon BOOLEAN DEFAULT false` — preview/teaser state
- `is_published BOOLEAN DEFAULT true` — visibility to shops (replaces "active/inactive" from spec; more descriptive)
- `sort_order INTEGER DEFAULT 0` — display ordering within a parent group

**Rationale**: These are category-level attributes (not language-specific), so they live on the main table. `is_published` is used instead of a separate `status` field for simplicity; soft deletes handle permanent removal.

---

## Decision 6: i18n Error Messages

**Decision**: All API error and success messages use the existing i18n pattern from the auth module:
- Add category-specific keys to `internal/modules/i18n/locales/en.json` and `ar.json`
- Use `contextutil.GetLang(c)` in handlers
- Return errors via `responses.I18nError(c, appErr, lang)`
- Validate requests via `validators.ValidateRequestI18n(c, &req, lang)`

**New Translation Keys** (prefix: `category.`):
```
category.created                    — "Category created successfully"
category.updated                    — "Category updated successfully"
category.deleted                    — "Category deactivated successfully"
category.not_found                  — "Category not found"
category.name_conflict              — "A category with this name already exists in {lang}"
category.invalid_parent             — "Parent category not found or invalid"
category.circular_parent            — "A category cannot be its own ancestor"
category.missing_translations       — "Translations for all supported languages are required"
category.unsupported_language       — "Unsupported language code: {code}"
category.fetched                    — "Categories fetched successfully"
```

---

## Decision 7: Access Control

**Decision**:
- **Admin only** (via `middleware.RequireAdmin()`): Create, Update, Delete
- **Public** (no auth required): List active categories (shops + unauthenticated browsing)
- **Any authenticated user**: Get category by ID (for admin management UI)

**Rationale**: Shops need to browse without mandatory authentication (future: guest ordering). Admin routes use the existing `RequireAdmin()` middleware.

---

## Decision 8: List/Tree Endpoint Behavior

**Decision**: `GET /api/v1/categories` returns a flat list for shop-facing use. Query param `?tree=true` returns nested tree. Response always includes translated `name` and `description` in the resolved language. Admin list supports `?published=all` to see unpublished categories.

**Pagination**: Supported via `?page` and `?limit` params for flat list. Tree response returns full tree (categories are finite in count).

---

## Resolved Clarifications from Spec

| Original Spec Assumption | Override from User Input |
|---|---|
| "Flat structure — no parent/child hierarchy" | **OVERRIDDEN**: hierarchical self-referential tree required |
| `is_active` boolean for deactivation | **REFINED**: use `is_published` flag; soft delete for removal |
| No image field | **ADDED**: optional `image_url TEXT` |
| Spec had no `is_new`, `is_coming_soon` | **ADDED**: both required |
