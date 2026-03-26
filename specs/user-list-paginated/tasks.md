# Tasks: List Users (Paginated & Searchable)

**Input**: Design documents from `/specs/user-list-paginated/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: Not explicitly requested in feature specification - tests are OPTIONAL

**Organization**: Tasks are grouped by implementation layer since this is a single-feature endpoint. No separate user stories with different priorities.

---

## Phase 1: DTOs (Data Transfer Objects)

**Purpose**: Define request and response structures

- [X] T001 [P] Add UserListQueryRequest struct to internal/modules/user/dto/user_dto.go
- [X] T002 [P] Add PaginatedUserResponse and PaginationMeta structs to internal/modules/user/dto/user_dto.go

---

## Phase 2: Repository Layer

**Purpose**: Database query implementation with dynamic filtering

- [X] T003 Add FindAll method to internal/modules/user/repository/user_repository.go

---

## Phase 3: Service Layer

**Purpose**: Business logic and DTO mapping

- [X] T004 Add ListUsers method to internal/modules/user/service/user_service.go

---

## Phase 4: Handler Layer

**Purpose**: HTTP request handling and validation

- [X] T005 Add ListUsers handler to internal/modules/user/handlers/user_handler.go

---

## Phase 5: Route Registration

**Purpose**: Wire up endpoint with authentication

- [X] T006 Add GET /api/v1/users route with middleware.RequireAdmin() in internal/modules/user/routes.go

---

## Phase 6: i18n (Internationalization)

**Purpose**: Add localization keys

- [X] T007 [P] Add users.fetched key to internal/modules/i18n/locales/en.json
- [X] T008 [P] Add users.fetched key to internal/modules/i18n/locales/ar.json

---

## Phase 7: Verification

**Purpose**: Verify implementation works correctly

- [X] T009 Run go build to ensure code compiles
- [X] T010 Run go fmt and go vet for code quality
- [ ] T011 Run swag init to regenerate Swagger docs (manual - swag not installed)

---

## Phase 8: Polish

- [X] T012 [P] Verify database indexes exist on first_name and last_name
- [ ] T013 Run quickstart.md test scenarios

---

## Dependencies & Execution Order

### Phase Dependencies

- **DTOs (Phase 1)**: No dependencies - start immediately
- **Repository (Phase 2)**: Depends on DTOs completion
- **Service (Phase 3)**: Depends on Repository completion
- **Handler (Phase 4)**: Depends on Service completion
- **Route (Phase 5)**: Depends on Handler completion
- **i18n (Phase 6)**: Can run in parallel with Route
- **Verification (Phase 7)**: Depends on all implementation phases
- **Polish (Phase 8)**: Final step after all implementation

### Within Each Phase

- Tasks marked [P] can run in parallel (different files, no dependencies)
- Complete phase before moving to next

### Parallel Opportunities

- T001 and T002 (DTOs) can run in parallel
- T007 and T008 (i18n) can run in parallel
- T009, T010, T011 can run in parallel

---

## Implementation Strategy

### Single Feature Delivery

1. Complete Phase 1: DTOs
2. Complete Phase 2: Repository
3. Complete Phase 3: Service
4. Complete Phase 4: Handler
5. Complete Phase 5: Route
6. Complete Phase 6: i18n
7. **STOP and VALIDATE**: Run verification phase
8. Complete Phase 8: Polish

### Quick Validation

After Phase 5 (Route Registration), the endpoint should be functional:
```bash
# Test with admin token
curl -X GET "http://localhost:8080/api/v1/users?page=1&limit=20" \
  -H "Authorization: Bearer ADMIN_TOKEN"
```

---

## Notes

- [P] tasks = different files, no dependencies on each other
- All tasks follow the checklist format: checkbox, ID, [P] marker, description, file path
- This is a single-feature endpoint - no user story phases needed
- Implementation follows the layered architecture: handlers → service → repository
