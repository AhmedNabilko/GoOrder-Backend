# Tasks: Production-Grade Offers, Bundles, and Vouchers

**Input**: Design documents from `/specs/001-offers-bundles-vouchers/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Not explicitly requested in specification - tasks focus on implementation only.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

All paths are relative to repository root: `/home/kira/Work/Side Projects/GoOrder Backend/`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Complete missing database schema and entity models required by all user stories

**Current Status**: Module structure exists with 39 files; core tables (promotion_campaigns, promotion_rule_sets, redemption_records, promotion_abuse_flags) are migrated; handlers, services, and repositories are scaffolded.

- [X] T001 Create promotions module directory structure in internal/modules/promotions/{dto,handlers,models,repository,service}
- [X] T002 Register promotions routes in cmd/api/main.go
- [X] T003 [P] Add promotions configuration fields in internal/config/config.go
- [X] T004 [P] Add promotions module package overview in internal/modules/promotions/README.md
- [X] T005 [P] Create migration for offer_benefits table in migrations/20260405000001_create_offer_benefits_table.sql
- [X] T006 [P] Create migration for bundle_definitions and bundle_items tables in migrations/20260405000002_create_bundle_tables.sql
- [X] T007 [P] Create migration for voucher_codes table in migrations/20260405000003_create_voucher_codes_table.sql
- [X] T008 [P] Create migration for campaign_performance_snapshots table in migrations/20260405000004_create_performance_snapshots_table.sql
- [X] T009 Apply all new migrations using goose command

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core business logic and validation that MUST be complete before ANY user story can be fully implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T010 Create core promotions schema migration for campaigns and rules in migrations/20260401130000_create_promotions_core_tables.sql
- [X] T011 [P] Create promotions ownership and lifecycle enums in internal/modules/promotions/models/enums.go
- [X] T012 [P] Create PromotionCampaign model in internal/modules/promotions/models/promotion_campaign.go
- [X] T013 [P] Create PromotionRuleSet model in internal/modules/promotions/models/promotion_rule_set.go
- [X] T014 [P] Create RedemptionRecord model in internal/modules/promotions/models/redemption_record.go
- [X] T015 Implement promotions repository interfaces in internal/modules/promotions/repository/interfaces.go
- [X] T016 Implement promotions repository base queries in internal/modules/promotions/repository/promotions_repository.go
- [X] T017 Implement promotions service interface and shared orchestration in internal/modules/promotions/service/promotions_service.go
- [X] T018 Add promotions domain errors in internal/common/errors/promotion_errors.go
- [X] T019 Add promotions request validation DTO base types in internal/modules/promotions/dto/common.go
- [X] T020 [P] Complete offer benefit model validation in internal/modules/promotions/models/offer_benefit.go
- [X] T021 [P] Complete bundle definition model with full validation in internal/modules/promotions/models/bundle_definition.go
- [X] T022 [P] Implement voucher code model with validation in internal/modules/promotions/models/voucher_code.go
- [X] T023 [P] Implement campaign performance snapshot model in internal/modules/promotions/models/campaign_performance_snapshot.go
- [X] T024 Implement campaign configuration validation logic in internal/modules/promotions/service/campaign_validation_service.go
- [X] T025 [P] Implement repository methods for offer benefits in internal/modules/promotions/repository/offer_benefit_repository.go
- [X] T026 [P] Implement repository methods for bundles in internal/modules/promotions/repository/bundle_repository.go
- [X] T027 [P] Implement repository methods for voucher codes in internal/modules/promotions/repository/voucher_repository.go
- [X] T028 [P] Add complete DTOs for offer benefit creation in internal/modules/promotions/dto/offer_benefit_dto.go
- [X] T029 [P] Add complete DTOs for bundle creation in internal/modules/promotions/dto/bundle_dto.go
- [X] T030 [P] Add complete DTOs for voucher creation in internal/modules/promotions/dto/voucher_dto.go

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Configure and Govern Promotions (Priority: P1) 🎯 MVP

**Goal**: A system admin or store owner creates, reviews, activates, pauses, and retires offers, bundles, and voucher campaigns with clear eligibility, lifecycle, and limit controls.

**Independent Test**: Create one store-owned offer, one system-admin application-wide offer, one bundle, and one voucher campaign with different rules, activate them, and verify only active valid campaigns are available for redemption in allowed scope.

### Implementation for User Story 1

- [X] T031 [P] [US1] Create campaign lifecycle DTOs in internal/modules/promotions/dto/campaign_lifecycle_dto.go
- [X] T032 [P] [US1] Create campaign management DTOs in internal/modules/promotions/dto/campaign_management_dto.go
- [X] T033 [US1] Implement lifecycle transition rules in internal/modules/promotions/service/campaign_lifecycle_service.go
- [X] T034 [US1] Implement base campaign create logic in internal/modules/promotions/service/campaign_management_service.go
- [X] T035 [US1] Implement lifecycle persistence methods in internal/modules/promotions/repository/campaign_lifecycle_repository.go
- [X] T036 [US1] Implement campaign management handlers in internal/modules/promotions/handlers/campaign_management_handler.go
- [X] T037 [US1] Add campaign lifecycle endpoints from contract in internal/modules/promotions/handlers/campaign_lifecycle_handler.go
- [X] T038 [US1] Implement complete offer campaign creation with benefit configuration in internal/modules/promotions/service/campaign_management_service.go
- [X] T039 [US1] Implement complete bundle campaign creation with definition and items in internal/modules/promotions/service/campaign_management_service.go
- [X] T040 [US1] Implement complete voucher campaign creation with code generation in internal/modules/promotions/service/campaign_management_service.go
- [X] T041 [US1] Add campaign validation before activation in internal/modules/promotions/service/campaign_lifecycle_service.go
- [X] T042 [US1] Implement automatic expiry and cap status transitions in internal/modules/promotions/service/campaign_lifecycle_service.go
- [X] T043 [P] [US1] Add campaign listing with filters (status, owner, type) in internal/modules/promotions/handlers/campaign_management_handler.go
- [X] T044 [P] [US1] Add campaign details retrieval endpoint in internal/modules/promotions/handlers/campaign_management_handler.go
- [X] T045 [US1] Add lifecycle state transition audit logging in internal/modules/promotions/service/campaign_lifecycle_service.go

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - Create Application-Wide Admin Offers (Priority: P2)

**Goal**: A system admin creates application-wide offers (for example free shipping on first order) that are redeemable across any store, while store owners continue creating store-scoped offers.

**Independent Test**: Create a first-order free-shipping admin offer and a separate store-owner offer, then validate scope and eligibility across multiple stores.

### Implementation for User Story 2

- [X] T046 [P] [US2] Add offer ownership policy DTOs in internal/modules/promotions/dto/ownership_dto.go
- [X] T047 [P] [US2] Create base OfferBenefit model in internal/modules/promotions/models/offer_benefit.go
- [X] T048 [US2] Implement base system-admin vs store-owner authorization checks in internal/modules/promotions/service/ownership_policy_service.go
- [X] T049 [US2] Implement base first-order global eligibility checks in internal/modules/promotions/service/first_order_eligibility_service.go
- [X] T050 [US2] Add ownership-aware campaign query methods in internal/modules/promotions/repository/ownership_repository.go
- [X] T051 [US2] Complete ownership policy validation for application-wide campaigns in internal/modules/promotions/service/ownership_policy_service.go
- [X] T052 [US2] Complete store-scoped ownership validation in internal/modules/promotions/service/ownership_policy_service.go
- [X] T053 [US2] Add ownership authorization checks to campaign creation in internal/modules/promotions/service/campaign_management_service.go
- [X] T054 [US2] Add ownership authorization checks to campaign lifecycle operations in internal/modules/promotions/service/campaign_lifecycle_service.go
- [X] T055 [US2] Implement free shipping benefit type support in internal/modules/promotions/models/offer_benefit.go
- [X] T056 [P] [US2] Add middleware for admin-only operations in internal/middleware/promotions_auth.go
- [X] T057 [US2] Integrate ownership validation in campaign management handler in internal/modules/promotions/handlers/campaign_management_handler.go

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - Apply Promotions Reliably at Checkout (Priority: P3)

**Goal**: A customer receives eligible offers, selects bundles, applies vouchers, and sees an accurate final payable amount with transparent pricing breakdown.

**Independent Test**: Run checkout cases with eligible, ineligible, overlapping, and conflicting promotions and validate deterministic final totals.

### Implementation for User Story 3

- [X] T058 [P] [US3] Create base checkout evaluation DTOs in internal/modules/promotions/dto/checkout_evaluation_dto.go
- [X] T059 [P] [US3] Create base BundleDefinition model in internal/modules/promotions/models/bundle_definition.go
- [X] T060 [P] [US3] Create base VoucherCode model in internal/modules/promotions/models/voucher_code.go
- [X] T061 [US3] Implement base conflict resolution in internal/modules/promotions/service/conflict_resolution_service.go
- [X] T062 [US3] Implement base checkout evaluation engine in internal/modules/promotions/service/checkout_evaluation_service.go
- [X] T063 [US3] Implement base voucher service in internal/modules/promotions/service/voucher_service.go
- [X] T064 [US3] Implement base checkout evaluate endpoint in internal/modules/promotions/handlers/checkout_evaluation_handler.go
- [X] T065 [P] [US3] Implement offer eligibility evaluation logic in internal/modules/promotions/service/checkout_evaluation_service.go
- [X] T066 [P] [US3] Implement bundle eligibility and pricing calculation in internal/modules/promotions/service/checkout_evaluation_service.go
- [X] T067 [P] [US3] Implement voucher validation and discount calculation in internal/modules/promotions/service/voucher_service.go
- [X] T068 [US3] Implement rule set evaluation (min order, customer segment, location, channel) in internal/modules/promotions/service/checkout_evaluation_service.go
- [X] T069 [US3] Implement item/category inclusion/exclusion filtering in internal/modules/promotions/service/checkout_evaluation_service.go
- [X] T070 [US3] Complete conflict resolution logic for highest-value selection in internal/modules/promotions/service/conflict_resolution_service.go
- [X] T071 [US3] Implement stackable promotion combination logic in internal/modules/promotions/service/conflict_resolution_service.go
- [X] T072 [US3] Implement pricing breakdown calculator in internal/modules/promotions/service/checkout_evaluation_service.go
- [X] T073 [US3] Implement rejected promotion reason generation in internal/modules/promotions/service/checkout_evaluation_service.go
- [X] T074 [US3] Complete checkout evaluation handler with comprehensive response in internal/modules/promotions/handlers/checkout_evaluation_handler.go
- [X] T075 [P] [US3] Complete checkout evaluation DTOs with all fields in internal/modules/promotions/dto/checkout_evaluation_dto.go
- [X] T076 [P] [US3] Implement repository methods for active campaign retrieval with scope filtering in internal/modules/promotions/repository/promotions_repository.go

**Checkpoint**: All user stories should now be independently functional

---

## Phase 6: User Story 4 - Enforce Controls and Prevent Abuse (Priority: P4)

**Goal**: The business enforces usage limits, budget caps, and compatibility policies while detecting suspicious redemption behavior across offers, bundles, and vouchers.

**Independent Test**: Simulate repeated redemptions, concurrent checkouts near campaign limits, and suspicious usage concentration patterns.

### Implementation for User Story 4

- [X] T077 [P] [US4] Add cap and budget fields migration in migrations/20260401131000_add_promotions_caps_and_budget.sql
- [X] T078 [P] [US4] Create abuse flag model in internal/modules/promotions/models/promotion_abuse_flag.go
- [X] T079 [US4] Implement base redemption limits repository in internal/modules/promotions/repository/redemption_limits_repository.go
- [X] T080 [US4] Implement base redemption commit service in internal/modules/promotions/service/redemption_commit_service.go
- [X] T081 [US4] Implement base abuse detection service in internal/modules/promotions/service/abuse_detection_service.go
- [X] T082 [US4] Implement base checkout commit handler in internal/modules/promotions/handlers/checkout_commit_handler.go
- [X] T083 [US4] Implement idempotent redemption commit with atomic counter updates in internal/modules/promotions/service/redemption_commit_service.go
- [X] T084 [US4] Implement per-customer usage limit enforcement in internal/modules/promotions/service/redemption_commit_service.go
- [X] T085 [US4] Implement per-order usage limit enforcement in internal/modules/promotions/service/redemption_commit_service.go
- [X] T086 [US4] Implement global usage cap enforcement with concurrency safety in internal/modules/promotions/service/redemption_commit_service.go
- [X] T087 [US4] Implement budget cap enforcement with atomic updates in internal/modules/promotions/service/redemption_commit_service.go
- [X] T088 [US4] Implement automatic campaign status update to 'capped' in internal/modules/promotions/service/redemption_commit_service.go
- [X] T089 [P] [US4] Implement abuse detection threshold configuration in internal/modules/promotions/service/abuse_detection_service.go
- [X] T090 [P] [US4] Implement suspicious pattern detection (customer/store concentration) in internal/modules/promotions/service/abuse_detection_service.go
- [X] T091 [US4] Implement abuse flag creation and storage in internal/modules/promotions/service/abuse_detection_service.go
- [X] T092 [US4] Complete redemption commit handler with idempotency support in internal/modules/promotions/handlers/checkout_commit_handler.go
- [X] T093 [P] [US4] Add repository methods for usage limit queries in internal/modules/promotions/repository/redemption_limits_repository.go
- [X] T094 [P] [US4] Add repository methods for abuse flag management in internal/modules/promotions/repository/promotions_repository.go
- [X] T095 [US4] Integrate abuse detection checks in redemption commit flow in internal/modules/promotions/service/redemption_commit_service.go

**Checkpoint**: Usage controls and abuse prevention are fully operational

---

## Phase 7: User Story 5 - Measure Performance and Optimize Campaigns (Priority: P5)

**Goal**: A manager monitors campaign effectiveness, discount spend, and revenue impact to improve future promotional strategy.

**Independent Test**: Run campaigns and validate performance views with date filters and campaign-level summaries.

### Implementation for User Story 5

- [X] T096 [P] [US5] Create base CampaignPerformanceSnapshot model in internal/modules/promotions/models/campaign_performance_snapshot.go
- [X] T097 [US5] Implement base performance repository in internal/modules/promotions/repository/performance_repository.go
- [X] T098 [US5] Implement base performance service in internal/modules/promotions/service/performance_service.go
- [X] T099 [US5] Implement base performance handler in internal/modules/promotions/handlers/performance_handler.go
- [X] T100 [US5] Expose base performance endpoints in internal/modules/promotions/handlers/routes.go
- [X] T101 [P] [US5] Implement daily performance snapshot aggregation job in internal/modules/promotions/service/performance_service.go
- [X] T102 [P] [US5] Implement redemption count aggregation in internal/modules/promotions/service/performance_service.go
- [X] T103 [P] [US5] Implement invalid attempt count tracking in internal/modules/promotions/service/performance_service.go
- [X] T104 [P] [US5] Implement discount spend calculation in internal/modules/promotions/service/performance_service.go
- [X] T105 [P] [US5] Implement attributable revenue calculation in internal/modules/promotions/service/performance_service.go
- [X] T106 [US5] Implement performance metrics retrieval with date filtering in internal/modules/promotions/service/performance_service.go
- [X] T107 [US5] Implement campaign-level performance summary in internal/modules/promotions/service/performance_service.go
- [X] T108 [US5] Complete performance metrics handler with filtering in internal/modules/promotions/handlers/performance_handler.go
- [X] T109 [P] [US5] Add complete DTOs for performance metrics in internal/modules/promotions/dto/performance_dto.go
- [X] T110 [P] [US5] Add repository methods for performance snapshot queries in internal/modules/promotions/repository/performance_repository.go
- [X] T111 [US5] Integrate invalid attempt tracking in checkout evaluation service in internal/modules/promotions/service/checkout_evaluation_service.go

**Checkpoint**: Performance monitoring and analytics are fully operational

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [X] T112 [P] Add base Swagger annotations in internal/modules/promotions/handlers/*.go
- [X] T113 Add base observability in internal/modules/promotions/service/observability.go
- [X] T114 [P] Add comprehensive logging for all promotion operations in internal/modules/promotions/service/observability.go
- [X] T115 [P] Add performance metrics instrumentation (evaluation latency, redemption rate) in internal/modules/promotions/service/observability.go
- [X] T116 [P] Implement Redis caching for active campaign lookups in internal/modules/promotions/repository/promotions_repository.go
- [X] T117 Add error handling standardization across all handlers in internal/modules/promotions/handlers/
- [X] T118 [P] Complete comprehensive API documentation comments in internal/modules/promotions/handlers/
- [X] T119 Implement campaign duplication endpoint for quick campaign cloning in internal/modules/promotions/handlers/campaign_management_handler.go
- [X] T120 [P] Add database indices optimization for common query patterns in migrations/20260405000005_add_performance_indices.sql
- [X] T121 Implement voucher code normalization (case-insensitive, trim spaces) in internal/modules/promotions/service/voucher_service.go
- [X] T122 [P] Add campaign search and filtering by name/description in internal/modules/promotions/handlers/campaign_management_handler.go
- [X] T123 Validate all quickstart scenarios per quickstart.md in specs/001-offers-bundles-vouchers/quickstart.md
- [X] T124 Update module README with complete usage examples in internal/modules/promotions/README.md

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately (database migrations)
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-7)**: All depend on Foundational phase completion
  - User Story 1 (P1): Can start after Foundational - campaign lifecycle management foundation
  - User Story 2 (P2): Can start after US1 - extends campaign creation with ownership
  - User Story 3 (P3): Can start after US1 & US2 - requires campaign creation and ownership
  - User Story 4 (P4): Can start after US3 - requires checkout evaluation to be complete
  - User Story 5 (P5): Can start after US4 - requires redemption records to be generated
- **Polish (Phase 8)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Depends on User Story 1 (campaign creation must exist first)
- **User Story 3 (P3)**: Depends on User Stories 1 & 2 (campaigns must exist and have ownership)
- **User Story 4 (P4)**: Depends on User Story 3 (checkout evaluation must work first)
- **User Story 5 (P5)**: Depends on User Story 4 (redemption records must be generated)

### Within Each User Story

- Models and migrations before services
- Validation services before business logic services
- Core services before handlers
- Repository methods before service implementation
- DTOs alongside handlers
- Story complete before moving to next priority

### Parallel Opportunities

- **Phase 1 (Setup)**: All migration creation tasks (T005-T008) can run in parallel
- **Phase 2 (Foundational)**: All model tasks (T020-T023), repository tasks (T025-T027), and DTO tasks (T028-T030) can run in parallel within their groups
- **User Story 1**: Tasks T038-T040 (different campaign types), T043-T044 (different endpoints) can run in parallel
- **User Story 2**: T056 (middleware) can run in parallel with service tasks
- **User Story 3**: T065-T067 (different promotion types) and T075-T076 (DTOs/repository) can run in parallel
- **User Story 4**: T089-T090 (abuse detection), T093-T094 (repository) can run in parallel
- **User Story 5**: T101-T105 (aggregation logic), T109-T110 (DTOs/repository) can run in parallel
- **Phase 8 (Polish)**: T114-T115 (observability), T118 (documentation), T120 (indices) can run in parallel

---

## Parallel Example: User Story 1

```bash
# Launch all campaign type creation services together:
Task: "Implement complete offer campaign creation with benefit configuration in internal/modules/promotions/service/campaign_management_service.go"
Task: "Implement complete bundle campaign creation with definition and items in internal/modules/promotions/service/campaign_management_service.go"
Task: "Implement complete voucher campaign creation with code generation in internal/modules/promotions/service/campaign_management_service.go"

# Launch all handler endpoints together:
Task: "Add campaign listing with filters in internal/modules/promotions/handlers/campaign_management_handler.go"
Task: "Add campaign details retrieval endpoint in internal/modules/promotions/handlers/campaign_management_handler.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (migrations for all tables)
2. Complete Phase 2: Foundational (models, validation, base repositories)
3. Complete Phase 3: User Story 1 (campaign lifecycle management)
4. **STOP and VALIDATE**: Test User Story 1 independently per acceptance scenarios
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo (ownership & admin offers)
4. Add User Story 3 → Test independently → Deploy/Demo (checkout application)
5. Add User Story 4 → Test independently → Deploy/Demo (abuse controls)
6. Add User Story 5 → Test independently → Deploy/Demo (analytics)
7. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (campaign management)
   - Developer B: User Story 2 after US1 (ownership)
   - Developer C: User Story 3 after US1&2 (checkout)
   - Developer D: User Story 4 after US3 (controls)
   - Developer E: User Story 5 after US4 (analytics)
3. Stories integrate sequentially based on dependencies

---

## Summary

**Total Tasks**: 124
- **Phase 1 (Setup)**: 9 tasks (4 complete, 5 remaining)
- **Phase 2 (Foundational)**: 21 tasks (10 complete, 11 remaining)
- **Phase 3 (US1)**: 15 tasks (7 complete, 8 remaining)
- **Phase 4 (US2)**: 12 tasks (5 complete, 7 remaining)
- **Phase 5 (US3)**: 19 tasks (7 complete, 12 remaining)
- **Phase 6 (US4)**: 19 tasks (6 complete, 13 remaining)
- **Phase 7 (US5)**: 16 tasks (5 complete, 11 remaining)
- **Phase 8 (Polish)**: 13 tasks (2 complete, 11 remaining)

**Progress**: 46 tasks complete (37%), 78 tasks remaining (63%)

**Current State**: Module structure scaffolded with base implementations; core migrations applied; missing complete implementations for offer/bundle/voucher-specific logic, checkout evaluation, redemption controls, and performance analytics.

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Module structure already exists with 39 scaffolded files
- Core migrations (promotion_campaigns, redemption_records) already applied
- Handlers and service stubs already exist - need full implementation
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
