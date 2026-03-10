# Tasks: City Module with Multi-Language Support

**Input**: Design documents from `specs/001-city-module/`
**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/openapi.yaml ✅, quickstart.md ✅

**Tests**: Unit tests included in Polish phase (not TDD — tests are written after implementation).

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: Which user story this task belongs to (US1, US2, US3, US4)
- Exact file paths included in all descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create directory structure and database migration before any code is written.

- [x] T001 Create city module directory structure: `internal/modules/cities/{dto,models,repository,service,handlers}/` and `internal/common/geo/`
- [x] T002 Create migration file `migrations/20260311000001_create_cities_tables.sql` with goose `-- +goose Up` / `-- +goose Down` markers using the exact SQL from data-model.md (cities table, city_translations table, indexes, update triggers)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core types and data-access layer that ALL user stories depend on.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

- [x] T003 Implement `GeoPoint` struct and `IsPointInPolygon` ray-casting function in `internal/common/geo/polygon.go` (exact implementation from plan.md Step 1; returns false for polygons with fewer than 3 points)
- [x] T004 [P] Create `City` GORM model in `internal/modules/cities/models/city.go` (embed `commonModels.BaseModel`; all fields from data-model.md including `BoundaryPolygon json.RawMessage`; `Translations []CityTranslation` association with `json:"-"`)
- [x] T005 [P] Create `CityTranslation` GORM model in `internal/modules/cities/models/city_translation.go` (embed `commonModels.BaseModel`; fields: `CityID uuid.UUID`, `Field string`, `Lang string`, `Value string` with GORM tags from data-model.md)
- [x] T006 Create all DTOs in `internal/modules/cities/dto/city_dto.go`: `TranslationInput`, `CreateCityRequest`, `UpdateCityRequest`, `CityResponse`, `DeliveryInfoResponse`, `DeliveryCheckResponse` — all fields must have `validate` and `example:"..."` struct tags matching the categories module style (see plan.md Step 3 and contracts/openapi.yaml schemas)
- [x] T007 Implement `CityRepository` interface and full GORM implementation in `internal/modules/cities/repository/city_repository.go`: define `ListFilter` struct; implement all 9 methods (`Create`, `GetByID`, `List`, `ListForDeliveryCheck`, `Update`, `UpsertTranslations`, `Delete`, `GetTranslations`, `NameExists`) per plan.md Step 4 key implementation details (transaction for Create, OnConflict upsert, ILIKE join for List search filter, active+delivery+polygon filter for ListForDeliveryCheck)

**Checkpoint**: Foundation ready — user story implementation can now begin.

---

## Phase 3: User Story 1 — Browse Cities in Preferred Language (Priority: P1) 🎯 MVP

**Goal**: Public endpoints return city list and single city detail with name/description translated into the requested language, falling back to English when the translation is missing.

**Independent Test**: `curl -s http://localhost:3000/api/v1/cities -H "Accept-Language: ar" | jq .` returns cities with name and description in Arabic; requesting a missing language returns the English fallback.

- [x] T008 [US1] Implement `CityService` interface and concrete type in `internal/modules/cities/service/city_service.go`: implement `List` and `GetByID` service methods plus private helpers `validateTranslationCoverage`, `inputToRows`, `resolveTranslation`, and `buildResponse` per plan.md Step 5 business logic; define `ListParams` struct
- [x] T009 [P] [US1] Add all `city.*` translation keys to `internal/modules/i18n/locales/en.json`: `city.fetched`, `city.created`, `city.updated`, `city.deleted`, `city.not_found`, `city.name_exists`, `city.translation_required`, `city.delivery_checked` with English values from plan.md Step 7
- [x] T010 [P] [US1] Add all `city.*` translation keys to `internal/modules/i18n/locales/ar.json` with Arabic values from plan.md Step 7
- [x] T011 [US1] Implement `List` and `GetByID` Fiber handlers (without `q` search param yet) in `internal/modules/cities/handlers/city_handler.go`: parse `page` and `limit` query params; read lang from context; call service; respond via `responses.*`; include full Swagger annotations for both handlers as specified in plan.md Step 6
- [x] T012 [US1] Wire city module into `cmd/api/main.go` `setupRoutes()`: initialize `cityRepo`, `citySvc`, `cityHandler`; create `/cities` route group on `v1`; register `GET /delivery-check` placeholder (points to `cityHandler.DeliveryCheck` — will be implemented in T014), `GET ""` (List), `GET /:id` (GetByID) — **delivery-check MUST be registered first** per Fiber routing rules

**Checkpoint**: `GET /api/v1/cities` and `GET /api/v1/cities/:id` return translated city data independently.

---

## Phase 4: User Story 2 — Check Delivery Availability by Location (Priority: P1)

**Goal**: `GET /api/v1/cities/delivery-check?lat=&lng=` returns `{is_available: true, city: {...}}` when coordinates fall inside an active delivery zone, or `{is_available: false}` for all other cases (outside, disabled, no polygon, invalid coords) — never an error.

**Independent Test**: Submit coordinates inside a seeded city polygon → `is_available: true` with fee info. Submit `lat=0&lng=0` → `is_available: false`. Submit `lat=999` → `is_available: false` (silent, no error).

- [x] T013 [US2] Add `CheckDelivery(ctx, lat, lng float64, lang string)` method and `buildDeliveryResponse` helper to `CityService` in `internal/modules/cities/service/city_service.go`: validate lat (−90..90) and lng (−180..180) ranges (invalid → return `{is_available: false}`); call `repo.ListForDeliveryCheck`; for each city `json.Unmarshal(BoundaryPolygon)` → `geo.IsPointInPolygon`; return first match; return `{is_available: false, city: nil}` if no match
- [x] T014 [US2] Implement `DeliveryCheck` Fiber handler in `internal/modules/cities/handlers/city_handler.go`: parse `lat` and `lng` query params as float64 (pass raw string to service — service handles validation); call `svc.CheckDelivery`; respond via `responses.Success`; include full Swagger annotations as specified in plan.md Step 6 (`DeliveryCheck` section)
- [x] T015 [US2] Confirm `DeliveryCheck` route registered in `cmd/api/main.go` points to the now-implemented `cityHandler.DeliveryCheck` handler (T012 registered this route as a placeholder; verify it compiles and the handler is correct)

**Checkpoint**: `GET /api/v1/cities/delivery-check?lat=30.052&lng=31.248` returns delivery info for seeded Cairo city. `lat=0&lng=0` returns `{is_available: false}`.

---

## Phase 5: User Story 3 — Search Cities Across Languages (Priority: P2)

**Goal**: Adding `?q=` to the List endpoint searches across all language translations (name + description) via ILIKE, returning results translated into the requested language.

**Independent Test**: `GET /api/v1/cities?q=القاهرة -H "Accept-Language: en"` returns the Cairo city in English. `GET /api/v1/cities?q=Cairo -H "Accept-Language: ar"` returns the same city in Arabic. An unmatched term returns an empty list.

- [x] T016 [US3] Add `q` query parameter parsing to the `List` handler in `internal/modules/cities/handlers/city_handler.go`: read `q` from query string; populate `service.ListParams{Query: q, Page: page, Limit: limit}`; the repository's ILIKE filter (implemented in T007) is activated automatically when `Query != ""`; update the `List` Swagger annotation to document the `q` parameter

**Checkpoint**: Single search param works across all stored languages without any additional endpoint.

---

## Phase 6: User Story 4 — Manage Cities (Admin) (Priority: P2)

**Goal**: Admin-authenticated `POST`, `PUT`, `DELETE /api/v1/cities` endpoints let administrators create, update, and soft-delete cities including their multi-language translations.

**Independent Test**: `POST /api/v1/cities` with admin JWT creates a city. `PUT /api/v1/cities/:id` updates it. `DELETE /api/v1/cities/:id` soft-deletes it (city disappears from List). Attempting the same without a valid admin JWT returns 401/403.

- [x] T017 [US4] Add `Create`, `Update`, and `Delete` methods to `CityService` in `internal/modules/cities/service/city_service.go` per plan.md Step 5 business logic: `Create` calls `validateTranslationCoverage` → `NameExists("en")` → `repo.Create`; `Update` fetches existing → `NameExists` (skip if name unchanged) → `repo.Update` scalar fields → `repo.UpsertTranslations` if provided → fetch fresh → `buildResponse`; `Delete` does 404 check then `repo.Delete`
- [x] T018 [US4] Implement `Create`, `Update`, and `Delete` Fiber handlers in `internal/modules/cities/handlers/city_handler.go`: parse body with `validators.ValidateRequestI18n`; parse UUID path param for Update/Delete; call service methods; respond with correct status codes (201 for Create, 200 for Update/Delete); include full Swagger annotations for all three handlers as specified in plan.md Step 6
- [x] T019 [US4] Register admin city routes in `cmd/api/main.go`: create admin group on `v1.Group("/cities", middleware.AuthMiddleware(jwtManager, userRepository), middleware.PreferenceLanguageMiddleware(preferenceRepository), middleware.RequireAdmin())`; register `Post("")`, `Put("/:id")`, `Delete("/:id")`

**Checkpoint**: Full CRUD cycle works end-to-end with admin JWT. Non-admin requests correctly rejected.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Tests, Swagger regeneration, and final validation across all stories.

- [x] T020 [P] Write table-driven unit tests in `internal/common/geo/polygon_test.go` covering 6 scenarios: point inside square polygon (true), point outside (false), boundary/edge point (deterministic), polygon with 2 points (false), empty polygon (false), non-rectangular triangle test (true)
- [x] T021 [P] Write table-driven unit tests with mocked `CityRepository` in `internal/modules/cities/service/city_service_test.go` covering: Create success (en+ar), Create missing "en" translation error, Create duplicate name error; GetByID success with lang resolution, GetByID fallback to en, GetByID 404; CheckDelivery inside polygon (available), CheckDelivery outside all polygons (not available), CheckDelivery with delivery disabled city, CheckDelivery nil polygon skipped, CheckDelivery invalid lat > 90 (not available), CheckDelivery invalid lng < -180 (not available); List returns translated results, List applies search filter, List returns empty list
- [x] T022 Regenerate Swagger documentation by running `swag init -g cmd/api/main.go -o docs` and verify city endpoints appear under the **cities** tag in `docs/swagger.json`
- [ ] T023 Validate quickstart.md scenarios: run `make test` (all tests pass with `-race`); execute the curl examples from `quickstart.md` against a local server to verify list, search, delivery-check, create, update, and delete all respond correctly

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: Depends on Phase 1 — **BLOCKS all user stories**
- **US1 (Phase 3)**: Depends on Phase 2 — no other story dependencies
- **US2 (Phase 4)**: Depends on Phase 2 + T003 (geo utility) — **T012 must be done first** (registers the delivery-check route)
- **US3 (Phase 5)**: Depends on Phase 2 + T011 (List handler exists)
- **US4 (Phase 6)**: Depends on Phase 2 — independent of US1/US2/US3
- **Polish (Phase 7)**: Depends on all stories being complete

### User Story Dependencies

- **US1 (P1)**: Can start immediately after Phase 2 — no story dependencies
- **US2 (P1)**: Can start after Phase 2; T013–T015 require T008 (CityService base) and T012 (route group initialized)
- **US3 (P2)**: Can start after Phase 2; T016 requires T011 (List handler file exists)
- **US4 (P2)**: Can start after Phase 2 — independent of US1/US2/US3

### Within Each Story

- DTOs → Models → Repository → Service → Handler → Route registration
- i18n keys (T009, T010) can be written in parallel with service/handler work
- All Polish tasks can run in parallel with each other

### Parallel Opportunities

- T004 [P] + T005 [P]: Different model files, no dependencies between them
- T009 [P] + T010 [P]: Different locale files (en.json vs ar.json)
- T020 [P] + T021 [P]: Different test files, no shared state

---

## Parallel Example: User Story 1

```bash
# These two tasks can be worked on simultaneously (different files):
Task T004: "Create City GORM model in internal/modules/cities/models/city.go"
Task T005: "Create CityTranslation GORM model in internal/modules/cities/models/city_translation.go"

# These two tasks can be worked on simultaneously (different files):
Task T009: "Add city.* translation keys to internal/modules/i18n/locales/en.json"
Task T010: "Add city.* translation keys to internal/modules/i18n/locales/ar.json"
```

## Parallel Example: Polish Phase

```bash
# All four Polish tasks can run simultaneously:
Task T020: "Write polygon tests in internal/common/geo/polygon_test.go"
Task T021: "Write CityService unit tests in internal/modules/cities/service/city_service_test.go"
Task T022: "Regenerate Swagger docs"
Task T023: "Validate quickstart.md scenarios"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001–T002)
2. Complete Phase 2: Foundational (T003–T007) — **CRITICAL, blocks everything**
3. Complete Phase 3: User Story 1 (T008–T012)
4. **STOP and VALIDATE**: `GET /api/v1/cities` returns translated cities ✅
5. Demo / deploy MVP

### Incremental Delivery

1. Setup + Foundational → Foundation ready
2. US1 (T008–T012) → Browse cities in any language → **MVP!**
3. US2 (T013–T015) → Delivery check live → Deploy
4. US3 (T016) → Search activated → Deploy
5. US4 (T017–T019) → Admin CRUD live → Deploy
6. Polish (T020–T023) → Tests + docs → Final validation

### Priority Note

US1 and US2 are both P1 — implement them before US3/US4. US2 (delivery check) is the feature that gates the ordering flow; it should be unblocked as soon as US1 is stable.

---

## Notes

- **Route ordering**: `delivery-check` MUST be registered before `/:id` in the Fiber route group (T012). Fiber matches routes in registration order; a dynamic `:id` segment would otherwise capture the literal string "delivery-check".
- **Compile safety**: After T012, the app will only compile once T014 (DeliveryCheck handler) exists. If working story-by-story, stub out the handler method in T012.
- **Migration timestamp**: Use `20260311000001` — must be greater than `20260309000002` (latest existing migration).
- **English name uniqueness**: Enforced at service layer via `repo.NameExists("en", name, excludeID)` before every create and update — no DB-level unique index on the EAV value column.
- **Polygon storage**: `BoundaryPolygon` is `json.RawMessage` in Go. Deserialize to `[]geo.GeoPoint` in the service layer only, never in the repository or handler.
- **[P] tasks** = different files, no incomplete dependencies — safe to parallelize
- **[Story] label** maps each task to its user story for independent traceability
- Commit after each task or logical group
- Stop at any checkpoint to validate the story independently before proceeding
