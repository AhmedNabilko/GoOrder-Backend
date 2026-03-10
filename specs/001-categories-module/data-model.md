# Data Model: Categories Module

**Branch**: `001-categories-module` | **Date**: 2026-03-09

---

## Entities

### 1. Category

**Table**: `categories`

| Column | Type | Constraints | Default | Notes |
|--------|------|-------------|---------|-------|
| `id` | `UUID` | PK | `gen_random_uuid()` | From BaseModel |
| `parent_id` | `UUID` | FK → categories(id), nullable | NULL | NULL = root category |
| `image_url` | `TEXT` | nullable | NULL | Caller-supplied URL; no upload |
| `is_new` | `BOOLEAN` | NOT NULL | `false` | Highlight as recently added |
| `is_coming_soon` | `BOOLEAN` | NOT NULL | `false` | Preview/teaser flag |
| `is_published` | `BOOLEAN` | NOT NULL | `true` | Visibility to shops |
| `sort_order` | `INTEGER` | NOT NULL | `0` | Display order within parent group |
| `created_at` | `TIMESTAMP` | NOT NULL | `now()` | From BaseModel |
| `updated_at` | `TIMESTAMP` | NOT NULL | `now()` | From BaseModel |
| `deleted_at` | `TIMESTAMP` | nullable | NULL | Soft delete (GORM standard) |

**Indexes**:
- `idx_categories_parent_id` on `parent_id`
- `idx_categories_is_published` on `is_published` WHERE `deleted_at IS NULL`
- `idx_categories_sort_order` on `(parent_id, sort_order)`
- `idx_categories_deleted_at` on `deleted_at`

**Relationships**:
- `parent_id FK → categories.id ON DELETE SET NULL` (orphan children become roots)
- `HasMany Children []Category GORM:"foreignKey:ParentID"`
- `BelongsTo Parent *Category GORM:"foreignKey:ParentID"`
- `HasMany Translations []CategoryTranslation`

---

### 2. CategoryTranslation

**Table**: `category_translations` — EAV pattern matching `store_translations` / `product_translations`

Each translatable field (`name`, `description`) is a separate row, keyed by `(category_id, field, lang)`.

| Column | Type | Constraints | Default | Notes |
|--------|------|-------------|---------|-------|
| `id` | `UUID` | PK | `gen_random_uuid()` | From BaseModel |
| `category_id` | `UUID` | FK → categories(id) ON DELETE CASCADE, NOT NULL | — | Owner category |
| `field` | `VARCHAR(100)` | NOT NULL | — | `"name"` or `"description"` |
| `lang` | `VARCHAR(10)` | NOT NULL | — | `"en"` or `"ar"` |
| `value` | `TEXT` | NOT NULL | — | Translated text |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | `now()` | |
| `updated_at` | `TIMESTAMPTZ` | NOT NULL | `now()` | |
| `deleted_at` | `TIMESTAMPTZ` | nullable | NULL | Soft delete |

**Example rows**:
```
category_id  | field       | lang | value
cat-uuid     | name        | en   | Beverages
cat-uuid     | name        | ar   | مشروبات
cat-uuid     | description | en   | Hot and cold drinks
cat-uuid     | description | ar   | مشروبات ساخنة وباردة
```

**Constraints**:
- `UNIQUE(category_id, field, lang)` — one value per field per language per category
- Name uniqueness enforced at service layer: query `WHERE field='name' AND lang=? AND LOWER(value)=LOWER(?)` before insert

**Indexes**:
- `idx_category_translations_category` on `(category_id)`
- `idx_category_translations_search` on `(lang, field, value)`
- `idx_category_translations_deleted` on `(deleted_at)`

---

## Go Models

### `internal/modules/categories/models/category.go`

```go
package models

import (
    "github.com/google/uuid"
    commonModels "github.com/robaa12/goorder/internal/common/models"
)

type Category struct {
    commonModels.BaseModel
    ParentID     *uuid.UUID           `gorm:"type:uuid;index"`
    ImageURL     *string              `gorm:"type:text"`
    IsNew        bool                 `gorm:"not null;default:false"`
    IsComingSoon bool                 `gorm:"not null;default:false"`
    IsPublished  bool                 `gorm:"not null;default:true"`
    SortOrder    int                  `gorm:"not null;default:0"`

    // Relationships (not serialized directly)
    Parent       *Category             `gorm:"foreignKey:ParentID"   json:"-"`
    Children     []Category            `gorm:"foreignKey:ParentID"   json:"-"`
    Translations []CategoryTranslation `gorm:"foreignKey:CategoryID" json:"-"`
}
```

### `internal/modules/categories/models/category_translation.go`

```go
package models

import (
    "github.com/google/uuid"
    commonModels "github.com/robaa12/goorder/internal/common/models"
)

type CategoryTranslation struct {
    commonModels.BaseModel
    CategoryID uuid.UUID `gorm:"type:uuid;not null;index"`
    Field      string    `gorm:"type:varchar(100);not null"`
    Lang       string    `gorm:"type:varchar(10);not null"`
    Value      string    `gorm:"type:text;not null"`
}
```

---

## DTOs

### `internal/modules/categories/dto/category_dto.go`

```go
// Input — one entry per language; name required, description optional per lang
type TranslationInput struct {
    Lang        string  `json:"lang"        validate:"required,oneof=en ar"`
    Name        string  `json:"name"        validate:"required,min=1,max=200"`
    Description *string `json:"description" validate:"omitempty,max=1000"`
}

type CreateCategoryRequest struct {
    ParentID     *string            `json:"parent_id"     validate:"omitempty,uuid4"`
    ImageURL     *string            `json:"image_url"     validate:"omitempty,url"`
    IsNew        bool               `json:"is_new"`
    IsComingSoon bool               `json:"is_coming_soon"`
    IsPublished  bool               `json:"is_published"`
    SortOrder    int                `json:"sort_order"    validate:"min=0"`
    Translations []TranslationInput `json:"translations"  validate:"required,min=1,dive"`
}

type UpdateCategoryRequest struct {
    ParentID     *string            `json:"parent_id"     validate:"omitempty,uuid4"`
    ImageURL     *string            `json:"image_url"     validate:"omitempty,url"`
    IsNew        *bool              `json:"is_new"`
    IsComingSoon *bool              `json:"is_coming_soon"`
    IsPublished  *bool              `json:"is_published"`
    SortOrder    *int               `json:"sort_order"    validate:"omitempty,min=0"`
    Translations []TranslationInput `json:"translations"  validate:"omitempty,dive"`
}

// Output — name/description resolved from EAV rows for the request language
type CategoryResponse struct {
    ID           string             `json:"id"`
    ParentID     *string            `json:"parent_id,omitempty"`
    ImageURL     *string            `json:"image_url,omitempty"`
    IsNew        bool               `json:"is_new"`
    IsComingSoon bool               `json:"is_coming_soon"`
    IsPublished  bool               `json:"is_published"`
    SortOrder    int                `json:"sort_order"`
    Name         string             `json:"name"`
    Description  *string            `json:"description,omitempty"`
    Children     []CategoryResponse `json:"children,omitempty"`
    CreatedAt    time.Time          `json:"created_at"`
    UpdatedAt    time.Time          `json:"updated_at"`
}
```

> `Name` and `Description` in the response are assembled by the service from the EAV rows:
> find `WHERE field='name' AND lang=resolvedLang` and `WHERE field='description' AND lang=resolvedLang`.

---

## Validation Rules

| Field | Rule |
|-------|------|
| `translations` | Required on create; MUST include one entry for each supported language (`en`, `ar`) |
| `translations[].name` | 1–200 chars, globally unique per language (case-insensitive, checked via service before insert) |
| `translations[].description` | Optional, max 1000 chars |
| `parent_id` | Must be a valid UUID of an existing non-deleted category; must not create a cycle |
| `image_url` | Must be a valid URL if provided |
| `sort_order` | Non-negative integer |

---

## State Transitions

```
[Created] is_published=true  →  visible to shops
[Created] is_published=false →  hidden from shops (draft)
[Published] → SET is_published=false → hidden (reversible)
[Any state] → DELETE (soft delete) → permanently unavailable (still in DB)
```

---

## Supported Languages

| Code | Language |
|------|----------|
| `en` | English |
| `ar` | Arabic |

Defined as a constant in the service layer; validated at request time against each `TranslationInput.Lang`.
