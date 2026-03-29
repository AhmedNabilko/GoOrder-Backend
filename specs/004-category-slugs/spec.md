# Feature Specification: Immutable Category Slugs

**Feature Branch**: `004-category-slugs`  
**Created**: 2026-03-29  
**Status**: Draft  
**Input**: User description: "Immutable category slugs for SEO and clean frontend routing"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Browse Categories via Clean URLs (Priority: P1)

Shoppers can access category pages using clean, human-readable URLs (e.g., `goorder.com/categories/electronics`) instead of cryptic identifiers. When a user clicks a category link or types a category slug URL, the system displays the correct category with its products.

**Why this priority**: Clean URLs are fundamental for SEO discoverability and user trust. This is the primary value proposition of slugs.

**Independent Test**: Can be fully tested by navigating to a category slug URL and verifying the correct category page loads with its products displayed.

**Acceptance Scenarios**:

1. **Given** a category "Electronics" with slug "electronics" exists, **When** user navigates to `/api/v1/categories/electronics`, **Then** the system returns the Electronics category details
2. **Given** a category with slug "smartphones" exists, **When** user navigates to `/api/v1/categories/smartphones`, **Then** the system returns the Smartphones category details
3. **Given** a category does not exist with slug "nonexistent", **When** user navigates to `/api/v1/categories/nonexistent`, **Then** the system returns a 404 Not Found response

---

### User Story 2 - Admin Creates Category with Auto-Generated Slug (Priority: P1)

When an admin creates a new category and does not provide a custom slug, the system automatically generates a URL-friendly slug from the English category name. The admin receives confirmation with the generated slug.

**Why this priority**: Automatic slug generation ensures consistency and reduces admin workload while maintaining the immutability guarantee.

**Independent Test**: Can be fully tested by creating a category with a name and no slug, then verifying the system generates and persists a proper slug.

**Acceptance Scenarios**:

1. **Given** admin creates category with name "Smart Phones" and no slug, **When** category is created, **Then** system generates slug "smart-phones" and returns 201 Created
2. **Given** admin creates category with name "Home & Garden!" and no slug, **When** category is created, **Then** system generates slug "home-garden" (special characters stripped) and returns 201 Created
3. **Given** admin creates category with name "Test" and no slug, **When** a category with slug "test" already exists, **Then** system generates slug "test-a7x9" with random suffix and returns 201 Created

---

### User Story 3 - Admin Creates Category with Custom Slug (Priority: P2)

An admin can optionally provide a custom slug when creating a category. The system validates uniqueness and rejects duplicates.

**Why this priority**: Gives admins control over URL structure for branding or marketing purposes while maintaining uniqueness constraints.

**Independent Test**: Can be fully tested by creating a category with a custom slug and verifying it is accepted, then attempting to create another with the same slug to verify rejection.

**Acceptance Scenarios**:

1. **Given** no category exists with slug "phones", **When** admin creates category with slug "phones", **Then** system accepts the slug and returns 201 Created
2. **Given** a category already exists with slug "phones", **When** admin creates another category with slug "phones", **Then** system rejects with 409 Conflict

---

### User Story 4 - Slug Immutability on Category Update (Priority: P2)

When an admin updates an existing category, any slug value in the update payload is ignored. The original slug remains permanently unchanged.

**Why this priority**: Immutability is a core business rule that prevents broken URLs and SEO ranking loss. This protection must be enforced at all update operations.

**Independent Test**: Can be fully tested by creating a category, then updating it with a different slug, and verifying the original slug remains unchanged.

**Acceptance Scenarios**:

1. **Given** a category exists with slug "electronics", **When** admin updates the category with slug "gadgets" in the payload, **Then** the slug remains "electronics" and update succeeds
2. **Given** a category exists with slug "electronics" and name "Electronics", **When** admin updates only the name to "Tech Gadgets", **Then** the slug remains "electronics" and the name updates successfully

---

### User Story 5 - Look Up Category by UUID (Priority: P3)

The same category endpoint accepts both UUID and slug identifiers, allowing API consumers to look up categories using either format.

**Why this priority**: Provides flexibility for different API consumers (frontend apps may prefer slugs, internal systems may use UUIDs).

**Independent Test**: Can be fully tested by looking up a category by its UUID through the same endpoint used for slug lookups.

**Acceptance Scenarios**:

1. **Given** a category exists with UUID "550e8400-e29b-41d4-a716-446655440000", **When** user navigates to `/api/v1/categories/550e8400-e29b-41d4-a716-446655440000`, **Then** the system returns the category details

---

### Edge Cases

- If a category name produces an empty slug after sanitization (e.g., "!!!", "&&&"), the system MUST reject creation with a 400 error requiring the admin to provide a manual slug
- If a generated slug exceeds 255 characters, the system MUST truncate at the nearest hyphen boundary (preserving readability)
- If two categories are created simultaneously with the same auto-generated slug, the database unique constraint rejects the second; the service retries with a random suffix
- Multiple consecutive hyphens in a slug are collapsed to a single hyphen during generation

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST store a unique, non-null slug identifier for each category
- **FR-002**: System MUST allow category lookup by slug through the public read endpoint
- **FR-003**: System MUST allow category lookup by UUID through the same public read endpoint
- **FR-004**: System MUST automatically generate a URL-friendly slug from the English category name when no slug is provided during creation
- **FR-005**: System MUST reject category creation with a duplicate slug and return a conflict error
- **FR-006**: System MUST enforce slug immutability by ignoring any slug value in category update requests
- **FR-007**: System MUST generate slugs that are lowercase, contain only alphanumeric characters and hyphens, and have no leading or trailing hyphens
- **FR-008**: System MUST prevent slug collisions by appending a random suffix when auto-generated slugs conflict with existing ones
- **FR-009**: System MUST support existing categories by generating slugs for all records during migration
- **FR-010**: System MUST return a 404 error when looking up a category by a slug or UUID that does not exist or is soft-deleted
- **FR-011**: System MUST reject category creation with a 400 error if the English name produces an empty slug after sanitization, requiring the admin to provide a manual slug
- **FR-012**: System MUST truncate auto-generated slugs to 255 characters at the nearest hyphen boundary when the source name is excessively long

### Key Entities *(include if feature involves data)*

- **Category**: Represents a product classification with a permanent, URL-safe slug identifier. Key attributes include UUID primary key, unique slug (max 255 characters), and multilingual name translations.
- **Category Slug**: The URL-friendly identifier derived from the English category name. Immutable after creation. Examples: "electronics", "home-garden", "smartphones-a7x9".

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can access category pages via clean, readable URLs (e.g., `/categories/electronics`) within 1 second of page load
- **SC-002**: 100% of categories have valid, unique slugs after system migration
- **SC-003**: Admins can create categories with either custom or auto-generated slugs in under 30 seconds
- **SC-004**: Zero broken category URLs due to slug changes (100% immutability compliance)
- **SC-005**: Category lookup by slug resolves correctly in under 500ms for 95% of requests
- **SC-006**: Auto-generated slugs match the source category name accurately (lowercase, hyphenated, sanitized) in 100% of cases

## Assumptions

- Categories already exist in the system with multilingual translations including an English ("en") translation
- The existing category system uses UUIDs as primary keys
- Categories support soft-delete (deleted_at timestamp)
- The system already has authentication and authorization for admin operations
- URL-safe characters are limited to lowercase letters, numbers, and hyphens
- The English translation is always available for slug generation
- The slug maximum length is 255 characters (standard VARCHAR limit)

## Clarifications

### Session 2026-03-29

- Q: How should the system handle a category name that produces an empty slug after sanitization (e.g., "!!!")? → A: Reject creation with a 400 error requiring the admin to provide a manual slug
- Q: How should the system handle a category name that produces a slug longer than 255 characters? → A: Truncate to 255 characters at the nearest hyphen boundary
