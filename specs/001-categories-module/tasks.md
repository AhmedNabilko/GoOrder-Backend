# Tasks: Categories Module

**Input**: Design documents from `/specs/001-categories-module/`
**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/categories-api.md ✅, quickstart.md ✅

**Tests**: Not requested — no test tasks generated.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2, US3)
- Exact file paths included in all descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create the module directory skeleton and database migration.

- [ ] T001 Create module directory structure: `internal/modules/categories/` with subdirs `dto/`, `models/`, `repository/`, `service/`, `handlers/`
- [ ] T002 Create goose migration file `migrations/20260309000001_create_categories_tables.sql` with `categories` and `category_translations` tables, indexes, and `update_updated_at_column` triggers per quickstart.md Step 1

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core types and infrastructure that ALL user stories depend on.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

- [ ] T003 [P] Create `Category` GORM model (self-referential with `Parent`, `Children`, `Translations` associations) in `internal/modules/categories/models/category.go`
- [ ] T004 [P] Create `CategoryTranslation` GORM model (EAV: `CategoryID`, `Field`, `Lang`, `Value`) in `internal/modules/categories/models/category_translation.go`
- [ ] T005 [P] Create DTOs (`TranslationInput`, `CreateCategoryRequest`, `UpdateCategoryRequest`, `CategoryResponse`) in `internal/modules/categories/dto/category_dto.go`
- [ ] T006 [P] Add 10 `category.*` i18n keys (created, updated, deleted, fetched, not_found, name_conflict, invalid_parent, circular_parent, missing_translations, unsupported_language) to `internal/modules/i18n/locales/en.json`
- [ ] T007 [P] Add 10 `category.*` i18n keys (Arabic translations) to `internal/modules/i18n/locales/ar.json`
- [ ] T008 Implement `CategoryRepository` interface and GORM struct with all methods (`Create`, `GetByID`, `List`, `ListTree`, `Update`, `UpsertTranslations`, `Delete`, `GetTranslations`, `NameExists`, `IsAncestor`) in `internal/modules/categories/repository/category_repository.go`

**Checkpoint**: Models, DTOs, i18n keys, and repository all ready — user story implementation can begin.

---

## Phase 3: User Story 1 — Admin Creates a Category with Translations (Priority: P1) 🎯 MVP

**Goal**: Platform admin can create a category with inline English + Arabic translations via `POST /api/v1/categories`.

**Independent Test**: Authenticate as admin → POST `/api/v1/categories` with `translations:[{lang:"en",...},{lang:"ar",...}]` → verify 201 response with `id` and translated `name`; attempt duplicate name → verify 409; attempt missing language → verify 400 with `category.missing_translations`.

- [ ] T009 [US1] Implement `CategoryService` interface and `Create` method (validate all supported languages present, check name uniqueness per lang via `NameExists`, validate `parent_id` exists if provided, TX insert category + translation EAV rows, return `CategoryResponse`) in `internal/modules/categories/service/category_service.go`
- [ ] T010 [US1] Implement `CategoryHandler.Create` (parse `CreateCategoryRequest`, call `validators.ValidateRequestI18n`, invoke `CategoryService.Create`, return `responses.Created`) in `internal/modules/categories/handlers/category_handler.go`
- [ ] T011 [US1] Wire `CategoryRepository`, `CategoryService`, `CategoryHandler` and register `POST /api/v1/categories` route (with `AuthMiddleware` + `prefLang` + `RequireAdmin`) in `cmd/api/main.go`; note: `I18nMiddleware(nil)` is already applied globally — do NOT add it again to category groups

**Checkpoint**: `POST /api/v1/categories` fully functional — admin can create categories independently.

---

## Phase 4: User Story 2 — Admin Views and Manages Categories (Priority: P2)

**Goal**: Platform admin can list all categories (including unpublished via `?published=all`), update translations/flags, and soft-delete categories.

**Independent Test**: Authenticate as admin → GET `/api/v1/categories?published=all` → verify all categories (including unpublished) returned; PUT `/api/v1/categories/:id` with updated Arabic translation → verify change persisted; DELETE `/api/v1/categories/:id` → verify 200 and category absent from published list; attempt same operations as shop user → verify 403.

- [ ] T012 [P] [US2] Implement `CategoryService.List` (filter `is_published=true` by default; allow `?published=all` for admin; pagination via `page`/`limit`; `?parent_id` filter; assemble `CategoryResponse` from EAV rows for resolved lang) in `internal/modules/categories/service/category_service.go`
- [ ] T013 [P] [US2] Implement `CategoryService.GetByID` (fetch category + translations by ID, return `CategoryResponse` for resolved lang, return `AppError` `category.not_found` if missing/deleted) in `internal/modules/categories/service/category_service.go`
- [ ] T014 [US2] Implement `CategoryService.Update` (check name uniqueness excluding self, validate new `parent_id`, run cycle detection via `IsAncestor`, TX update category fields + upsert provided translation EAV rows, return updated `CategoryResponse`) in `internal/modules/categories/service/category_service.go`
- [ ] T015 [US2] Implement `CategoryService.Delete` (soft-delete by setting `deleted_at` via GORM; return `AppError` `category.not_found` if already deleted) in `internal/modules/categories/service/category_service.go`
- [ ] T016 [P] [US2] Implement `CategoryHandler.List` (resolve lang via `contextutil.GetLang`, parse `page`/`limit`/`parent_id`/`published` query params, call `CategoryService.List`, return `responses.OK` with pagination meta) in `internal/modules/categories/handlers/category_handler.go`
- [ ] T017 [P] [US2] Implement `CategoryHandler.GetByID` (parse `:id` UUID param, call `CategoryService.GetByID`, return `responses.OK` or `responses.I18nError`) in `internal/modules/categories/handlers/category_handler.go`
- [ ] T018 [US2] Implement `CategoryHandler.Update` (parse `:id`, parse `UpdateCategoryRequest`, call `validators.ValidateRequestI18n`, invoke `CategoryService.Update`, return `responses.OK`) in `internal/modules/categories/handlers/category_handler.go`
- [ ] T019 [US2] Implement `CategoryHandler.Delete` (parse `:id`, invoke `CategoryService.Delete`, return `responses.OK` with `category.deleted` message) in `internal/modules/categories/handlers/category_handler.go`
- [ ] T020 [US2] Register public GET routes and admin CRUD routes in `cmd/api/main.go`: public group (`GET /categories`, `GET /categories/:id`) with NO extra middleware — `I18nMiddleware(nil)` already applied globally covers `?lang=` → `Accept-Language` → default "en"; admin group (`PUT /categories/:id`, `DELETE /categories/:id`) with `AuthMiddleware` + `prefLang` + `RequireAdmin` — `prefLang` (`PreferenceLanguageMiddleware`) upgrades lang to user's saved preference when no explicit `?lang=` or `Accept-Language` was sent

**Checkpoint**: Full admin CRUD functional — list, update, and deactivate all independently testable.

---

## Phase 5: User Story 3 — Shop Browses Available Categories (Priority: P3)

**Goal**: Unauthenticated/shop users can browse published categories in their preferred language, including nested tree view.

**Independent Test**: No auth → GET `/api/v1/categories?lang=ar` → verify only `is_published=true` categories returned with Arabic names; GET `/api/v1/categories?tree=true&lang=en` → verify nested `children` structure; deactivate a category → verify it no longer appears in public list.

- [ ] T021 [US3] Implement `CategoryService.ListTree` (fetch root categories with `is_published=true`, recursively preload `Children` filtered by `is_published`, assemble nested `CategoryResponse` tree for resolved lang) in `internal/modules/categories/service/category_service.go`
- [ ] T022 [US3] Update `CategoryHandler.List` to handle `?tree=true` query param: call `CategoryService.ListTree` and return nested response without pagination meta in `internal/modules/categories/handlers/category_handler.go`

**Checkpoint**: Public browsing fully functional — shop users can list, filter, and browse the category tree without authentication.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final wiring, compilation verification, and integration validation.

- [ ] T023 Add `Category` and `CategoryTranslation` models to the GORM `AutoMigrate` call (or confirm migration-only approach is used) in `cmd/api/main.go` or the DB initialization file
- [ ] T024 [P] Run `go build ./...` from repository root and fix any compilation errors
- [ ] T025 Validate end-to-end flow against quickstart.md Quick Test Flow (create root category, list in Arabic, tree view) and confirm all 5 endpoints respond correctly

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: Depends on Phase 1 — **BLOCKS all user stories**
- **US1 (Phase 3)**: Depends on Phase 2 — no dependency on US2 or US3
- **US2 (Phase 4)**: Depends on Phase 2 — may reuse service file from US1 (T009), so start after T009
- **US3 (Phase 5)**: Depends on Phase 4 (T016 must exist before T022 update)
- **Polish (Phase 6)**: Depends on all user stories complete

### User Story Dependencies

- **US1 (P1)**: Can start after Phase 2 — no dependency on other stories
- **US2 (P2)**: Can start after Phase 2; T014/T015 extend the service started in T009 (same file, sequential)
- **US3 (P3)**: Depends on T016 (List handler) being implemented in US2; T022 extends T016

### Within Each User Story

- Models and DTOs before service
- Repository before service
- Service before handler
- Handler before route registration

### Parallel Opportunities

- **Phase 2**: T003, T004, T005, T006, T007 can all run in parallel (different files)
- **Phase 4**: T012/T013 (service methods) can run in parallel; T016/T017 (handler methods) can run in parallel after their service counterparts
- **T006/T007** (en.json + ar.json) always parallelizable

---

## Parallel Example: Phase 2 (Foundational)

```
Parallel batch 1 (all different files):
  T003 → internal/modules/categories/models/category.go
  T004 → internal/modules/categories/models/category_translation.go
  T005 → internal/modules/categories/dto/category_dto.go
  T006 → internal/modules/i18n/locales/en.json
  T007 → internal/modules/i18n/locales/ar.json

Sequential (depends on T003 + T004):
  T008 → internal/modules/categories/repository/category_repository.go
```

## Parallel Example: Phase 4 (US2 Service Layer)

```
Parallel batch (both extend same file but different methods — split into sequential):
  T012 → CategoryService.List
  T013 → CategoryService.GetByID
  (T014 after T012/T013 complete — same file)
  (T015 after T014 — same file)

Parallel batch (handler methods, different logical sections):
  T016 → CategoryHandler.List
  T017 → CategoryHandler.GetByID
  (T018 after T016/T017 — same file)
  (T019 after T018 — same file)
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001–T002)
2. Complete Phase 2: Foundational (T003–T008) — **critical blocker**
3. Complete Phase 3: US1 (T009–T011)
4. **STOP and VALIDATE**: `POST /api/v1/categories` works end-to-end
5. Admin can create categories with translations → MVP delivered

### Incremental Delivery

1. Setup + Foundational → skeleton ready
2. US1 (T009–T011) → Create endpoint live → **MVP**
3. US2 (T012–T020) → Full admin CRUD live
4. US3 (T021–T022) → Public tree browsing live
5. Polish (T023–T025) → Production-ready

### Parallel Team Strategy

With two developers after Phase 2 completes:
- **Dev A**: US1 (T009–T011) → then US3 (T021–T022)
- **Dev B**: US2 service layer (T012–T015) → then US2 handlers (T016–T020)

---

## Notes

- [P] tasks operate on different files with no shared dependencies
- [Story] label maps each task to its user story for traceability
- All service methods are in one file (`category_service.go`) — treat as sequential within a story
- All handler methods are in one file (`category_handler.go`) — treat as sequential within a story
- Repository is fully implemented in Phase 2 so all stories share the same repo layer
- `resolveTranslation` and `inputToRows` helpers (from quickstart.md Step 4) should be implemented as private functions in `category_service.go` during T009
- Commit after each phase checkpoint to enable rollback if needed
