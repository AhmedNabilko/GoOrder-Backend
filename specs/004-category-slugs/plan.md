# Implementation Plan: Immutable Category Slugs

**Branch**: `004-category-slugs` | **Date**: 2026-03-29 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/004-category-slugs/spec.md`

## Summary

Add immutable URL-friendly slug identifiers to the categories module. Slugs are auto-generated from the English translation name or optionally provided by admins during creation. Once created, slugs are permanently locked to prevent broken URLs and SEO ranking loss. The public read endpoint supports lookup by both UUID and slug through a single `:identifier` parameter. Edge cases: names producing empty slugs are rejected (400); long slugs are truncated at 255 chars at hyphen boundary.

## Technical Context

**Language/Version**: Go 1.21+
**Primary Dependencies**: Fiber v2, GORM, go-playground/validator v10, zerolog, Viper
**Storage**: PostgreSQL 15+ (categories table)
**Testing**: Go standard testing (`go test`)
**Target Platform**: Linux server (Dockerized)
**Project Type**: Web service (REST API)
**Performance Goals**: Category lookup by slug resolves in under 500ms for 95% of requests
**Constraints**: Slugs must be unique, immutable after creation, max 255 chars, URL-safe (lowercase alphanumeric + hyphens). Empty slug after sanitization is rejected with 400 (FR-011). Long slugs truncated at 255 chars at nearest hyphen boundary (FR-012).
**Scale/Scope**: Categories module enhancement; ~10 files modified/created

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| Modular Monolith | ✅ Pass | Changes confined to existing categories module |
| Clean Architecture | ✅ Pass | Layers: model → repository → service → handler preserved |
| Database Migrations | ✅ Pass | Uses goose format with +goose Up/Down |
| Error Handling | ✅ Pass | Uses existing `errors.AppError` pattern |
| Validation | ✅ Pass | Uses go-playground/validator via `validators.ValidateStructI18n` |
| i18n Support | ✅ Pass | Slug derived from English translation; responses use Accept-Language |

## Project Structure

### Documentation (this feature)

```text
specs/004-category-slugs/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   └── category-api.md  # API contract for slug endpoints
└── tasks.md             # Phase 2 output (NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
internal/modules/categories/
├── models/
│   ├── category.go                  # ADD: Slug field
│   └── category_translation.go      # No change
├── dto/
│   └── category_dto.go              # ADD: Slug to requests/response
├── repository/
│   └── category_repository.go       # ADD: GetBySlug, SlugExists methods
├── service/
│   └── category_service.go          # ADD: generateSlug, slug logic in Create
└── handlers/
    └── category_handler.go          # ADD: identifier-based lookup, slug form field

migrations/
└── YYYYMMDDHHMMSS_add_slug_to_categories.sql  # NEW migration

internal/pkg/slug/                   # NEW package
└── slug.go                          # Slug generation (Generate, ValidateSlug, truncation at hyphen boundary)
```

**Structure Decision**: Extends existing categories module following the established modular monolith pattern. New `internal/pkg/slug` package for reusable slug generation logic.

## Complexity Tracking

No violations. All changes follow existing project patterns.
