# Implementation Plan: Database Demo Data Seeding

**Branch**: `001-db-seeding` | **Date**: 2026-04-01 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-db-seeding/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

Create a command-line seeding script that populates the GoOrder Backend database with demo data in both English and Arabic, enabling frontend developers to test the application with realistic bilingual content. The script will create users (customer, store_owner, driver, admin), cities, store categories, stores, menu items with option groups, driver profiles, system translations, and user addresses. The seeding process will be idempotent (detectable via predefined demo user emails) and will maintain referential integrity by creating entities in dependency order.

## Technical Context

**Language/Version**: Go 1.25.0  
**Primary Dependencies**: GORM (ORM), Fiber v2 (HTTP), go-playground/validator v10, zerolog (logging), Viper (config), go-redis v9  
**Storage**: PostgreSQL 15+ (primary database with geospatial support), Redis (language preference caching - optional for seeding)  
**Testing**: Go testing (`go test`), table-driven tests required for 3+ scenarios  
**Target Platform**: Linux server (containerized via Docker/Kubernetes in production)  
**Project Type**: Web service with CLI tooling (seeding script will be a standalone CLI command)  
**Performance Goals**: Seed completion in <30 seconds for ~50+ entities with bilingual content  
**Constraints**: Must maintain referential integrity (foreign keys), must be idempotent (re-runnable), must use production password hashing  
**Scale/Scope**: ~50+ demo entities across 10+ tables (users, cities, stores, menu items, categories, translations, drivers, addresses)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### I. Modular Monolith Architecture
**Status**: ✅ COMPLIANT  
**Reasoning**: Seeding script will be organized under `cmd/seed/main.go` as a standalone CLI tool. It will import service interfaces from existing modules (`internal/modules/user/service`, `internal/modules/store/services`, etc.) and will NOT bypass module boundaries by directly accessing repositories or models. Seed data population will go through service layer APIs where they exist, or will create entities via GORM in dependency order for modules without complex business logic.

### II. Layered Design Boundary
**Status**: ✅ COMPLIANT  
**Reasoning**: The seeding script is a CLI tool that operates outside the HTTP handler layer. It will interact with the database through GORM models (similar to the existing `internal/seed/admin.go` pattern) for data creation. No handler DTOs will be used; the script will work with database models directly, which is appropriate for a data seeding context that bypasses HTTP validation.

### III. Security-First
**Status**: ✅ COMPLIANT  
**Reasoning**: All demo user passwords will be hashed using the production `hash.HashPassword()` function from `internal/pkg/hash`. The shared demo password (e.g., "Demo@123") will be documented in a README, not committed to version control. No JWT tokens or authentication bypasses are needed for seeding. The script will be run manually by developers, not exposed as an HTTP endpoint.

### IV. Testing Standards
**Status**: ⚠️ PARTIAL (Acceptable for MVP)  
**Reasoning**: Unit tests for the seeding script are not required for the MVP since this is a developer tool for local/staging environments, not production code. However, the script's idempotency and correct entity creation order can be verified through manual testing and re-run scenarios. If the script becomes critical for CI/CD pipelines, table-driven tests will be added for entity creation functions.

### V. API & Code Standards
**Status**: ✅ COMPLIANT  
**Reasoning**: The seeding script will follow Go naming conventions (snake_case files, PascalCase exported types, camelCase unexported). Imports will be organized in three groups (stdlib → external → internal). Since this is not an HTTP endpoint, the `/api/v1` prefix and response helpers do not apply. Git commits will follow Conventional Commits format: `feat(seed): add demo data seeding script`.

**Overall Compliance**: ✅ PASS (1 partial acceptable for developer tooling)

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
cmd/
├── api/                    # Existing HTTP API server
│   └── main.go
└── seed/                   # NEW: Seeding CLI tool
    └── main.go             # Entry point for seeding script

internal/
├── common/                 # Shared utilities (validators, errors, models, responses)
├── config/                 # Configuration management
├── database/               # Database connection setup
├── middleware/             # HTTP middleware (auth, RBAC - not used by seeder)
├── modules/                # Feature modules (entities + logic)
│   ├── admin/
│   ├── auth/
│   ├── categories/         # Product categories (hierarchical)
│   ├── cities/             # Cities with geospatial data
│   ├── driver/             # Driver profiles
│   ├── i18n/               # Translation system
│   ├── menu/               # Menu items, option groups, option values
│   ├── store/              # Stores, store categories
│   └── user/               # Users, addresses, sessions
├── pkg/                    # Internal packages (jwt, hash, logger, etc.)
└── seed/                   # Existing seed utilities
    └── admin.go            # Existing admin user seeder

migrations/                 # Database migrations (goose format)

specs/
└── 001-db-seeding/         # This feature's documentation
    ├── plan.md             # This file
    ├── research.md         # Phase 0 output (upcoming)
    ├── data-model.md       # Phase 1 output (upcoming)
    ├── quickstart.md       # Phase 1 output (upcoming)
    └── contracts/          # Phase 1 output (CLI interface spec)
```

**Structure Decision**: This is a web service backend with CLI tooling. The new seeding script will be added as `cmd/seed/main.go` to keep it separate from the HTTP API (`cmd/api/main.go`). Seed logic will be organized in `internal/seed/` with separate files per entity type (e.g., `users.go`, `stores.go`, `menu_items.go`) following the existing `admin.go` pattern. The script will import database models from `internal/modules/[module]/models/` and use GORM for data creation.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
