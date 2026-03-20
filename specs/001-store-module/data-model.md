# Data Model: Store Module

**Date**: 2026-03-18  
**Feature**: Store Module (001-store-module)  
**Purpose**: Define database entities, relationships, and constraints

---

## Overview

The Store Module introduces three primary entities and extends one existing entity:

1. **Store** - Business/restaurant registered on the platform
2. **StoreCategory** - Predefined business types (Restaurants, Pharmacy, etc.)
3. **StoreTranslation** - Bilingual name/description fields (EAV pattern)
4. **User** (extended) - Existing entity with store_owner role support

**Key Design Decisions**:
- Store translations use existing `store_translations` table (created in Sprint 3)
- Operating hours stored as optional JSONB (display-only, not for availability logic)
- Status managed via PostgreSQL ENUM with service-layer state machine
- Soft deletes enabled via `BaseModel` (preserves order history relationships)
- Geolocation stored as decimal lat/lng (no PostGIS extension needed for MVP)

---

## Entity Definitions

### 1. Store

**Purpose**: Represents a business/restaurant on the GoOrder platform.

**Go Model** (`internal/modules/store/models/store.go`):

```go
package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	"gorm.io/datatypes"
)

type StoreStatus string

const (
	StatusPending   StoreStatus = "pending"
	StatusApproved  StoreStatus = "approved"
	StatusRejected  StoreStatus = "rejected"
	StatusSuspended StoreStatus = "suspended"
)

type Store struct {
	commonModels.BaseModel
	
	// Ownership & Status
	OwnerID        uuid.UUID   `gorm:"type:uuid;not null;uniqueIndex" json:"owner_id"`
	CategoryID     uuid.UUID   `gorm:"type:uuid;not null;index" json:"category_id"`
	Status         StoreStatus `gorm:"type:store_status;not null;default:'pending';index" json:"status"`
	RejectionReason *string    `gorm:"type:text" json:"rejection_reason,omitempty"`
	IsOpen         bool        `gorm:"not null;default:false;index" json:"is_open"`
	
	// Contact Information
	Phone     string  `gorm:"type:varchar(20);not null" json:"phone"`
	Email     *string `gorm:"type:varchar(255)" json:"email,omitempty"`
	
	// Physical Address
	Address    string  `gorm:"type:text;not null" json:"address"`
	City       string  `gorm:"type:varchar(100);not null;index" json:"city"`
	State      *string `gorm:"type:varchar(100)" json:"state,omitempty"`
	Country    string  `gorm:"type:varchar(100);not null" json:"country"`
	PostalCode *string `gorm:"type:varchar(20)" json:"postal_code,omitempty"`
	
	// Geolocation (for proximity search)
	Latitude  float64 `gorm:"type:decimal(10,8);not null;index" json:"latitude"`
	Longitude float64 `gorm:"type:decimal(11,8);not null;index" json:"longitude"`
	
	// Delivery Settings
	DeliveryRadius      float64 `gorm:"type:decimal(5,2);not null;default:5.0" json:"delivery_radius_km"`
	DeliveryFee         float64 `gorm:"type:decimal(10,2);not null;default:0.0" json:"delivery_fee"`
	MinimumOrder        float64 `gorm:"type:decimal(10,2);not null;default:0.0" json:"minimum_order"`
	EstimatedDeliveryTime int   `gorm:"not null;default:30" json:"estimated_delivery_time_minutes"`
	
	// Operating Hours (optional, informational only)
	OperatingHours datatypes.JSON `gorm:"type:jsonb" json:"operating_hours,omitempty"`
	
	// Branding
	LogoURL  *string `gorm:"type:text" json:"logo_url,omitempty"`
	CoverURL *string `gorm:"type:text" json:"cover_url,omitempty"`
	
	// Statistics (updated by future modules)
	Rating       float64 `gorm:"type:decimal(3,2);default:0.0" json:"rating"`
	TotalReviews int     `gorm:"not null;default:0" json:"total_reviews"`
	TotalOrders  int     `gorm:"not null;default:0" json:"total_orders"`
	IsFeatured   bool    `gorm:"not null;default:false;index" json:"is_featured"`
	
	// Relationships (not serialized directly)
	Owner        *User               `gorm:"foreignKey:OwnerID" json:"-"`
	Category     *StoreCategory      `gorm:"foreignKey:CategoryID" json:"-"`
	Translations []StoreTranslation  `gorm:"foreignKey:StoreID" json:"-"`
}

// TableName overrides the default table name
func (Store) TableName() string {
	return "stores"
}
```

**Database Schema** (PostgreSQL):

```sql
-- Create ENUM type for store status
CREATE TYPE store_status AS ENUM ('pending', 'approved', 'rejected', 'suspended');

-- Create stores table
CREATE TABLE stores (
    id                         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id                   UUID         NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    category_id                UUID         NOT NULL REFERENCES store_categories(id) ON DELETE RESTRICT,
    status                     store_status NOT NULL DEFAULT 'pending',
    rejection_reason           TEXT,
    is_open                    BOOLEAN      NOT NULL DEFAULT false,
    
    phone                      VARCHAR(20)  NOT NULL,
    email                      VARCHAR(255),
    
    address                    TEXT         NOT NULL,
    city                       VARCHAR(100) NOT NULL,
    state                      VARCHAR(100),
    country                    VARCHAR(100) NOT NULL,
    postal_code                VARCHAR(20),
    
    latitude                   DECIMAL(10,8) NOT NULL,
    longitude                  DECIMAL(11,8) NOT NULL,
    
    delivery_radius_km         DECIMAL(5,2)  NOT NULL DEFAULT 5.0,
    delivery_fee               DECIMAL(10,2) NOT NULL DEFAULT 0.0,
    minimum_order              DECIMAL(10,2) NOT NULL DEFAULT 0.0,
    estimated_delivery_time_minutes INT      NOT NULL DEFAULT 30,
    
    operating_hours            JSONB,
    
    logo_url                   TEXT,
    cover_url                  TEXT,
    
    rating                     DECIMAL(3,2)  DEFAULT 0.0,
    total_reviews              INT           NOT NULL DEFAULT 0,
    total_orders               INT           NOT NULL DEFAULT 0,
    is_featured                BOOLEAN       NOT NULL DEFAULT false,
    
    created_at                 TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at                 TIMESTAMPTZ   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at                 TIMESTAMPTZ,
    
    CONSTRAINT stores_owner_unique UNIQUE (owner_id),
    CONSTRAINT stores_latitude_range CHECK (latitude BETWEEN -90 AND 90),
    CONSTRAINT stores_longitude_range CHECK (longitude BETWEEN -180 AND 180),
    CONSTRAINT stores_delivery_radius_positive CHECK (delivery_radius_km > 0),
    CONSTRAINT stores_delivery_fee_nonnegative CHECK (delivery_fee >= 0),
    CONSTRAINT stores_minimum_order_nonnegative CHECK (minimum_order >= 0),
    CONSTRAINT stores_rating_range CHECK (rating BETWEEN 0 AND 5)
);

-- Indexes for performance
CREATE INDEX idx_stores_owner_id      ON stores (owner_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_stores_category_id   ON stores (category_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_stores_status        ON stores (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_stores_is_open       ON stores (is_open) WHERE deleted_at IS NULL;
CREATE INDEX idx_stores_city          ON stores (city) WHERE deleted_at IS NULL;
CREATE INDEX idx_stores_latitude      ON stores (latitude) WHERE deleted_at IS NULL;
CREATE INDEX idx_stores_longitude     ON stores (longitude) WHERE deleted_at IS NULL;
CREATE INDEX idx_stores_is_featured   ON stores (is_featured) WHERE deleted_at IS NULL;
CREATE INDEX idx_stores_deleted_at    ON stores (deleted_at);

-- Composite index for geolocation queries
CREATE INDEX idx_stores_location ON stores (latitude, longitude) WHERE deleted_at IS NULL AND status = 'approved';
```

**Validation Rules**:
- `owner_id`: Must reference existing user with `store_owner` role (enforced in service layer)
- `category_id`: Must reference existing active store category
- `phone`: E.164 format (e.g., +1234567890)
- `email`: Valid email format (optional)
- `latitude`: Range -90 to 90 (database constraint)
- `longitude`: Range -180 to 180 (database constraint)
- `delivery_radius_km`: Must be > 0
- `delivery_fee`: Must be ≥ 0
- `minimum_order`: Must be ≥ 0
- `rating`: Range 0.0 to 5.0 (database constraint)

**State Transitions**:
```
pending → approved      (admin approves)
pending → rejected      (admin rejects with reason)
approved → suspended    (admin enforcement)
approved → active       (store owner toggles is_open=true)
suspended → approved    (admin restores)
```

**Operating Hours Format** (optional JSONB):
```json
{
  "monday": {
    "open": "09:00",
    "close": "22:00",
    "closed": false
  },
  "tuesday": {
    "open": "09:00",
    "close": "22:00",
    "closed": false
  },
  "sunday": {
    "open": "",
    "close": "",
    "closed": true
  }
}
```

---

### 2. StoreCategory

**Purpose**: Predefined business types (Restaurants, Pharmacy, Grocery, etc.).

**Go Model** (`internal/modules/store/models/store_category.go`):

```go
package models

import (
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type StoreCategory struct {
	commonModels.BaseModel
	
	// Unique identifier (e.g., "restaurant", "pharmacy")
	Slug      string  `gorm:"type:varchar(50);uniqueIndex;not null" json:"slug"`
	
	// English name (for admin UI and fallback)
	NameEn    string  `gorm:"type:varchar(100);not null" json:"name_en"`
	
	// Arabic name
	NameAr    string  `gorm:"type:varchar(100);not null" json:"name_ar"`
	
	// Optional icon URL
	IconURL   *string `gorm:"type:text" json:"icon_url,omitempty"`
	
	// Display order (lower = higher priority)
	SortOrder int     `gorm:"not null;default:0" json:"sort_order"`
	
	// Active status
	IsActive  bool    `gorm:"not null;default:true;index" json:"is_active"`
	
	// Relationships
	Stores    []Store `gorm:"foreignKey:CategoryID" json:"-"`
}

func (StoreCategory) TableName() string {
	return "store_categories"
}
```

**Database Schema**:

```sql
CREATE TABLE store_categories (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       VARCHAR(50)  NOT NULL UNIQUE,
    name_en    VARCHAR(100) NOT NULL,
    name_ar    VARCHAR(100) NOT NULL,
    icon_url   TEXT,
    sort_order INT          NOT NULL DEFAULT 0,
    is_active  BOOLEAN      NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_store_categories_is_active ON store_categories (is_active) WHERE deleted_at IS NULL;
CREATE INDEX idx_store_categories_sort_order ON store_categories (sort_order) WHERE deleted_at IS NULL;
CREATE INDEX idx_store_categories_deleted_at ON store_categories (deleted_at);
```

**Seed Data** (examples):
```sql
INSERT INTO store_categories (slug, name_en, name_ar, sort_order) VALUES
('restaurant', 'Restaurants', 'مطاعم', 1),
('fast-food', 'Fast Food', 'وجبات سريعة', 2),
('cafe', 'Cafés & Coffee', 'مقاهي', 3),
('grocery', 'Groceries', 'بقالة', 4),
('pharmacy', 'Pharmacy', 'صيدلية', 5),
('bakery', 'Bakery', 'مخبز', 6),
('desserts', 'Desserts', 'حلويات', 7),
('flowers', 'Flowers & Gifts', 'ورود وهدايا', 8);
```

---

### 3. StoreTranslation

**Purpose**: Bilingual name and description fields using EAV pattern.

**Go Model** (`internal/modules/store/models/store_translation.go`):

```go
package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type StoreTranslation struct {
	commonModels.BaseModel
	
	StoreID uuid.UUID `gorm:"type:uuid;not null;index" json:"store_id"`
	Field   string    `gorm:"type:varchar(100);not null" json:"field"` // "name" or "description"
	Lang    string    `gorm:"type:varchar(10);not null" json:"lang"`   // "en" or "ar"
	Value   string    `gorm:"type:text;not null" json:"value"`
	
	// Relationship
	Store *Store `gorm:"foreignKey:StoreID" json:"-"`
}

func (StoreTranslation) TableName() string {
	return "store_translations"
}
```

**Database Schema** (already exists from Sprint 3):

```sql
-- Table already created in migration 20260305000001_create_i18n_tables.sql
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
```

**Example Data**:
```sql
-- Store with bilingual name and description
INSERT INTO store_translations (store_id, field, lang, value) VALUES
('uuid-1', 'name', 'en', 'Pizza Palace'),
('uuid-1', 'name', 'ar', 'قصر البيتزا'),
('uuid-1', 'description', 'en', 'Authentic Italian pizza with fresh ingredients'),
('uuid-1', 'description', 'ar', 'بيتزا إيطالية أصيلة مع مكونات طازجة');
```

**Validation Rules**:
- `field`: Must be "name" or "description"
- `lang`: Must be "en" or "ar"
- `value`: Required, 1-1000 characters for name, 1-5000 characters for description

---

### 4. User (Extended)

**Purpose**: Existing user entity extended to support store ownership.

**Existing Model** (`internal/modules/user/models/user.go`) - **NO CHANGES NEEDED**:

```go
// User already supports store_owner role
type UserRole string

const (
	RoleCustomer   UserRole = "customer"
	RoleStoreOwner UserRole = "store_owner"  // ✅ Already exists
	RoleDriver     UserRole = "driver"
	RoleAdmin      UserRole = "admin"
)

type User struct {
	commonModels.BaseModel
	Email     string   `gorm:"uniqueIndex;not null" json:"email"`
	Role      UserRole `gorm:"type:varchar(20);not null;default:'customer'" json:"role"`
	// ... other fields ...
}
```

**Relationship**:
- One-to-one: A user with `store_owner` role can own exactly one store
- Constraint: `UNIQUE (owner_id)` on `stores` table enforces this
- Foreign key: `stores.owner_id` → `users.id` with `ON DELETE RESTRICT` (cannot delete user who owns a store)

---

## Relationships Summary

```
┌──────────────┐
│    users     │
│              │
└──────┬───────┘
       │ 1
       │ (owner_id)
       │
       ↓ 1 (store_owner role only)
┌──────────────────────┐
│      stores          │
│                      │
└───┬──────────────┬───┘
    │ 1            │ *
    │              │
    │ *            ↓ 1
┌───┴─────────────────┐   ┌───────────────────────┐
│ store_translations  │   │   store_categories    │
│                     │   │                       │
└─────────────────────┘   └───────────────────────┘
```

**Cascade Behaviors**:
- Delete user → **RESTRICT** (cannot delete if store exists)
- Delete store → **CASCADE** on store_translations
- Delete category → **RESTRICT** (cannot delete if stores exist)
- Soft delete store → Related translations remain (filtered by store.deleted_at)

---

## Indexes & Performance

**Critical Indexes**:
1. `stores.owner_id` - Lookup store by owner (for owner dashboard)
2. `stores.status` - Filter by approval status (admin views)
3. `stores.is_open` - "Open now" customer filter
4. `stores.city` - Filter by city (customer search)
5. `stores(latitude, longitude)` - Geolocation bounding box queries
6. `store_translations(field, lang, value)` - Full-text search by name/description

**Query Patterns**:
- **Owner lookup**: `SELECT * FROM stores WHERE owner_id = ?` (uses `idx_stores_owner_id`)
- **City filter**: `SELECT * FROM stores WHERE city = ? AND status = 'approved'` (uses `idx_stores_city`)
- **Location search**: `SELECT * FROM stores WHERE latitude BETWEEN ? AND ? AND longitude BETWEEN ? AND ?` (uses `idx_stores_location`)
- **Text search**: `SELECT DISTINCT store_id FROM store_translations WHERE lang = ? AND field IN ('name', 'description') AND LOWER(value) LIKE ?` (uses `idx_store_translations_search`)

---

## Migration Files

**Required Migrations**:

1. `20260318000001_create_store_categories_table.up.sql` - Create categories table
2. `20260318000002_create_stores_table.up.sql` - Create stores table with ENUM and constraints
3. `20260318000003_seed_store_categories.up.sql` - Seed default categories

**Note**: `store_translations` table already exists from migration `20260305000001_create_i18n_tables.sql`.

---

## Data Integrity Rules

**Business Rules Enforced at Database Level**:
- ✅ One store per owner: `UNIQUE (owner_id)` constraint
- ✅ Valid coordinates: `CHECK` constraints on latitude/longitude ranges
- ✅ Non-negative fees: `CHECK` constraints on delivery_fee, minimum_order
- ✅ Valid rating: `CHECK` constraint (0-5 range)
- ✅ Valid status values: `store_status` ENUM type

**Business Rules Enforced at Service Layer**:
- ✅ Owner must have `store_owner` role (validated before insert)
- ✅ Status transitions follow state machine rules
- ✅ Only approved stores can be toggled open
- ✅ Category must be active (validated before insert)
- ✅ Bilingual translations required (name_en, name_ar, desc_en, desc_ar)

**Soft Delete Behavior**:
- Stores use `deleted_at` for soft deletes (preserves order history)
- All queries filter `deleted_at IS NULL` automatically via GORM
- Translations cascade soft-delete (not deleted, just hidden via store relationship)

---

## Summary

**New Tables**: 2 (`stores`, `store_categories`)  
**Existing Tables Reused**: 2 (`users`, `store_translations`)  
**Total Foreign Keys**: 2 (owner_id → users, category_id → store_categories)  
**Indexes**: 14 (8 on stores, 3 on store_categories, 3 on store_translations)  
**Constraints**: 7 CHECK constraints + 2 UNIQUE constraints + foreign key constraints  

**Complexity Assessment**: **Low-Medium**
- Reuses existing EAV translation pattern (proven by categories module)
- Standard GORM relationships (one-to-many, many-to-one)
- No recursive hierarchies or complex joins
- Geolocation uses simple lat/lng (no PostGIS extension)
- Status management via ENUM + service layer validation
