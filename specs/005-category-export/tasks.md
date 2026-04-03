# Tasks: Category CSV Export

**Branch**: `005-category-export`
**Input**: Design documents from `/specs/005-category-export/`
**Prerequisites**: plan.md, research.md, data-model.md, contracts/csv-export-api.md, quickstart.md

**Tests**: Not explicitly requested — no test tasks generated.

**Organization**: Tasks are grouped by layer to enable incremental implementation. All changes confined to existing categories module.

## Format: `- [ ] [ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: User story label (US1 for export feature)
- Include exact file paths in descriptions

---

## Phase 1: Repository Layer

**Purpose**: Add batch query method to fetch categories with English names for CSV export.

- [X] T001 [US1] Add `ExportBatch(ctx context.Context, publishedOnly bool, offset, limit int) ([]ExportRow, error)` method to `CategoryRepository` interface and GORM implementation in `internal/modules/categories/repository/category_repository.go`
  - Use raw SQL with `LEFT JOIN category_translations` on `field='name' AND lang='en'`
  - Use `COALESCE(ct.value, '')` for missing translations
  - Filter `deleted_at IS NULL`
  - Filter `is_published=true` only when `publishedOnly=true`
  - Order by `sort_order ASC`
  - Return slice of struct with `ID`, `Name`, `Slug` fields

---

## Phase 2: Service Layer

**Purpose**: Add streaming export logic with context cancellation handling.

- [X] T002 [US1] Add `ExportCSV(ctx context.Context, w io.Writer, publishedOnly bool) error` method to `CategoryService` interface and implementation in `internal/modules/categories/service/category_service.go`
  - Create `csv.Writer` wrapping the provided `io.Writer`
  - Write header row: `id,name,slug`
  - Loop with batch size 500, incrementing offset
  - Check `ctx.Err() != nil` between batches — exit early if client disconnected
  - Write each row and flush after each batch
  - Return nil on success or error on database failure

---

## Phase 3: Handler Layer

**Purpose**: Add HTTP handler that sets response headers and invokes streaming service.

- [X] T003 [US1] Add `ExportCSV(c *fiber.Ctx) error` method to `CategoryHandler` in `internal/modules/categories/handlers/category_handler.go`
  - Parse optional `published` query param (default `false` — export all)
  - Set `Content-Type: text/csv; charset=utf-8`
  - Set `Content-Disposition: attachment; filename="categories_export_YYYYMMDD_HHMM.csv"`
  - Call `c.Context().SetBodyStreamWriter` with callback that invokes `service.ExportCSV`
  - Pass `c.UserContext()` for cancellation support
  - On service error, log via zerolog (stream may be partially sent)

---

## Phase 4: Route Registration

**Purpose**: Wire the export endpoint under admin routes.

- [X] T004 [US1] Register `GET /api/v1/categories/export` route on `categoriesAdmin` group in `cmd/api/main.go`
  - Add `categoriesAdmin.Get("/export", categoryHandler.ExportCSV)` after existing admin route registrations
  - Already protected by `authMW` + `RequireAdmin()` middleware on the group

---

## Phase 5: Polish & Validation

**Purpose**: Verify implementation compiles and matches quickstart scenarios.

- [X] T005 [P] Run `go build ./...` from repository root and fix any compilation errors
- [X] T006 [P] Run `go fmt ./internal/modules/categories/...` to ensure consistent formatting
- [X] T007 Validate against quickstart.md: run `go test -v ./internal/modules/categories/...` and confirm no regressions

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Repository)**: No dependencies — start immediately
- **Phase 2 (Service)**: Depends on Phase 1 — needs `ExportBatch` method
- **Phase 3 (Handler)**: Depends on Phase 2 — needs `ExportCSV` service method
- **Phase 4 (Route)**: Depends on Phase 3 — needs handler method
- **Phase 5 (Polish)**: Depends on all phases complete

### Parallel Opportunities

- **Phase 5**: T005, T006, T007 can all run in parallel (independent checks)

---

## Parallel Example: Phase 5 (Polish)

```bash
Parallel batch (all independent checks):
  T005 → go build ./...
  T006 → go fmt ./internal/modules/categories/...
  T007 → go test -v ./internal/modules/categories/...
```

---

## Implementation Strategy

### Incremental Delivery

1. Phase 1: Repository batch query → verify SQL returns correct rows
2. Phase 2: Service streaming logic → verify CSV output format
3. Phase 3: Handler with headers → verify HTTP response
4. Phase 4: Route registration → full endpoint functional
5. Phase 5: Build & validate → production ready

### MVP (Entire Feature)

This is a single user story — complete all phases for the full feature:

1. T001: Repository `ExportBatch` method
2. T002: Service `ExportCSV` method
3. T003: Handler `ExportCSV` method
4. T004: Route registration
5. T005-T007: Build and validate

**STOP and VALIDATE**: `curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/categories/export -o categories.csv` returns valid CSV

---

## Task Summary

**Total Tasks**: 7

**By Phase**:
- Phase 1 (Repository): 1 task
- Phase 2 (Service): 1 task
- Phase 3 (Handler): 1 task
- Phase 4 (Route): 1 task
- Phase 5 (Polish): 3 tasks

**By Story**:
- US1 (Export): 4 implementation tasks
- Polish: 3 validation tasks

**Parallel Tasks**: 3 tasks marked [P] in Phase 5

**Suggested Scope**: All phases (7 tasks) — this is a single feature with no sub-stories

---

## Notes

- All changes confined to existing categories module files — no new files created
- No database migrations required — uses existing `categories` + `category_translations` tables
- Streaming response ensures O(1) memory regardless of category count
- English-only export by design (per spec requirement)
- Context cancellation between batches prevents wasted DB queries on client disconnect
- `encoding/csv` package handles RFC 4180 compliance automatically
- Commit after Phase 4 (endpoint functional) and Phase 5 (validated)
