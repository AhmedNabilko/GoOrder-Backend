# Research: Database Demo Data Seeding

**Feature**: 001-db-seeding  
**Date**: 2026-04-01  
**Status**: Complete

## Overview

This document captures research findings and design decisions for implementing a database seeding script that populates the GoOrder Backend with demo data in English and Arabic for frontend development testing.

---

## Research Questions & Resolutions

### 1. Existing Seeding Infrastructure

**Question**: Does the project already have seeding infrastructure or patterns we should follow?

**Finding**: Yes, the project has an existing seed pattern:
- Location: `internal/seed/admin.go`
- Pattern: Functions that accept `*gorm.DB` and use direct GORM model creation
- Features: Idempotency via count checks, environment-based configuration, structured logging

**Decision**: Follow the existing pattern by:
- Creating seed functions in `internal/seed/` directory (e.g., `users.go`, `stores.go`, `menu_items.go`)
- Creating CLI entry point at `cmd/seed/main.go`
- Using similar idempotency checks (predefined demo email addresses)
- Leveraging existing `internal/pkg/logger` for progress tracking
- Using GORM for direct database access (appropriate for seeding context)

**Rationale**: Consistency with existing codebase patterns reduces cognitive load and makes the seeding script familiar to developers already working on the project.

---

### 2. Password Hashing for Demo Users

**Question**: Should demo user passwords be hashed with production-grade security or simplified for developer convenience?

**Finding**: The existing admin seeder (`internal/seed/admin.go:32-35`) uses `hash.HashPassword()` from `internal/pkg/hash`, which implements bcrypt hashing.

**Decision**: Use production password hashing with a documented shared password:
- All demo users will use the password: **`Demo@123`**
- Hash using `hash.HashPassword()` (bcrypt)
- Document credentials in a README or quickstart guide

**Rationale**: 
- Maintains consistency with existing admin seeder
- Tests authentication flow realistically
- Prevents bad security practices from being copied to production code
- Shared password simplifies frontend testing without sacrificing security patterns

---

### 3. Idempotency Strategy

**Question**: How should the script detect already-seeded data and handle re-runs?

**Finding**: The existing admin seeder checks for existing records via role-based count query before seeding.

**Decision**: Use predefined demo email addresses as idempotency markers:
- Check for `demo-customer@goorder.local` before seeding users
- If found, skip user creation (optionally log "already seeded")
- Allow partial re-runs: if cities exist but stores don't, create stores only
- Use GORM's `FirstOrCreate` where appropriate for continuation behavior

**Predefined Demo User Emails**:
```
demo-customer@goorder.local     (role: customer, language: en)
demo-customer-ar@goorder.local  (role: customer, language: ar)
demo-owner@goorder.local        (role: store_owner, language: en)
demo-owner2@goorder.local       (role: store_owner, language: ar)
demo-driver@goorder.local       (role: driver, language: en)
demo-driver2@goorder.local      (role: driver, language: ar)
demo-admin@goorder.local        (role: admin, language: en)
```

**Rationale**: 
- Predictable email addresses make manual testing easier
- Checking for demo users is simpler than checking all entity types
- Allows graceful continuation after partial failures
- Avoids duplicate key constraint errors on re-runs

---

### 4. Entity Creation Order

**Question**: In what order must entities be created to satisfy foreign key constraints?

**Finding**: Based on model analysis, the following dependency graph exists:

```
1. Users (no dependencies, required by Stores, DriverProfiles, Addresses)
2. Cities (no dependencies, required by Stores, DriverProfiles)
3. Categories (self-referencing, create parents first)
4. StoreCategories (pre-seeded via migration, no creation needed)
5. Stores (requires: Users[store_owner], Cities, StoreCategories)
6. StoreTranslations (requires: Stores)
7. CityTranslations (requires: Cities)
8. CategoryTranslations (requires: Categories)
9. MenuItems (requires: Stores, optionally Categories)
10. MenuItemTranslations (requires: MenuItems)
11. MenuItemImages (requires: MenuItems)
12. MenuItemOptionGroups (requires: MenuItems)
13. MenuItemOptionGroupTranslations (requires: OptionGroups)
14. MenuItemOptionValues (requires: OptionGroups)
15. MenuItemOptionValueTranslation (requires: OptionValues)
16. DriverProfiles (requires: Users[driver], Cities)
17. Addresses (requires: Users, Cities)
18. Translations (system messages, no dependencies)
```

**Decision**: Create entities in strict dependency order as shown above. Use a transaction-free approach (leave partial data on failure) but ensure each seeding function is independently callable.

**Rationale**: Prevents foreign key constraint violations while allowing idempotent re-runs to complete missing entities.

---

### 5. Translation Data Structure

**Question**: How are bilingual translations stored and what's required for complete coverage?

**Finding**: The project uses two translation patterns:

**Pattern 1: Inline Bilingual Fields** (simple lookups)
- Example: `StoreCategory` has `NameEn` and `NameAr` fields
- Already seeded via migration `20260318000003_seed_store_categories.sql`

**Pattern 2: EAV Translation Tables** (complex entities)
- Tables: `{entity}_translations` with `(entity_id, field, lang, value)`
- Unique constraint: `(entity_id, field, lang)`
- Supported fields per entity:
  - **Stores**: `name`, `description`
  - **Cities**: `name` (city name)
  - **Categories**: `name`, `description`
  - **MenuItems**: `name`, `description`
  - **MenuItemOptionGroups**: `name`
  - **MenuItemOptionValues**: `name`

**Decision**: For every translatable entity, create translation records for BOTH `en` and `ar`:
- Stores: English + Arabic `name` and `description`
- Menu Items: English + Arabic `name` and `description`
- Option Groups: English + Arabic `name`
- Option Values: English + Arabic `name`
- Cities: English + Arabic `name`
- Categories: English + Arabic `name` and `description`

**Sample Data Strategy**: Use realistic but simple bilingual content:
```
EN: "Margherita Pizza" / AR: "بيتزا مارجريتا"
EN: "Fresh mozzarella, tomatoes, basil" / AR: "جبن موزاريلا طازج، طماطم، ريحان"
```

**Rationale**: Complete bilingual coverage tests frontend language switching without missing translations causing bugs.

---

### 6. Logging and Progress Tracking

**Question**: What level of logging is appropriate for the seeding script?

**Finding**: The existing admin seeder uses `internal/pkg/logger` with structured logging:
- `logger.Info()` for success messages
- `logger.Error()` for failures (with error context)
- `logger.Fatal()` for unrecoverable errors

**Decision**: Use summary-level logging with entity counts:
```
INFO: Starting database seeding...
INFO: Checking for existing demo data...
INFO: Created 7 demo users
INFO: Created 3 cities with translations
INFO: Created 5 stores with translations
INFO: Created 25 menu items with 50 option groups
ERROR: Failed to create driver profile: <error details>
INFO: Seeding completed successfully in 12.3s
```

**Rationale**: 
- Summary counts provide progress visibility without overwhelming output
- Error details help debug failures
- Timing information validates performance goal (<30s)

---

### 7. Image URL Handling

**Question**: Should the script upload real images to S3 or use placeholder URLs?

**Finding**: The project uses AWS S3 for file storage (configured in `.env` with `AWS_S3_BUCKET`, `AWS_REGION`, etc.). However, S3 may not be configured in all development environments.

**Decision**: Use **placeholder URLs** for demo data:
- Menu item images: `https://via.placeholder.com/400x300?text=MenuItem+{ID}`
- Store logos: `https://via.placeholder.com/200x200?text=Store+Logo`
- Store covers: `https://via.placeholder.com/800x400?text=Store+Cover`
- City images: `https://via.placeholder.com/600x400?text=City+{Name}`

**Alternative**: If S3 is configured, optionally download public domain images from a predefined list and upload them.

**Rationale**: 
- Placeholder URLs work universally without external dependencies
- Frontend can test image display without requiring S3 setup
- Reduces seeding complexity and execution time
- Prevents failures when S3 is not configured

---

### 8. Demo Data Realism vs. Simplicity

**Question**: Should demo data prioritize performance testing (realistic volume/variety) or simplicity (minimal but valid)?

**Finding**: Based on spec requirements:
- **SC-001**: <30 seconds execution time
- **SC-002**: At least 50 total entities
- **SC-003**: 100% translation coverage
- **FR-013**: Structurally valid with reasonable variety, balanced for frontend testing needs

**Decision**: Use **structured simplicity** approach:
- **3 cities**: Cairo, Alexandria, Giza (Egypt focus based on `CountryCode: "EG"`)
- **7 users**: 2 customers, 2 owners, 2 drivers, 1 admin (mixed languages)
- **5 stores**: Mix of categories (restaurant, cafe, grocery, pharmacy, bakery)
- **5 menu items per store** = 25 total menu items
- **2 option groups per menu item** (1 required variant, 1 optional add-on)
- **3 option values per option group** = 150 option values
- **2-level category hierarchy**: 3 parent categories + 6 child categories
- **3 driver profiles** assigned across cities
- **20 system translations** (validation, auth, error messages)
- **1-2 addresses per customer user**

**Total Entities**: ~300+ (exceeds 50 minimum)

**Rationale**: 
- Provides realistic relationships without excessive data generation
- Tests all features (customization, multilingual, hierarchy) without performance penalty
- Meets 30-second execution constraint
- Gives frontend sufficient variety for UI testing

---

### 9. Geographic Data for Cities

**Question**: What coordinate data and boundaries should be used for Egyptian cities?

**Decision**: Use approximate city center coordinates:

| City | Latitude | Longitude | Country Code | Currency |
|------|----------|-----------|--------------|----------|
| Cairo | 30.0444 | 31.2357 | EG | EGP |
| Alexandria | 31.2001 | 29.9187 | EG | EGP |
| Giza | 30.0131 | 31.2089 | EG | EGP |

**BoundaryPolygon**: Use `NULL` for simplicity (or simple square bounding boxes if needed for testing)

**Delivery Settings**:
- `IsDeliveryEnabled`: `true`
- `BaseDeliveryFee`: 10.00 EGP (Cairo), 15.00 EGP (Alexandria), 12.00 EGP (Giza)
- `ServiceFeeRate`: 0.05 (5%)

**Rationale**: 
- Real coordinates enable geospatial feature testing
- Null boundaries simplify seeding without breaking functionality
- Fee variation tests price calculation logic

---

### 10. Option Groups Design

**Question**: What's the difference between required variants and optional add-ons?

**Finding**: Based on `MenuItemOptionGroup` model:
- `IsRequired`: boolean flag
- `MinSelections`: minimum choices (0 for optional)
- `MaxSelections`: maximum choices (nullable = unlimited)

**Decision**: Create two distinct option group types per menu item:

**Type 1: Required Variant** (e.g., Size)
- `IsRequired: true`
- `MinSelections: 1`
- `MaxSelections: 1`
- Example values: Small (-5.00 EGP), Medium (0.00), Large (+10.00)

**Type 2: Optional Add-ons** (e.g., Extra Toppings)
- `IsRequired: false`
- `MinSelections: 0`
- `MaxSelections: 3` (or null for unlimited)
- Example values: Extra Cheese (+5.00), Olives (+3.00), Mushrooms (+4.00)

**Rationale**: 
- Tests both selection constraint types
- Demonstrates price adjustment calculations (positive and negative)
- Covers min/max selection validation

---

### 11. Hierarchical Categories

**Question**: How should parent-child category relationships be structured?

**Finding**: `Category` model has self-referencing `ParentID` field.

**Decision**: Create 2-level hierarchy:

**Parent Categories** (ParentID = NULL):
1. Food & Beverages
2. Groceries & Essentials
3. Health & Wellness

**Child Categories** (ParentID = parent UUID):
- Under "Food & Beverages":
  - Pizza
  - Burgers
  - Desserts
- Under "Groceries & Essentials":
  - Fresh Produce
  - Dairy
- Under "Health & Wellness":
  - Medicines

**Rationale**: 
- Tests hierarchical relationships
- Provides realistic product organization
- Limits depth to 2 levels for simplicity

---

### 12. Operating Hours Structure

**Question**: What format should `stores.operating_hours` JSON use?

**Finding**: Field type is `datatypes.JSON` (JSONB in PostgreSQL)

**Decision**: Use standard weekly schedule format:
```json
{
  "monday": {"open": "09:00", "close": "22:00", "is_closed": false},
  "tuesday": {"open": "09:00", "close": "22:00", "is_closed": false},
  "wednesday": {"open": "09:00", "close": "22:00", "is_closed": false},
  "thursday": {"open": "09:00", "close": "22:00", "is_closed": false},
  "friday": {"open": "12:00", "close": "23:00", "is_closed": false},
  "saturday": {"open": "09:00", "close": "23:00", "is_closed": false},
  "sunday": {"open": "10:00", "close": "21:00", "is_closed": false}
}
```

**Rationale**: 
- Standard format easily parseable by frontend
- Allows variation (Friday opens later, Sunday closes earlier)
- Tests JSON serialization/deserialization

---

### 13. System Translation Keys

**Question**: What translation keys should be seeded for frontend error/validation testing?

**Decision**: Seed 20 common keys across categories:

**Category: auth**
- `auth.login.success`: "Login successful" / "تم تسجيل الدخول بنجاح"
- `auth.login.failed`: "Invalid credentials" / "بيانات اعتماد غير صالحة"
- `auth.logout.success`: "Logged out successfully" / "تم تسجيل الخروج بنجاح"

**Category: validation**
- `validation.email.invalid`: "Invalid email format" / "صيغة البريد الإلكتروني غير صالحة"
- `validation.password.min`: "Password must be at least 8 characters" / "يجب أن تكون كلمة المرور 8 أحرف على الأقل"
- `validation.required`: "This field is required" / "هذا الحقل مطلوب"

**Category: error**
- `error.server`: "Internal server error" / "خطأ في الخادم الداخلي"
- `error.notfound`: "Resource not found" / "المورد غير موجود"
- `error.unauthorized`: "Unauthorized access" / "وصول غير مصرح به"

**Category: notification**
- `notification.order.placed`: "Order placed successfully" / "تم تقديم الطلب بنجاح"
- `notification.order.confirmed`: "Order confirmed" / "تم تأكيد الطلب"

*[Continue for 20 total keys]*

**Rationale**: Covers common user flows (auth, validation, errors) for frontend testing.

---

### 14. Driver Vehicle Types

**Question**: What vehicle types should be used for demo drivers?

**Decision**: Use common delivery vehicle types:
- `motorcycle`: Fast, urban delivery
- `car`: Larger orders, longer distances
- `bicycle`: Eco-friendly, short distances

**Sample Data**:
- Driver 1: `motorcycle`, Plate: "ABC-1234"
- Driver 2: `car`, Plate: "XYZ-5678"
- Driver 3: `bicycle`, Plate: "N/A"

**Rationale**: Tests vehicle type variation and allows frontend to display different icons.

---

### 15. Performance Optimization

**Question**: How can we ensure seeding completes in <30 seconds?

**Decision**: 
1. **Batch inserts**: Use GORM's `CreateInBatches()` for large datasets (option values)
2. **Disable GORM hooks**: Use `Session(&gorm.Session{SkipHooks: true})` if needed
3. **Skip Redis caching**: Seeding script doesn't need to populate Redis
4. **Minimize logging**: Log summaries, not individual record creation
5. **Use transactions sparingly**: Only where atomicity is critical (not for entire seed)

**Benchmark Target**: 
- 300+ entities in <30 seconds = ~10 entities/second
- Focus on minimizing database round-trips

**Rationale**: Meets SC-001 success criteria while maintaining data integrity.

---

## Technology Decisions

### CLI Command Structure

**Decision**: Create standalone CLI command at `cmd/seed/main.go`

**Usage**:
```bash
# Build and run
go run cmd/seed/main.go

# Or via compiled binary
go build -o bin/seed cmd/seed/main.go
./bin/seed

# Or via Makefile target
make seed
```

**Rationale**: 
- Separates seeding from API server (`cmd/api/main.go`)
- Follows Go standard project layout
- Allows easy CI/CD integration

---

### Configuration

**Decision**: Reuse existing config from `internal/config` and database connection from `internal/database`

**Environment Variables Used**:
- `DB_*`: Database connection settings (host, port, user, password, dbname)
- No additional env vars needed for MVP

**Rationale**: Leverages existing infrastructure, no duplication.

---

### Error Handling

**Decision**: Use panic-free error handling with graceful degradation

**Pattern**:
```go
func SeedUsers(db *gorm.DB) error {
    // Check if already seeded
    var count int64
    if err := db.Model(&User{}).Where("email LIKE ?", "demo-%@goorder.local").Count(&count).Error; err != nil {
        return fmt.Errorf("failed to check existing users: %w", err)
    }
    if count > 0 {
        logger.Info("Demo users already exist, skipping")
        return nil
    }

    // Create users...
    if err := db.Create(&users).Error; err != nil {
        return fmt.Errorf("failed to create demo users: %w", err)
    }

    logger.Info("Created demo users", "count", len(users))
    return nil
}
```

**Main function**: Call each seed function in order, log errors but continue seeding remaining entities

**Rationale**: Partial seeding is acceptable; allows re-runs to complete missing data.

---

## Implementation Plan Summary

### File Structure
```
cmd/seed/main.go                    # CLI entry point
internal/seed/
  ├── admin.go                      # Existing admin seeder
  ├── users.go                      # Demo users (customers, owners, drivers, admin)
  ├── cities.go                     # Cities + translations
  ├── categories.go                 # Product categories (hierarchical) + translations
  ├── stores.go                     # Stores + translations
  ├── menu_items.go                 # Menu items + translations + images
  ├── option_groups.go              # Option groups + values + translations
  ├── drivers.go                    # Driver profiles
  ├── addresses.go                  # User addresses
  ├── translations.go               # System translations
  └── data.go                       # Shared demo data constants
```

### Execution Flow
1. Initialize database connection
2. Check for existing demo data (via demo user email)
3. Seed in dependency order:
   - Users → Cities → Categories → Stores → MenuItems → OptionGroups → Drivers → Addresses → Translations
4. Log summary with counts and timing
5. Exit with status code (0 = success, 1 = errors occurred)

### Testing Strategy
- **Manual testing**: Run script on fresh database, verify entity counts
- **Re-run testing**: Run script twice, verify no duplicates created
- **Partial failure testing**: Delete some entities, re-run, verify completion
- **Frontend integration testing**: Login with demo credentials, browse stores, test language switching

---

## Alternatives Considered

### Alternative 1: SQL-based seeding (goose migrations)
**Rejected because**: 
- Less flexible than Go code (hard to generate UUIDs, calculate dates)
- Mixing seeding with schema migrations violates separation of concerns
- Harder to make idempotent (would need complex SQL logic)

### Alternative 2: Faker library for realistic data
**Rejected because**: 
- Adds external dependency
- Generated data is unpredictable (harder to document for frontend devs)
- Overkill for demo data (realism not required per spec clarification)

### Alternative 3: JSON data files
**Rejected because**: 
- Harder to maintain referential integrity (foreign keys)
- Requires UUID generation logic anyway
- Less type-safe than Go structs

---

## Open Questions

None. All clarifications resolved via spec and model analysis.

---

## Next Steps

Proceed to **Phase 1: Design & Contracts** to create:
1. `data-model.md`: Detailed entity schemas with sample demo data
2. `contracts/cli.md`: CLI interface specification
3. `quickstart.md`: Usage guide for frontend developers
