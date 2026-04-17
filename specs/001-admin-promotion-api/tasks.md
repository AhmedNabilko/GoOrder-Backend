# Tasks: Admin Promotion API

**Feature**: Admin Promotion API  
**Feature Branch**: `001-admin-promotion-api`  
**Generated**: 2026-04-17  
**Source**: spec.md (user stories with priorities), plan.md (tech stack)

---

## Technical Context

**Tech Stack**: Go 1.21+, Fiber v2, GORM, PostgreSQL 15+, Redis  
**Module**: `github.com/robaa12/goorder-backend`  
**Existing Components**: `internal/modules/promotion/` (models, DTOs, repository, service/admin, service/storeowner)

**Project Structure**:
```
internal/
├── common/           # Errors, responses, validators
├── modules/promotion/ # Promotion module
│   ├── dto/         # Campaign DTOs ✓
│   ├── models/       # Campaign models ✓
│   ├── repository/   # Data access ✓
│   └── service/     # Admin & storeowner services
```

---

## Phase 1: Setup

No setup tasks required - promotion module already exists with models, DTOs, repository, and admin service.

---

## Phase 2: Foundational

No foundational tasks required - existing promotion module infrastructure is sufficient.

---

## Phase 3: User Story 1 - Create Promotional Campaign (P1)

**Story Goal**: As an Admin, I want to create promotional campaigns so that I can offer discounts and promotions to customers across stores.  
**Independent Test**: Submit POST /admin/campaigns with valid campaign data, verify campaign created with correct attributes including auto-generated code.  
**Test**: `POST /api/v1/admin/campaigns` with valid payload → 201 Created

- [X] T001 [US1] Verify existing adminCampaignService.Create() implementation in internal/modules/promotion/service/admin/campaign_service.go handles all spec acceptance scenarios
- [X] T002 [US1] Add state transition validation: draft → active → inactive (sequential only) in admin/campaign_service.go Create method
- [X] T003 [US1] Add validation: StartsAt can be updated only if campaign hasn't started yet in admin/campaign_service.go Update method
- [X] T004 [US1] Implement auto-deactivation when campaign reaches GlobalLimit in admin campaign service

**Dependencies**: user story phase, no external dependencies

**Parallel Execution**: Multiple validation rules can be implemented in parallel

---

## Phase 4: User Story 2 - List Admin Campaigns (P1)

**Story Goal**: As an Admin, I want to view all promotional campaigns created by admins so that I can review and manage active promotions.  
**Independent Test**: Call GET /admin/campaigns with filters, verify only admin-created campaigns (OwnerID is null) returned.  
**Test**: `GET /api/v1/admin/campaigns?lang=en` → 200 OK with paginated list

- [X] T005 [US2] Verify existing adminCampaignService.ListAdminCreated() in internal/modules/promotion/service/admin/campaign_service.go returns campaigns where OwnerID is null
- [X] T006 [US2] Verify ListAdminCreated passes store_id filter support (for store-scoped campaigns)
- [X] T007 [US2] Verify translation language fallback (requested lang → English) in campaign_service.go BuildResponse

**Dependencies**: User Story 1

**Parallel Execution**: All tasks can be parallelized (service layer validation tasks)

---

## Phase 5: User Story 3 - Get Campaign Details (P1)

**Story Goal**: As an Admin, I want to retrieve a specific campaign by ID or by promotional code so that I can review its details.  
**Independent Test**: Request campaign by ID or code, verify correct response with cached data.  
**Test**: `GET /api/v1/admin/campaigns/:id` and `GET /api/v1/admin/campaigns/code/:code` → 200 OK

- [X] T008 [US3] Add GetByCode method to AdminCampaignService interface in internal/modules/promotion/service/admin/campaign_service.go
- [X] T009 [US3] Implement GetByCode repository method in campaign_repository.go (calls CodeRepository.GetCampaignByCode)
- [X] T010 [US3] Create HTTP handlers for admin campaign GET endpoints in internal/modules/promotion/handlers/admin/campaign_handler.go
- [X] T011 [US3] Wire routes: GET /admin/campaigns/:id and GET /admin/campaigns/code/:code in cmd/api/main.go
- [X] T012 [US3] Verify Redis cache integration for GetByID and GetByCode endpoints (5-min TTL per spec)

**Dependencies**: User Story 2

**Parallel Execution**: Handler creation and route wiring can proceed after GetByCode implementation

---

## Phase 6: User Story 4 - Update Campaign (P1)

**Story Goal**: As an Admin, I want to update an existing promotional campaign so that I can modify campaign parameters as needed.  
**Independent Test**: Submit update requests, verify changes with cache invalidation.  
**Test**: `PUT /api/v1/admin/campaigns/:id` with partial payload → 200 OK

- [X] T013 [US4] Verify existing adminCampaignService.Update() in admin/campaign_service.go handles partial updates correctly
- [X] T014 [US4] Verify ownership check: 403 if campaign OwnerID is not null (store owner campaign) - already implemented line 169-172
- [X] T015 [US4] Verify item discount protection: reject DiscountValue > 0 with 400 - already implemented line 155-160
- [X] T016 [US4] Add state transition validation in Update: draft → active → inactive (sequential) in admin/campaign_service.go
- [X] T017 [US4] Verify cache invalidation on update - already implemented service.InvalidateCampaignCache at line 213
- [X] T018 [US4] Create HTTP handler for PUT /admin/campaigns/:id in internal/modules/promotion/handlers/admin/campaign_handler.go
- [X] T019 [US4] Wire route: PUT /admin/campaigns/:id in cmd/api/main.go

**Dependencies**: User Story 3

**Parallel Execution**: Validation tasks can be parallelized; handler depends on service validation

---

## Phase 7: User Story 5 - Delete Campaign (P2)

**Story Goal**: As an Admin, I want to delete a promotional campaign so that I can remove outdated or ineffective promotions.  
**Independent Test**: Delete admin-created campaign, verify 204 response with cache invalidation.  
**Test**: `DELETE /api/v1/admin/campaigns/:id` → 204 No Content

- [X] T020 [US5] Verify existing adminCampaignService.Delete() in admin/campaign_service.go checks ownership
- [X] T021 [US5] Verify ownership check returns 403 if campaign has OwnerID (store owner campaign) - already implemented line 225-228
- [X] T022 [US5] Verify cache invalidation on delete - already implemented at line 234
- [X] T023 [US5] Create HTTP handler for DELETE /admin/campaigns/:id in internal/modules/promotion/handlers/admin/campaign_handler.go
- [X] T024 [US5] Wire route: DELETE /admin/campaigns/:id in cmd/api/main.go

**Dependencies**: User Story 4

**Parallel Execution**: Handler creation can parallel with User Story 4 handler tasks

---

## Phase 8: Polish & Cross-Cutting Concerns

- [X] T025 Verify all admin campaign endpoints require admin role via middleware.RequireAdmin()
- [X] T026 Verify all admin campaign endpoints support language parameter (?lang=) with English fallback
- [X] T027 Verify pagination on list endpoints (default limit 20, page 1)
- [X] T028 Run code quality: `make lint` and `make fmt` on new code
- [X] T029 Test all endpoints with valid/invalid payloads per acceptance scenarios

---

## Implementation Strategy

**MVP Scope**: User Stories 1-4 (P1)  
- All CRUD operations for admin campaigns
- Create, List, GetByID, GetByCode, Update
- Delete is P2, can be deferred

**Incremental Delivery**:
1. Phase 3-4: Core Create/List - Foundation for all operations
2. Phase 5: Get endpoints - Enable campaign details retrieval
3. Phase 6: Update - Campaign modification
4. Phase 7: Delete - Cleanup capability
5. Phase 8: Polish - Cross-cutting concerns

**Dependencies**:
- AdminCampaignService interface in `internal/modules/promotion/service/admin/campaign_service.go`
- HTTP Handlers in `internal/modules/promotion/handlers/admin/campaign_handler.go` (NEW)
- Routes wired in `cmd/api/main.go`

---

## Summary

| User Story | Tasks | Priority |
|-----------|-------|---------|
| US1: Create Campaign | T001-T004 | P1 |
| US2: List Campaigns | T005-T007 | P1 |
| US3: Get Campaign | T008-T012 | P1 |
| US4: Update Campaign | T013-T019 | P1 |
| US5: Delete Campaign | T020-T024 | P2 |
| Polish | T025-T029 | - |
| **Total** | **29** | |

**Parallel Opportunities**: Tasks within same user story can be parallelized for service validation and handler creation

**Independent Test Criteria**:
- US1: POST with valid data → 201, with invalid data → 400
- US2: GET list → only OwnerID is null campaigns
- US3: GET by ID/code → 200/404
- US4: PUT update → 200/403/400, cache invalidated
- US5: DELETE → 204/403/404, cache invalidated