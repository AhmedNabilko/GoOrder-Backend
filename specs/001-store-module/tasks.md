# Tasks: Store Module

**Branch**: `001-store-module`  
**Input**: Design documents from `/specs/001-store-module/`  
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

**Tests**: Not explicitly requested in specification - focusing on implementation tasks only.

## Format: `- [ ] [ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Project Infrastructure)

**Purpose**: Database migrations and foundational data structures

**⚠️ CRITICAL**: These tasks create the database schema. Must complete before ANY user story implementation.

- [ ] T001 Create migration file `migrations/20260318000001_create_store_categories_table.up.sql` with store_categories table schema per data-model.md
- [ ] T002 Create migration file `migrations/20260318000001_create_store_categories_table.down.sql` with DROP TABLE statement
- [ ] T003 Create migration file `migrations/20260318000002_create_stores_table.up.sql` with store_status ENUM type and stores table schema per data-model.md
- [ ] T004 Create migration file `migrations/20260318000002_create_stores_table.down.sql` with DROP TABLE and DROP TYPE statements
- [ ] T005 Create migration file `migrations/20260318000003_seed_store_categories.up.sql` with INSERT statements for 8 default categories (restaurant, fast-food, cafe, grocery, pharmacy, bakery, desserts, flowers)
- [ ] T006 Create migration file `migrations/20260318000003_seed_store_categories.down.sql` with DELETE statements for seeded categories
- [ ] T007 Run goose migrations to apply all store module migrations to local database

**Checkpoint**: Database schema ready - model implementation can begin

---

## Phase 2: Foundational (Core Models & Utilities)

**Purpose**: Core models, repositories, and utilities that ALL user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

### Models (Parallel)

- [ ] T008 [P] Create StoreStatus type and constants in `internal/modules/store/models/store.go` (pending, approved, rejected, suspended)
- [ ] T009 [P] Create Store model struct in `internal/modules/store/models/store.go` embedding BaseModel with all fields per data-model.md
- [ ] T010 [P] Create StoreCategory model in `internal/modules/store/models/store_category.go` with slug, name_en, name_ar, icon_url, sort_order, is_active
- [ ] T011 [P] Create StoreTranslation model in `internal/modules/store/models/store_translation.go` with store_id, field, lang, value per EAV pattern

### DTOs (Parallel)

- [ ] T012 [P] Create CreateStoreRequest DTO in `internal/modules/store/dto/create_store_request.go` with validation tags per contracts/02-store-owner-endpoints.md
- [ ] T013 [P] Create UpdateStoreRequest DTO in `internal/modules/store/dto/update_store_request.go` with optional fields and validation tags
- [ ] T014 [P] Create StoreSearchRequest DTO in `internal/modules/store/dto/store_search_request.go` with query, filters, pagination per contracts/01-public-endpoints.md
- [ ] T015 [P] Create StoreResponse DTO in `internal/modules/store/dto/store_response.go` for public store data with localized name/description
- [ ] T016 [P] Create StoreSearchResponse DTO in `internal/modules/store/dto/store_search_response.go` with stores array and pagination metadata
- [ ] T017 [P] Create CategoryResponse DTO in `internal/modules/store/dto/category_response.go` with id, slug, name (localized)

### Repository Layer (Sequential - models must exist first)

- [ ] T018 Create CategoryRepository interface in `internal/modules/store/repository/category_repository.go` with GetByID, List, GetBySlug methods
- [ ] T019 Implement GORMCategoryRepository in `internal/modules/store/repository/category_repository.go` with GORM queries for active categories sorted by sort_order
- [ ] T020 Create StoreRepository interface in `internal/modules/store/repository/store_repository.go` with Create, GetByID, GetByOwnerID, Update, Delete, Search methods
- [ ] T021 Implement Create method in `internal/modules/store/repository/store_repository.go` using GORM transaction to insert Store and StoreTranslation rows
- [ ] T022 Implement GetByID method with Preload("Translations") and Preload("Category") in `internal/modules/store/repository/store_repository.go`
- [ ] T023 Implement Update method using GORM Save in `internal/modules/store/repository/store_repository.go`
- [ ] T024 Implement UpsertTranslations method using GORM clause.OnConflict for (store_id, field, lang) in `internal/modules/store/repository/store_repository.go`
- [ ] T025 Implement SearchByText method filtering store_translations by lang and field with LIKE query in `internal/modules/store/repository/store_repository.go`
- [ ] T026 Implement SearchStores method with filters (category, city, status, is_open, rating) and pagination in `internal/modules/store/repository/store_repository.go`

### Service Utilities (Parallel)

- [ ] T027 [P] Create CalculateDistance function implementing Haversine formula in `internal/modules/store/service/distance_calculator.go` per research.md
- [ ] T028 [P] Create ValidateOperatingHours function validating day names and time format (HH:MM) in `internal/modules/store/service/validators.go`
- [ ] T029 [P] Create AWS S3 client initialization in `internal/modules/store/service/image_service.go` with explicit 10-second timeout per constitution

### Error Constants

- [ ] T030 Define store-specific errors in `internal/modules/store/errors.go`: ErrStoreAlreadyExists, ErrStoreNotFound, ErrStoreNotApproved, ErrInvalidCoordinates, ErrUnauthorizedStoreAccess

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Store Owner Registration (Priority: P1) 🎯 MVP

**Goal**: Enable store owners to register their business with bilingual information, creating stores with "pending" status awaiting admin approval

**Independent Test**: Store owner user can POST to `/api/v1/stores` with valid bilingual data (name_en, name_ar, description_en, description_ar, coordinates, category), receive 201 response, and verify store exists in database with status="pending"

### Service Layer for US1

- [ ] T031 [US1] Create StoreService struct in `internal/modules/store/service/store_service.go` with repository dependencies
- [ ] T032 [US1] Implement CreateStore method in `internal/modules/store/service/store_service.go` validating owner role, checking duplicate store, setting status to pending, creating 4 translation rows (name_en, name_ar, desc_en, desc_ar)
- [ ] T033 [US1] Implement GetMyStore method in `internal/modules/store/service/store_service.go` fetching store by owner_id and enriching with translations for requested language
- [ ] T034 [US1] Add validateCoordinates helper checking latitude (-90 to 90) and longitude (-180 to 180) ranges in `internal/modules/store/service/store_service.go`
- [ ] T035 [US1] Add toStoreResponse helper converting Store model + translations to StoreResponse DTO with localized name/description in `internal/modules/store/service/store_service.go`

### Handler Layer for US1

- [ ] T036 [US1] Create StoreOwnerHandler struct in `internal/modules/store/handlers/store_owner_handler.go` with service dependency
- [ ] T037 [US1] Implement CreateStore handler with JWT auth, role check, request validation, service call, 201 response in `internal/modules/store/handlers/store_owner_handler.go`
- [ ] T038 [US1] Implement GetMyStore handler extracting owner_id from JWT context in `internal/modules/store/handlers/store_owner_handler.go`
- [ ] T039 [US1] Add Swagger annotations for POST /api/v1/stores and GET /api/v1/stores/me in `internal/modules/store/handlers/store_owner_handler.go`

### Route Registration for US1

- [ ] T040 [US1] Register POST /api/v1/stores route with JWT middleware and RequireStoreOwner middleware in `cmd/api/main.go` setupRoutes function
- [ ] T041 [US1] Register GET /api/v1/stores/me route with JWT middleware and RequireStoreOwner middleware in `cmd/api/main.go` setupRoutes function

**Checkpoint**: User Story 1 complete - store owners can register businesses and view their pending store

---

## Phase 4: User Story 2 - Store Profile Management (Priority: P1)

**Goal**: Enable store owners to update their store information including bilingual content, delivery settings, and operating hours

**Independent Test**: Store owner can PUT to `/api/v1/stores/:id` with updated fields (phone, delivery_fee, operating_hours), receive 200 response, and verify changes persist in database and display correctly in both languages

### Service Layer for US2

- [ ] T042 [US2] Implement UpdateStore method in `internal/modules/store/service/store_service.go` validating owner authorization, updating scalar fields, upserting translations if provided
- [ ] T043 [US2] Add checkOwnerAuthorization helper verifying owner_id matches authenticated user in `internal/modules/store/service/store_service.go`
- [ ] T044 [US2] Implement DeleteStore method with soft delete (setting deleted_at) in `internal/modules/store/service/store_service.go`

### Handler Layer for US2

- [ ] T045 [US2] Implement UpdateStore handler (PUT /api/v1/stores/:id) with owner authorization check in `internal/modules/store/handlers/store_owner_handler.go`
- [ ] T046 [US2] Implement DeleteStore handler (DELETE /api/v1/stores/:id) with owner authorization check in `internal/modules/store/handlers/store_owner_handler.go`
- [ ] T047 [US2] Add Swagger annotations for PUT /api/v1/stores/:id and DELETE /api/v1/stores/:id in `internal/modules/store/handlers/store_owner_handler.go`

### Route Registration for US2

- [ ] T048 [US2] Register PUT /api/v1/stores/:id route with JWT and RequireStoreOwner middleware in `cmd/api/main.go`
- [ ] T049 [US2] Register DELETE /api/v1/stores/:id route with JWT and RequireStoreOwner middleware in `cmd/api/main.go`

**Checkpoint**: User Story 2 complete - store owners can update and delete their stores

---

## Phase 5: User Story 3 - Store Discovery & Search (Priority: P1)

**Goal**: Enable customers to find stores using text search, category filter, location proximity, and other criteria with results in their preferred language

**Independent Test**: Customer can GET /api/v1/stores with query parameters (query=pizza, city=Cairo, lat/lng/radius, category, open_only, lang=ar) and receive paginated results with stores matching filters, sorted correctly, displaying Arabic translations

### Service Layer for US3

- [ ] T050 [US3] Implement SearchStores method in `internal/modules/store/service/store_service.go` orchestrating text search, filters, distance calculation, sorting, pagination
- [ ] T051 [US3] Add applyTextSearch helper calling repository SearchByText and filtering store IDs in `internal/modules/store/service/store_service.go`
- [ ] T052 [US3] Add applyLocationFilter helper calculating bounding box from lat/lng/radius per research.md in `internal/modules/store/service/store_service.go`
- [ ] T053 [US3] Add calculateDistances helper iterating stores and calling CalculateDistance (Haversine) in `internal/modules/store/service/store_service.go`
- [ ] T054 [US3] Add applySorting helper sorting by distance/rating/name based on sort parameter in `internal/modules/store/service/store_service.go`
- [ ] T055 [US3] Add enrichWithTranslations helper converting stores to DTOs with localized content per language in `internal/modules/store/service/store_service.go`
- [ ] T056 [US3] Implement GetStoreByID method fetching approved store with translations and category in `internal/modules/store/service/store_service.go`
- [ ] T057 [US3] Implement ListCategories method in `internal/modules/store/service/store_service.go` fetching active categories sorted by sort_order

### Handler Layer for US3

- [ ] T058 [US3] Create StoreHandler struct in `internal/modules/store/handlers/store_handler.go` with service dependency
- [ ] T059 [US3] Implement SearchStores handler (GET /api/v1/stores) parsing query params, extracting language from Accept-Language header or lang param in `internal/modules/store/handlers/store_handler.go`
- [ ] T060 [US3] Implement GetStoreByID handler (GET /api/v1/stores/:id) returning approved stores only in `internal/modules/store/handlers/store_handler.go`
- [ ] T061 [US3] Implement ListCategories handler (GET /api/v1/stores/categories) with localized category names in `internal/modules/store/handlers/store_handler.go`
- [ ] T062 [US3] Add Swagger annotations for GET /api/v1/stores, GET /api/v1/stores/:id, GET /api/v1/stores/categories in `internal/modules/store/handlers/store_handler.go`

### Route Registration for US3

- [ ] T063 [US3] Register GET /api/v1/stores route (public, no auth) in `cmd/api/main.go`
- [ ] T064 [US3] Register GET /api/v1/stores/categories route (public, no auth) in `cmd/api/main.go`
- [ ] T065 [US3] Register GET /api/v1/stores/:id route (public, no auth) in `cmd/api/main.go`

**Checkpoint**: User Story 3 complete - customers can search and discover stores with multilingual support

---

## Phase 6: User Story 6 - Multilingual Store Content (Priority: P1)

**Goal**: Ensure all store information displays correctly in English and Arabic based on customer language preference

**Independent Test**: Create store with English and Arabic content, then fetch as customer with Accept-Language: ar header and verify Arabic name/description returned, repeat with Accept-Language: en and verify English content

**Note**: This user story is implemented through foundational infrastructure (StoreTranslation model, translation enrichment in service layer) already completed in previous phases. No additional tasks required - validation only.

### Validation for US6

- [ ] T066 [US6] Verify translation enrichment logic in StoreService.toStoreResponse correctly selects translations based on lang parameter
- [ ] T067 [US6] Verify language extraction from Accept-Language header or lang query param in all public handlers
- [ ] T068 [US6] Verify category name localization in ListCategories using name_en or name_ar based on language preference

**Checkpoint**: User Story 6 complete - bilingual content working across all endpoints

---

## Phase 7: User Story 4 - Store Status Management (Priority: P2)

**Goal**: Enable admins to approve/reject/suspend stores and enable store owners to toggle their approved stores between open and closed states

**Independent Test**: Admin can PATCH /api/v1/admin/stores/:id/approve to change pending store to approved, then store owner can PATCH /api/v1/stores/:id/toggle-open to set is_open=true

### Service Layer for US4

- [ ] T069 [US4] Implement ApproveStore method in `internal/modules/store/service/store_service.go` validating status=pending, setting status=approved
- [ ] T070 [US4] Implement RejectStore method with rejection_reason parameter in `internal/modules/store/service/store_service.go` validating status=pending, setting status=rejected
- [ ] T071 [US4] Implement SuspendStore method with suspension_reason parameter in `internal/modules/store/service/store_service.go` validating status=approved, setting status=suspended
- [ ] T072 [US4] Implement RestoreStore method in `internal/modules/store/service/store_service.go` validating status=suspended, setting status=approved, clearing rejection_reason
- [ ] T073 [US4] Implement ToggleStoreOpen method in `internal/modules/store/service/store_service.go` validating status=approved, owner authorization, updating is_open flag
- [ ] T074 [US4] Implement ToggleFeatured method in `internal/modules/store/service/store_service.go` updating is_featured flag (admin only)

### Handler Layer for US4 (Admin)

- [ ] T075 [US4] Create StoreAdminHandler struct in `internal/modules/store/handlers/store_admin_handler.go` with service dependency
- [ ] T076 [US4] Implement ApproveStore handler (PATCH /api/v1/admin/stores/:id/approve) in `internal/modules/store/handlers/store_admin_handler.go`
- [ ] T077 [US4] Implement RejectStore handler (PATCH /api/v1/admin/stores/:id/reject) with rejection_reason validation in `internal/modules/store/handlers/store_admin_handler.go`
- [ ] T078 [US4] Implement SuspendStore handler (PATCH /api/v1/admin/stores/:id/suspend) with suspension_reason in `internal/modules/store/handlers/store_admin_handler.go`
- [ ] T079 [US4] Implement RestoreStore handler (PATCH /api/v1/admin/stores/:id/restore) in `internal/modules/store/handlers/store_admin_handler.go`
- [ ] T080 [US4] Implement ToggleFeatured handler (PATCH /api/v1/admin/stores/:id/featured) in `internal/modules/store/handlers/store_admin_handler.go`
- [ ] T081 [US4] Implement ListStores admin handler (GET /api/v1/admin/stores) with status filter, search, pagination in `internal/modules/store/handlers/store_admin_handler.go`
- [ ] T082 [US4] Implement GetStoreDetails admin handler (GET /api/v1/admin/stores/:id) including owner info and all statuses in `internal/modules/store/handlers/store_admin_handler.go`
- [ ] T083 [US4] Add Swagger annotations for all admin endpoints in `internal/modules/store/handlers/store_admin_handler.go`

### Handler Layer for US4 (Store Owner)

- [ ] T084 [US4] Implement ToggleOpen handler (PATCH /api/v1/stores/:id/toggle-open) with owner authorization in `internal/modules/store/handlers/store_owner_handler.go`
- [ ] T085 [US4] Add Swagger annotation for PATCH /api/v1/stores/:id/toggle-open in `internal/modules/store/handlers/store_owner_handler.go`

### Route Registration for US4

- [ ] T086 [US4] Register admin routes under /api/v1/admin/stores with JWT and RequireAdmin middleware in `cmd/api/main.go`
- [ ] T087 [US4] Register PATCH /api/v1/stores/:id/toggle-open with JWT and RequireStoreOwner middleware in `cmd/api/main.go`

**Checkpoint**: User Story 4 complete - admins can manage store status, owners can toggle open/closed

---

## Phase 8: User Story 5 - Store Image Management (Priority: P2)

**Goal**: Enable store owners to upload logo and cover images with validation (JPEG/PNG, max 5MB), storing in AWS S3 and deleting old images when replaced

**Independent Test**: Store owner can POST to /api/v1/stores/:id/logo with multipart file upload, receive 200 with S3 URL, verify image accessible and logo_url updated in database

### Service Layer for US5

- [ ] T088 [US5] Create ImageService struct in `internal/modules/store/service/image_service.go` with S3 client initialized per research.md
- [ ] T089 [US5] Implement ValidateImage function checking file size (<=5MB), MIME type (image/jpeg or image/png), actual format with image.DecodeConfig in `internal/modules/store/service/image_service.go`
- [ ] T090 [US5] Implement UploadLogo method uploading to S3 path stores/{store_id}/logo.jpg with 10-second timeout in `internal/modules/store/service/image_service.go`
- [ ] T091 [US5] Implement UploadCover method uploading to S3 path stores/{store_id}/cover.jpg in `internal/modules/store/service/image_service.go`
- [ ] T092 [US5] Implement DeleteImage method removing object from S3 bucket in `internal/modules/store/service/image_service.go`
- [ ] T093 [US5] Add UploadStoreLogo method in `internal/modules/store/service/store_service.go` orchestrating validation, old image deletion, S3 upload, database update
- [ ] T094 [US5] Add UploadStoreCover method in `internal/modules/store/service/store_service.go` with same orchestration

### Handler Layer for US5

- [ ] T095 [US5] Implement UploadLogo handler (POST /api/v1/stores/:id/logo) parsing multipart/form-data in `internal/modules/store/handlers/store_owner_handler.go`
- [ ] T096 [US5] Implement UploadCover handler (POST /api/v1/stores/:id/cover) parsing multipart/form-data in `internal/modules/store/handlers/store_owner_handler.go`
- [ ] T097 [US5] Add Swagger annotations for POST /api/v1/stores/:id/logo and POST /api/v1/stores/:id/cover in `internal/modules/store/handlers/store_owner_handler.go`

### Route Registration for US5

- [ ] T098 [US5] Register POST /api/v1/stores/:id/logo route with JWT and RequireStoreOwner middleware in `cmd/api/main.go`
- [ ] T099 [US5] Register POST /api/v1/stores/:id/cover route with JWT and RequireStoreOwner middleware in `cmd/api/main.go`

**Checkpoint**: User Story 5 complete - store owners can upload and manage logo/cover images

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Final improvements, documentation, and validation

- [ ] T100 [P] Regenerate Swagger documentation with `~/go/bin/swag init -g cmd/api/main.go --output docs`
- [ ] T101 [P] Add zerolog logging for store creation (INFO level) in StoreService.CreateStore
- [ ] T102 [P] Add zerolog logging for status changes (INFO level) in StoreService approval/rejection/suspension methods
- [ ] T103 [P] Add zerolog logging for S3 upload failures (ERROR level) in ImageService
- [ ] T104 [P] Verify all errors wrapped in AppError throughout service layer
- [ ] T105 [P] Verify all handlers return standard Response envelope using responses.OK, responses.Error
- [ ] T106 Run complete quickstart.md validation following all test scenarios
- [ ] T107 Test edge case: duplicate store creation (verify 409 Conflict response)
- [ ] T108 Test edge case: invalid coordinates (latitude=95, verify 400 Bad Request)
- [ ] T109 Test edge case: toggle open on pending store (verify 400 with appropriate error message)
- [ ] T110 Test edge case: unauthorized store update (owner A tries to update owner B's store, verify 403 Forbidden)
- [ ] T111 Test edge case: image upload exceeding 5MB (verify 400 with size limit error)
- [ ] T112 Test edge case: MIME spoofing (PNG with .jpg extension, verify actual format validation)
- [ ] T113 [P] Code review: Verify no cross-module imports (only internal/common allowed)
- [ ] T114 [P] Code review: Verify layered structure (handlers → service → repository → models)
- [ ] T115 [P] Run `make fmt` to format all Go code
- [ ] T116 [P] Run `make lint` and fix any golangci-lint warnings
- [ ] T117 Run `make test` to execute all tests (if any written)
- [ ] T118 Run `make build` to verify clean compilation

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: No dependencies - can start immediately
- **Phase 2 (Foundational)**: Depends on Phase 1 (migrations applied) - BLOCKS all user stories
- **Phase 3-8 (User Stories)**: All depend on Phase 2 completion
  - US1 (Phase 3): Can start immediately after Phase 2
  - US2 (Phase 4): Can start after Phase 2, may run parallel with US1
  - US3 (Phase 5): Can start after Phase 2, may run parallel with US1/US2
  - US6 (Phase 6): Validation only, depends on US1/US3 completion
  - US4 (Phase 7): Can start after Phase 2, independent of other stories
  - US5 (Phase 8): Can start after Phase 2, independent of other stories
- **Phase 9 (Polish)**: Depends on all desired user stories being complete

### User Story Dependencies

**Priority 1 (MVP Core)**:
- **US1 (Store Registration)**: Independent - only depends on Phase 2
- **US2 (Profile Management)**: Independent - only depends on Phase 2, extends US1
- **US3 (Discovery/Search)**: Independent - only depends on Phase 2
- **US6 (Multilingual)**: Infrastructure implemented in Phase 2, validation in US1/US3

**Priority 2 (Enhanced Features)**:
- **US4 (Status Management)**: Independent - only depends on Phase 2
- **US5 (Image Management)**: Independent - only depends on Phase 2

### Recommended Execution Order

**MVP First (P1 Stories Only)**:
1. Phase 1: Setup (migrations)
2. Phase 2: Foundational (models, repos, utils)
3. Phase 3: US1 (registration) → STOP & TEST
4. Phase 4: US2 (profile mgmt) → STOP & TEST
5. Phase 5: US3 (search/discovery) → STOP & TEST
6. Phase 6: US6 (multilingual validation)
7. Phase 9: Polish & validate

**Full Feature (All Stories)**:
Continue from MVP with:
8. Phase 7: US4 (status management) → STOP & TEST
9. Phase 8: US5 (image upload) → STOP & TEST
10. Phase 9: Polish & final validation

### Parallel Opportunities

**Within Phase 1 (Setup)**: All migration files can be created in parallel (T001-T006)

**Within Phase 2 (Foundational)**:
- Models (T008-T011) can run in parallel
- DTOs (T012-T017) can run in parallel after models
- Service utilities (T027-T029) can run in parallel

**Across User Stories** (after Phase 2 completes):
- Phase 3 (US1) + Phase 5 (US3) + Phase 7 (US4) can run in parallel (different files)
- Phase 4 (US2) can run parallel with Phase 8 (US5)

**Within Phase 9 (Polish)**:
- Logging tasks (T101-T103) can run in parallel
- Code review tasks (T113-T114) can run in parallel
- Formatting/linting/build (T115-T118) can run in parallel

---

## Parallel Example: Foundational Phase

```bash
# Launch all model creation together:
Task T008: "Create StoreStatus type in internal/modules/store/models/store.go"
Task T009: "Create Store model in internal/modules/store/models/store.go"
Task T010: "Create StoreCategory model in internal/modules/store/models/store_category.go"
Task T011: "Create StoreTranslation model in internal/modules/store/models/store_translation.go"

# Then launch all DTO creation together:
Task T012: "Create CreateStoreRequest DTO in internal/modules/store/dto/create_store_request.go"
Task T013: "Create UpdateStoreRequest DTO in internal/modules/store/dto/update_store_request.go"
Task T014: "Create StoreSearchRequest DTO in internal/modules/store/dto/store_search_request.go"
Task T015: "Create StoreResponse DTO in internal/modules/store/dto/store_response.go"
Task T016: "Create StoreSearchResponse DTO in internal/modules/store/dto/store_search_response.go"
Task T017: "Create CategoryResponse DTO in internal/modules/store/dto/category_response.go"
```

---

## Parallel Example: User Stories

```bash
# After Phase 2 completes, launch multiple stories in parallel:

Developer A works on Phase 3 (US1 - Registration):
  T031-T041: Store registration implementation

Developer B works on Phase 5 (US3 - Search):
  T050-T065: Store search implementation

Developer C works on Phase 7 (US4 - Status Management):
  T069-T087: Admin status management implementation
```

---

## Implementation Strategy

### MVP First (User Stories 1, 2, 3, 6 Only - Priority P1)

**Delivers**: Store registration, profile management, customer search/discovery with full bilingual support

1. Complete Phase 1: Setup (migrations)
2. Complete Phase 2: Foundational (CRITICAL - blocks everything)
3. Complete Phase 3: US1 (registration) → **STOP & VALIDATE**
   - Test: Store owner can register business with bilingual data
   - Test: Duplicate registration blocked
   - Test: Validation errors for invalid coordinates
4. Complete Phase 4: US2 (profile management) → **STOP & VALIDATE**
   - Test: Store owner can update delivery settings
   - Test: Operating hours saved correctly
   - Test: Unauthorized access blocked
5. Complete Phase 5: US3 (search/discovery) → **STOP & VALIDATE**
   - Test: Customer search by text query returns relevant results
   - Test: Location-based search with distance calculation
   - Test: Arabic language preference returns Arabic content
6. Complete Phase 6: US6 (validation)
7. Complete Phase 9: Polish → **MVP READY FOR DEPLOYMENT**

**MVP Success Criteria**:
- ✅ Store owners can register (pending status)
- ✅ Store owners can update profiles
- ✅ Customers can search/discover stores
- ✅ Full English/Arabic support
- ⚠️ Note: Admin approval workflow NOT included in MVP (stores stay pending)

### Full Feature (Add Priority P2)

**Delivers**: Complete store module with admin workflows and image management

Continue from MVP:

8. Complete Phase 7: US4 (status management) → **STOP & VALIDATE**
   - Test: Admin can approve pending stores
   - Test: Store owner can toggle approved store open/closed
   - Test: Suspended stores hidden from search
9. Complete Phase 8: US5 (image upload) → **STOP & VALIDATE**
   - Test: Logo upload to S3
   - Test: Image validation (size, format)
   - Test: Old image deletion on replace
10. Complete Phase 9: Polish → **FULL FEATURE READY**

---

## Task Summary

**Total Tasks**: 118

**By Phase**:
- Phase 1 (Setup): 7 tasks
- Phase 2 (Foundational): 23 tasks
- Phase 3 (US1): 11 tasks
- Phase 4 (US2): 8 tasks
- Phase 5 (US3): 16 tasks
- Phase 6 (US6): 3 tasks (validation only)
- Phase 7 (US4): 19 tasks
- Phase 8 (US5): 12 tasks
- Phase 9 (Polish): 19 tasks

**By Priority**:
- P1 (MVP): 68 tasks (Phases 1-6 + Polish)
- P2 (Enhanced): 31 tasks (Phases 7-8)
- Cross-cutting: 19 tasks (Phase 9)

**Parallel Tasks**: 41 tasks marked [P] can run in parallel with other tasks

**Suggested MVP Scope**: Phases 1-6 (User Stories 1, 2, 3, 6) = 68 tasks
- Enables store registration and customer discovery
- Full bilingual support
- No admin approval workflow (all stores remain pending)
- No image uploads
- Estimated effort: 3-5 developer days

**Full Feature Scope**: All phases = 118 tasks
- Complete admin workflows
- Image management with S3
- Estimated effort: 5-8 developer days

---

## Notes

- [P] tasks = different files, no dependencies - can run in parallel
- [Story] label (US1-US6) maps task to specific user story for traceability
- Each user story is independently completable and testable
- Stop at any checkpoint to validate story independently
- Migrations MUST be applied before model creation (Phase 1 before Phase 2)
- Foundation MUST be complete before any user story work (Phase 2 before Phase 3+)
- Tests not included (not requested in spec) - focus on implementation
- Commit after each logical group of tasks
- Run `make fmt`, `make lint`, `make build` frequently during development
