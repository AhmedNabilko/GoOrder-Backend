# Implementation Plan: Store Module

**Branch**: `001-store-module` | **Date**: 2026-03-18 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-store-module/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

The Store Module implements the supply-side foundation of the GoOrder delivery platform, enabling store owners to register and manage their businesses while providing customers with discovery and search capabilities. The module supports bilingual content (English/Arabic), geolocation-based search, admin approval workflows, and cloud-based image storage. The technical approach uses Go/Fiber with GORM for data access, PostgreSQL with geospatial indexing for location queries, the existing EAV translation pattern for i18n, and AWS S3 for image storage.

## Technical Context

**Language/Version**: Go 1.21+ (module: `github.com/robaa12/goorder-backend`)  
**Primary Dependencies**: Fiber v2 (HTTP), GORM (ORM), go-playground/validator v10 (validation), zerolog (logging), Viper (config), redis/go-redis/v9 (caching), AWS SDK for Go v2 (S3 storage)  
**Storage**: PostgreSQL 15+ (primary data store with geospatial extensions), Redis (language preference caching - optional)  
**Testing**: Go's built-in testing framework with table-driven tests, testify for assertions  
**Target Platform**: Linux server (containerized via Docker, production deployment on Kubernetes)  
**Project Type**: Web service - REST API for multi-role delivery platform  
**Performance Goals**: Search queries <2 seconds for up to 1000 stores, immediate status updates (approval/open/close), distance calculations within 1% accuracy using Haversine formula  
**Constraints**: 5 MB maximum image upload size, 20 default / 100 maximum pagination size, explicit 10-second timeout for S3 operations  
**Scale/Scope**: Initial capacity for 1000 stores, supporting bilingual content (English/Arabic) across 6 user stories with 23 functional requirements

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### I. Modular Monolith Architecture
✅ **PASS**: Store module will live under `internal/modules/store/` with its own handlers, service, repository, models, and DTOs. No cross-module imports planned. Routes registered centrally in `cmd/api/main.go`'s `setupRoutes()`. Shared types (e.g., error wrappers, response envelopes, context utils) already exist in `internal/common/`.

### II. Security by Default
✅ **PASS**: 
- Store owner authentication uses existing JWT middleware (access: 15 min, refresh: 7 days)
- RBAC middleware `RequireStoreOwner()` already exists and will be applied to protected endpoints
- Authorization checks ensure store owners can only modify their own stores (owner_id verification)
- AWS S3 SDK client will use explicit 10-second timeout (no `http.DefaultClient`)
- Admin-only endpoints protected with `RequireAdmin()` middleware
- No OAuth or third-party provider integration in this module

### III. Layered Module Structure
✅ **PASS**: Module will follow strict layering:
```
handlers (Fiber context, validation) 
  → service (business logic, distance calculations, status transitions)
    → repository (GORM queries, geospatial filters, translations)
      → models (Store, StoreCategory, StoreTranslation)
```
DTOs separate from models. Service layer will not reference `*fiber.Ctx`.

### IV. Explicit Error Handling
✅ **PASS**: All errors wrapped in `*errors.AppError`. Will use existing sentinel errors (`ErrUnauthorized`, `ErrNotFound`, `ErrBadRequest`, etc.) and create store-specific errors (e.g., `ErrStoreAlreadyExists`, `ErrStoreNotApproved`, `ErrInvalidCoordinates`). Raw GORM/S3 errors wrapped at repository layer with `errors.InternalServerError()`.

### V. API Consistency
✅ **PASS**:
- All routes prefixed `/api/v1/stores`
- All responses use `responses.Response` envelope
- Database models use UUID primary keys via `models.BaseModel`
- Timestamps use `TIMESTAMPTZ` (inherited from `BaseModel`)
- Swagger annotations will be added for all endpoints
- Will regenerate docs with: `~/go/bin/swag init -g cmd/api/main.go --output docs`

### VI. Observability
✅ **PASS**:
- Will use shared `internal/pkg/logger` (zerolog-backed)
- No direct `fmt.Println` or `log.Print` usage
- Store creation/updates/status changes logged at INFO level
- Failed S3 uploads logged at ERROR level with context
- No changes needed to `/api/v1/health` endpoint

### VII. Simplicity & YAGNI
✅ **PASS**:
- No premature abstractions planned
- Reusing existing patterns: EAV translations (from categories module), RBAC middleware (from auth module), common response/error utilities
- Operating hours stored as optional JSON (not a separate table) - simple approach for display-only data
- S3 integration uses official AWS SDK (no custom abstraction layer)
- Distance calculation uses well-established Haversine formula (no custom geospatial library)

### Tech Stack Compliance
✅ **PASS**: Uses only approved technologies:
- Go 1.21+ with Fiber v2, GORM, PostgreSQL 15+, Redis, AWS S3
- Migrations via goose with `+goose Up/Down` format
- i18n via EAV pattern (existing `store_translations` table)
- No new dependencies introduced beyond AWS SDK (already approved for file storage)

**Constitution Check Result**: ✅ **ALL GATES PASSED** - Proceed to Phase 0 research.

## Project Structure

### Documentation (this feature)

```text
specs/[###-feature]/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
internal/modules/store/
├── dto/
│   ├── create_store_request.go       # Store registration payload
│   ├── update_store_request.go       # Store profile update payload
│   ├── store_response.go             # Public store data (with translations)
│   ├── store_search_request.go       # Search/filter parameters
│   └── store_search_response.go      # Paginated search results
├── models/
│   ├── store.go                      # Store entity (embeds BaseModel)
│   ├── store_category.go             # Category entity
│   └── store_translation.go          # EAV translations (name, description)
├── repository/
│   ├── store_repository.go           # CRUD operations, geospatial queries
│   └── category_repository.go        # Category lookup
├── service/
│   ├── store_service.go              # Business logic, status transitions
│   ├── image_service.go              # S3 upload/delete operations
│   └── distance_calculator.go        # Haversine formula implementation
└── handlers/
    ├── store_handler.go              # Public endpoints (list, search, view)
    ├── store_owner_handler.go        # Owner endpoints (create, update, toggle)
    └── store_admin_handler.go        # Admin endpoints (approve, reject, suspend)

migrations/
├── 20260318000001_create_stores_table.up.sql
├── 20260318000001_create_stores_table.down.sql
├── 20260318000002_create_store_categories_table.up.sql
├── 20260318000002_create_store_categories_table.down.sql
└── 20260318000003_seed_store_categories.up.sql
    # Note: store_translations table already exists from Sprint 3

cmd/api/
└── main.go                           # Route registration in setupRoutes()

tests/ (co-located with implementation)
└── internal/modules/store/
    ├── service/
    │   ├── store_service_test.go     # Business logic tests
    │   └── distance_calculator_test.go  # Haversine accuracy tests
    └── handlers/
        └── store_handler_test.go     # HTTP handler tests
```

**Structure Decision**: This is a single-project Go backend using the modular monolith pattern. The store module follows the established pattern from existing modules (auth, user, categories). All routes are centrally registered in `cmd/api/main.go`. Tests are co-located with implementation files using the `_test.go` suffix.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

**No violations detected.** All design decisions comply with constitution principles.

---

## Phase 1 Re-Evaluation (Post-Design)

**Date**: 2026-03-18  
**Status**: ✅ **ALL GATES STILL PASSING**

After completing detailed design (data-model.md, contracts/, quickstart.md), re-evaluated constitution compliance:

### Architecture Review
- ✅ Module structure follows established patterns (mirrors categories module)
- ✅ No new abstractions introduced (reuses existing EAV, RBAC, response patterns)
- ✅ Route registration centralized in main.go
- ✅ No cross-module imports needed

### Security Review
- ✅ All protected endpoints use JWT + RBAC middleware
- ✅ S3 client configured with explicit 10-second timeout
- ✅ Owner authorization checked in service layer (owner_id verification)
- ✅ Admin endpoints protected with `RequireAdmin()` middleware
- ✅ Image validation prevents MIME spoofing (actual format verification)

### Data Model Review
- ✅ Uses BaseModel (UUID primary keys, soft deletes, TIMESTAMPTZ)
- ✅ EAV translation pattern matches categories module
- ✅ Foreign keys with appropriate cascade behaviors
- ✅ Database constraints enforce business rules (lat/lng ranges, non-negative fees)
- ✅ PostgreSQL ENUM for status (type-safe)

### Error Handling Review
- ✅ All errors wrapped in `*errors.AppError`
- ✅ Service layer defines sentinel errors (ErrStoreNotFound, ErrStoreAlreadyExists, etc.)
- ✅ Repository returns GORM errors, service wraps with context

### API Consistency Review
- ✅ All routes prefixed `/api/v1/stores` and `/api/v1/admin/stores`
- ✅ All responses use `responses.Response` envelope
- ✅ Swagger annotations planned for all endpoints
- ✅ Language preference via `Accept-Language` header

### Simplicity Review
- ✅ No new dependencies beyond AWS SDK (already approved)
- ✅ Haversine formula implemented in Go (no external geospatial library)
- ✅ Operating hours as simple JSONB (no separate table)
- ✅ Bounding box queries (no PostGIS extension for MVP)

**Conclusion**: Design phase complete. All gates passed. Ready to proceed to Phase 2 (task breakdown via `/speckit.tasks`).
