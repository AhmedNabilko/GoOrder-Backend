# Implementation Plan: Backend Translations (i18n)

**Branch**: `001-add-translations` | **Date**: 2026-03-04 | **Spec**: [spec.md](./spec.md)  
**Input**: Feature specification from `specs/001-add-translations/spec.md`

## Summary

Implement a full i18n translation system for the GoOrder Backend supporting English (`en`) and Arabic (`ar`). This involves:

1. A core translation engine (`internal/pkg/i18n`) that loads static translation keys from the database into memory at startup and refreshes them every 60 seconds.
2. A language-detection middleware that resolves the active language per-request using the priority chain: `?lang` query param → `Accept-Language` header → authenticated user's saved preference → `en` default.
3. Updated `responses` and `validators` packages to use the resolved language for all user-facing messages.
4. A `user_preferences` table and CRUD endpoints so authenticated users can persist their language preference.
5. An `i18n` module (admin CRUD for translation entries) with role-protected endpoints.
6. An `entity_translations` table that stores bilingual text (name, description) for store and product entities via a polymorphic join pattern, enabling full SQL queryability without JSONB.

## Technical Context

**Language/Version**: Go 1.21+ (module: `github.com/robaa12/goorder-backend`)  
**Primary Dependencies**: Fiber v2, GORM, go-playground/validator v10, zerolog, Viper, redis/go-redis/v9  
**Storage**: PostgreSQL 15+ (primary), Redis (language preference cache — optional, not required for MVP)  
**Testing**: `go test` with race detector (`make test`)  
**Target Platform**: Linux server, Docker-hosted Postgres + Redis  
**Project Type**: Web service (Modular Monolith)  
**Performance Goals**: Language resolution overhead < 50ms per request at normal load (SC-002); in-memory cache makes this trivially achievable  
**Constraints**: No new direct dependencies unless strictly necessary (Constitution VII — YAGNI); all existing `responses.*` and validation error messages must be i18n-aware after this feature  
**Scale/Scope**: Initial baseline ~50–100 translation keys; entity translation table supports N stores × N fields × 2 languages

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Modular Monolith | ✅ PASS | New code lives in `internal/modules/i18n/` and `internal/pkg/i18n/`. No cross-module imports. Shared helpers in `internal/pkg/i18n`. Routes registered in `setupRoutes()` only. |
| II. Security by Default | ✅ PASS | Admin endpoints gated by `RBACMiddleware(RoleAdmin)`. No new auth mechanisms introduced. All outbound HTTP calls use explicit timeouts (none needed for this feature). |
| III. Layered Module Structure | ✅ PASS | i18n module follows `handlers → service → repository → models` strictly. i18n middleware only reads from pkg/i18n cache — no direct DB calls in middleware. |
| IV. Explicit Error Handling | ✅ PASS | All errors wrapped in `*errors.AppError`. Sentinel errors defined for missing translation key (returns key as fallback, not an error). |
| V. API Consistency | ✅ PASS | Routes prefixed `/api/v1`. Responses use `responses.Response` envelope. All timestamps `TIMESTAMPTZ`. PKs UUID via `gen_random_uuid()`. Swagger annotations required. |
| VI. Observability | ✅ PASS | Background reload goroutine logs via `internal/pkg/logger`. Cache reload errors logged (never silently swallowed). |
| VII. Simplicity & YAGNI | ✅ PASS | No new dependencies. In-memory map (stdlib `sync.RWMutex` + `map`) is sufficient — no Redis caching layer needed for translation keys. Entity translation uses a single shared polymorphic table rather than per-entity translation tables. |

**Complexity Tracking** (Constitution VII requires justification for non-trivial patterns):

| Decision | Why Needed | Simpler Alternative Rejected Because |
|----------|-----------|--------------------------------------|
| Polymorphic entity translation table (`entity_translations`) | Stores bilingual fields for store + product + any future entity without schema changes | Per-entity translation tables require a new migration per new translatable entity; JSONB rejected (not queryable — raised in clarification) |
| Background goroutine for cache reload | SC-004: admin edits must be live within 60s without restart | On-demand DB lookup per request rejected (violates SC-002 latency requirement and FR-012) |
| `sync.RWMutex`-protected in-memory map | Thread-safe reads during background reload | Redis as secondary cache rejected (adds infra dependency for a problem solvable with stdlib) |

## Project Structure

### Documentation (this feature)

```text
specs/001-add-translations/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   ├── user-preferences.md
│   └── translations-admin.md
└── tasks.md             # Phase 2 output (/speckit.tasks — NOT created here)
```

### Source Code (repository root)

```text
internal/
├── pkg/
│   └── i18n/
│       ├── i18n.go          # Core engine: Translator struct, T(), LoadTranslations(), background reload
│       └── helpers.go       # GetEntityTranslation(lang, entityID, entityType, field) helper
├── middleware/
│   └── i18n.go              # Language detection middleware (resolves lang into c.Locals("lang"))
├── common/
│   ├── responses/
│   │   └── response.go      # Updated: OK/Error/ValidationError accept optional lang param
│   └── validators/
│       └── validator.go     # Updated: getErrorMessage returns translated strings via pkg/i18n
└── modules/
    └── i18n/
        ├── models/
        │   ├── translation.go       # Translation (static message key/value store)
        │   └── user_preference.go   # UserPreference (per-user language/timezone/currency)
        ├── dto/
        │   ├── translation_dto.go
        │   └── preference_dto.go
        ├── repository/
        │   ├── translation_repository.go
        │   └── preference_repository.go
        ├── service/
        │   ├── translation_service.go
        │   └── preference_service.go
        └── handlers/
            ├── translation_handler.go   # Admin CRUD for translation entries
            └── preference_handler.go    # Authenticated user preference CRUD

migrations/
└── 20260305000001_create_i18n_tables.sql   # user_preferences + translations + entity_translations

internal/modules/i18n/locales/
├── en.json   # Baseline English translation keys (seed data)
└── ar.json   # Baseline Arabic translation keys (seed data)
```

**Structure Decision**: Modular Monolith Option 1. All new source lives under `internal/`. No new top-level directories. Shared translation engine in `internal/pkg/i18n/` (accessible to all modules); feature module in `internal/modules/i18n/` (owns models, service, repository, handlers). This matches the existing `pkg/jwt`, `pkg/cache`, `pkg/oauth` pattern exactly.
