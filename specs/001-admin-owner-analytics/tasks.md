---
description: "Task list for Admin and Owner Analytics"
---

# Tasks: Admin and Owner Analytics

**Input**: Design documents from `/specs/001-admin-owner-analytics/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Create the analytics module directory structure in `internal/modules/analytics/` with `dto/`, `handlers/`, `repository/`, `service/`, and `models/`
- [x] T002 Create the feature documentation folder structure in `specs/001-admin-owner-analytics/contracts/` if needed for endpoint contracts
- [x] T003 Update route registration entry points to reserve analytics route mounting in `internal/modules/**/handlers/`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Define shared analytics DTOs and response envelope types in `internal/modules/analytics/dto/analytics_dto.go`
- [x] T005 Define analytics scope and period entities in `internal/modules/analytics/models/analytics_scope.go` and `internal/modules/analytics/models/analytics_period.go`
- [x] T006 Implement the analytics repository interface and query boundary in `internal/modules/analytics/repository/analytics_repository.go`
- [x] T007 Implement the analytics service interface and access-scope checks in `internal/modules/analytics/service/analytics_service.go`
- [x] T008 Wire analytics handlers into module registration and route mounting in `internal/modules/analytics/handlers/routes.go`
- [x] T009 Add contract documentation and Swagger-ready endpoint notes for the admin and store analytics endpoints in `specs/001-admin-owner-analytics/contracts/admin-analytics.md` and `specs/001-admin-owner-analytics/contracts/store-analytics.md`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Admin views platform analytics (Priority: P1) 🎯 MVP

**Goal**: Deliver the platform-wide admin analytics view across all stores.

**Independent Test**: An admin can request analytics without a store identifier and receive platform-wide summary and chart data for the selected date range.

### Implementation for User Story 1

- [x] T010 [P] [US1] Add platform analytics response DTOs in `internal/modules/analytics/dto/admin_analytics_dto.go`
- [x] T011 [P] [US1] Implement platform-wide aggregate query methods in `internal/modules/analytics/repository/admin_analytics_repository.go`
- [x] T012 [US1] Implement admin analytics service logic for scope resolution and query orchestration in `internal/modules/analytics/service/admin_analytics_service.go`
- [x] T013 [US1] Implement the admin analytics handler and route in `internal/modules/analytics/handlers/admin_analytics_handler.go`
- [x] T014 [US1] Register the admin analytics endpoint under `/api/v1/admin/analytics` in `internal/modules/analytics/handlers/routes.go`
- [x] T015 [US1] Update admin analytics contract examples, response notes, and Swagger documentation details in `specs/001-admin-owner-analytics/contracts/admin-analytics.md` and `internal/modules/analytics/handlers/admin_analytics_handler.go`

**Checkpoint**: User Story 1 should be fully functional and independently demonstrable.

---

## Phase 4: User Story 2 - Store owner views store analytics by store id (Priority: P2)

**Goal**: Deliver store-scoped analytics for the authenticated owner's store.

**Independent Test**: A store owner can request analytics for their own store and receive only that store's data.

### Implementation for User Story 2

- [x] T016 [P] [US2] Add store analytics response DTOs in `internal/modules/analytics/dto/store_analytics_dto.go`
- [x] T017 [P] [US2] Implement store-scoped query methods in `internal/modules/analytics/repository/store_analytics_repository.go`
- [x] T018 [US2] Implement ownership validation and store lookup in `internal/modules/analytics/service/store_owner_analytics_service.go`
- [x] T019 [US2] Implement the store owner analytics handler and route in `internal/modules/analytics/handlers/store_owner_analytics_handler.go`
- [x] T020 [US2] Register the owner analytics endpoint under `/api/v1/stores/{store_id}/analytics` in `internal/modules/analytics/handlers/routes.go`
- [x] T021 [US2] Update the store analytics contract for owner scope and Swagger documentation details in `specs/001-admin-owner-analytics/contracts/store-analytics.md` and `internal/modules/analytics/handlers/store_owner_analytics_handler.go`

**Checkpoint**: User Story 1 and User Story 2 should both work independently.

---

## Phase 5: User Story 3 - Admin uses store-scoped analytics for any store (Priority: P3)

**Goal**: Allow admins to reuse the store-scoped analytics endpoint for any store identifier.

**Independent Test**: An admin can request store-scoped analytics for different store ids and receive the matching store data or a not-found response for invalid ids.

### Implementation for User Story 3

- [x] T022 [P] [US3] Extend store-scoped request handling to accept admin access in `internal/modules/analytics/service/store_owner_analytics_service.go`
- [x] T023 [US3] Adjust authorization checks for admin access to store analytics in `internal/modules/analytics/handlers/store_owner_analytics_handler.go`
- [x] T024 [US3] Add admin-facing route documentation notes and Swagger documentation details for store-scoped analytics in `specs/001-admin-owner-analytics/contracts/store-analytics.md` and `internal/modules/analytics/handlers/store_owner_analytics_handler.go`

**Checkpoint**: All user stories should now be independently functional.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T025 [P] Normalize analytics response metadata and error handling across `internal/modules/analytics/handlers/`
- [x] T026 [P] Review and tighten aggregate query performance in `internal/modules/analytics/repository/`
- [x] T027 Validate quickstart guidance against the final implementation in `specs/001-admin-owner-analytics/quickstart.md`
- [x] T028 Update any feature notes or module references in `AGENTS.md` if analytics adds new recurring guidance

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in priority order (P1 → P2 → P3)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Reuses the shared analytics module but stays independently testable
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - Extends the store-scoped access path for admins

### Within Each User Story

- Models and DTOs before repositories and services
- Services before handlers and route wiring
- Contract docs updated alongside endpoint changes
- Story complete before moving to next priority

### Parallel Opportunities

- Tasks marked [P] in Setup can run in parallel
- Shared DTO/model/repository scaffolding in Phase 2 can run in parallel where files differ
- US1 DTO and repository tasks can run in parallel
- US2 DTO and repository tasks can run in parallel
- Polish tasks marked [P] can run in parallel

---

## Parallel Example: User Story 1

```text
Task: "Add platform analytics response DTOs in `internal/modules/analytics/dto/admin_analytics_dto.go`"
Task: "Implement platform-wide aggregate query methods in `internal/modules/analytics/repository/admin_analytics_repository.go`"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: User Story 1
4. Validate platform-wide analytics independently
5. Stop and demo the admin analytics MVP

### Incremental Delivery

1. Complete Setup + Foundational
2. Deliver User Story 1 as the MVP
3. Deliver User Story 2 for owner-specific analytics
4. Deliver User Story 3 for admin reuse of store-scoped analytics
5. Finish with shared polish and performance review

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundation is done:
   - Developer A: User Story 1
   - Developer B: User Story 2
   - Developer C: User Story 3
3. Merge and validate each story independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Avoid vague tasks and cross-story file conflicts
