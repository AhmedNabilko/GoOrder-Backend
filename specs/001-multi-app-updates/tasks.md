# Tasks: Multi-App Update Status Management

**Input**: Design documents from `C:\Users\PC\Desktop\go-backend\GoOrder-Backend\specs\001-multi-app-updates\`
**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/update-api.md`, `quickstart.md`

**Tests**: Test implementation tasks are included because plan and quickstart explicitly require unit/integration validation and `make test` execution.

## Format: `[ID] [P?] [Story] Description`

- `[P]` means task is parallelizable (different files, no blocking dependency)
- `[Story]` label appears only on user-story tasks (`[US1]`, `[US2]`, `[US3]`)

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create update module skeleton and documentation scaffolding.

- [x] T001 Create update module directories `internal/modules/update/dto/`, `internal/modules/update/models/`, `internal/modules/update/repository/`, `internal/modules/update/service/`, and `internal/modules/update/handlers/`
- [x] T002 Create route registration file `internal/modules/update/routes.go`
- [x] T003 [P] Create DTO definitions file `internal/modules/update/dto/update_dto.go`
- [x] T004 [P] Create model definitions file `internal/modules/update/models/update_configuration.go`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Build core persistence, service, and wiring required by all user stories.

**⚠️ CRITICAL**: No user story implementation starts before this phase is complete.

- [x] T005 Create migration `migrations/<timestamp>_create_update_configurations.sql` for update configuration storage and one-active-config-per-app constraints
- [x] T006 Implement repository contract and GORM implementation in `internal/modules/update/repository/update_repository.go`
- [x] T007 Implement core service skeleton and semantic version comparison helpers in `internal/modules/update/service/update_service.go`
- [x] T008 Implement base handler struct and constructor in `internal/modules/update/handlers/update_handler.go`
- [x] T009 Wire update module repositories, service, handlers, and route groups in `cmd/api/main.go`
- [x] T010 Register public and admin update routes in `internal/modules/update/routes.go`

**Checkpoint**: Foundation ready; user stories can be implemented and tested independently.

---

## Phase 3: User Story 1 - Mobile app checks update status (Priority: P1) 🎯 MVP

**Goal**: Mobile clients can check update status by app key/current version and receive clear optional/required decision.

**Independent Test**: Send `POST /api/v1/updates/check` for valid app key and version; verify correct no-update, optional-update, required-update, unknown-app, and invalid-version outcomes.

### Tests for User Story 1

- [x] T011 [P] [US1] Add table-driven service tests for version comparison and decision logic in `internal/modules/update/service/update_service_test.go`
- [x] T012 [P] [US1] Add handler tests for public update-check success and validation errors in `internal/modules/update/handlers/update_handler_test.go`

### Implementation for User Story 1

- [x] T013 [US1] Implement public check request/response DTO validation in `internal/modules/update/dto/update_dto.go`
- [x] T014 [US1] Implement public check business flow in `internal/modules/update/service/update_service.go`
- [x] T015 [US1] Implement `POST /updates/check` handler using response helpers and AppError handling in `internal/modules/update/handlers/update_handler.go`
- [x] T016 [US1] Add public check route mapping in `internal/modules/update/routes.go`

**Checkpoint**: User Story 1 is independently functional and can be shipped as MVP.

---

## Phase 4: User Story 2 - Admin manages update settings per app (Priority: P2)

**Goal**: Admin users can create/update per-app configuration with enable/disable and optional/required update type.

**Independent Test**: Call `PUT /api/v1/admin/updates/{app_key}` as admin and non-admin; verify writes succeed only for admin and affect only target app.

### Tests for User Story 2

- [x] T017 [P] [US2] Add repository tests for upsert behavior and single-active-config enforcement in `internal/modules/update/repository/update_repository_test.go`
- [x] T018 [P] [US2] Add handler auth/authorization tests for admin update endpoint in `internal/modules/update/handlers/update_handler_test.go`

### Implementation for User Story 2

- [x] T019 [US2] Implement admin upsert DTO and enum/semver validation rules in `internal/modules/update/dto/update_dto.go`
- [x] T020 [US2] Implement admin configuration upsert service flow with audit timestamps in `internal/modules/update/service/update_service.go`
- [x] T021 [US2] Implement admin upsert handler `PUT /admin/updates/:app_key` in `internal/modules/update/handlers/update_handler.go`
- [x] T022 [US2] Protect admin configuration routes with auth + admin RBAC middleware in `internal/modules/update/routes.go`

**Checkpoint**: User Stories 1 and 2 both work independently.

---

## Phase 5: User Story 3 - Admin reviews current update configuration (Priority: P3)

**Goal**: Admin users can fetch one app configuration and list all app configurations for auditing.

**Independent Test**: Call `GET /api/v1/admin/updates/{app_key}` and `GET /api/v1/admin/updates` as admin; verify payload correctness, app isolation, and non-admin rejection.

### Tests for User Story 3

- [x] T023 [P] [US3] Add service tests for get-one and list-all configuration retrieval in `internal/modules/update/service/update_service_test.go`
- [x] T024 [P] [US3] Add handler tests for admin get/list responses and error cases in `internal/modules/update/handlers/update_handler_test.go`

### Implementation for User Story 3

- [x] T025 [US3] Implement repository read methods for single and bulk configuration retrieval in `internal/modules/update/repository/update_repository.go`
- [x] T026 [US3] Implement service methods for get-by-app-key and list-all configurations in `internal/modules/update/service/update_service.go`
- [x] T027 [US3] Implement admin handlers `GET /admin/updates/:app_key` and `GET /admin/updates` in `internal/modules/update/handlers/update_handler.go`
- [x] T028 [US3] Register admin read routes in `internal/modules/update/routes.go`

**Checkpoint**: All user stories are independently functional.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Finalize docs, quality checks, and contract/spec alignment.

- [x] T029 [P] Update API contract examples and final response fields in `specs/001-multi-app-updates/contracts/update-api.md`
- [x] T030 [P] Update quickstart verification steps based on implemented endpoints in `specs/001-multi-app-updates/quickstart.md`
- [x] T031 Execute full test suite and fix regressions using `make test`
- [x] T032 Run formatting and lint checks using `make fmt` and `make lint`

---

## Dependencies & Execution Order

### Phase Dependencies

- Phase 1 -> no prerequisites
- Phase 2 -> depends on Phase 1, blocks all user stories
- Phase 3 (US1) -> depends on Phase 2
- Phase 4 (US2) -> depends on Phase 2; can proceed after US1 MVP or in parallel staffing model
- Phase 5 (US3) -> depends on Phase 2; uses admin infrastructure from US2 routes/guards
- Phase 6 -> depends on completed stories selected for release

### User Story Dependencies

- US1 (P1): independent after foundational phase
- US2 (P2): independent after foundational phase, but naturally builds on same module service/repository
- US3 (P3): depends on foundational work and reuses admin route protections introduced in US2

### Dependency Graph

- `US1 -> MVP release candidate`
- `US2 -> admin write management complete`
- `US3 -> admin audit/read complete`
- Recommended order: `US1 -> US2 -> US3`

---

## Parallel Execution Examples

### User Story 1

```bash
Task T011 and Task T012 can run in parallel.
```

### User Story 2

```bash
Task T017 and Task T018 can run in parallel.
```

### User Story 3

```bash
Task T023 and Task T024 can run in parallel.
```

---

## Implementation Strategy

### MVP First (US1 only)

1. Complete Phase 1 and Phase 2.
2. Complete Phase 3 (US1).
3. Validate US1 independent test criteria.
4. Release MVP for mobile update-check capability.

### Incremental Delivery

1. Deliver US1 (public checks).
2. Deliver US2 (admin update management).
3. Deliver US3 (admin audit/list views).
4. Complete polish tasks and rerun quality gates.
