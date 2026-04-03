# Tasks: Download Import Templates API

**Feature**: Download Import Templates API  
**Branch**: `007-download-import-templates`  
**Tech Stack**: Go 1.25.0, Fiber v2, GORM, zerolog, Go embed

## Feature Summary

Provide a dedicated GET endpoint for admin users to download a pre-built ZIP archive containing CSV templates for the Catalog Bulk Import feature. The ZIP file is embedded in the binary at compile time using Go's `embed` package. The endpoint requires admin authentication, enforces per-user rate limiting (10/hour), and logs all download attempts for audit.

---

## Phase 1: Setup

No setup tasks required. The `catalogimport` module already exists with the embedded ZIP file at `internal/modules/catalogimport/templates/templates.zip`.

---

## Phase 2: Foundational

No foundational tasks required. The project already has:
- Authentication middleware (`middleware/auth.go`)
- RBAC middleware (`middleware/rbac.go` with `RequireAdmin()`)
- Error handling (`internal/common/errors/`)
- Response helpers (`internal/common/responses/`)

---

## Phase 3: User Story 1 - Admin downloads template archive (P1)

**Story Goal**: Allow authenticated admin users to download a ZIP archive containing CSV templates for catalog bulk import.

**Independent Test Criteria**: Make an authenticated GET request to `/api/v1/admin/catalog/import/templates` as an admin user and verify the response contains a valid ZIP archive with the expected 4 CSV files.

### Implementation Tasks

- [x] T001 [US1] Create template service in `internal/modules/catalogimport/service/template_service.go` to handle embedded ZIP file serving
- [x] T002 [US1] Create template handler in `internal/modules/catalogimport/handlers/template_handler.go` with DownloadTemplates handler method
- [x] T003 [US1] Register route GET `/api/v1/admin/catalog/import/templates` in `cmd/api/main.go` with auth and admin middleware
- [x] T004 [US1] Verify ZIP file exists at `internal/modules/catalogimport/templates/templates.zip` and contains 4 CSV files

---

## Phase 4: User Story 2 - Unauthorized user attempts download (P2)

**Story Goal**: Ensure non-admin users receive 403 Forbidden when attempting to download templates.

**Independent Test Criteria**: Make a GET request as a non-admin user and verify 403 response. Make unauthenticated request and verify 401 response.

### Implementation Tasks

- [x] T005 [P] [US2] Add admin role check using existing `RequireAdmin()` middleware on the template download route
- [x] T006 [P] [US2] Test 403 response when non-admin user attempts download
- [x] T007 [P] [US2] Test 401 response when unauthenticated user attempts download

---

## Phase 5: User Story 3 - System reliability under load (P3)

**Story Goal**: Ensure the endpoint handles concurrent requests efficiently with rate limiting.

**Independent Test Criteria**: Simulate 10+ concurrent admin requests and verify all receive successful responses within 2 seconds (first 10), then 429 for rate-limited requests.

### Implementation Tasks

- [x] T008 [US3] Implement in-memory rate limiter for template downloads (10 requests per user per hour) in `internal/modules/catalogimport/service/rate_limiter.go`
- [x] T009 [US3] Integrate rate limiter into template handler before serving file
- [x] T010 [US3] Return HTTP 429 with error code `RATE_LIMIT_EXCEEDED` when limit exceeded

---

## Phase 6: Polish & Cross-Cutting Concerns

**Story Goal**: Ensure all download attempts are logged for audit purposes.

### Implementation Tasks

- [x] T011 Add structured logging for all download attempts in template handler using zerolog
- [x] T012 Log includes: user_id, timestamp, status (success/forbidden/unauthorized/rate_limited), ip, action
- [x] T013 Verify response headers: Content-Type is `application/zip`, Content-Disposition is `attachment; filename="catalog_import_templates.zip"`

---

## Dependencies

```
Phase 3 (US1) ──┬──> Phase 4 (US2) ──> Phase 5 (US3) ──> Phase 6
                │         │                │
                │         v                v
                │    Uses auth         Uses auth
                │    middleware        middleware
                v
         Uses existing
         catalogimport
         module
```

---

## Parallel Execution Examples

The following tasks can be executed in parallel as they work on different files:

- **T005, T006, T007**: Authorization tests can run in parallel after T003
- **T008, T009, T010**: Rate limiting implementation and testing can be done together

---

## Implementation Strategy

### MVP Scope (US1 only)

The MVP includes only User Story 1:
- T001: Template service
- T002: Template handler
- T003: Route registration
- T004: Verify ZIP file

This provides the core functionality: authenticated admin users can download the template ZIP file.

### Incremental Delivery

1. **Sprint 1**: US1 - Core download functionality
2. **Sprint 2**: US2 - Authorization enforcement
3. **Sprint 3**: US3 - Rate limiting
4. **Sprint 4**: Polish - Logging and final verification

---

## Task Summary

| Phase | Task Count | Description |
|-------|------------|-------------|
| Phase 1: Setup | 0 | No setup needed |
| Phase 2: Foundational | 0 | No foundational tasks |
| Phase 3: US1 | 4 | Template download implementation |
| Phase 4: US2 | 3 | Authorization enforcement |
| Phase 5: US3 | 3 | Rate limiting |
| Phase 6: Polish | 3 | Logging and verification |
| **Total** | **13** | |

---

## Verification Checklist

- [x] Admin user can download ZIP file (200 OK)
- [x] ZIP contains 4 CSV files: `items_template.csv`, `modifier_groups_template.csv`, `modifier_values_template.csv`, `translations_template.csv`
- [x] Content-Type header is `application/zip`
- [x] Content-Disposition header includes `filename="catalog_import_templates.zip"`
- [x] Non-admin user receives 403 Forbidden
- [x] Unauthenticated user receives 401 Unauthorized
- [x] Rate limiting kicks in after 10 requests per hour (429 Too Many Requests)
- [x] All download attempts are logged with user_id, timestamp, status, ip
- [x] Response time < 2 seconds