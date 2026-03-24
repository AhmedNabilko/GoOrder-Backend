# Data Model: Menu Module

**Branch**: `001-menu-module` | **Date**: 2026-03-24

---

## Entity Relationship Overview

```
stores (existing)
  └── menu_items  (store_id FK)
        ├── menu_item_translations  (EAV: field ∈ {name, description})
        ├── menu_item_images        (url, is_primary, sort_order)
        └── menu_item_option_groups (is_required distinguishes variants vs options)
              ├── menu_item_option_group_translations  (EAV: field = name)
              └── menu_item_option_values
                    └── menu_item_option_value_translations  (EAV: field = name)

categories (existing, cross-module)
  └── menu_items.category_id  (optional FK, ON DELETE SET NULL)
```

---

## Go Models

### `menu_item.go`

```go
type MenuItem struct {
    commonModels.BaseModel

    StoreID          uuid.UUID  `gorm:"type:uuid;not null;index"`
    CategoryID       *uuid.UUID `gorm:"type:uuid;index"`
    BasePrice        float64    `gorm:"type:decimal(10,2);not null;default:0.00"`
    CompareAtPrice   *float64   `gorm:"type:decimal(10,2)"`
    IsAvailable      bool       `gorm:"not null;default:true;index"`
    IsActive         bool       `gorm:"not null;default:true;index"`
    SortOrder        int        `gorm:"not null;default:0"`

    // Relationships (not serialized directly)
    Translations []MenuItemTranslation  `gorm:"foreignKey:MenuItemID" json:"-"`
    Images       []MenuItemImage        `gorm:"foreignKey:MenuItemID" json:"-"`
    OptionGroups []MenuItemOptionGroup  `gorm:"foreignKey:MenuItemID" json:"-"`
}
```

### `menu_item_translation.go`

```go
type MenuItemTranslation struct {
    commonModels.BaseModel

    MenuItemID uuid.UUID `gorm:"type:uuid;not null;index"`
    Field      string    `gorm:"type:varchar(100);not null"` // "name" | "description"
    Lang       string    `gorm:"type:varchar(10);not null"`  // "en" | "ar"
    Value      string    `gorm:"type:text;not null"`
}
// Unique constraint: (menu_item_id, field, lang)
```

### `menu_item_image.go`

```go
type MenuItemImage struct {
    commonModels.BaseModel

    MenuItemID uuid.UUID `gorm:"type:uuid;not null;index"`
    URL        string    `gorm:"type:text;not null"`
    IsPrimary  bool      `gorm:"not null;default:false"`
    SortOrder  int       `gorm:"not null;default:0"`
}
```

### `option_group.go`

```go
type MenuItemOptionGroup struct {
    commonModels.BaseModel

    MenuItemID    uuid.UUID `gorm:"type:uuid;not null;index"`
    IsRequired    bool      `gorm:"not null;default:false"` // true = variant, false = option
    MinSelections int       `gorm:"not null;default:0"`
    MaxSelections *int      `gorm:"type:integer"`           // NULL = unlimited
    SortOrder     int       `gorm:"not null;default:0"`

    // Relationships
    Translations []MenuItemOptionGroupTranslation `gorm:"foreignKey:OptionGroupID" json:"-"`
    Values       []MenuItemOptionValue            `gorm:"foreignKey:OptionGroupID" json:"-"`
}
```

### `option_group_translation.go`

```go
type MenuItemOptionGroupTranslation struct {
    commonModels.BaseModel

    OptionGroupID uuid.UUID `gorm:"type:uuid;not null;index"`
    Field         string    `gorm:"type:varchar(100);not null"` // "name"
    Lang          string    `gorm:"type:varchar(10);not null"`
    Value         string    `gorm:"type:text;not null"`
}
// Unique constraint: (option_group_id, field, lang)
```

### `option_value.go`

```go
type MenuItemOptionValue struct {
    commonModels.BaseModel

    OptionGroupID   uuid.UUID `gorm:"type:uuid;not null;index"`
    PriceAdjustment float64   `gorm:"type:decimal(10,2);not null;default:0.00"` // can be negative
    IsAvailable     bool      `gorm:"not null;default:true"`
    SortOrder       int       `gorm:"not null;default:0"`

    // Relationships
    Translations []MenuItemOptionValueTranslation `gorm:"foreignKey:OptionValueID" json:"-"`
}
```

### `option_value_translation.go`

```go
type MenuItemOptionValueTranslation struct {
    commonModels.BaseModel

    OptionValueID uuid.UUID `gorm:"type:uuid;not null;index"`
    Field         string    `gorm:"type:varchar(100);not null"` // "name"
    Lang          string    `gorm:"type:varchar(10);not null"`
    Value         string    `gorm:"type:text;not null"`
}
// Unique constraint: (option_value_id, field, lang)
```

---

## Database Schema (Goose Migration)

**Migration file**: `20260324000001_create_menu_tables.sql`

```sql
-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS menu_items (
    id               UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id         UUID         NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    category_id      UUID         REFERENCES categories(id) ON DELETE SET NULL,
    base_price       DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    compare_at_price DECIMAL(10,2),
    is_available     BOOLEAN      NOT NULL DEFAULT true,
    is_active        BOOLEAN      NOT NULL DEFAULT true,
    sort_order       INTEGER      NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at       TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_menu_items_store_id    ON menu_items (store_id);
CREATE INDEX IF NOT EXISTS idx_menu_items_category_id ON menu_items (category_id);
CREATE INDEX IF NOT EXISTS idx_menu_items_is_available ON menu_items (is_available);
CREATE INDEX IF NOT EXISTS idx_menu_items_is_active   ON menu_items (is_active);

CREATE OR REPLACE TRIGGER update_menu_items_updated_at
    BEFORE UPDATE ON menu_items
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- EAV translations
CREATE TABLE IF NOT EXISTS menu_item_translations (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    menu_item_id UUID         NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    field        VARCHAR(100) NOT NULL,
    lang         VARCHAR(10)  NOT NULL,
    value        TEXT         NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at   TIMESTAMPTZ,
    CONSTRAINT menu_item_translations_unique UNIQUE (menu_item_id, field, lang)
);

CREATE INDEX IF NOT EXISTS idx_menu_item_translations_item_id ON menu_item_translations (menu_item_id);

-- Images (multiple per item, one primary)
CREATE TABLE IF NOT EXISTS menu_item_images (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    menu_item_id UUID        NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    url          TEXT        NOT NULL,
    is_primary   BOOLEAN     NOT NULL DEFAULT false,
    sort_order   INTEGER     NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at   TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_menu_item_images_item_id ON menu_item_images (menu_item_id);

-- Option groups (variants = required, options = optional)
CREATE TABLE IF NOT EXISTS menu_item_option_groups (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    menu_item_id   UUID        NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    is_required    BOOLEAN     NOT NULL DEFAULT false,
    min_selections INTEGER     NOT NULL DEFAULT 0,
    max_selections INTEGER,
    sort_order     INTEGER     NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_menu_item_option_groups_item_id ON menu_item_option_groups (menu_item_id);

CREATE OR REPLACE TRIGGER update_menu_item_option_groups_updated_at
    BEFORE UPDATE ON menu_item_option_groups
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Option group translations (EAV)
CREATE TABLE IF NOT EXISTS menu_item_option_group_translations (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    option_group_id UUID         NOT NULL REFERENCES menu_item_option_groups(id) ON DELETE CASCADE,
    field           VARCHAR(100) NOT NULL,
    lang            VARCHAR(10)  NOT NULL,
    value           TEXT         NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at      TIMESTAMPTZ,
    CONSTRAINT option_group_translations_unique UNIQUE (option_group_id, field, lang)
);

-- Option values
CREATE TABLE IF NOT EXISTS menu_item_option_values (
    id               UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    option_group_id  UUID         NOT NULL REFERENCES menu_item_option_groups(id) ON DELETE CASCADE,
    price_adjustment DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    is_available     BOOLEAN      NOT NULL DEFAULT true,
    sort_order       INTEGER      NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at       TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_menu_item_option_values_group_id ON menu_item_option_values (option_group_id);

CREATE OR REPLACE TRIGGER update_menu_item_option_values_updated_at
    BEFORE UPDATE ON menu_item_option_values
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Option value translations (EAV)
CREATE TABLE IF NOT EXISTS menu_item_option_value_translations (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    option_value_id UUID         NOT NULL REFERENCES menu_item_option_values(id) ON DELETE CASCADE,
    field           VARCHAR(100) NOT NULL,
    lang            VARCHAR(10)  NOT NULL,
    value           TEXT         NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at      TIMESTAMPTZ,
    CONSTRAINT option_value_translations_unique UNIQUE (option_value_id, field, lang)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS menu_item_option_value_translations;
DROP TABLE IF EXISTS menu_item_option_values;
DROP TABLE IF EXISTS menu_item_option_group_translations;
DROP TABLE IF EXISTS menu_item_option_groups;
DROP TABLE IF EXISTS menu_item_images;
DROP TABLE IF EXISTS menu_item_translations;
DROP TABLE IF EXISTS menu_items;
-- +goose StatementEnd
```

---

## Validation Rules

| Entity | Field | Rule |
|---|---|---|
| MenuItem | base_price | ≥ 0, decimal(10,2) |
| MenuItem | compare_at_price | nullable, ≥ 0, decimal(10,2) |
| MenuItem | translations | required EN + AR; fields: name (required), description (optional) |
| MenuItem | category_id | optional, must be valid category UUID if provided |
| MenuItemImage | url | valid URL, non-empty |
| MenuItemImage | is_primary | exactly one image must be primary if images provided |
| OptionGroup | min_selections | ≥ 0; for is_required=true, min_selections ≥ 1 |
| OptionGroup | max_selections | nullable; if set, must be ≥ min_selections |
| OptionGroup | translations | required EN + AR; field: name |
| OptionGroup | values | at least 1 value required |
| OptionValue | price_adjustment | any decimal(10,2) value (can be negative) |
| OptionValue | translations | required EN + AR; field: name |

---

## State Transitions

```
MenuItem.is_available:  true ↔ false  (store owner toggle, also part of bulk-toggle)
MenuItem.is_active:     true ↔ false  (store owner toggle, also part of bulk-toggle)
MenuItem.deleted_at:    NULL → timestamp  (soft delete, irreversible via API)

OptionValue.is_available: true ↔ false  (store owner per-value toggle via update endpoint)
```

---

## Key Indexes

| Table | Index | Purpose |
|---|---|---|
| menu_items | store_id | Filter items by store (primary list query) |
| menu_items | category_id | Filter items by category |
| menu_items | is_available, is_active | Filter for customer-facing queries |
| menu_item_translations | menu_item_id | Join for language resolution |
| menu_item_option_groups | menu_item_id | Preload option groups per item |
| menu_item_option_values | option_group_id | Preload values per group |
