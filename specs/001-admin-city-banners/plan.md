# Implementation Plan: Admin City Banners

**Branch**: `001-admin-city-banners` | **Date**: 2026-04-19 | **Spec**: `specs/001-admin-city-banners/spec.md`
**Input**: Feature specification from `specs/001-admin-city-banners/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

Add a new admin-only `banners` module that supports city-assigned carousel banners with optional image/action/heading/description/overlay color, optional display order, and active/inactive lifecycle.
Creation and update accept multipart form-data with image upload in the same endpoint using the existing Bunny-backed storage workflow, with fully localized API messages (en/ar) and complete Swagger docs with examples.

## Technical Context

<!--
  ACTION REQUIRED: Replace the content in this section with the technical details
  for the project. The structure here is presented in advisory capacity to guide
  the iteration process.
-->

**Language/Version**: Go 1.21+  
**Primary Dependencies**: Fiber v2, GORM, go-playground/validator v10, project i18n package, Bunny storage service  
**Storage**: PostgreSQL 15+ (banner records), Bunny object storage (banner images)  
**Testing**: `go test -v ./...` plus module-focused unit/integration tests with mocks  
**Target Platform**: Linux server (HTTP API)  
**Project Type**: Modular monolith web-service  
**Performance Goals**: City banner list responses under 300ms p95 for typical city payloads (<=50 banners)  
**Constraints**: Keep image upload in same create/update request; enforce admin-only management; use existing i18n and AppError/response helpers; max upload size within existing app body limit and image validator policy  
**Scale/Scope**: Initial scope is one new module with 6 endpoints (admin CRUD/list + public city-active list), supporting hundreds of banners and dozens of cities without schema redesign

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Principle I - Modular Monolith Architecture**: PASS. New feature is scoped as `internal/modules/banners` with required sub-layers (`dto`, `models`, `repository`, `service`, `handlers`).
- **Principle II - Layered Design Boundary**: PASS. Plan keeps flow `handlers -> service -> repository -> models` and uses DTO contracts at handler boundary.
- **Principle III - Security-First**: PASS. All management endpoints protected with JWT middleware + `RequireAdmin()`. Error responses use `AppError` + localized `responses.I18nError`.
- **Principle IV - Testing Standards**: PASS. Tests will be colocated and table-driven where 3+ scenarios exist; storage and repository interactions mocked in unit tests.
- **Principle V - API & Code Standards**: PASS. Routes under `/api/v1`, response helpers used, swagger contracts documented, naming/import conventions unchanged.

**Pre-Phase-0 Gate Result**: PASS

## Project Structure

### Documentation (this feature)

```text
specs/001-admin-city-banners/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)
<!--
  ACTION REQUIRED: Replace the placeholder tree below with the concrete layout
  for this feature. Delete unused options and expand the chosen structure with
  real paths (e.g., apps/admin, packages/something). The delivered plan must
  not include Option labels.
-->

```text
cmd/api/
├── main.go
└── swagger.go

docs/
├── swagger.yaml
└── swagger.json

internal/
├── common/
│   ├── errors/
│   ├── responses/
│   └── validators/
├── middleware/
└── modules/
    ├── banners/
    │   ├── dto/
    │   ├── handlers/
    │   ├── models/
    │   ├── repository/
    │   └── service/
    ├── cities/
    └── i18n/

internal/pkg/
├── bunny/
└── storage/

migrations/
```

**Structure Decision**: Use existing single Go backend structure and add one module under `internal/modules/banners` with constitution-mandated layered boundaries. Integrate routes in `cmd/api/main.go`, swagger annotations in handlers plus generated docs in `docs/`.

## Phase 0: Research Output

- Completed and documented in `specs/001-admin-city-banners/research.md`.
- All earlier uncertainties were resolved using existing repository patterns (Bunny upload, multipart handlers, localized responses, swagger examples).

## Phase 1: Design & Contracts Output

- Data model documented in `specs/001-admin-city-banners/data-model.md`.
- API contracts documented in `specs/001-admin-city-banners/contracts/banner-api.yaml`.
- Validation and usage walkthrough documented in `specs/001-admin-city-banners/quickstart.md`.
- Agent context update script executed for `opencode`.

## Constitution Check (Post-Design)

- **Principle I - Modular Monolith Architecture**: PASS. Design keeps all banner domain concerns isolated in `internal/modules/banners` and consumes city/i18n/storage only via services/interfaces.
- **Principle II - Layered Design Boundary**: PASS. Contracts map to handler DTOs; business rules remain in service; data access in repository.
- **Principle III - Security-First**: PASS. Admin-only endpoints explicitly protected; public read endpoint is read-only and active-only.
- **Principle IV - Testing Standards**: PASS. Test plan includes colocated unit tests with mocked storage/repository and table-driven validation cases.
- **Principle V - API & Code Standards**: PASS. Route prefix/versioning, response helpers, and swagger contract expectations preserved.

**Post-Phase-1 Gate Result**: PASS

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
