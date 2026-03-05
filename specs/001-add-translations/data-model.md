# Data Model: Backend Translations (i18n)

**Feature**: `001-add-translations`  
**Date**: 2026-03-04  
**Research**: [research.md](./research.md)

---

## Entity Overview

```
users (existing)
  └── user_preferences (1:1, new)

translations (new — static message key store)

store_translations (new — bilingual fields for store entities)
    ↳ references stores.id (FK)

product_translations (new — bilingual fields for product entities)
    ↳ references products.id (FK)
```

---

## 1. `translations` Table

Stores system-wide static message keys (errors, validation messages, notifications). Managed by admins. Loaded into memory at startup.

### GORM Model: `Translation`

```go
// File: internal/modules/i18n/models/translation.go
package i18nmodels

import "github.com/robaa12/goorder-backend/internal/common/models"

type TranslationCategory string

const (
    CategoryValidation   TranslationCategory = "validation"
    CategoryError        TranslationCategory = "error"
    CategoryNotification TranslationCategory = "notification"
    CategoryGeneral      TranslationCategory = "general"
    CategoryAuth         TranslationCategory = "auth"
)

type Translation struct {
    models.BaseModel

    Key      string              `gorm:"uniqueIndex;not null;size:255"   json:"key"`
    En       string              `gorm:"not null;type:text"              json:"en"`
    Ar       string              `gorm:"not null;type:text"              json:"ar"`
    Category TranslationCategory `gorm:"type:varchar(50);index"          json:"category"`
}

func (Translation) TableName() string { return "translations" }
```

### SQL Schema (goose migration)

```sql
-- +goose Up
CREATE TABLE translations (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    key        VARCHAR(255) NOT NULL,
    en         TEXT         NOT NULL,
    ar         TEXT         NOT NULL,
    category   VARCHAR(50),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    CONSTRAINT translations_key_unique UNIQUE (key)
);

CREATE INDEX idx_translations_category ON translations (category);
CREATE INDEX idx_translations_deleted_at ON translations (deleted_at);

-- +goose Down
DROP TABLE IF EXISTS translations;
```

### Validation Rules

| Field      | Rule                                                   |
|------------|--------------------------------------------------------|
| `key`      | Required. Unique. Dot-notation format (e.g., `auth.invalid_credentials`). Max 255 chars. |
| `en`       | Required. Non-empty text.                             |
| `ar`       | Required. Non-empty text.                             |
| `category` | Optional. Must be one of: `validation`, `error`, `notification`, `general`, `auth`. |

---

## 2. `user_preferences` Table

Stores per-user language, timezone, and currency preferences. One record per user, created on first save.

### GORM Model: `UserPreference`

```go
// File: internal/modules/i18n/models/user_preference.go
package i18nmodels

import (
    "github.com/google/uuid"
    "github.com/robaa12/goorder-backend/internal/common/models"
)

type UserPreference struct {
    models.BaseModel

    UserID   uuid.UUID `gorm:"uniqueIndex;not null"           json:"user_id"`
    Language string    `gorm:"size:10;not null;default:'en'"  json:"language"`
    Timezone string    `gorm:"size:50;not null;default:'UTC'" json:"timezone"`
    Currency string    `gorm:"size:10;not null;default:'USD'" json:"currency"`
}

func (UserPreference) TableName() string { return "user_preferences" }
```

### SQL Schema

```sql
-- +goose Up
CREATE TABLE user_preferences (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    language   VARCHAR(10) NOT NULL DEFAULT 'en',
    timezone   VARCHAR(50) NOT NULL DEFAULT 'UTC',
    currency   VARCHAR(10) NOT NULL DEFAULT 'USD',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    CONSTRAINT user_preferences_user_id_unique UNIQUE (user_id)
);

CREATE INDEX idx_user_preferences_deleted_at ON user_preferences (deleted_at);

-- +goose Down
DROP TABLE IF EXISTS user_preferences;
```

### Validation Rules

| Field      | Rule                                             |
|------------|--------------------------------------------------|
| `user_id`  | Required. Must reference a valid `users.id`.    |
| `language` | Required. Must be one of: `en`, `ar`. Default `en`. |
| `timezone` | Optional on update. Max 50 chars. Default `UTC`. |
| `currency` | Optional on update. Max 10 chars. Default `USD`. |

### State Transitions

```
[No record]  ---(first PUT/PATCH)--->  [Preference record created with provided values]
[Exists]     ---(PUT/PATCH)--------->  [Fields updated; partial updates allowed]
[Exists]     ---(user deleted)------->  [Cascade deleted via FK ON DELETE CASCADE]
```

---

## 3. `store_translations` Table

Stores bilingual text fields (`name`, `description`) for store entities. Owned and queried by the store module's translation repository. One row per store × field × language combination.

### GORM Model: `StoreTranslation`

```go
// File: internal/modules/i18n/models/store_translation.go
package i18nmodels

import (
    "github.com/google/uuid"
    "github.com/robaa12/goorder-backend/internal/common/models"
)

type StoreTranslation struct {
    models.BaseModel

    StoreID uuid.UUID `gorm:"not null;index"        json:"store_id"`
    Field   string    `gorm:"size:100;not null"      json:"field"`
    Lang    string    `gorm:"size:10;not null"       json:"lang"`
    Value   string    `gorm:"type:text;not null"     json:"value"`
}

func (StoreTranslation) TableName() string { return "store_translations" }
```

### SQL Schema (goose migration)

```sql
-- +goose Up
CREATE TABLE store_translations (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id   UUID         NOT NULL,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10)  NOT NULL,
    value      TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    CONSTRAINT store_translations_unique UNIQUE (store_id, field, lang)
);

CREATE INDEX idx_store_translations_store   ON store_translations (store_id);
CREATE INDEX idx_store_translations_search  ON store_translations (field, lang, value);
CREATE INDEX idx_store_translations_deleted ON store_translations (deleted_at);

-- +goose Down
DROP TABLE IF EXISTS store_translations;
```

### Validation Rules

| Field      | Rule                                                   |
|------------|--------------------------------------------------------|
| `store_id` | Required. Must reference a valid `stores.id`.          |
| `field`    | Required. One of: `name`, `description`. Max 100 chars.|
| `lang`     | Required. One of: `en`, `ar`. Max 10 chars.            |
| `value`    | Required. Non-empty text.                              |

### Read Pattern

```sql
-- Get translated field for a store in the requested language (with en fallback)
SELECT value FROM store_translations
WHERE store_id = $1 AND field = $2 AND lang = $3 AND deleted_at IS NULL
LIMIT 1;
-- If no rows: retry with lang = 'en'. If still no rows: return "".
```

### Filter/Sort Pattern (SC-005)

```sql
-- Filter stores by Arabic name
SELECT s.* FROM stores s
JOIN store_translations st
  ON st.store_id = s.id
  AND st.field = 'name'
  AND st.lang = 'ar'
  AND st.deleted_at IS NULL
WHERE st.value ILIKE '%مطعم%';
```

---

## 4. `product_translations` Table

Stores bilingual text fields (`name`, `description`) for product entities. Owned and queried by the product module's translation repository. One row per product × field × language combination.

### GORM Model: `ProductTranslation`

```go
// File: internal/modules/i18n/models/product_translation.go
package i18nmodels

import (
    "github.com/google/uuid"
    "github.com/robaa12/goorder-backend/internal/common/models"
)

type ProductTranslation struct {
    models.BaseModel

    ProductID uuid.UUID `gorm:"not null;index"        json:"product_id"`
    Field     string    `gorm:"size:100;not null"      json:"field"`
    Lang      string    `gorm:"size:10;not null"       json:"lang"`
    Value     string    `gorm:"type:text;not null"     json:"value"`
}

func (ProductTranslation) TableName() string { return "product_translations" }
```

### SQL Schema (goose migration)

```sql
-- +goose Up
CREATE TABLE product_translations (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID         NOT NULL,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10)  NOT NULL,
    value      TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    CONSTRAINT product_translations_unique UNIQUE (product_id, field, lang)
);

CREATE INDEX idx_product_translations_product ON product_translations (product_id);
CREATE INDEX idx_product_translations_search  ON product_translations (field, lang, value);
CREATE INDEX idx_product_translations_deleted ON product_translations (deleted_at);

-- +goose Down
DROP TABLE IF EXISTS product_translations;
```

### Validation Rules

| Field        | Rule                                                   |
|--------------|--------------------------------------------------------|
| `product_id` | Required. Must reference a valid `products.id`.        |
| `field`      | Required. One of: `name`, `description`. Max 100 chars.|
| `lang`       | Required. One of: `en`, `ar`. Max 10 chars.            |
| `value`      | Required. Non-empty text.                              |

### Read Pattern

```sql
-- Get translated field for a product in the requested language (with en fallback)
SELECT value FROM product_translations
WHERE product_id = $1 AND field = $2 AND lang = $3 AND deleted_at IS NULL
LIMIT 1;
-- If no rows: retry with lang = 'en'. If still no rows: return "".
```

---

## 5. In-Memory Translation Cache

Not a database entity — documents the runtime data structure used by `internal/pkg/i18n`.

### Structure

```go
// internal/pkg/i18n/i18n.go
type Translator struct {
    mu      sync.RWMutex
    data    map[string]map[string]string  // key → { "en": "...", "ar": "..." }
    db      *gorm.DB
    Default *Translator  // package-level singleton
}
```

### Load Sequence

```
main.go: database.Connect()
       → i18n.Init(db)          // loads all Translation rows into memory
       → i18n.StartReload(ctx)  // starts 60s background goroutine
       → setupRoutes(...)       // middleware can now call i18n.T(lang, key)
```

### Lookup Logic

```
T(lang, key):
  1. RLock
  2. Look up data[key]
  3. RUnlock
  4. If found: return data[key][lang] ?? data[key]["en"] ?? key
  5. If not found: return key   (never error)
```

---

## 6. Entity Relationships Diagram

```
users (existing)
│ id (PK)
│ language VARCHAR(10)    ← kept for backward compat; not authoritative
│ ...
│
└──1:1── user_preferences (new)
          id (PK)
          user_id (FK → users.id, UNIQUE)
          language VARCHAR(10)   ← authoritative preference
          timezone VARCHAR(50)
          currency VARCHAR(10)


translations (new)
  id (PK)
  key VARCHAR(255) UNIQUE
  en TEXT
  ar TEXT
  category VARCHAR(50)


store_translations (new)
  id (PK)
  store_id UUID  (logical FK → stores.id; enforced FK added when stores table is created)
  field VARCHAR(100)   ← 'name' | 'description'
  lang VARCHAR(10)     ← 'en' | 'ar'
  value TEXT
  UNIQUE(store_id, field, lang)


product_translations (new)
  id (PK)
  product_id UUID  (logical FK → products.id; enforced FK added when products table is created)
  field VARCHAR(100)   ← 'name' | 'description'
  lang VARCHAR(10)     ← 'en' | 'ar'
  value TEXT
  UNIQUE(product_id, field, lang)
```

> **Note**: FK constraints (`REFERENCES stores(id)`, `REFERENCES products(id)`) are intentionally deferred to the sprints that create those tables. Referential integrity is enforced at the service layer until then.

---

## 7. Full Migration File

**Filename**: `migrations/20260305000001_create_i18n_tables.sql`

```sql
-- +goose Up
-- +goose StatementBegin

-- user_preferences: per-user language, timezone, currency
CREATE TABLE user_preferences (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    language   VARCHAR(10) NOT NULL DEFAULT 'en',
    timezone   VARCHAR(50) NOT NULL DEFAULT 'UTC',
    currency   VARCHAR(10) NOT NULL DEFAULT 'USD',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT user_preferences_user_id_unique UNIQUE (user_id)
);
CREATE INDEX idx_user_preferences_deleted_at ON user_preferences (deleted_at);

-- translations: static system message keys (errors, validation, notifications)
CREATE TABLE translations (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    key        VARCHAR(255) NOT NULL,
    en         TEXT         NOT NULL,
    ar         TEXT         NOT NULL,
    category   VARCHAR(50),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT translations_key_unique UNIQUE (key)
);
CREATE INDEX idx_translations_category   ON translations (category);
CREATE INDEX idx_translations_deleted_at ON translations (deleted_at);

-- store_translations: bilingual name/description fields for store entities
CREATE TABLE store_translations (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id   UUID         NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10)  NOT NULL,
    value      TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT store_translations_unique UNIQUE (store_id, field, lang)
);
CREATE INDEX idx_store_translations_store   ON store_translations (store_id);
CREATE INDEX idx_store_translations_search  ON store_translations (field, lang, value);
CREATE INDEX idx_store_translations_deleted ON store_translations (deleted_at);

-- product_translations: bilingual name/description fields for product entities
CREATE TABLE product_translations (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID         NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10)  NOT NULL,
    value      TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT product_translations_unique UNIQUE (product_id, field, lang)
);
CREATE INDEX idx_product_translations_product ON product_translations (product_id);
CREATE INDEX idx_product_translations_search  ON product_translations (field, lang, value);
CREATE INDEX idx_product_translations_deleted ON product_translations (deleted_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS product_translations;
DROP TABLE IF EXISTS store_translations;
DROP TABLE IF EXISTS translations;
DROP TABLE IF EXISTS user_preferences;
-- +goose StatementEnd
```
