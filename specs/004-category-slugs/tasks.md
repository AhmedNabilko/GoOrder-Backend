# Tasks: Immutable Category Slugs

**Input**: Design documents from `/specs/004-category-slugs/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/

**Tests**: Not explicitly requested in spec. Skipping test tasks.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Database migration and slug utility package creation

- [X] T001 Create goose migration file `migrations/20260329000001_add_slug_to_categories.sql` with three-phase safe migration: (1) ADD nullable slug column, (2) UPDATE from English translations via JOIN with category_translations, (3) ALTER to NOT NULL + partial UNIQUE index `WHERE deleted_at IS NULL` (allows slug reuse after soft-delete per research.md)
- [X] T002 [P] Create slug generation package `internal/pkg/slug/slug.go` with Generate() function implementing: lowercase, Unicode normalization, special char stripping, hyphen spacing, consecutive hyphen collapse, leading/trailing trim, truncation at 255 chars at hyphen boundary

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core model, DTO, and repository changes that all user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 Add `Slug` field to Category model in `internal/modules/categories/models/category.go` with gorm tag `uniqueIndex;size:255;not null`
- [X] T004 [P] Add optional `Slug` field to `CreateCategoryRequest` in `internal/modules/categories/dto/category_dto.go` with validate tag `omitempty,min=1,max=255`
- [X] T005 [P] Add `Slug` field to `CategoryResponse` in `internal/modules/categories/dto/category_dto.go`
- [X] T006 Add `GetBySlug(ctx, slug)` method to `CategoryRepository` interface and implement in `internal/modules/categories/repository/category_repository.go` with `deleted_at IS NULL` filter (soft-deleted categories excluded per FR-010)
- [X] T007 [P] Add `SlugExists(ctx, slug, excludeID)` method to `CategoryRepository` interface and implement in `internal/modules/categories/repository/category_repository.go`

**Checkpoint**: Foundation ready - user story implementation can now begin

---

## Phase 3: User Story 1 - Browse Categories via Clean URLs (Priority: P1) 🎯 MVP

**Goal**: Shoppers can access category pages using clean, human-readable URLs (e.g., `/api/v1/categories/electronics`)

**Independent Test**: Navigate to `/api/v1/categories/electronics` and verify the correct category details are returned

- [X] T008 [US1] Add `GetBySlug(ctx, slug, lang)` method to `CategoryService` interface and implement in `internal/modules/categories/service/category_service.go` calling repo.GetBySlug; return 404 if not found or soft-deleted (FR-010)
- [X] T009 [US1] Modify `GetByID` handler method in `internal/modules/categories/handlers/category_handler.go` to detect identifier type: if uuid.Parse succeeds query by ID, else query by slug

**Checkpoint**: Users can look up categories by slug via `/api/v1/categories/:identifier`

---

## Phase 4: User Story 2 - Admin Creates Category with Auto-Generated Slug (Priority: P1)

**Goal**: When admin creates a category without providing a slug, the system auto-generates one from the English name

**Independent Test**: Create a category with name "Smart Phones" and no slug, verify system generates slug "smart-phones"

- [X] T010 [US2] Implement slug auto-generation logic in `Create` method of `internal/modules/categories/service/category_service.go`: if req.Slug is nil, call slug.Generate() with English translation name; if result is empty → return 400 error (FR-011); if collision detected via repo.SlugExists → append 4-char alphanumeric suffix using `crypto/rand` and retry (FR-008, per research.md); if provided slug already exists → return 409 conflict (FR-005)
- [X] T011 [US2] Set the generated/provided slug on the Category model before repo.Create in `internal/modules/categories/service/category_service.go`
- [X] T012 [US2] Include slug in `CategoryResponse` returned from Create in `internal/modules/categories/service/category_service.go` (buildResponse function)
- [X] T013 [US2] Parse `slug` form field in `parseCategoryCreateForm` helper in `internal/modules/categories/handlers/category_handler.go`

**Checkpoint**: Admin can create categories with auto-generated slugs; empty names are rejected with 400

---

## Phase 5: User Story 3 - Admin Creates Category with Custom Slug (Priority: P2)

**Goal**: Admin can optionally provide a custom slug when creating a category; duplicates are rejected

**Independent Test**: Create category with slug "phones", then attempt another with same slug and verify 409 Conflict

- [X] T014 [US3] Add slug validation in `Create` method of `internal/modules/categories/service/category_service.go`: if req.Slug provided, validate format (lowercase alphanumeric + hyphens, 1-255 chars) and check uniqueness via repo.SlugExists; return 409 on conflict
- [X] T015 [US3] Add custom slug validator function in `internal/pkg/slug/slug.go` (ValidateSlug) checking: lowercase alphanumeric + hyphens only, no leading/trailing hyphens, 1-255 chars (FR-007)

**Checkpoint**: Admin can provide custom slugs with uniqueness enforcement

---

## Phase 6: User Story 4 - Slug Immutability on Category Update (Priority: P2)

**Goal**: When admin updates a category, any slug value in the payload is ignored; original slug remains unchanged

**Independent Test**: Create category with slug "electronics", update with slug "gadgets" in payload, verify slug remains "electronics"

- [X] T016 [US4] Verify `UpdateCategoryRequest` in `internal/modules/categories/dto/category_dto.go` does NOT include a Slug field (immutability by exclusion)
- [X] T017 [US4] Verify `Update` method in `internal/modules/categories/service/category_service.go` does not modify the slug field on the Category model (existing code review)

**Checkpoint**: Slug immutability enforced; update payloads cannot change slugs

---

## Phase 7: User Story 5 - Look Up Category by UUID (Priority: P3)

**Goal**: The same `/api/v1/categories/:identifier` endpoint handles both UUID and slug lookups

**Independent Test**: Look up a category by its UUID through the same endpoint used for slug lookups

- [X] T018 [US5] Verify the identifier detection logic in handler (from T009) correctly handles UUID strings by testing with an existing category UUID

**Checkpoint**: Unified endpoint supports both UUID and slug identifiers

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Final cleanup and verification

- [X] T019 Add i18n translation keys for slug-related error messages to the i18n package: `category.slug_conflict` (409), `category.slug_invalid` (422), `category.slug_empty` (400 for FR-011)
- [X] T020 Run `make fmt && make lint` to ensure code quality
- [X] T021 Verify quickstart.md test scenarios pass manually

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-7)**: All depend on Foundational phase completion
  - US1 (P1) and US2 (P1) can run in parallel after Foundational
  - US3 (P2) depends on US2 (slug generation must exist)
  - US4 (P2) is independent after Foundational
  - US5 (P3) depends on US1 (same handler method)
- **Polish (Phase 8)**: Depends on all desired user stories being complete

### User Story Dependencies

- **US1 (P1)**: Depends on Foundational (Phase 2) - No story dependencies
- **US2 (P1)**: Depends on Foundational (Phase 2) - No story dependencies
- **US3 (P2)**: Depends on US2 (slug generation must exist first)
- **US4 (P2)**: Depends on Foundational (Phase 2) - Review only (immutability already in place)
- **US5 (P3)**: Depends on US1 (shares handler method)

### Parallel Opportunities

- T001 and T002 can run in parallel (different files)
- T004 and T005 can run in parallel (different DTOs, same file but non-conflicting additions)
- T006 and T007 can run in parallel (different methods in repository)
- US1 and US2 can be implemented in parallel after Foundational completes
- US3 and US4 can be implemented in parallel after their prerequisites

---

## Parallel Example: Foundational Phase

```bash
# After T003 completes, launch in parallel:
Task: "Add Slug to CreateCategoryRequest in dto/category_dto.go"
Task: "Add Slug to CategoryResponse in dto/category_dto.go"
Task: "Add SlugExists method in repository/category_repository.go"
```

## Parallel Example: User Stories 1 & 2

```bash
# After Foundational completes, launch in parallel:
Task: "Add GetBySlug to service (US1)"
Task: "Implement slug auto-generation in Create (US2)"
```

---

## Implementation Strategy

### MVP First (User Stories 1 + 2 Only)

1. Complete Phase 1: Setup (migration + slug package)
2. Complete Phase 2: Foundational (model, DTO, repository)
3. Complete Phase 3: US1 - Browse by slug
4. Complete Phase 4: US2 - Auto-generated slug creation
5. **STOP and VALIDATE**: Test slug lookup and auto-generation independently
6. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add US1 + US2 → Test independently → Deploy/Demo (MVP!)
3. Add US3 → Custom slug support → Deploy/Demo
4. Add US4 → Immutability verification → Deploy/Demo
5. Add US5 → UUID lookup verification → Deploy/Demo

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: US1 (slug lookup endpoint)
   - Developer B: US2 (auto-generated slug creation)
3. After US1+US2 complete:
   - Developer A: US5 (UUID lookup verification)
   - Developer B: US3 (custom slug) + US4 (immutability review)

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- US4 is primarily a review task - immutability is already enforced by exclusion from UpdateCategoryRequest DTO
