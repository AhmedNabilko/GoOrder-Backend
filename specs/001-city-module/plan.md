# Implementation Plan: City Module with Multi-Language Support

**Branch**: `001-city-module` | **Date**: 2026-03-10 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `specs/001-city-module/spec.md`

---

## Summary

Add a fully-featured City module to GoOrder-Backend following the Modular Monolith architecture. Cities store multi-language `name` and `description` via the same EAV translation pattern as the Categories module. The module exposes public endpoints for listing/searching translated cities and a GPS-based delivery availability check (point-in-polygon), plus admin-only CRUD with Swagger documentation matching the categories module quality standard.

---

## Technical Context

**Language/Version**: Go 1.21+
**Primary Dependencies**: Fiber v2, GORM, go-playground/validator v10, google/uuid, swaggo/swag
**Storage**: PostgreSQL 15+ (`cities` + `city_translations` tables, JSONB for `boundary_polygon`)
**Testing**: `go test` with `-race` flag; table-driven tests; mocked repositories
**Target Platform**: Linux server (Docker / Kubernetes)
**Project Type**: Web service (Modular Monolith REST API)
**Performance Goals**: Consistent with categories module baseline; delivery check O(n × polygon_size) where n = number of active cities
**Constraints**: All endpoints under `/api/v1`; responses via `responses.*` helpers; errors via `AppError`; no external GIS libraries
**Scale/Scope**: Tens to low hundreds of cities; no pagination concerns for delivery check (iterate all active cities)

---

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| **I. Modular Monolith** | ✅ PASS | Module lives at `internal/modules/cities/` with exactly `dto/`, `models/`, `repository/`, `service/`, `handlers/` sub-layers. No cross-module repository access. |
| **II. Layered Design** | ✅ PASS | Dependency flow: `handlers → service → repository → models`. DTOs never leave handlers. DB models never serialized to HTTP. Business logic (polygon check, name uniqueness) in service layer only. |
| **III. Security-First** | ✅ PASS | All admin routes protected by `AuthMiddleware` + `RequireAdmin()`. All errors use `AppError`. No secrets in code. |
| **IV. Testing Standards** | ✅ PASS | Tests colocated with source files. Table-driven tests for service methods with ≥3 scenarios. Repositories mocked via interfaces. Geo utility has its own unit tests. |
| **V. API & Code Standards** | ✅ PASS | Routes prefixed `/api/v1`. Responses via `responses.*`. Go naming conventions followed. Swagger annotations on all handlers. |

**Complexity Tracking**: No violations — no justification table needed.

---

## Project Structure

### Documentation (this feature)

```text
specs/001-city-module/
├── spec.md              ✅ Done
├── plan.md              ✅ This file
├── research.md          ✅ Done
├── data-model.md        ✅ Done
├── quickstart.md        ✅ Done
├── contracts/
│   └── openapi.yaml     ✅ Done
└── tasks.md             ⏳ Next (/speckit.tasks)
```

### Source Code

```text
internal/
├── common/
│   └── geo/
│       └── polygon.go            NEW — pure Go ray-casting point-in-polygon utility
│       └── polygon_test.go       NEW — table-driven tests
│
└── modules/
    └── cities/                   NEW — city module root
        ├── dto/
        │   └── city_dto.go       NEW — request/response DTOs with validate + example tags
        ├── models/
        │   ├── city.go           NEW — City GORM model
        │   └── city_translation.go  NEW — CityTranslation EAV model
        ├── repository/
        │   └── city_repository.go   NEW — interface + GORM implementation
        ├── service/
        │   └── city_service.go      NEW — business logic, polygon check, translation resolution
        │   └── city_service_test.go NEW — table-driven unit tests (mocked repo)
        └── handlers/
            └── city_handler.go      NEW — Fiber handlers with full Swagger annotations

migrations/
└── YYYYMMDDHHMMSS_create_cities_tables.sql   NEW — goose Up/Down migration

cmd/api/
└── main.go    MODIFIED — register city routes in setupRoutes()

internal/modules/i18n/locales/
├── en.json    MODIFIED — add city.* translation keys
└── ar.json    MODIFIED — add city.* translation keys (Arabic)
```

---

## Phase 0: Research

**Status**: Complete — see [research.md](./research.md)

All decisions resolved:

| # | Decision | Outcome |
|---|----------|---------|
| 1 | Translation storage | EAV table identical to `category_translations` |
| 2 | Point-in-polygon | Pure Go ray-casting in `internal/common/geo/polygon.go` |
| 3 | Delivery check response | Flag + `{name, base_delivery_fee, service_fee_rate, support_phone, currency_code}` |
| 4 | Search implementation | `q` param on list endpoint → `ILIKE` on `city_translations.value` |
| 5 | Admin authorization | Same `AuthMiddleware + RequireAdmin()` as categories |
| 6 | Invalid coordinates | Silent → `{is_available: false}` |
| 7 | Polygon storage | JSONB in PostgreSQL; `json.RawMessage` in Go |
| 8 | Name uniqueness | Pre-check `NameExists("en", name, excludeID)` before create/update |
| 9 | Module structure | `internal/modules/cities/` with 5 sub-layers |
| 10 | Geo utility placement | `internal/common/geo/` (shared, reusable) |

---

## Phase 1: Design & Contracts

**Status**: Complete

### Data Model

See [data-model.md](./data-model.md) for full schema.

**Summary**:
- `cities` table: 14 columns + soft delete
- `city_translations` EAV table: `(city_id, field, lang, value)` with unique constraint
- `BoundaryPolygon` stored as JSONB; deserialized to `[]geo.GeoPoint` in service layer
- `internal/common/geo.GeoPoint` + `IsPointInPolygon()` utility

### API Contracts

See [contracts/openapi.yaml](./contracts/openapi.yaml) for full OpenAPI 3.0 spec.

**Endpoints Summary**:

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| `GET` | `/api/v1/cities` | Public | List cities (paginated). Add `?q=` for cross-language search. |
| `GET` | `/api/v1/cities/delivery-check` | Public | Check delivery by `?lat=&lng=`. Returns `{is_available, city?}`. |
| `GET` | `/api/v1/cities/:id` | Public | Get single city by UUID. |
| `POST` | `/api/v1/cities` | Admin JWT | Create city with translations. |
| `PUT` | `/api/v1/cities/:id` | Admin JWT | Update city (partial). |
| `DELETE` | `/api/v1/cities/:id` | Admin JWT | Soft-delete city. |

**Route registration order** (important for Fiber — static before param):
```go
cities := v1.Group("/cities")
cities.Get("/delivery-check", cityHandler.DeliveryCheck)  // registered FIRST
cities.Get("", cityHandler.List)
cities.Get("/:id", cityHandler.GetByID)
// Admin group (same path prefix with middleware)
```

---

## Phase 2: Implementation Guide

### Step-by-step implementation order

Follow this order to satisfy layer dependencies (bottom-up):

#### Step 1 — Geo Utility
**File**: `internal/common/geo/polygon.go`

```go
package geo

type GeoPoint struct {
    Lat float64 `json:"lat"`
    Lng float64 `json:"lng"`
}

// IsPointInPolygon returns true if (lat, lng) falls inside polygon.
// Ray-casting (even-odd rule). Returns false for < 3 points.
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

**Test**: `internal/common/geo/polygon_test.go` — table-driven covering:
- Point clearly inside square polygon
- Point clearly outside
- Point on edge (boundary behavior)
- Polygon with < 3 points → false
- Empty polygon → false

---

#### Step 2 — Models
**Files**: `internal/modules/cities/models/city.go`, `city_translation.go`

Follow exact same structure as `categories/models/`. Use `commonModels.BaseModel` for all models.

---

#### Step 3 — DTOs
**File**: `internal/modules/cities/dto/city_dto.go`

Key types:
```
TranslationInput    — {lang, name, description?} with validate tags + example tags
CreateCityRequest   — all required fields + translations[]
UpdateCityRequest   — all fields as pointers (partial update) + optional translations[]
CityResponse        — flat response with resolved name/description (no polygon exposed)
DeliveryInfoResponse — {name, base_delivery_fee, service_fee_rate, support_phone, currency_code}
DeliveryCheckResponse — {is_available bool, city *DeliveryInfoResponse}
```

**Swagger example tags**: Every field must have an `example:"..."` struct tag matching the categories module style.

---

#### Step 4 — Repository
**File**: `internal/modules/cities/repository/city_repository.go`

Interface:
```go
type CityRepository interface {
    Create(ctx, city *models.City, rows []models.CityTranslation) error
    GetByID(ctx, id uuid.UUID) (*models.City, error)
    List(ctx, filter ListFilter) ([]models.City, int64, error)
    ListForDeliveryCheck(ctx) ([]models.City, error)  // active + delivery enabled + non-nil polygon
    Update(ctx, city *models.City) error
    UpsertTranslations(ctx, rows []models.CityTranslation) error
    Delete(ctx, id uuid.UUID) error
    GetTranslations(ctx, cityID uuid.UUID) ([]models.CityTranslation, error)
    NameExists(ctx, lang, name string, excludeID *uuid.UUID) (bool, error)
}
```

`ListFilter`:
```go
type ListFilter struct {
    Query string     // search term (applied to city_translations.value ILIKE)
    Page  int
    Limit int
}
```

**Key implementation details**:
- `List`: When `filter.Query != ""`, join `city_translations` where `value ILIKE '%query%'` → returns distinct cities
- `ListForDeliveryCheck`: `WHERE status=true AND is_delivery_enabled=true AND boundary_polygon IS NOT NULL`, preloads translations, no pagination (used only for delivery check)
- `Create`: Transaction — insert city, set `CityID` on all rows, bulk-insert translations
- `UpsertTranslations`: `OnConflict(clause.OnConflict{Columns: ["city_id","field","lang"], DoUpdates: clause.AssignmentColumns(["value"])})`
- `NameExists`: `city_translations WHERE field='name' AND lang=? AND LOWER(value)=LOWER(?) AND city_id != excludeID`

---

#### Step 5 — Service
**File**: `internal/modules/cities/service/city_service.go`

```go
var supportedLanguages = []string{"en", "ar"}

type CityService interface {
    Create(ctx, req *dto.CreateCityRequest, lang string) (*dto.CityResponse, error)
    GetByID(ctx, id uuid.UUID, lang string) (*dto.CityResponse, error)
    List(ctx, filter ListParams, lang string) ([]dto.CityResponse, int64, error)
    Update(ctx, id uuid.UUID, req *dto.UpdateCityRequest, lang string) (*dto.CityResponse, error)
    Delete(ctx, id uuid.UUID) error
    CheckDelivery(ctx, lat, lng float64, lang string) (*dto.DeliveryCheckResponse, error)
}
```

`ListParams`:
```go
type ListParams struct {
    Query string
    Page  int
    Limit int
}
```

**Business logic**:
- `Create`: `validateTranslationCoverage` → `NameExists("en")` → `repo.Create`
- `GetByID`: fetch → `resolveTranslation` → `buildResponse`
- `List`: `repo.List(filter)` → map through `buildResponse` for each city
- `Update`: fetch existing → `NameExists("en", name, &id)` (skip if name not changing) → `repo.Update` scalar fields → `repo.UpsertTranslations` if provided → fetch fresh → `buildResponse`
- `Delete`: `GetByID` (404 check) → `repo.Delete`
- `CheckDelivery`:
  1. Parse/validate lat & lng (if invalid range or parse error → return `{is_available: false}`)
  2. `repo.ListForDeliveryCheck(ctx)` — only active, delivery-enabled, polygon-set cities
  3. For each city: deserialize `BoundaryPolygon` → `json.Unmarshal(city.BoundaryPolygon, &polygon)` → `geo.IsPointInPolygon(lat, lng, polygon)` → on match: `buildDeliveryResponse(city, lang)` → return
  4. No match found → `{is_available: false, city: nil}`

**Helpers**:
```
validateTranslationCoverage(inputs) — ensures "en" is present
inputToRows(cityID, inputs) — converts []TranslationInput → []CityTranslation
resolveTranslation(rows, lang, field) — finds value or falls back to "en"
buildResponse(city, rows, lang) — assembles CityResponse
buildDeliveryResponse(city, lang) — assembles DeliveryCheckResponse
```

**Error codes** (i18n keys):
```
city.not_found        → 404
city.name_exists      → 409
city.translation_required → 422
city.internal_error   → 500
```

---

#### Step 6 — Handler
**File**: `internal/modules/cities/handlers/city_handler.go`

Methods and their Swagger annotations:

**`List`** — `GET /api/v1/cities`
```go
// @Summary List cities
// @Description Returns a paginated list of active cities. Pass `q` to search across all language translations. Results are translated into the requested language.
// @Tags cities
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param q      query string false "Search term matched against name/description in all languages"
// @Param page   query int    false "Page number (default: 1)"
// @Param limit  query int    false "Items per page, 1–100 (default: 20)"
// @Success 200 {object} responses.Response{data=[]dto.CityResponse} "Cities fetched successfully"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities [get]
```

**`DeliveryCheck`** — `GET /api/v1/cities/delivery-check` (**register BEFORE /:id**)
```go
// @Summary Check delivery availability by GPS coordinates
// @Description Checks if delivery is available at the given GPS coordinates.
//   Returns is_available=true with city fee info if inside an active delivery zone.
//   Invalid or out-of-range coordinates return is_available=false without an error.
// @Tags cities
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param lat query number true  "User latitude (-90 to 90)"    example(30.052)
// @Param lng query number true  "User longitude (-180 to 180)" example(31.248)
// @Success 200 {object} responses.Response{data=dto.DeliveryCheckResponse} "Delivery check completed"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities/delivery-check [get]
```

**`GetByID`** — `GET /api/v1/cities/:id`
```go
// @Summary Get city by ID
// @Description Fetch a single city by UUID. Name and description resolved for requested language (falls back to English).
// @Tags cities
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "City UUID" example(a1b2c3d4-e5f6-7890-abcd-ef1234567890)
// @Success 200 {object} responses.Response{data=dto.CityResponse} "City fetched successfully"
// @Failure 404 {object} responses.Response "City not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities/{id} [get]
```

**`Create`** — `POST /api/v1/cities` (admin)
```go
// @Summary Create a city
// @Description Create a new city with multi-language translations. English name must be unique. Admin only.
// @Tags cities
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.CreateCityRequest true "City data"
// @Success 201 {object} responses.Response{data=dto.CityResponse} "City created successfully"
// @Failure 400 {object} responses.Response "Invalid request body"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 409 {object} responses.Response "City name already exists"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities [post]
```

**`Update`** — `PUT /api/v1/cities/:id` (admin)
```go
// @Summary Update a city
// @Description Update an existing city. All fields optional; only supplied fields are changed.
//   Provide translations array to upsert specific language entries.
// @Tags cities
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "City UUID"
// @Param request body dto.UpdateCityRequest true "Fields to update"
// @Success 200 {object} responses.Response{data=dto.CityResponse} "City updated successfully"
// @Failure 400 {object} responses.Response "Invalid request body or malformed UUID"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "City not found"
// @Failure 409 {object} responses.Response "City name already exists"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities/{id} [put]
```

**`Delete`** — `DELETE /api/v1/cities/:id` (admin)
```go
// @Summary Delete a city
// @Description Soft-delete a city by UUID. City is immediately hidden from all public endpoints.
// @Tags cities
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "City UUID"
// @Success 200 {object} responses.Response "City deleted successfully"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - admin role required"
// @Failure 404 {object} responses.Response "City not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/cities/{id} [delete]
```

---

#### Step 7 — i18n Locale Keys

**`internal/modules/i18n/locales/en.json`** — add:
```json
"city.fetched":             "City fetched successfully",
"city.created":             "City created successfully",
"city.updated":             "City updated successfully",
"city.deleted":             "City deleted successfully",
"city.not_found":           "City not found",
"city.name_exists":         "A city with this name already exists",
"city.translation_required":"At least one translation entry is required",
"city.delivery_checked":    "Delivery check completed"
```

**`internal/modules/i18n/locales/ar.json`** — add:
```json
"city.fetched":             "تم جلب المدينة بنجاح",
"city.created":             "تم إنشاء المدينة بنجاح",
"city.updated":             "تم تحديث المدينة بنجاح",
"city.deleted":             "تم حذف المدينة بنجاح",
"city.not_found":           "المدينة غير موجودة",
"city.name_exists":         "توجد مدينة بهذا الاسم بالفعل",
"city.translation_required":"مطلوب إدخال ترجمة واحدة على الأقل",
"city.delivery_checked":    "تم التحقق من التوصيل"
```

---

#### Step 8 — Route Registration

**`cmd/api/main.go`** — inside `setupRoutes()`:

```go
// Initialize city module
cityRepo    := cityrepository.NewCityRepository(db)
citySvc     := cityservice.NewCityService(cityRepo)
cityHandler := cityhandlers.NewCityHandler(citySvc)

// Public city routes (with global I18nMiddleware already applied)
cityRoutes := v1.Group("/cities")
cityRoutes.Get("/delivery-check", cityHandler.DeliveryCheck)  // MUST be before /:id
cityRoutes.Get("", cityHandler.List)
cityRoutes.Get("/:id", cityHandler.GetByID)

// Admin city routes
adminCity := v1.Group("/cities",
    middleware.AuthMiddleware(jwtManager, userRepository),
    middleware.PreferenceLanguageMiddleware(preferenceRepository),
    middleware.RequireAdmin(),
)
adminCity.Post("", cityHandler.Create)
adminCity.Put("/:id", cityHandler.Update)
adminCity.Delete("/:id", cityHandler.Delete)
```

---

#### Step 9 — Migration File

**Filename**: `migrations/YYYYMMDDHHMMSS_create_cities_tables.sql`

Use the exact SQL from [data-model.md](./data-model.md) with proper `-- +goose Up` / `-- +goose Down` markers.

**Naming convention**: Timestamp must be later than `20260309000002` (latest existing migration).

---

#### Step 10 — Regenerate Swagger

```bash
swag init -g cmd/api/main.go -o docs
```

---

## Testing Strategy

### Unit Tests

**`internal/common/geo/polygon_test.go`**:
```go
// Table-driven cases:
// - inside: true for point clearly inside square
// - outside: false for point outside
// - edge: deterministic behavior for boundary point
// - degenerate_line: polygon with 2 points → false
// - empty: empty polygon → false
// - triangle: non-rectangular polygon test
```

**`internal/modules/cities/service/city_service_test.go`**:
```go
// Create:
// - success with en+ar translations
// - error when "en" translation missing
// - error when name already exists (NameExists returns true)
//
// GetByID:
// - success with language resolution
// - fallback to "en" when "ar" missing
// - 404 when city not found
//
// CheckDelivery:
// - returns available + city info when inside polygon
// - returns not_available when outside all polygons
// - returns not_available when is_delivery_enabled=false
// - returns not_available when polygon is nil/empty
// - returns not_available for invalid lat (> 90)
// - returns not_available for invalid lng (< -180)
//
// List:
// - returns translated results
// - applies search filter
// - returns empty list when no match
```

### Integration Tests (opt-in)

```bash
go test ./internal/modules/cities/... -tags=integration -v
```

Test a real database transaction with the Create + GetByID + Delete flow.

---

## Clean Code Principles Applied

| Principle | Applied As |
|-----------|-----------|
| Single Responsibility | Each layer has one job: handler=parse/respond, service=business logic, repo=data access |
| Interface Segregation | `CityRepository` interface defined in repository package; service depends on interface, not concrete type |
| Dependency Inversion | `CityService` receives `CityRepository` interface via constructor injection |
| DRY | `resolveTranslation`, `inputToRows`, `buildResponse` helpers extracted; `IsPointInPolygon` in shared `geo` package |
| Fail Fast | Invalid coordinates caught at start of `CheckDelivery`; missing "en" translation caught before DB write |
| No Magic | All constants named; no raw strings for lang codes (use `"en"`, `"ar"` — same as categories module) |
| Error Context | All errors wrapped with domain code (e.g., `"city.not_found"`) + original error for logging |
