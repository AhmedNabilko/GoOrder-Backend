# Tasks: Public Promotion API

**Input**: Design documents from `specs/002-public-promotion-module/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are included in Polish phase as requested in the implementation plan.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [ ] T001 Initialize public subdirectories in `internal/modules/promotion/service/public` and `internal/modules/promotion/handlers/public`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T002 Update `internal/modules/promotion/dto/campaign_dto.go` with `OfferDetails`, `PublicCampaignResponse`, and `ValidateCodeRequest`
- [ ] T003 Update `internal/modules/promotion/repository/interface.go` to include `GetCampaignsByItemID` in `ItemRepository`
- [ ] T004 Implement `GetCampaignsByItemID` in `internal/modules/promotion/repository/item_repository.go`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Store Campaigns & Details (Priority: P1) 🎯 MVP

**Goal**: Allow customers to browse active campaigns for a store and see details.

**Independent Test**: Fetch `GET /api/v1/public/stores/{id}/campaigns` and verify localized response with guardrails applied.

### Implementation for User Story 1

- [ ] T005 [P] [US1] Implement `ensureActivePublic` helper in `internal/modules/promotion/service/public/campaign_service.go`
- [ ] T006 [P] [US1] Implement `ListStoreCampaigns` in `internal/modules/promotion/service/public/campaign_service.go`
- [ ] T007 [P] [US1] Implement `GetCampaignByID` with cache-aside in `internal/modules/promotion/service/public/campaign_service.go`
- [ ] T008 [US1] Create `CampaignHandler` in `internal/modules/promotion/handlers/public/campaign_handler.go` with `List` and `GetByID`
- [ ] T009 [US1] Register public routes in `internal/modules/promotion/module.go` (if it exists) or `main.go`

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - Promo Codes (Priority: P2)

**Goal**: Allow customers to validate promo codes and see associated offers.

**Independent Test**: Post a code to `POST /api/v1/public/campaigns/validate-code` and verify `OfferDetails` response.

### Implementation for User Story 2

- [ ] T010 [US2] Implement `ValidatePromoCode` in `internal/modules/promotion/service/public/campaign_service.go`
- [ ] T011 [US2] Implement `ValidateCode` handler in `internal/modules/promotion/handlers/public/campaign_handler.go`

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - Item Offers (Priority: P3)

**Goal**: Allow customers to see offers available for a specific item.

**Independent Test**: Fetch `GET /api/v1/public/items/{id}/offer` and verify it correctly resolves via ID or Code.

### Implementation for User Story 3

- [ ] T012 [US3] Implement `GetItemCampaigns` in `internal/modules/promotion/service/public/campaign_service.go`
- [ ] T013 [US3] Implement `VerifyItemOffer` in `internal/modules/promotion/service/public/campaign_service.go`
- [ ] T014 [US3] Implement `GetByItemID` and `VerifyOffer` handlers in `internal/modules/promotion/handlers/public/campaign_handler.go`

**Checkpoint**: All user stories should now be independently functional

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements and verification

- [ ] T015 [P] Add unit tests for public service in `internal/modules/promotion/service/public/campaign_service_test.go`
- [ ] T016 [P] Add unit tests for public handlers in `internal/modules/promotion/handlers/public/campaign_handler_test.go`
- [ ] T017 Run `quickstart.md` validation via cURL

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
- **Polish (Final Phase)**: Depends on all user stories being complete

### Parallel Opportunities

- T005, T006, T007 within US1 are parallelizable service implementations.
- T015, T016 tests can run in parallel.
- US1, US2, US3 can start in parallel once T004 is finished, provided they don't block on the shared Handler file (can use separate files if needed, but here they share `campaign_handler.go`).

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently
