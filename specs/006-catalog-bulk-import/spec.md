# Feature Specification: Catalog Bulk Import API

**Feature Branch**: `006-catalog-bulk-import`  
**Created**: 2026-04-01  
**Status**: Draft  
**Input**: User description: "Catalog Bulk Import API for importing menu items, modifier groups, modifier values, and translations via CSV files with image proxying to S3"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Admin Imports Complete Catalog (Priority: P1)

An admin can upload four CSV files to bulk import a store's entire catalog: menu items, modifier groups, modifier values, and translations. The system validates all data, downloads and stores product images, and creates all records in a single atomic operation.

**Why this priority**: This is the primary value proposition — enabling admins to quickly onboard or update a store's menu catalog without manual data entry.

**Independent Test**: Can be fully tested by uploading four valid CSV files and verifying all menu items, modifiers, and translations are created correctly with images stored.

**Acceptance Scenarios**:

1. **Given** an admin uploads four valid CSV files for a store, **When** the import is processed, **Then** all new menu items, modifier groups, modifier values, and translations are created and the response returns a detailed summary with counts by entity type, list of skipped handles, and list of failed image URLs
2. **Given** an admin uploads CSV files with image URLs, **When** the import is processed, **Then** images are downloaded from the external URLs and stored in the system's storage, with the new URLs saved against the menu items
3. **Given** an admin uploads CSV files where items reference categories that exist, **When** the import is processed, **Then** items are correctly associated with their categories
4. **Given** an admin uploads CSV files where some image URLs are broken or invalid, **When** the import is processed, **Then** the system skips those images, completes the import for all valid records, and reports the failed image URLs in the response
5. **Given** an admin uploads CSV files containing handles that already exist in the database, **When** the import is processed, **Then** the system skips those existing handles, inserts only new ones, and lists all skipped handles in the response

---

### User Story 2 - Admin Receives Detailed Validation Errors (Priority: P1)

When CSV data contains validation errors, the admin receives a structured error response that pinpoints the exact file, row, handle, and issue. This allows the admin to correct their CSVs and re-upload without guessing.

**Why this priority**: Without precise error reporting, admins would waste significant time debugging import failures, leading to poor user experience and adoption resistance.

**Independent Test**: Can be fully tested by uploading CSV files with known errors and verifying the response includes specific file, row, handle, and issue details for each error.

**Acceptance Scenarios**:

1. **Given** an item references a `category_slug` that does not exist in the database, **When** the import is validated, **Then** the response includes an error specifying the file, row, handle, and the missing category slug
2. **Given** a modifier value references a `group_handle` not present in the uploaded `modifier_groups.csv`, **When** the import is validated, **Then** the response includes an error identifying the invalid reference
3. **Given** a menu item or modifier is missing a required English translation, **When** the import is validated, **Then** the response includes an error specifying which handle lacks an `en` translation
4. **Given** multiple validation errors exist across different CSV files, **When** the import is validated, **Then** the response includes all errors in a single structured payload rather than failing on the first error

---

### User Story 3 - Admin Upload Fails Due to Authorization (Priority: P2)

When a non-admin user (store owner, driver, or customer) attempts to import catalog data, the system rejects the request with a forbidden response.

**Why this priority**: Catalog imports are sensitive operations that can overwrite existing data; strict authorization prevents unauthorized bulk changes.

**Independent Test**: Can be fully tested by attempting an import with a non-admin user token and verifying a 403 Forbidden response.

**Acceptance Scenarios**:

1. **Given** a store owner user attempts to import catalog data, **When** the request is received, **Then** the system returns 403 Forbidden
2. **Given** a customer user attempts to import catalog data, **When** the request is received, **Then** the system returns 403 Forbidden

---

### User Story 4 - Admin Receives Payload Too Large Error (Priority: P2)

When the combined size of uploaded CSV files exceeds the configured limit, the system rejects the request before processing begins.

**Why this priority**: Prevents server resource exhaustion and provides clear feedback so the admin can split large imports into smaller batches.

**Independent Test**: Can be fully tested by uploading CSV files exceeding the size limit and verifying a 413 Payload Too Large response.

**Acceptance Scenarios**:

1. **Given** the combined CSV file size exceeds 15MB, **When** the import is attempted, **Then** the system returns 413 Payload Too Large before any validation or processing

---

### Edge Cases

- If a CSV contains duplicate handles within the same file, the import must fail validation with a descriptive error identifying the duplicate
- If an image URL returns a non-image file or an HTTP error, the system skips that image, continues the import, and reports the failed image(s) in the response
- If the store specified in the URL does not exist, the system must return a 404 Not Found
- If a `modifier_type` value is not strictly `Variant` or `Option`, validation must fail
- If `max_select` is less than `min_select` in a modifier group, validation must fail
- If `price_base` is negative, validation must fail
- If a `lang` code in translations is not a valid ISO code, validation must fail
- If an optional `price_compare_at` is provided but is not greater than `price_base`, the system should accept it but this may be flagged as a warning
- If a handle in the import payload already exists in the database for the target store, the system silently skips that record and continues processing the remaining new handles
- If an import request is received while another import is already in progress for the same store, the system rejects the second request with 409 Conflict

## Clarifications

### Session 2026-04-01

- Q: What should happen when an admin imports data for a store that already has existing catalog items? → A: Append only — insert only new handles, skip any that already exist (no updates)
- Q: How should the system handle partial image download failures within an otherwise valid import? → A: Skip failed images, continue import, report which images failed in the response
- Q: How should the system handle concurrent import requests for the same store? → A: Reject second import while one is in progress for the same store (409 Conflict)
- Q: What level of detail should the success response include? → A: Full detail — breakdown by entity type, list of skipped handles, list of failed images

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST accept four CSV files: `file_items`, `file_groups`, `file_values`, `file_translations`
- **FR-002**: System MUST restrict the import endpoint to users with the admin role only, rejecting all other roles with 403 Forbidden
- **FR-003**: System MUST validate that the target store exists before processing the import
- **FR-004**: System MUST validate that all `category_slug` values in items.csv match existing categories in the database
- **FR-005**: System MUST validate that all relational handles (`item_handle`, `group_handle`, `reference_handle`) resolve to a primary `handle` defined within the uploaded payload
- **FR-006**: System MUST enforce that every unique handle across items, modifier groups, and modifier values has at least one translation row with `lang = 'en'` in the translations file
- **FR-007**: System MUST accept Arabic (`ar`) translations as optional but not required
- **FR-008**: System MUST download images from provided `image_url` values and store them in the system's cloud storage
- **FR-009**: System MUST save the resulting storage URLs as primary images associated with the corresponding menu items
- **FR-010**: System MUST execute all database insertions (items, groups, values, translations, image records) as a single atomic transaction, rolling back entirely on any failure
- **FR-011**: System MUST return a structured error response with file name, row number, handle, and issue description when validation fails
- **FR-012**: System MUST return all validation errors in a single response rather than failing on the first error encountered
- **FR-013**: System MUST enforce a maximum combined CSV payload size of 15MB, returning 413 if exceeded
- **FR-014**: System MUST validate that `handle` values are unique within their respective CSV files
- **FR-015**: System MUST validate that `modifier_type` is strictly `Variant` or `Option`
- **FR-016**: System MUST validate that `max_select` is greater than or equal to `min_select` in modifier groups
- **FR-017**: System MUST validate that `price_base` is greater than or equal to 0
- **FR-018**: System MUST validate that `sort_order` values are greater than or equal to 0
- **FR-019**: System MUST return 201 Created with a detailed summary including: breakdown of created entities by type (items, groups, values, translations), list of skipped handles, and list of failed image URLs
- **FR-020**: System MUST return 500 Internal Server Error for transaction failures, storage upload failures, or unhandled exceptions
- **FR-021**: System MUST skip any handle that already exists in the database for the target store and only insert new handles (append-only behavior)
- **FR-022**: System MUST skip any image that fails to download or is not a valid image file, continue the import, and include the list of failed image URLs in the response
- **FR-023**: System MUST reject an import request with 409 Conflict if another import is already in progress for the same store

### Key Entities *(include if feature involves data)*

- **Menu Item**: The core catalog entity with a semantic handle, base price, optional compare-at price, active status, sort order, optional category association, and optional image URL
- **Modifier Group**: A container for options or variants attached to a menu item, with type (Variant/Option), min/max selection constraints, and sort order
- **Modifier Value**: A specific choice within a modifier group, with price adjustment (positive, negative, or zero), availability status, and sort order
- **Translation**: A localized name and optional description for any handle (item, group, or value) in a specific language code
- **Menu Item Image**: A stored image URL associated with a menu item, marked as primary when imported from an external source

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Admins can successfully import a catalog of up to 1,000 items with all modifiers and translations in under 60 seconds
- **SC-002**: 100% of validation errors are reported with specific file, row, handle, and issue details in a single response
- **SC-003**: Zero partial database imports occur — either all data records are created or none are (100% transactional atomicity for database writes; image download failures are excluded from this atomicity)
- **SC-004**: Image proxying completes for up to 500 images within the import processing time
- **SC-005**: Non-admin users receive a forbidden response within 200ms of attempting an import
- **SC-006**: Imports exceeding the size limit are rejected immediately before any processing begins
- **SC-007**: 100% of imported menu items have at least one English translation associated with them

## Assumptions

- The system already has categories created in the database before import
- The store exists and is properly configured before catalog import is attempted
- The system's cloud storage is configured and accessible for image uploads
- Image URLs provided in CSV are publicly accessible without authentication
- The system uses standard ISO 639-1 language codes for translation language identifiers
- The `handle` field serves as a temporary semantic identifier during import and is not persisted as a database field — it is only used to resolve relationships within the CSV payload
- Combined CSV size limit of 15MB applies to the sum of all four files
- Image processing (download and upload) occurs before the database transaction opens to ensure atomicity
- The system supports concurrent image downloading to optimize performance
