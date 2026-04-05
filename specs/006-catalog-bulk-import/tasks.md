# Tasks: Catalog Bulk Import API

**Feature**: `006-catalog-bulk-import`
**Branch**: `006-catalog-bulk-import`
**Created**: 2026-04-01

## Phase 1: Setup

- [X] T001 Create module directory structure `internal/modules/catalogimport/` with dto/, models/, repository/, service/, handlers/ subdirectories
- [X] T002 [P] Create import request DTOs in `internal/modules/catalogimport/dto/import_request.go` (ItemRow, ModifierGroupRow, ModifierValueRow, TranslationRow structs with validation tags)
- [X] T003 [P] Create import response DTOs in `internal/modules/catalogimport/dto/import_response.go` (ImportResult, ValidationError, CreatedSummary structs matching API contract)

## Phase 2: Foundational

- [X] T004 Implement CSV parser in `internal/modules/catalogimport/service/csv_parser.go` (parse 4 CSV files into row DTOs, detect duplicate handles within files)
- [X] T005 Implement relational validator in `internal/modules/catalogimport/service/validator.go` (cross-file references, category slug lookup, English translation requirement, modifier type/min-max validation)
- [X] T006 Implement image proxy service in `internal/modules/catalogimport/service/image_proxy.go` (concurrent download with errgroup, upload to S3, collect failures)
- [X] T007 Implement import repository in `internal/modules/catalogimport/repository/import_repository.go` (bulk insert items/groups/values/translations/images, handle existence checks, advisory lock via pg_try_advisory_xact_lock)

## Phase 3: User Story 1 — Admin Imports Complete Catalog (P1)

**Goal**: Admin can upload four CSV files to bulk import a store's entire catalog with atomic transaction.

**Independent Test**: Upload four valid CSV files and verify all menu items, modifiers, and translations are created correctly with images stored.

- [X] T008 [US1] Implement import service orchestration in `internal/modules/catalogimport/service/import_service.go` (parse → validate → download images → atomic transaction → build response)
- [X] T009 [US1] Implement import handler in `internal/modules/catalogimport/handlers/import_handler.go` (POST /api/v1/admin/stores/:store_id/catalog/import, multipart form parsing, size check)
- [X] T010 [US1] Register import route in `cmd/api/main.go` (wire catalogimport module: handler, service, repository, inject S3 service and category repository)
- [X] T011 [US1] Implement handle-to-UUID resolution logic in import service (in-memory maps, resolve item_handle/group_handle references during insert)
- [X] T012 [US1] Implement append-only logic in import repository (check existing handles by store, skip duplicates, return skipped list)
- [X] T013 [US1] Implement success response builder in import service (created counts by entity type, skipped handles list, failed images list)

## Phase 4: User Story 2 — Admin Receives Detailed Validation Errors (P1)

**Goal**: When CSV data contains validation errors, admin receives structured error response with file, row, handle, and issue details.

**Independent Test**: Upload CSV files with known errors and verify response includes specific file, row, handle, and issue details for each error.

- [X] T014 [US2] Implement structural validation in csv_parser.go (required fields, types, ranges: price_base >= 0, sort_order >= 0, modifier_type ∈ {Variant, Option}, max_select >= min_select)
- [X] T015 [US2] Implement relational validation errors in validator.go (category_slug not found, group_handle missing, item_handle missing, missing en translation)
- [X] T016 [US2] Implement error accumulation in validator.go (collect all errors before returning, never fail-fast, format per API contract)
- [X] T017 [US2] Implement duplicate handle detection in csv_parser.go (track handles per file, report duplicates with file/row/handle details)

## Phase 5: User Story 3 — Admin Upload Fails Due to Authorization (P2)

**Goal**: Non-admin users are rejected with 403 Forbidden.

**Independent Test**: Attempt import with non-admin token and verify 403 Forbidden response.

- [X] T018 [US3] Add admin-only middleware to import route in `cmd/api/main.go` (use existing RBAC middleware, restrict to admin role)
- [X] T019 [US3] Verify import handler is not accessible by store_owner, driver, or customer roles

## Phase 6: User Story 4 — Admin Receives Payload Too Large Error (P2)

**Goal**: Combined CSV files exceeding 15MB are rejected before processing.

**Independent Test**: Upload CSV files exceeding size limit and verify 413 Payload Too Large response.

- [X] T020 [US4] Implement combined file size check in import handler (sum file sizes from multipart headers before reading content, reject if > 15MB)
- [X] T021 [US4] Implement store existence check in import handler (verify store_id exists before processing, return 404 if not found)

## Phase 7: Polish & Cross-Cutting Concerns

- [X] T022 [P] Add logging throughout import flow in service files (zerolog: request received, parse complete, validation complete, image download progress, transaction commit)
- [X] T023 [P] Implement concurrent import lock check in import service (pg_try_advisory_xact_lock, return 409 Conflict if lock held)
- [X] T024 [P] Add input validation for store_id path param in import handler (valid UUID format)
- [X] T025 Verify error responses match API contract (400/401/403/404/409/413/500 status codes and message formats)
- [X] T026 Run `make fmt && make lint` to ensure code quality

---

## Dependencies

```
Phase 1 (Setup) ──→ Phase 2 (Foundational) ──→ Phase 3 (US1) ──→ Phase 4 (US2)
                                                                     │
                                              Phase 5 (US3) ◄───────┘
                                              Phase 6 (US4) ◄───────┘
                                                     │
                                              Phase 7 (Polish)
```

- US1 depends on Foundational (csv_parser, validator, image_proxy, repository)
- US2 depends on Foundational (validator, csv_parser for error collection)
- US3 depends on route registration in US1
- US4 depends on handler in US1
- All stories can be tested independently once their phase is complete

## Parallel Execution

**Phase 1 (Setup)**: T002, T003 can run in parallel (different files)

**Phase 2 (Foundational)**: T004, T005, T006 can run in parallel (different files); T007 depends on T005 (needs validation logic)

**Phase 3 (US1)**: T011, T012 can run in parallel (different concerns in same service); T010 depends on T008, T009

**Phase 4 (US2)**: T014, T015, T017 can run in parallel (different validation aspects); T016 depends on T014, T015

## Implementation Strategy

**MVP Scope**: Phases 1-3 (Setup + Foundational + US1) — delivers core import functionality with atomic transaction and image proxying.

**Incremental Delivery**:
1. MVP (Phases 1-3): Working import endpoint with CSV parsing, validation, image download, and atomic insert
2. Phase 4: Enhanced error reporting for validation failures
3. Phases 5-6: Security hardening (auth, size limits)
4. Phase 7: Polish and logging

**Testing Approach**: Use quickstart.md curl commands for manual verification. No automated tests unless explicitly requested.
