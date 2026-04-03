# Data Model: Catalog Bulk Import

**Date**: 2026-04-01

## Overview

This feature does not introduce new persisted entities. It uses existing menu models (`MenuItem`, `MenuItemOptionGroup`, `MenuItemOptionValue`, `MenuItemImage`, and their translation tables) plus the existing `Category` model.

The data model below defines the **transient CSV row structures** used during parsing and validation, and the **import lock** mechanism.

## Transient CSV Row DTOs

### ItemRow (from items.csv)

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| handle | string | yes | unique within file, non-empty |
| category_slug | string | yes | must exist in categories table |
| price_base | float64 | yes | >= 0 |
| price_compare_at | float64 | no | > price_base if provided |
| is_active | bool | yes | — |
| sort_order | int | yes | >= 0 |
| image_url | string | no | valid URL format |

### ModifierGroupRow (from modifier_groups.csv)

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| handle | string | yes | unique within file, non-empty |
| item_handle | string | yes | must reference an item handle in items.csv |
| modifier_type | string | yes | strictly "Variant" or "Option" |
| min_select | int | yes | >= 0 |
| max_select | int | no | NULL = unlimited; if provided, >= min_select |
| sort_order | int | yes | >= 0 |

### ModifierValueRow (from modifier_values.csv)

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| handle | string | yes | unique within file, non-empty |
| group_handle | string | yes | must reference a group handle in modifier_groups.csv |
| price_adjustment | float64 | yes | can be negative, zero, or positive |
| is_available | bool | yes | — |
| sort_order | int | yes | >= 0 |

### TranslationRow (from translations.csv)

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| handle | string | yes | must reference a handle in items, groups, or values |
| lang | string | yes | ISO 639-1 (en, ar, etc.) |
| name | string | yes | non-empty |
| description | string | no | — |

## Relationships (Cross-CSV References)

```
ItemRow 1──* ModifierGroupRow (via group.item_handle → item.handle)
ModifierGroupRow 1──* ModifierValueRow (via value.group_handle → group.handle)
ItemRow 1──* TranslationRow (via translation.handle → item.handle)
ModifierGroupRow 1──* TranslationRow (via translation.handle → group.handle)
ModifierValueRow 1──* TranslationRow (via translation.handle → value.handle)
ItemRow *──1 Category (via item.category_slug → category.slug)
```

## Validation Rules

1. **Handle uniqueness**: Each handle must be unique within its CSV file (FR-014)
2. **Cross-reference integrity**: All `item_handle`, `group_handle`, and `reference_handle` values must resolve to a handle defined in the uploaded payload (FR-005)
3. **Category existence**: All `category_slug` values must match existing categories in the database (FR-004)
4. **English translation required**: Every unique handle across items, groups, and values must have at least one translation row with `lang = 'en'` (FR-006)
5. **Modifier type**: Must be strictly "Variant" or "Option" (FR-015)
6. **Min/Max selection**: `max_select >= min_select` when max_select is provided (FR-016)
7. **Price non-negative**: `price_base >= 0` (FR-017)
8. **Sort order non-negative**: `sort_order >= 0` (FR-018)
9. **Duplicate handle in DB**: If handle already exists for target store, skip insert (FR-021)

## Import Lock (Transient State)

No persistent table. Uses PostgreSQL advisory lock:

```sql
-- Attempt to acquire non-blocking lock for store
SELECT pg_try_advisory_xact_lock(hashtext('store_catalog_import_{store_id}'));

-- Returns true if lock acquired, false if another import is in progress
-- Lock is automatically released on transaction commit/rollback
```

## State Transitions

The import process has these phases:

1. **Received** — Handler receives multipart request, validates auth + store existence
2. **Size Check** — Combined file size verified against 15MB limit
3. **Parsing** — All four CSVs parsed into row DTOs
4. **Structural Validation** — Per-row field validation (types, ranges, required fields)
5. **Relational Validation** — Cross-file reference checks, category slug lookup, translation completeness
6. **Image Download** — Concurrent download of image URLs, upload to S3
7. **Transaction** — Atomic insert of all records using existing GORM models
8. **Response** — Return 201 with summary or 400/409/413/500 with errors

## Mapping: CSV Rows → Existing DB Models

| CSV Row | DB Model | Key Mapping |
|---------|----------|-------------|
| ItemRow | `menu.MenuItem` | handle → new UUID, category_slug → Category.ID |
| ModifierGroupRow | `menu.MenuItemOptionGroup` | handle → new UUID, item_handle → MenuItem.ID |
| ModifierValueRow | `menu.MenuItemOptionValue` | handle → new UUID, group_handle → OptionGroup.ID |
| TranslationRow (item) | `menu.MenuItemTranslation` | handle → MenuItem.ID, field="name"/"description" |
| TranslationRow (group) | `menu.MenuItemOptionGroupTranslation` | handle → OptionGroup.ID, field="name" |
| TranslationRow (value) | `menu.MenuItemOptionValueTranslation` | handle → OptionValue.ID, field="name" |
| image_url | `menu.MenuItemImage` | downloaded URL stored, IsPrimary=true |
