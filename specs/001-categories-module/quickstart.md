# Quickstart: Categories Module

**Branch**: `001-categories-module`

---

## Prerequisites

- Go 1.21+, PostgreSQL 15+, Redis running (`make docker-up`)
- Existing migrations applied
- A valid admin JWT token (via `POST /api/v1/auth/login` with `role=admin` user)

---

## File Layout (to be created)

```
internal/modules/categories/
├── dto/
│   └── category_dto.go           # Request/response DTOs
├── models/
│   ├── category.go               # Category GORM model
│   └── category_translation.go  # CategoryTranslation GORM model (EAV)
├── repository/
│   └── category_repository.go   # DB operations
├── service/
│   └── category_service.go      # Business logic
└── handlers/
    └── category_handler.go      # Fiber handlers

migrations/
└── 20260309000001_create_categories_tables.sql

internal/modules/i18n/locales/
├── en.json    # +10 category.* keys
└── ar.json    # +10 category.* keys

cmd/api/main.go   # wire + register routes
```

---

## Step 1: Database Migration

`migrations/20260309000001_create_categories_tables.sql`:

```sql
-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS categories (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id     UUID        REFERENCES categories(id) ON DELETE SET NULL,
    image_url     TEXT,
    is_new        BOOLEAN     NOT NULL DEFAULT false,
    is_coming_soon BOOLEAN    NOT NULL DEFAULT false,
    is_published  BOOLEAN     NOT NULL DEFAULT true,
    sort_order    INTEGER     NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_categories_parent_id    ON categories (parent_id);
CREATE INDEX IF NOT EXISTS idx_categories_is_published ON categories (is_published) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_categories_sort_order   ON categories (parent_id, sort_order);
CREATE INDEX IF NOT EXISTS idx_categories_deleted_at   ON categories (deleted_at);

CREATE OR REPLACE TRIGGER update_categories_updated_at
    BEFORE UPDATE ON categories
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- EAV translation table — matches store_translations / product_translations pattern
CREATE TABLE IF NOT EXISTS category_translations (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID         NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    field       VARCHAR(100) NOT NULL,
    lang        VARCHAR(10)  NOT NULL,
    value       TEXT         NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ,
    CONSTRAINT category_translations_unique UNIQUE (category_id, field, lang)
);

CREATE INDEX IF NOT EXISTS idx_category_translations_category ON category_translations (category_id);
CREATE INDEX IF NOT EXISTS idx_category_translations_search   ON category_translations (lang, field, value);
CREATE INDEX IF NOT EXISTS idx_category_translations_deleted  ON category_translations (deleted_at);

CREATE OR REPLACE TRIGGER update_category_translations_updated_at
    BEFORE UPDATE ON category_translations
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS category_translations;
DROP TABLE IF EXISTS categories;
-- +goose StatementEnd
```

Apply: `goose -dir migrations postgres "..." up`

---

## Step 2: Models

### `models/category.go`
```go
package models

import (
    "github.com/google/uuid"
    commonModels "github.com/robaa12/goorder/internal/common/models"
)

type Category struct {
    commonModels.BaseModel
    ParentID     *uuid.UUID            `gorm:"type:uuid;index"`
    ImageURL     *string               `gorm:"type:text"`
    IsNew        bool                  `gorm:"not null;default:false"`
    IsComingSoon bool                  `gorm:"not null;default:false"`
    IsPublished  bool                  `gorm:"not null;default:true"`
    SortOrder    int                   `gorm:"not null;default:0"`
    Parent       *Category             `gorm:"foreignKey:ParentID"   json:"-"`
    Children     []Category            `gorm:"foreignKey:ParentID"   json:"-"`
    Translations []CategoryTranslation `gorm:"foreignKey:CategoryID" json:"-"`
}
```

### `models/category_translation.go`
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

## Step 3: Repository Interface

```go
type CategoryRepository interface {
    Create(ctx context.Context, cat *models.Category, rows []models.CategoryTranslation) error
    GetByID(ctx context.Context, id uuid.UUID) (*models.Category, error)
    List(ctx context.Context, filter ListFilter) ([]models.Category, int64, error)
    ListTree(ctx context.Context, publishedOnly bool) ([]models.Category, error)
    Update(ctx context.Context, cat *models.Category) error
    UpsertTranslations(ctx context.Context, rows []models.CategoryTranslation) error
    Delete(ctx context.Context, id uuid.UUID) error
    // Returns matching EAV rows for a category
    GetTranslations(ctx context.Context, categoryID uuid.UUID) ([]models.CategoryTranslation, error)
    // For uniqueness check: does any other category have field=name, lang=?, LOWER(value)=LOWER(?)?
    NameExists(ctx context.Context, lang, name string, excludeID *uuid.UUID) (bool, error)
    IsAncestor(ctx context.Context, ancestorID, descendantID uuid.UUID) (bool, error)
}
```

---

## Step 4: Service — Building the Response from EAV

```go
// resolveTranslation picks name and description from EAV rows for a given lang
func resolveTranslation(rows []models.CategoryTranslation, lang string) (name string, description *string) {
    for _, r := range rows {
        if r.Lang != lang {
            continue
        }
        switch r.Field {
        case "name":
            name = r.Value
        case "description":
            v := r.Value
            description = &v
        }
    }
    return
}
```

When writing translations from `TranslationInput`:
```go
// For each TranslationInput, produce EAV rows
func inputToRows(categoryID uuid.UUID, inputs []dto.TranslationInput) []models.CategoryTranslation {
    var rows []models.CategoryTranslation
    for _, t := range inputs {
        rows = append(rows, models.CategoryTranslation{
            CategoryID: categoryID, Field: "name", Lang: t.Lang, Value: t.Name,
        })
        if t.Description != nil {
            rows = append(rows, models.CategoryTranslation{
                CategoryID: categoryID, Field: "description", Lang: t.Lang, Value: *t.Description,
            })
        }
    }
    return rows
}
```

---

## Step 5: Route Registration

```go
// in cmd/api/main.go setupRoutes()

categoryRepo    := categoryRepository.NewCategoryRepository(db)
categoryService := categoryService.NewCategoryService(categoryRepo)
categoryHandler := categoryHandlers.NewCategoryHandler(categoryService)

// Public (shop + unauthenticated)
categories := v1.Group("/categories", middleware.I18nMiddleware(i18nEngine))
categories.Get("", categoryHandler.List)
categories.Get("/:id", categoryHandler.GetByID)

// Admin-only
categoriesAdmin := v1.Group("/categories",
    middleware.AuthMiddleware(jwtManager),
    prefLang,
    middleware.RequireAdmin(),
)
categoriesAdmin.Post("", categoryHandler.Create)
categoriesAdmin.Put("/:id", categoryHandler.Update)
categoriesAdmin.Delete("/:id", categoryHandler.Delete)
```

---

## Step 6: i18n Keys

**`en.json`** — add:
```json
"category.created": "Category created successfully",
"category.updated": "Category updated successfully",
"category.deleted": "Category deactivated successfully",
"category.fetched": "Categories fetched successfully",
"category.not_found": "Category not found",
"category.name_conflict": "A category with this name already exists",
"category.invalid_parent": "Parent category not found or invalid",
"category.circular_parent": "A category cannot be its own ancestor",
"category.missing_translations": "Translations for all supported languages are required",
"category.unsupported_language": "Unsupported language code"
```

**`ar.json`** — add:
```json
"category.created": "تم إنشاء الفئة بنجاح",
"category.updated": "تم تحديث الفئة بنجاح",
"category.deleted": "تم إلغاء تفعيل الفئة بنجاح",
"category.fetched": "تم جلب الفئات بنجاح",
"category.not_found": "الفئة غير موجودة",
"category.name_conflict": "توجد فئة بهذا الاسم بالفعل",
"category.invalid_parent": "الفئة الأم غير موجودة أو غير صالحة",
"category.circular_parent": "لا يمكن أن تكون الفئة سلفًا لنفسها",
"category.missing_translations": "مطلوب ترجمات لجميع اللغات المدعومة",
"category.unsupported_language": "كود اللغة غير مدعوم"
```

---

## Quick Test Flow

```bash
TOKEN=$(curl -s -X POST localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"..."}' | jq -r '.data.access_token')

# Create root category
curl -X POST localhost:3000/api/v1/categories \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "is_new": true, "is_published": true, "sort_order": 1,
    "translations": [
      {"lang":"en","name":"Food","description":"All food items"},
      {"lang":"ar","name":"طعام","description":"جميع المواد الغذائية"}
    ]
  }'

# List (Arabic)
curl "localhost:3000/api/v1/categories?lang=ar"

# Tree view
curl "localhost:3000/api/v1/categories?tree=true&lang=en"
```
