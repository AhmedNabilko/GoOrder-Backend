# Data Model: City Module

**Branch**: `001-city-module` | **Date**: 2026-03-10

---

## Entities

### 1. City

Primary table representing a serviceable geographic area.

| Column | Go Type | DB Type | Constraints | Default |
|--------|---------|---------|-------------|---------|
| `id` | `uuid.UUID` | `UUID` | PK, not null | `gen_random_uuid()` |
| `image_url` | `*string` | `TEXT` | nullable | — |
| `country_code` | `string` | `VARCHAR(10)` | not null | — |
| `country_name` | `string` | `VARCHAR(100)` | not null | — |
| `currency_code` | `string` | `VARCHAR(10)` | not null | — |
| `latitude` | `float64` | `DECIMAL(10,7)` | not null | — |
| `longitude` | `float64` | `DECIMAL(10,7)` | not null | — |
| `boundary_polygon` | `json.RawMessage` | `JSONB` | nullable | `NULL` |
| `status` | `bool` | `BOOLEAN` | not null | `true` |
| `is_delivery_enabled` | `bool` | `BOOLEAN` | not null | `true` |
| `base_delivery_fee` | `float64` | `DECIMAL(10,2)` | not null | `0` |
| `service_fee_rate` | `float64` | `DECIMAL(5,4)` | not null | `0` |
| `support_phone` | `*string` | `VARCHAR(20)` | nullable | — |
| `created_at` | `time.Time` | `TIMESTAMPTZ` | not null | `now()` |
| `updated_at` | `time.Time` | `TIMESTAMPTZ` | not null | `now()` |
| `deleted_at` | `gorm.DeletedAt` | `TIMESTAMPTZ` | nullable, indexed | `NULL` |

**Indexes**:
- `idx_cities_status` on `(status)` where `deleted_at IS NULL`
- `idx_cities_is_delivery_enabled` on `(is_delivery_enabled)` where `deleted_at IS NULL`
- `idx_cities_deleted_at` on `(deleted_at)`

**Notes**:
- `boundary_polygon` stores a JSON array of `{lat, lng}` objects, e.g. `[{"lat":30.1,"lng":31.2}, ...]`
- A polygon with fewer than 3 points is treated as invalid and the city is skipped in delivery checks
- Soft deletes via `deleted_at` (GORM convention)

---

### 2. CityTranslation

EAV translation table (identical pattern to `category_translations`).

| Column | Go Type | DB Type | Constraints | Default |
|--------|---------|---------|-------------|---------|
| `id` | `uuid.UUID` | `UUID` | PK, not null | `gen_random_uuid()` |
| `city_id` | `uuid.UUID` | `UUID` | FK → cities.id, not null, indexed | — |
| `field` | `string` | `VARCHAR(100)` | not null, values: `name` \| `description` | — |
| `lang` | `string` | `VARCHAR(10)` | not null, values: `en` \| `ar` | — |
| `value` | `string` | `TEXT` | not null | — |
| `created_at` | `time.Time` | `TIMESTAMPTZ` | not null | `now()` |
| `updated_at` | `time.Time` | `TIMESTAMPTZ` | not null | `now()` |
| `deleted_at` | `gorm.DeletedAt` | `TIMESTAMPTZ` | nullable, indexed | `NULL` |

**Unique Constraint**: `(city_id, field, lang)` where `deleted_at IS NULL`

**Indexes**:
- `idx_city_translations_city_id` on `(city_id)`
- `idx_city_translations_field_lang` on `(field, lang)`
- `idx_city_translations_value` on `(value)` — supports `ILIKE` search
- `idx_city_translations_deleted_at` on `(deleted_at)`

---

## Go Struct Definitions

### models/city.go

```go
package models

import (
    "encoding/json"

    commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type City struct {
    commonModels.BaseModel
    ImageURL          *string         `gorm:"type:text"`
    CountryCode       string          `gorm:"type:varchar(10);not null"`
    CountryName       string          `gorm:"type:varchar(100);not null"`
    CurrencyCode      string          `gorm:"type:varchar(10);not null"`
    Latitude          float64         `gorm:"type:decimal(10,7);not null"`
    Longitude         float64         `gorm:"type:decimal(10,7);not null"`
    BoundaryPolygon   json.RawMessage `gorm:"type:jsonb"`
    Status            bool            `gorm:"not null;default:true"`
    IsDeliveryEnabled bool            `gorm:"not null;default:true"`
    BaseDeliveryFee   float64         `gorm:"type:decimal(10,2);not null;default:0"`
    ServiceFeeRate    float64         `gorm:"type:decimal(5,4);not null;default:0"`
    SupportPhone      *string         `gorm:"type:varchar(20)"`

    Translations []CityTranslation `gorm:"foreignKey:CityID" json:"-"`
}
```

### models/city_translation.go

```go
package models

import (
    "github.com/google/uuid"
    commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type CityTranslation struct {
    commonModels.BaseModel
    CityID uuid.UUID `gorm:"type:uuid;not null;index"`
    Field  string    `gorm:"type:varchar(100);not null"`
    Lang   string    `gorm:"type:varchar(10);not null"`
    Value  string    `gorm:"type:text;not null"`
}
```

---

## GeoPoint Type (shared utility)

### internal/common/geo/polygon.go

```go
package geo

// GeoPoint represents a latitude/longitude coordinate.
type GeoPoint struct {
    Lat float64 `json:"lat"`
    Lng float64 `json:"lng"`
}

// IsPointInPolygon returns true if (lat, lng) is inside the polygon
// using the ray-casting (even-odd rule) algorithm.
// Returns false for polygons with fewer than 3 points.
func IsPointInPolygon(lat, lng float64, polygon []GeoPoint) bool {
    n := len(polygon)
    if n < 3 {
        return false
    }
    inside := false
    j := n - 1
    for i := 0; i < n; i++ {
        xi, yi := polygon[i].Lng, polygon[i].Lat
        xj, yj := polygon[j].Lng, polygon[j].Lat
        if ((yi > lat) != (yj > lat)) && (lng < (xj-xi)*(lat-yi)/(yj-yi)+xi) {
            inside = !inside
        }
        j = i
    }
    return inside
}
```

---

## Database Migration

**File**: `migrations/YYYYMMDDHHMMSS_create_cities_tables.sql`

```sql
-- +goose Up

CREATE TABLE cities (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    image_url        TEXT,
    country_code     VARCHAR(10)    NOT NULL,
    country_name     VARCHAR(100)   NOT NULL,
    currency_code    VARCHAR(10)    NOT NULL,
    latitude         DECIMAL(10,7)  NOT NULL,
    longitude        DECIMAL(10,7)  NOT NULL,
    boundary_polygon JSONB,
    status           BOOLEAN        NOT NULL DEFAULT TRUE,
    is_delivery_enabled BOOLEAN     NOT NULL DEFAULT TRUE,
    base_delivery_fee   DECIMAL(10,2) NOT NULL DEFAULT 0,
    service_fee_rate    DECIMAL(5,4)  NOT NULL DEFAULT 0,
    support_phone    VARCHAR(20),
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ
);

CREATE INDEX idx_cities_status ON cities (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_cities_is_delivery_enabled ON cities (is_delivery_enabled) WHERE deleted_at IS NULL;
CREATE INDEX idx_cities_deleted_at ON cities (deleted_at);

CREATE TABLE city_translations (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city_id    UUID         NOT NULL REFERENCES cities(id) ON DELETE CASCADE,
    field      VARCHAR(100) NOT NULL,
    lang       VARCHAR(10)  NOT NULL,
    value      TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT uq_city_translations UNIQUE (city_id, field, lang)
);

CREATE INDEX idx_city_translations_city_id    ON city_translations (city_id);
CREATE INDEX idx_city_translations_field_lang ON city_translations (field, lang);
CREATE INDEX idx_city_translations_value      ON city_translations (value);
CREATE INDEX idx_city_translations_deleted_at ON city_translations (deleted_at);

CREATE OR REPLACE FUNCTION update_cities_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_cities_updated_at
BEFORE UPDATE ON cities
FOR EACH ROW EXECUTE FUNCTION update_cities_updated_at();

CREATE OR REPLACE FUNCTION update_city_translations_updated_at()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_city_translations_updated_at
BEFORE UPDATE ON city_translations
FOR EACH ROW EXECUTE FUNCTION update_city_translations_updated_at();

-- +goose Down

DROP TRIGGER IF EXISTS trg_city_translations_updated_at ON city_translations;
DROP TRIGGER IF EXISTS trg_cities_updated_at ON cities;
DROP FUNCTION IF EXISTS update_city_translations_updated_at();
DROP FUNCTION IF EXISTS update_cities_updated_at();
DROP TABLE IF EXISTS city_translations;
DROP TABLE IF EXISTS cities;
```

---

## Relationships

```
City (1) ──── (*) CityTranslation
                    city_id FK → cities.id
                    field ∈ {name, description}
                    lang ∈ {en, ar}
```

---

## State Transitions

```
City.status:
  true (active)  ←→  false (inactive)
  - false hides city from all public endpoints (list, search, delivery check)
  - Admin can toggle via PUT /api/v1/cities/:id

City.is_delivery_enabled:
  true  ←→  false
  - false causes delivery check to return {is_available: false} even if coords are inside boundary
  - status must ALSO be true for delivery to be considered
```

---

## Uniqueness Rules

- City `name` (field='name', lang='en') must be unique across all non-deleted cities.
- Enforced by `NameExists(ctx, "en", name, excludeID *uuid.UUID) (bool, error)` in the repository layer before any create or update operation.
