# Implementation Plan: Catalog Bulk Import API

**Branch**: `006-catalog-bulk-import` | **Date**: 2026-04-01 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/006-catalog-bulk-import/spec.md`

## Summary

A CSV-based bulk import API for admin users to upload menu items, modifier groups, modifier values, and translations into a store's catalog. The system validates all CSV data relationally, downloads and proxies product images to S3, and inserts all database records in a single atomic transaction. Existing handles are skipped (append-only). Failed image downloads are reported but do not block the import.

## Technical Context

**Language/Version**: Go 1.25.0
**Primary Dependencies**: Fiber v2.52.12, GORM v1.31.1, go-playground/validator/v10, zerolog, AWS SDK for Go v2 (Cloudflare R2), encoding/csv (stdlib)
**Storage**: PostgreSQL 15+ (GORM models: MenuItem, MenuItemOptionGroup, MenuItemOptionValue, MenuItemImage, translations via EAV pattern)
**Testing**: Go stdlib `testing` with table-driven tests
**Target Platform**: Linux server (Docker container)
**Project Type**: Web service (Fiber HTTP API, modular monolith)
**Performance Goals**: 1,000 items with modifiers and translations in <60 seconds; 500 images proxied during import processing
**Constraints**: Combined CSV payload max 15MB; single atomic transaction for all DB inserts; append-only semantics (skip existing handles); admin-only endpoint
**Scale/Scope**: ~5-7 new files in `internal/modules/catalogimport/`; 1 new migration for import lock table; no new external dependencies beyond stdlib CSV parser

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

Constitution is a template (`[PRINCIPLE_1_NAME]`) — no violations to evaluate. Follows AGENTS.md conventions:
- Modular monolith pattern: new `catalogimport` module under `internal/modules/`
- PascalCase types, camelCase unexported, PascalCase exported functions
- Import grouping: stdlib → external → internal
- `errors.AppError` for all error returns
- `models.BaseModel` UUID/soft-delete pattern
- `validators.ValidateRequest` for input validation
- Conventional commits format

## Project Structure

### Documentation (this feature)

```text
specs/006-catalog-bulk-import/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
└── contracts/           # Phase 1 output
    └── import-api.md
```

### Source Code (repository root)

```text
internal/modules/catalogimport/
├── dto/
│   ├── import_request.go      # Multipart form DTO + CSV row DTOs
│   └── import_response.go     # Import result + validation error DTOs
├── models/
│   └── import_lock.go         # Per-store import lock (advisory lock or DB row)
├── repository/
│   └── import_repository.go   # Bulk insert operations, handle existence checks, lock ops
├── service/
│   ├── import_service.go      # Orchestration: parse → validate → download images → transaction
│   ├── csv_parser.go          # CSV parsing and row-level validation
│   ├── validator.go           # Relational validation (cross-file references, category slugs)
│   └── image_proxy.go         # Concurrent image download + S3 upload
└── handlers/
    └── import_handler.go      # POST /api/v1/admin/stores/:store_id/catalog/import
```

**Structure Decision**: Single module `catalogimport` following existing pattern (menu, categories, store). Reuses existing menu models, category repository for slug validation, and S3 service for image storage.

## Complexity Tracking

> No constitution violations to justify.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| — | — | — |
