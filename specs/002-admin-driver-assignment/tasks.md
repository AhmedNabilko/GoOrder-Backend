# Tasks: Admin Driver Assignment

**Input**: Design documents from `/specs/002-admin-driver-assignment/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/api.md

**Tests**: Tests are included natively below collocated with their logic according to the project testing standards.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [X] T001 Create structural folders for driver assignment `internal/modules/driver/models` and `internal/modules/admin/dto`
- [X] T002 [P] Configure i18n translation keys for driver update, status change, and profile fetch in the existing localization files/redis dictionaries.

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 Generate goose migration file `migrations/20260315000000_create_driver_profiles.sql` defining the schema from `data-model.md`.
- [X] T004 Create `DriverProfile` model mapped to DB constraints in `internal/modules/driver/models/driver_profile.go`.
- [X] T005 Create base interfaces/repository for `DriverProfile` in `internal/modules/driver/repository/driver_repository.go`.

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

## Phase 3: User Story 1 - Admin Configures Driver Settings (Priority: P1) 🎯 MVP

**Goal**: Admins assign driver to a city, set limits, set commission, and vehicle details.

**Independent Test**: Can be fully tested by an admin setting a driver's city and max concurrent orders, and verifying the driver profile reflects these changes.

### Implementation for User Story 1

- [X] T006 [P] [US1] Create validation DTOs in `internal/modules/admin/dto/driver_config.go` matching API contracts.
- [X] T007 [P] [US1] Add `UpdateDriverProfile` method logic to `internal/modules/driver/service/driver_service.go` tracking edge case restrictions.
- [X] T008 [P] [US1] Write test file `internal/modules/driver/service/driver_service_test.go` covering profile update configurations.
- [X] T009 [US1] Implement REST Handler in `internal/modules/admin/handlers/driver_handler.go` with RBAC Admin middleware.
- [X] T010 [US1] Register `PUT /api/v1/admin/drivers/:driverId/profile` route in admin router.

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

## Phase 4: User Story 2 - Driver Toggles Availability Status (Priority: P2)

**Goal**: Drivers can toggle their status online/offline.

**Independent Test**: Can be tested by a driver logging in, toggling their status to "online", and verifying the system marks them as available.

### Implementation for User Story 2

- [X] T011 [P] [US2] Create status validation DTOs (`Online`/`Offline` enums) in `internal/modules/driver/dto/status.go`.
- [X] T012 [P] [US2] Add `UpdateStatus` toggle method logic to `internal/modules/driver/service/driver_service.go`.
- [X] T013 [P] [US2] Extend test file `internal/modules/driver/service/driver_service_test.go` checking status update edge cases.
- [X] T014 [US2] Implement REST Handler in `internal/modules/driver/handlers/status_handler.go` with RBAC Driver middleware.
- [X] T015 [US2] Register `PATCH /api/v1/driver/status` route in driver router.

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

## Phase 5: User Story 3 - Admin Configures Platform Commission Profile Extension (Priority: P3)

**Goal**: Extend existing user profile endpoints to fetch the driver profile eagerly.

**Independent Test**: Profile endpoint GET returns `driver_profile` block when authenticated user is driver.

### Implementation for User Story 3

- [X] T016 [P] [US3] Identify and add `DriverProfile` pointer alias payload into `internal/modules/user/dto/profile.go`.
- [X] T017 [US3] Update profile fetch method inside `internal/modules/user/repository/user_repository.go` to safely `Preload("DriverProfile")` if user has `driver` role.
- [X] T018 [US3] Create or update `internal/modules/user/handlers/profile_handler.go` to return the modified dto model correctly mapped via `responses.OK`.
- [X] T019 [US3] Write testing cases in `internal/modules/user/handlers/profile_handler_test.go` to assert nested `driver_profile` is strictly presented.

**Checkpoint**: All user stories should now be independently functional

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [X] T020 Run quickstart.md validation locally to verify endpoint payload contracts physically match docs.
- [X] T021 Code cleanup and formatting compliance check `make fmt && make lint` across updated modules.

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed sequentially in priority order (P1 → P2 → P3) or sequentially separated by team capacities.
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories.
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - Highly parallel to US1 but operates on similar service files (git merge tracking).
- **User Story 3 (P3)**: Can start after Foundational (Phase 2). Wait for foundational entity creations.

### Within Each User Story

- DTOs and Structs first.
- Services and Tests next.
- Handlers and routing last.

### Parallel Opportunities

- All Foundational schema definitions and model definitions run in parallel to standard API definition structures.
- Tests should execute closely with their dependent services.
