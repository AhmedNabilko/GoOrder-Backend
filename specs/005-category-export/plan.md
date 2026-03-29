# Implementation Plan: Category CSV Export

**Branch**: `005-category-export` | **Date**: 2026-03-30 | **Spec**: [spec.md](../export-categories.md)
**Input**: Feature specification from `/specs/export-categories.md`

## Summary

Add an admin-only CSV export endpoint for categories. The export produces a flat CSV file with three columns (id, name, slug) using HTTP streaming to maintain O(1) memory regardless of dataset size. Database queries use server-side cursor batching (500 rows per batch). The English name is resolved from the `category_translations` EAV table (`field = 'name'`, `lang = 'en'`).

## Technical Context

**Language/Version**: Go 1.21+
**Primary Dependencies**: Fiber v2, GORM, go-playground/validator v10, zerolog, Viper
**Storage**: PostgreSQL 15+ (categories + category_translations tables)
**Testing**: Go standard testing (`go test`)
**Target Platform**: Linux server (Dockerized)
**Project Type**: Web service (REST API)
**Performance Goals**: Memory stays O(1) during export; batch size 500 rows; streaming response
**Constraints**: Admin-only; flat CSV (no hierarchy); English name only; RFC 4180 compliant; handles missing translations gracefully; chunked transfer encoding; must detect client disconnection (context cancellation) and halt batching loop to free DB connections
**Scale/Scope**: Categories module enhancement; ~3-4 files modified/created

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| Modular Monolith | ✅ Pass | Changes confined to existing categories module |
| Clean Architecture | ✅ Pass | Layers: repository → service → handler preserved |
| Database Migrations | ✅ Pass | No schema changes required |
| Error Handling | ✅ Pass | Uses existing `errors.AppError` pattern |
| Validation | ✅ Pass | Query param validation in handler |
| i18n Support | ⚠️ N/A | Export is English-only by design (spec requirement) |

## Project Structure

### Documentation (this feature)

```text
specs/005-category-export/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
└── contracts/
    └── csv-export-api.md  # API contract for export endpoint
```

### Source Code (repository root)

```text
internal/modules/categories/
├── handlers/
│   └── category_handler.go    # ADD: ExportCSV handler method
├── service/
│   └── category_service.go    # ADD: ExportCSV method (streaming writer)
├── repository/
│   └── category_repository.go # ADD: ExportBatch method (cursor-based batching)
└── dto/
    └── category_dto.go        # No change (reuse existing model)

cmd/api/
└── main.go                    # ADD: admin route for export endpoint
```

**Structure Decision**: Extends existing categories module following the established modular monolith pattern. No new packages required. The export endpoint follows the existing admin route pattern (`/api/v1/categories/export` under the `categoriesAdmin` group with `authMW` + `RequireAdmin()` middleware).

## Edge Case Handling Summary

| Edge Case | Resolution | Layer |
|-----------|------------|-------|
| Missing English translation | `COALESCE(ct.value, '')` → empty string in CSV | Repository SQL |
| Zero categories | Return 200 with header-only CSV (`id,name,slug`) | Handler |
| Client disconnection | Check `ctx.Err()` between batches; halt loop | Service/Repository |
| Special characters | `encoding/csv` handles RFC 4180 quoting automatically | Handler

## Complexity Tracking

No violations. All changes follow existing project patterns. Streaming CSV export is a well-established pattern for Go web services.
