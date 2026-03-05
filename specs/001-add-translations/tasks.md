# Tasks: Backend Translations (i18n)

**Input**: Design documents from `specs/001-add-translations/`  
**Prerequisites**: plan.md ✅ | spec.md ✅ | research.md ✅ | data-model.md ✅ | contracts/ ✅ | quickstart.md ✅

**Tests**: Not requested — no test tasks generated.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no incomplete task dependencies)
- **[Story]**: Which user story this task belongs to (US1–US4)
- Exact file paths are specified in every task description

## Path Conventions

All source paths are relative to the repository root. This is a single Go project (Modular Monolith).

```
internal/pkg/i18n/               ← shared translation engine (no module ownership)
internal/middleware/              ← language detection middleware
internal/modules/i18n/           ← i18n feature module
internal/common/responses/       ← updated to support translated messages
internal/common/validators/      ← updated to return translated validation errors
migrations/                      ← goose migration files
cmd/api/main.go                  ← route registration + i18n bootstrap
```

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create the file scaffolding and migration that all user stories depend on. No business logic yet.

- [x] T001 Create migration file `migrations/20260305000001_create_i18n_tables.sql` with `user_preferences`, `translations`, `store_translations`, and `product_translations` tables exactly as specified in `specs/001-add-translations/data-model.md` (Section 7 — Full Migration File)
- [x] T002 [P] Create directory `internal/pkg/i18n/` and empty placeholder files: `i18n.go`, `helpers.go`
- [x] T003 [P] Create directory `internal/modules/i18n/` with empty subdirectory structure: `models/`, `dto/`, `repository/`, `service/`, `handlers/`
- [x] T004 [P] Create baseline translation seed files `internal/modules/i18n/locales/en.json` and `internal/modules/i18n/locales/ar.json`

**Checkpoint**: Migration file exists and compiles. Seed JSON files are valid JSON with matching keys in both languages. Directories created.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

- [x] T005 Implement `internal/pkg/i18n/i18n.go`
- [x] T006 Implement `internal/pkg/i18n/helpers.go`
- [x] T007 Implement i18n module models in `internal/modules/i18n/models/translation.go`
- [x] T008 [P] Implement i18n module models in `internal/modules/i18n/models/user_preference.go`
- [x] T009 [P] Implement per-entity translation models: `internal/modules/i18n/models/store_translation.go` (StoreTranslation) and `internal/modules/i18n/models/product_translation.go` (ProductTranslation) as specified in `specs/001-add-translations/data-model.md` Sections 3 and 4
- [x] T010 Implement `internal/middleware/i18n.go`
- [x] T011 Bootstrap i18n in `cmd/api/main.go`

**Checkpoint**: `go build ./...` passes. The server starts, logs "Translation cache loaded (N keys)" and "Background reload started". `c.Locals("lang")` is set on every request. Language resolution is verifiable with `?lang=ar`.

---

## Phase 3: User Story 1 — Content Displayed in User's Language (Priority: P1) 🎯 MVP

**Goal**: Every user-facing error, validation failure, and success message is returned in the request's resolved language (English or Arabic). This is the core value of the entire feature.

**Independent Test**: `POST /api/v1/auth/register` with empty body and `?lang=ar` returns validation error messages in Arabic. Same request without `?lang` returns English. Unsupported `?lang=fr` returns English fallback.

- [x] T012 [US1] Update `internal/common/validators/validator.go`
- [x] T013 [US1] Update `internal/common/responses/response.go`
- [x] T014 [US1] Update `internal/modules/auth/handlers/auth_handler.go`
- [x] T015 [US1] Update `internal/modules/auth/handlers/oauth_handler.go`
- [x] T016 [US1] Seed the `translations` table at startup from locale JSON files

**Checkpoint**: `POST /api/v1/auth/register` (empty body) with `?lang=ar` returns Arabic validation messages. Same without `?lang` returns English. `?lang=fr` returns English fallback. `go build ./...` passes.

---

## Phase 4: User Story 2 — Language Preference Persisted Per User (Priority: P2)

**Goal**: Authenticated users can `PUT /api/v1/users/preferences` to save their language preference and have it automatically applied to all subsequent responses without specifying `?lang=`.

**Independent Test**: Register + login a user, `PUT /api/v1/users/preferences` with `{"language":"ar"}`, then `POST /api/v1/auth/register` (empty body, no `?lang=`) with the user's token — validation errors are returned in Arabic.

- [x] T017 [US2] Implement `internal/modules/i18n/repository/preference_repository.go`
- [x] T018 [US2] Implement `internal/modules/i18n/dto/preference_dto.go`
- [x] T019 [US2] Implement `internal/modules/i18n/service/preference_service.go`
- [x] T020 [US2] Implement `internal/modules/i18n/handlers/preference_handler.go`
- [x] T021 [US2] Register user preference routes in `cmd/api/main.go` `setupRoutes()`
- [x] T022 [US2] Add Swagger annotations to `internal/modules/i18n/handlers/preference_handler.go`

**Checkpoint**: `PUT /api/v1/users/preferences` `{"language":"ar"}` succeeds; subsequent requests without `?lang=` return Arabic messages for that user. `GET /api/v1/users/preferences` returns the saved preference. `go build ./...` passes.

---

## Phase 5: User Story 3 — Admin Manages Translation Entries (Priority: P3)

**Goal**: Admin users can create, read, update, and delete translation entries via `GET/POST /api/v1/translations` and `PUT/DELETE /api/v1/translations/:key`. Changes are live within 60 seconds via background cache reload.

**Independent Test**: Admin `POST /api/v1/translations` with a new key, wait ≤60s, trigger a response using that key and verify the new text appears. Non-admin request to same endpoint returns 403.

- [x] T023 [US3] Implement `internal/modules/i18n/repository/translation_repository.go`
- [x] T024 [US3] Implement `internal/modules/i18n/dto/translation_dto.go`
- [x] T025 [US3] Implement `internal/modules/i18n/service/translation_service.go`
- [x] T026 [US3] Implement `internal/modules/i18n/handlers/translation_handler.go`
- [x] T027 [US3] Register translation admin routes in `cmd/api/main.go` `setupRoutes()`
- [x] T028 [US3] Add predefined sentinel errors in `internal/common/errors/errors.go`

**Checkpoint**: Admin `POST /api/v1/translations` creates an entry (201). `GET /api/v1/translations` lists entries with pagination. `PUT /api/v1/translations/:key` updates. `DELETE /api/v1/translations/:key` returns 204. Non-admin request returns 403. `go build ./...` passes.

---

## Phase 6: User Story 4 — Bilingual Content for Store and Product Entities (Priority: P4)

**Goal**: Establish the `store_translations` and `product_translations` tables and per-entity repositories so that when store/product modules are built (future sprints), they can store and retrieve bilingual `name` and `description` values using the entity's own repository. The tables are queryable — filters and sorts work directly on Arabic/English values.

**Independent Test**: Directly insert rows into `store_translations` (via psql or a test seed), call the store translation repository's `GetTranslation(db, storeID, "name", "ar")` and verify the Arabic value is returned. Call with `lang="ar"` when only `en` exists and verify English fallback is returned.

- [x] T029 [P] [US4] Implement `internal/modules/i18n/dto/store_translation_dto.go` and `internal/modules/i18n/dto/product_translation_dto.go`
- [x] T030 [US4] Implement `internal/modules/i18n/repository/store_translation_repository.go` with `GetTranslation`, `UpsertTranslation`, `DeleteAllForStore` methods; implement `internal/modules/i18n/repository/product_translation_repository.go` with equivalent methods
- [x] T031 [US4] Remove `internal/pkg/i18n/helpers.go` (no shared polymorphic helper needed); verify `go build ./...` passes cleanly after removal

**Checkpoint**: `store_translation_repository` and `product_translation_repository` are usable by any module. Both tables accept upserts and enforce their unique constraints. `DeleteAllForStore` / `DeleteAllForProduct` can be called safely from store/product deletion handlers in future sprints. `internal/pkg/i18n/helpers.go` removed. `go build ./...` passes.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Swagger regeneration, observability, and final validation across all stories.

- [x] T032 Regenerate Swagger docs
- [x] T033 [P] Add structured log lines in `internal/pkg/i18n/i18n.go`
- [x] T034 [P] Run full quickstart validation from `specs/001-add-translations/quickstart.md`
- [x] T035 [P] Run `make fmt && make lint`
- [x] T036 Run `make test`

**Checkpoint**: `go build ./...` passes. `make test` passes. All new endpoints visible in Swagger UI. Server logs show translation cache events. quickstart.md validation passes end-to-end.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No dependencies — start immediately. T002, T003, T004 are parallel.
- **Phase 2 (Foundational)**: Depends on Phase 1. T005 → T006 (helpers depend on engine). T007 → T008, T009 can be parallel. T010 depends on T008 (PreferenceReader interface needs UserPreference model). T011 depends on T005, T010.
- **Phase 3 (US1)**: Depends on Phase 2 complete. T012 → T013 (responses depend on validators). T014, T015 parallel (different handler files). T016 depends on T005.
- **Phase 4 (US2)**: Depends on Phase 2. T017 → T019 → T020 → T021 (service depends on repo; handler on service; routes on handler). T018 parallel with T017.
- **Phase 5 (US3)**: Depends on Phase 2. T023 → T025 → T026 → T027. T024 parallel with T023. T028 parallel with any.
- **Phase 6 (US4)**: Depends on Phase 2. T029, T030, T031 can be parallel.
- **Phase 7 (Polish)**: Depends on all story phases complete. T033, T034, T035 parallel with T032.

### User Story Dependencies

- **US1 (P1)**: No dependency on other stories. Can start as soon as Phase 2 is done.
- **US2 (P2)**: No dependency on US1. Can start in parallel with US1 after Phase 2.
- **US3 (P3)**: No dependency on US1 or US2. Can start in parallel after Phase 2.
- **US4 (P4)**: No dependency on US1–US3. Can start in parallel after Phase 2.

### Within Each User Story

- Models before services
- Services before handlers
- Handlers before route registration
- Route registration before Swagger annotation task
- Story complete before moving to Polish phase

### Parallel Opportunities

- Phase 1: T002, T003, T004 in parallel
- Phase 2: T007, T008, T009 in parallel (models); T005, T006 sequential
- Phase 3: T014, T015 in parallel (different handler files)
- Phase 4: T017, T018 in parallel
- Phase 6: T029, T030, T031 in parallel
- Phase 7: T032, T033, T034, T035 in parallel (then T036 last)
- After Phase 2: US1, US2, US3, US4 phases can all run in parallel (independent)

---

## Parallel Example: User Story 1

```bash
# After Phase 2 is complete, launch US1 tasks:

# Step 1 — update validators and responses in parallel:
Task: "T012 Update internal/common/validators/validator.go for i18n"
Task: "T013 Update internal/common/responses/response.go for i18n"

# Step 2 — update auth handlers in parallel (after T012+T013):
Task: "T014 Update internal/modules/auth/handlers/auth_handler.go"
Task: "T015 Update internal/modules/auth/handlers/oauth_handler.go"

# Step 3 — seed translations (depends on T005 from Phase 2):
Task: "T016 Implement SeedTranslations and call from main.go"
```

## Parallel Example: User Story 2 (runs concurrently with US1)

```bash
# Independently, after Phase 2:
Task: "T017 Implement preference_repository.go"
Task: "T018 Implement preference_dto.go"  # parallel with T017

# Then sequentially:
Task: "T019 Implement preference_service.go"
Task: "T020 Implement preference_handler.go"
Task: "T021 Register routes in main.go"
Task: "T022 Add Swagger annotations"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete **Phase 1**: Setup — create migration, dirs, seed JSONs
2. Complete **Phase 2**: Foundational — translation engine, models, i18n middleware, bootstrap
3. Complete **Phase 3**: US1 — update validators, responses, auth handlers, seed DB
4. **STOP and VALIDATE**: Trigger `POST /api/v1/auth/register` with `?lang=ar` and verify Arabic messages
5. Deploy / demo this single increment

### Incremental Delivery

1. Setup + Foundational → Foundation ready (all tables exist, cache running, lang resolved per request)
2. Add US1 → Test independently → Demo: all errors/validations in user's language ✅
3. Add US2 → Test independently → Demo: language auto-applied to authenticated users ✅
4. Add US3 → Test independently → Demo: admin can manage translation entries live ✅
5. Add US4 → Test independently → Demo: entity translation table ready for store/product sprints ✅
6. Polish → Swagger, logs, lint, regression tests ✅

### Parallel Team Strategy

With multiple developers after Phase 2 is complete:

- **Developer A**: US1 (validators + responses + auth handlers)
- **Developer B**: US2 (user preferences — repo, service, handler, routes)
- **Developer C**: US3 (admin translation CRUD — repo, service, handler, routes)
- **Developer D**: US4 (entity translation repo + helper verification)

All four can work simultaneously — zero file conflicts between story phases.

---

## Notes

- `[P]` tasks operate on different files with no dependencies on incomplete tasks in the same phase
- `[Story]` label maps each task to the user story in `spec.md` for full traceability
- Existing functions in `validators.go` and `responses.go` are **preserved unchanged** — new i18n-aware variants are added alongside (no breaking changes to existing handlers)
- The `users.language` column on the `users` table is **kept as-is** for backward compatibility; `user_preferences.language` is the authoritative source going forward
- `store_translations` and `product_translations` use enforced FK constraints with `ON DELETE CASCADE`; no application-layer referential integrity needed. Future translatable entities require a new migration each (accepted tradeoff for query performance).
- Each entity module owns its translation repository — no shared polymorphic helper exists. `internal/pkg/i18n/helpers.go` is removed.
- Commit after each phase checkpoint using conventional commit format: `feat(i18n): <description>`
