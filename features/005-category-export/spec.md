# Feature Specification: Category CSV Export

**Feature Branch**: `[005-category-export]`  
**Created**: 2026-03-30  
**Status**: Draft  
**Input**: User description: "Category CSV Export for administrators"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Export All Categories (Priority: P1)

As a system administrator, I want to export the complete category catalog to a CSV file so that I can audit the category data and perform bulk analysis.

**Why this priority**: This is the primary use case - administrators need to download category data for external system syncing and auditing.

**Independent Test**: Can be tested by calling the endpoint without parameters and verifying a valid CSV containing all categories is downloaded.

**Acceptance Scenarios**:

1. **Given** the system contains categories in the database, **When** the administrator calls the export endpoint without filters, **Then** all non-deleted categories are exported to CSV with id, name, and slug columns
2. **Given** the database is empty, **When** the administrator calls the export endpoint, **Then** a valid CSV file with only the header row is downloaded (200 OK response)

---

### User Story 2 - Export Only Published Categories (Priority: P2)

As a system administrator, I want to export only active/published categories so that I can generate a list for external systems that should only see published items.

**Why this priority**: This enables filtering for production-use cases where unpublished categories should not be included.

**Independent Test**: Can be tested by calling the endpoint with ?published=true and verifying only published categories are included.

**Acceptance Scenarios**:

1. **Given** the database contains both published and unpublished categories, **When** the administrator calls with ?published=true, **Then** only categories where is_published=true are exported
2. **Given** no categories are published, **When** the administrator calls with ?published=true, **Then** a valid CSV with only header row is downloaded

---

### User Story 3 - Handle Missing Translations Gracefully (Priority: P3)

As a system administrator, I want the export to continue even if some category translations are missing, so that I can still retrieve the data that exists.

**Why this priority**: Prevents export failures due to data inconsistencies; allows partial data retrieval.

**Independent Test**: Can be tested by creating a category without an English name translation and verifying export succeeds with empty name value.

**Acceptance Scenarios**:

1. **Given** a category exists without an English name translation, **When** the export runs, **Then** that category is still exported with an empty name value (no crash)
2. **Given** most categories have translations but a few do not, **When** export runs, **Then** all categories with valid data are exported

---

### Edge Cases

- What happens when network disconnects during large file download? (System halts immediately, frees resources)
- How does system handle category names with commas, quotes, or newlines? (CSV writer wraps in quotes and escapes per RFC 4180)
- What if database query times out during export? (Log partial progress, return partial CSV with error message indicating incomplete export)
- What if database error occurs during export? (Abort immediately, return 500 error with details)

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST provide a GET endpoint at /api/v1/admin/categories/export accessible to authenticated administrators
- **FR-002**: System MUST accept an optional query parameter "published" (boolean) to filter exported categories
- **FR-003**: System MUST return response with Content-Type: text/csv; charset=utf-8 and Content-Disposition: attachment header
- **FR-004**: Exported CSV MUST contain columns: id (UUID), name (English translation), slug (unique string)
- **FR-005**: System MUST use streaming response to avoid buffering entire dataset in memory
- **FR-006**: System MUST fetch categories in batches of 500 rows to prevent query timeouts
- **FR-007**: Missing English translations MUST output empty string (not fail the export)
- **FR-008**: Zero results MUST return 200 OK with CSV containing only header row (not 404)
- **FR-009**: CSV fields containing commas, quotes, or newlines MUST be properly quoted and escaped per RFC 4180

### Key Entities *(include if feature involves data)*

- **Category**: Represents a product category in the system, with id (UUID), slug, and translation relationships
- **CategoryTranslation**: Stores localized fields (name, description) for each category in supported languages (filtered to English only for this export)

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Administrators can download a complete category CSV file within 30 seconds for catalogs up to 100,000 categories
- **SC-002**: System maintains O(1) memory usage regardless of category count during export (streaming)
- **SC-003**: Export completes successfully even when database contains categories with missing translations
- **SC-004**: CSV file downloads correctly in browser with proper filename format (categories_export_YYYYMMDD_HHMM.csv)
- **SC-005**: Operation generates logs with row counts, duration, and error messages for observability

## Clarifications

### Session 2026-03-30

- Q: Should the export operation emit logging/metrics for observability? → A: Basic logging (success/failure, row counts, duration, error messages)
- Q: How should database query timeouts be handled? → A: Fixed timeout with graceful failure - log partial progress, return partial CSV with error message
- Q: Which scope boundaries should be explicitly documented? → A: Parent/child hierarchy not included (flat export only)
- Q: How should database errors during export be handled? → A: Abort export immediately, return error response (500) with details

## Out of Scope

- Parent/child category hierarchy relationships (flat export only)
- Arabic translations (English-only as per spec)

## Assumptions

- Existing JWT authentication and admin role authorization system will be reused
- Category translation table already exists with lang field
- HTTP streaming capabilities are available in the web framework
- Database supports server-side cursors for batched queries
- Network disconnection during streaming is handled via context cancellation