# Tasks: Admin City Banners

**Input**: Design documents from `/specs/001-admin-city-banners/`
**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/banner-api.yaml`, `quickstart.md`

**Tests**: Include module-level unit/integration tests because testing guidance is explicit in the feature docs (`spec.md` scenarios and `quickstart.md` test commands).

**Organization**: Tasks are grouped by user story so each story is independently implementable and testable.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: User story label (`[US1]`, `[US2]`, `[US3]`) for story-phase tasks only
- Every task includes an exact file path

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create the banners module skeleton and baseline wiring points.

- [X] T001 Create banners module directory structure with package stubs in `internal/modules/banners/dto/.gitkeep`, `internal/modules/banners/models/.gitkeep`, `internal/modules/banners/repository/.gitkeep`, `internal/modules/banners/service/.gitkeep`, and `internal/modules/banners/handlers/.gitkeep`
- [X] T002 Create initial banners module files in `internal/modules/banners/dto/banner_dto.go`, `internal/modules/banners/models/banner.go`, `internal/modules/banners/repository/banner_repository.go`, `internal/modules/banners/service/banner_service.go`, and `internal/modules/banners/handlers/banner_handler.go`
- [X] T003 Register `banners` Swagger tag metadata in `cmd/api/main.go`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Build shared persistence, contracts, and wiring that block all user stories.

**⚠️ CRITICAL**: Complete this phase before starting user story implementation.

- [X] T004 Add banner table migration with city foreign key, soft delete, and indexes in `migrations/202604190001_create_banners_table.sql`
- [X] T005 Implement `Banner` GORM model (fields, constraints, city relation) in `internal/modules/banners/models/banner.go`
- [X] T006 [P] Define create/update/list DTO contracts and multipart form helpers in `internal/modules/banners/dto/banner_dto.go`
- [X] T007 [P] Implement repository interface and base GORM methods (create/get/list/update/delete) in `internal/modules/banners/repository/banner_repository.go`
- [X] T008 Implement service interface, shared validation helpers, and storage/city dependency contracts in `internal/modules/banners/service/banner_service.go`
- [X] T009 Implement handler struct, shared error mapping, and multipart image upload helper using storage backend in `internal/modules/banners/handlers/banner_handler.go`
- [X] T010 Wire banners repository/service/handler initialization and base route groups in `cmd/api/main.go`

**Checkpoint**: Foundation ready; user stories can now be implemented independently.

---

## Phase 3: User Story 1 - Admin creates city banner in one step (Priority: P1) 🎯 MVP

**Goal**: Let admins create a city banner in one request with optional fields and optional image upload.

**Independent Test**: With an admin token, `POST /api/v1/admin/banners` succeeds for heading-only and full multipart payloads, and non-admin create attempts are rejected with localized authorization errors.

### Tests for User Story 1

- [X] T011 [P] [US1] Add service tests for create rules (`city_id` exists, image-or-heading requirement, storage failure rollback path) in `internal/modules/banners/service/banner_service_test.go`
- [X] T012 [P] [US1] Add handler tests for multipart create success and non-admin rejection in `internal/modules/banners/handlers/banner_handler_test.go`

### Implementation for User Story 1

- [X] T013 [US1] Implement `Create` service flow with city existence validation and at-least-one-of (`image` or `heading`) rule in `internal/modules/banners/service/banner_service.go`
- [X] T014 [US1] Implement admin create endpoint (`POST /api/v1/admin/banners`) with same-request Bunny upload handling in `internal/modules/banners/handlers/banner_handler.go`
- [X] T015 [US1] Add create-related i18n keys/messages for success, validation, and unauthorized/forbidden responses in `internal/modules/i18n/locales/en.json` and `internal/modules/i18n/locales/ar.json`
- [X] T016 [US1] Finalize admin create route registration with auth + admin middleware in `cmd/api/main.go`

**Checkpoint**: User Story 1 is functional and independently testable (MVP).

---

## Phase 4: User Story 2 - Admin manages banner lifecycle per city (Priority: P2)

**Goal**: Enable admin list/get/update/delete and public city active-banner retrieval with lifecycle behavior.

**Independent Test**: Create a banner, list by city, update selected optional fields (including clearing values), toggle active status, retrieve public city banners (active-only), and delete banner with consistent results.

### Tests for User Story 2

- [X] T017 [P] [US2] Add repository tests for city/status filtering and active-only city queries in `internal/modules/banners/repository/banner_repository_test.go`
- [X] T018 [P] [US2] Add service tests for partial update, clearable optional fields, status transitions, and delete behavior in `internal/modules/banners/service/banner_service_test.go`
- [X] T019 [P] [US2] Add handler tests for admin list/get/update/delete and public city list responses in `internal/modules/banners/handlers/banner_handler_test.go`

### Implementation for User Story 2

- [X] T020 [US2] Implement repository query methods for admin filters (`city_id`, `is_active`) and city active-banner listing order semantics in `internal/modules/banners/repository/banner_repository.go`
- [X] T021 [US2] Implement service methods for list/get/update/delete and active-only city retrieval in `internal/modules/banners/service/banner_service.go`
- [X] T022 [US2] Implement admin endpoints (`GET /admin/banners`, `GET /admin/banners/{id}`, `PUT /admin/banners/{id}`, `DELETE /admin/banners/{id}`) in `internal/modules/banners/handlers/banner_handler.go`
- [X] T023 [US2] Implement public endpoint (`GET /api/v1/cities/{city_id}/banners`) returning only active banners in `internal/modules/banners/handlers/banner_handler.go`
- [X] T024 [US2] Register lifecycle and public banner routes with correct middleware separation in `cmd/api/main.go`

**Checkpoint**: User Stories 1 and 2 both work independently.

---

## Phase 5: User Story 3 - API consumers get localized and documented banner APIs (Priority: P3)

**Goal**: Deliver complete Swagger examples and full localized API messaging for all banner endpoints.

**Independent Test**: Every banner endpoint appears in Swagger with request/response examples, and switching language context (`en`/`ar`) returns translated success and error messages.

### Tests for User Story 3

- [X] T025 [P] [US3] Add localization-focused handler tests asserting translated banner messages for success/error flows in `internal/modules/banners/handlers/banner_handler_test.go`
- [X] T026 [P] [US3] Add API documentation verification checklist test notes for all banner endpoints in `specs/001-admin-city-banners/quickstart.md`

### Implementation for User Story 3

- [X] T027 [US3] Add complete banner localization keys (success, validation, not-found, storage failure, forbidden) in `internal/modules/i18n/locales/en.json` and `internal/modules/i18n/locales/ar.json`
- [X] T028 [US3] Add full Swagger annotations with request/response examples for all banner handlers in `internal/modules/banners/handlers/banner_handler.go`
- [X] T029 [US3] Align OpenAPI contract details with implemented payloads/examples in `specs/001-admin-city-banners/contracts/banner-api.yaml`
- [X] T030 [US3] Regenerate and verify published Swagger artifacts in `docs/swagger.yaml`, `docs/swagger.json`, and `cmd/api/swagger.go`

**Checkpoint**: All user stories are independently functional, localized, and documented.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final validation and quality checks spanning all stories.

- [X] T031 [P] Run focused banners module tests and fix failures from `go test -v ./internal/modules/banners/...` in `internal/modules/banners/`
- [X] T032 [P] Run full regression tests and resolve banner integration issues from `go test -v ./...` in `cmd/api/main.go`
- [X] T033 Execute manual quickstart smoke flow and record any implementation deltas in `specs/001-admin-city-banners/quickstart.md`

---

## Phase 7: Banner Multi-language Content + Localized CTA

**Purpose**: Add city-style translation storage for banner content fields and introduce localized `cta_action_text`.

### Data Model & Migration (Blocking)

- [X] T034 Add banner translations table migration with unique (`banner_id`, `field`, `lang`) constraint and supporting indexes in `migrations/202604190002_create_banner_translations_table.sql`
- [X] T035 Add migration backfill to copy existing `banners.heading` and `banners.description` into `banner_translations` as `lang='en'` in `migrations/202604190002_create_banner_translations_table.sql`
- [X] T036 Add `BannerTranslation` GORM model in `internal/modules/banners/models/banner_translation.go`
- [X] T037 Update `Banner` model to include translations relation and new `cta_action_text` response surface compatibility in `internal/modules/banners/models/banner.go`

### DTO & Parsing Contracts

- [X] T038 Add translation input DTOs for localized banner content (`heading`, `description`, `cta_action_text`) in `internal/modules/banners/dto/banner_dto.go`
- [X] T039 Update create/update multipart parsers to accept `translations` JSON payload and patch semantics for localized fields in `internal/modules/banners/dto/banner_dto.go`
- [X] T040 Extend banner response DTO to include resolved localized `cta_action_text` and translation-aware content mapping in `internal/modules/banners/dto/banner_dto.go`
- [X] T041 Add temporary backward-compat mapping that treats legacy root `heading`/`description` inputs as English translations when `translations` is omitted in `internal/modules/banners/dto/banner_dto.go`

### Repository Layer

- [X] T042 Extend banner repository interface and GORM implementation to preload translations on read paths in `internal/modules/banners/repository/banner_repository.go`
- [X] T043 Implement translation upsert/replace method for (`banner_id`, `field`, `lang`) rows in `internal/modules/banners/repository/banner_repository.go`
- [X] T044 Ensure create/update/get/list/list-by-city-active return translation-loaded banner entities in `internal/modules/banners/repository/banner_repository.go`

### Service Logic

- [X] T045 Add translation helpers (`inputToRows`, `resolveTranslation`, English fallback) for banner content fields in `internal/modules/banners/service/banner_service.go`
- [X] T046 Update create flow to validate translation coverage (`en` required), enforce image-or-localized-heading rule, and persist translations in `internal/modules/banners/service/banner_service.go`
- [X] T047 Update update flow for partial translation patching and clearable localized fields (`heading`, `description`, `cta_action_text`) in `internal/modules/banners/service/banner_service.go`
- [X] T048 Update response mapping to resolve `heading`, `description`, and `cta_action_text` using request language with English fallback in `internal/modules/banners/service/banner_service.go`
- [X] T049 Add legacy compatibility fallback from old banner columns when translation rows are missing during transition in `internal/modules/banners/service/banner_service.go`

### Handler & API Layer

- [X] T050 Update create endpoint to parse localized `translations` multipart payload and continue supporting legacy fields during rollout in `internal/modules/banners/handlers/banner_handler.go`
- [X] T051 Update update endpoint to support localized translation patching and explicit field clearing in `internal/modules/banners/handlers/banner_handler.go`
- [X] T052 Ensure admin/public banner responses consistently return language-resolved content including `cta_action_text` in `internal/modules/banners/handlers/banner_handler.go`
- [X] T053 Add/align error code handling for translation validation failures in localized responses in `internal/modules/banners/handlers/banner_handler.go`

### Tests

- [X] T054 [P] Add repository tests for translation preload and translation upsert behavior in `internal/modules/banners/repository/banner_repository_test.go`
- [X] T055 [P] Extend service tests for localized create/update, fallback-to-English, and localized `cta_action_text` resolution in `internal/modules/banners/service/banner_service_test.go`
- [X] T056 [P] Extend handler tests for multipart `translations` parsing, `Accept-Language` behavior, and legacy field compatibility in `internal/modules/banners/handlers/banner_handler_test.go`
- [X] T057 Add public city banners regression tests verifying active-only localized content + `cta_action_text` output in `internal/modules/banners/handlers/banner_handler_test.go`

### Documentation, Contract, and Localization

- [X] T058 Update Swagger annotations for banner create/update/list/get endpoints with `translations` payload and `cta_action_text` examples in `internal/modules/banners/handlers/banner_handler.go`
- [X] T059 Align OpenAPI contract with translation schema and localized CTA field in `specs/001-admin-city-banners/contracts/banner-api.yaml`
- [X] T060 Regenerate Swagger artifacts after contract/annotation updates in `docs/swagger.yaml`, `docs/swagger.json`, and `cmd/api/swagger.go`
- [X] T061 Add any new translation-related message keys/codes to locale resources in `internal/modules/i18n/locales/en.json` and `internal/modules/i18n/locales/ar.json`
- [X] T062 Update quickstart with localized banner content smoke scenarios (`en`/`ar` + fallback) in `specs/001-admin-city-banners/quickstart.md`

### Final Validation

- [X] T063 [P] Run focused banners module tests for localized-banner changes and fix failures from `go test -v ./internal/modules/banners/...` in `internal/modules/banners/`
- [X] T064 [P] Run full regression tests and resolve integration issues from `go test -v ./...` in `cmd/api/main.go`
- [ ] T065 Execute manual smoke flow validating localized `heading`/`description`/`cta_action_text` with `Accept-Language: en` and `ar` plus English fallback in `specs/001-admin-city-banners/quickstart.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No dependencies.
- **Phase 2 (Foundational)**: Depends on Phase 1; blocks all story work.
- **Phase 3 (US1)**: Depends on Phase 2; delivers MVP create flow.
- **Phase 4 (US2)**: Depends on Phase 2 and extends US1 data/contracts.
- **Phase 5 (US3)**: Depends on US1 + US2 endpoints existing.
- **Phase 6 (Polish)**: Depends on completion of all desired stories.
- **Phase 7 (Multi-language Enhancement)**: Depends on Phases 1-6 and revalidates all banner endpoints.

### User Story Dependency Graph

- **US1 (P1)** → **US2 (P2)** → **US3 (P3)**
- US2 relies on persisted banner create behavior from US1.
- US3 relies on complete endpoint surface from US1 and US2.

### Within Each User Story

- Tests first (write and observe failures).
- Repository/model/DTO updates before service logic.
- Service logic before handler route behavior.
- Handler implementation before final route wiring and docs updates.

### Parallel Opportunities

- In Phase 2, `T006` and `T007` can run in parallel after `T005`.
- In US1, `T011` and `T012` can run in parallel.
- In US2, `T017`, `T018`, and `T019` can run in parallel.
- In US3, `T025` and `T026` can run in parallel.
- In Polish, `T031` and `T032` can run in parallel.
- In Phase 7, `T054`, `T055`, and `T056` can run in parallel after implementation tasks are merged.

---

## Parallel Example: User Story 1

```bash
# Parallel test work for US1
Task: "Add service tests for create rules in internal/modules/banners/service/banner_service_test.go"
Task: "Add handler tests for multipart create in internal/modules/banners/handlers/banner_handler_test.go"
```

## Parallel Example: User Story 2

```bash
# Parallel test work for US2
Task: "Add repository tests for filters in internal/modules/banners/repository/banner_repository_test.go"
Task: "Add service tests for update/delete in internal/modules/banners/service/banner_service_test.go"
Task: "Add handler lifecycle tests in internal/modules/banners/handlers/banner_handler_test.go"
```

## Parallel Example: User Story 3

```bash
# Parallel documentation/localization verification for US3
Task: "Add localization assertions in internal/modules/banners/handlers/banner_handler_test.go"
Task: "Add docs verification checklist in specs/001-admin-city-banners/quickstart.md"
```

---

## Implementation Strategy

### MVP First (US1 only)

1. Complete Phase 1 (Setup).
2. Complete Phase 2 (Foundational).
3. Complete Phase 3 (US1).
4. Validate independent create-flow acceptance scenarios before proceeding.

### Incremental Delivery

1. Deliver US1 (admin create in one request).
2. Deliver US2 (admin lifecycle + public active listing).
3. Deliver US3 (localized messages + complete Swagger examples).
4. Finish with Phase 6 regression and quickstart validation.

### Parallel Team Strategy

1. Team completes Phases 1-2 together.
2. After foundation:
   - Dev A: US1 service/handler implementation
   - Dev B: US2 repository and query optimization
   - Dev C: US3 localization and Swagger examples
3. Merge in priority order with phase checkpoints.

---

## Notes

- All tasks follow the required checklist format: `- [ ] T### [P] [US#] Description with file path`.
- `[US#]` labels are used only in user story phases.
- Keep API responses on existing `AppError` + `responses.I18nError` patterns.
- Keep banner image upload in create/update endpoints (no separate upload endpoint).
