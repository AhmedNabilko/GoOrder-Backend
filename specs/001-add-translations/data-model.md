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

entity_translations (new — polymorphic bilingual content for store/product)
    ↳ references stores.id  (entity_type = 'store')
    ↳ references products.id (entity_type = 'product')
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

## 3. `entity_translations` Table

Polymorphic bilingual content store for any entity that needs translated text fields (initially: stores, products).

### GORM Model: `EntityTranslation`

```go
// File: internal/modules/i18n/models/entity_translation.go
package i18nmodels

import (
    "github.com/google/uuid"
    "github.com/robaa12/goorder-backend/internal/common/models"
)

type EntityTranslation struct {
    models.BaseModel

    EntityID   uuid.UUID `gorm:"not null;index"                     json:"entity_id"`
    EntityType string    `gorm:"size:50;not null;index"             json:"entity_type"`
    Field      string    `gorm:"size:100;not null"                  json:"field"`
    Lang       string    `gorm:"size:10;not null"                   json:"lang"`
    Value      string    `gorm:"type:text;not null"                 json:"value"`
}

func (EntityTranslation) TableName() string { return "entity_translations" }
```

### SQL Schema

```sql
-- +goose Up
CREATE TABLE entity_translations (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id   UUID         NOT NULL,
    entity_type VARCHAR(50)  NOT NULL,
    field       VARCHAR(100) NOT NULL,
    lang        VARCHAR(10)  NOT NULL,
    value       TEXT         NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ,

    CONSTRAINT entity_translations_unique UNIQUE (entity_id, entity_type, field, lang)
);

-- Index for fast lookup by entity (primary read pattern)
CREATE INDEX idx_entity_translations_entity ON entity_translations (entity_type, entity_id);

-- Index for filter/sort queries on translated values (SC-005)
CREATE INDEX idx_entity_translations_search ON entity_translations (entity_type, field, lang, value);

CREATE INDEX idx_entity_translations_deleted_at ON entity_translations (deleted_at);

-- +goose Down
DROP TABLE IF EXISTS entity_translations;
```

### Validation Rules

| Field         | Rule                                                     |
|---------------|----------------------------------------------------------|
| `entity_id`   | Required. Valid UUID.                                    |
| `entity_type` | Required. One of: `store`, `product`. Max 50 chars.     |
| `field`       | Required. One of: `name`, `description`. Max 100 chars. |
| `lang`        | Required. One of: `en`, `ar`. Max 10 chars.             |
| `value`       | Required. Non-empty text.                                |

### Read Pattern

```sql
-- Get translated field for a specific entity and language (with en fallback)
SELECT value FROM entity_translations
WHERE entity_id = $1
  AND entity_type = $2
  AND field = $3
  AND lang = $4
  AND deleted_at IS NULL
LIMIT 1;
-- If no rows: retry with lang = 'en'. If still no rows: return "".
```

### Filter/Sort Pattern (SC-005)

```sql
-- Filter stores by Arabic name
SELECT s.* FROM stores s
JOIN entity_translations et
  ON et.entity_id = s.id
  AND et.entity_type = 'store'
  AND et.field = 'name'
  AND et.lang = 'ar'
  AND et.deleted_at IS NULL
WHERE et.value ILIKE '%مطعم%';
```

---

## 4. In-Memory Translation Cache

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

## 5. Entity Relationships Diagram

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


entity_translations (new)
  id (PK)
  entity_id UUID          ← logical FK to stores.id or products.id
  entity_type VARCHAR(50) ← 'store' | 'product'
  field VARCHAR(100)      ← 'name' | 'description'
  lang VARCHAR(10)        ← 'en' | 'ar'
  value TEXT
  UNIQUE(entity_id, entity_type, field, lang)
```

> **Note**: `entity_translations.entity_id` is a logical (not enforced) FK because PostgreSQL cannot define a FK to multiple tables. Referential integrity is enforced at the application service layer.

---

## 6. Full Migration File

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
CREATE INDEX idx_translations_category  ON translations (category);
CREATE INDEX idx_translations_deleted_at ON translations (deleted_at);

-- entity_translations: polymorphic bilingual fields for store/product entities
CREATE TABLE entity_translations (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id   UUID         NOT NULL,
    entity_type VARCHAR(50)  NOT NULL,
    field       VARCHAR(100) NOT NULL,
    lang        VARCHAR(10)  NOT NULL,
    value       TEXT         NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at  TIMESTAMPTZ,
    CONSTRAINT entity_translations_unique UNIQUE (entity_id, entity_type, field, lang)
);
CREATE INDEX idx_entity_translations_entity   ON entity_translations (entity_type, entity_id);
CREATE INDEX idx_entity_translations_search   ON entity_translations (entity_type, field, lang, value);
CREATE INDEX idx_entity_translations_deleted_at ON entity_translations (deleted_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS entity_translations;
DROP TABLE IF EXISTS translations;
DROP TABLE IF EXISTS user_preferences;
-- +goose StatementEnd
```
