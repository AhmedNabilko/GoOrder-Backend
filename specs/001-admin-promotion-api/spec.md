# Feature Specification: Admin Promotion API

**Feature Branch**: `[001-admin-promotion-api]`  
**Created**: 2026-04-17  
**Status**: Draft  
**Input**: User description: "@admin-promotion.md"

## Clarifications

### Session 2026-04-17

- Q: What state transitions are allowed? → A: draft → active → inactive (sequential only)
- Q: Can StartsAt be updated to a past date? → A: Can be updated if the campaign hasn't started yet
- Q: How to handle concurrent updates? → A: Last write wins (no race condition handling)
- Q: Behavior when campaign reaches GlobalLimit? → A: Auto-deactivate campaign when limit reached

---

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Create Promotional Campaign (Priority: P1)

As an Admin, I want to create promotional campaigns so that I can offer discounts and promotions to customers across stores.

**Why this priority**: This is the core functionality that enables admins to manage promotional campaigns. Without this, no promotional campaigns can be created.

**Independent Test**: Can be fully tested by submitting a POST request with valid campaign data and verifying the campaign is created with correct attributes including automatic code generation.

**Acceptance Scenarios**:

1. **Given** I am an authenticated Admin, **When** I submit a valid campaign with English translation name, shipping discount, and future start/end dates, **Then** the campaign is created with OwnerID set to null and returns 201 Created with CampaignResponse
2. **Given** I am an authenticated Admin, **When** I submit a campaign without English translation name, **Then** the system returns 400 Bad Request
3. **Given** I am an authenticated Admin, **When** I submit a campaign with IsCodeBased true but no codes provided, **Then** the system auto-generates a code from the English name
4. **Given** I am an authenticated Admin, **When** I submit a campaign with an invalid StoreID, **Then** the system returns 400 Bad Request

---

### User Story 2 - List Admin Campaigns (Priority: P1)

As an Admin, I want to view all promotional campaigns created by admins so that I can review and manage active promotions.

**Why this priority**: Essential for admins to see what promotions exist and filter them by various criteria.

**Independent Test**: Can be tested by calling GET /admin/campaigns with various filters and verifying only admin-created campaigns (OwnerID is null) are returned.

**Acceptance Scenarios**:

1. **Given** there are existing admin-created campaigns, **When** I request the list with no filters, **Then** I receive a paginated list containing only campaigns where OwnerID is null
2. **Given** there are existing campaigns, **When** I filter by store_id, **Then** only campaigns for that store are returned
3. **Given** there are existing campaigns, **When** I provide a language parameter, **Then** campaign names and descriptions are returned in that language (fallback to English)

---

### User Story 3 - Get Campaign Details (Priority: P1)

As an Admin, I want to retrieve a specific campaign by ID or by promotional code so that I can review its details.

**Why this priority**: Allows admins to view specific campaign information for auditing or modification purposes.

**Independent Test**: Can be tested by requesting campaigns by ID or code and verifying correct response with cached data.

**Acceptance Scenarios**:

1. **Given** a campaign exists, **When** I request it by valid ID, **Then** I receive the CampaignResponse with all details
2. **Given** a campaign does not exist, **When** I request it by ID, **Then** I receive 404 Not Found
3. **Given** a valid code exists, **When** I request by code, **Then** I receive the associated CampaignResponse
4. **Given** an invalid or inactive code, **When** I request by code, **Then** I receive 404 Not Found

---

### User Story 4 - Update Campaign (Priority: P1)

As an Admin, I want to update an existing promotional campaign so that I can modify campaign parameters as needed.

**Why this priority**: Critical for campaign management - allows admins to adjust promotions based on performance or business needs.

**Independent Test**: Can be tested by submitting update requests and verifying changes are applied correctly with cache invalidation.

**Acceptance Scenarios**:

1. **Given** an admin-created campaign exists, **When** I submit valid updates, **Then** the campaign is updated and returns 200 OK with updated CampaignResponse
2. **Given** a campaign exists with OwnerID set (store owner campaign), **When** I attempt to update it, **Then** I receive 403 Forbidden
3. **Given** an admin-created campaign exists, **When** I attempt to set ItemDiscountValue > 0, **Then** I receive 400 Bad Request
4. **Given** an admin-created campaign exists, **When** I update ItemIDs or Codes arrays, **Then** they are replaced with the new values
5. **Given** an admin-created campaign exists, **When** I omit ItemIDs or Codes in the update, **Then** existing values remain unchanged

---

### User Story 5 - Delete Campaign (Priority: P2)

As an Admin, I want to delete a promotional campaign so that I can remove outdated or ineffective promotions.

**Why this priority**: Allows admins to clean up campaigns that are no longer needed, with proper ownership checks.

**Independent Test**: Can be tested by deleting admin-created campaigns and verifying 204 response with cache invalidation.

**Acceptance Scenarios**:

1. **Given** an admin-created campaign exists, **When** I delete it, **Then** I receive 204 No Content and campaign is removed
2. **Given** a campaign with OwnerID set exists, **When** I attempt to delete it, **Then** I receive 403 Forbidden
3. **Given** a non-existent campaign, **When** I attempt to delete it, **Then** I receive 404 Not Found

---

### Edge Cases

- What happens when campaign dates are in the past?
- How does the system handle concurrent updates to the same campaign? → Last write wins
- What happens when auto-generated code creates a duplicate?
- How does the system handle translation requests for unsupported languages?
- What happens when campaign has reached its global usage limit? → Auto-deactivate campaign

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST allow admins to create promotional campaigns with shipping discounts, translations, and optional promo codes
- **FR-002**: System MUST require English translation name for all campaigns
- **FR-003**: System MUST automatically set OwnerID to null for admin-created campaigns
- **FR-004**: System MUST auto-generate promo codes when IsCodeBased is true but no codes are provided
- **FR-005**: System MUST allow listing campaigns filtered by store, discount value, discount type, with pagination support
- **FR-006**: System MUST return campaign names/descriptions in requested language with English fallback
- **FR-007**: System MUST allow admins to retrieve campaigns by ID or by promotional code
- **FR-008**: System MUST allow updates to admin-created campaigns (where OwnerID is null)
- **FR-009**: System MUST reject updates to campaigns owned by store owners (where OwnerID is not null) with 403 Forbidden
- **FR-010**: System MUST reject any attempt to set item discount value > 0 with 400 Bad Request
- **FR-011**: System MUST apply partial updates where only provided fields are modified
- **FR-012**: System MUST invalidate cache upon campaign create, update, or delete
- **FR-013**: System MUST allow any authenticated admin to modify/delete admin-created campaigns (relaxed from strict 1:1 ownership)
- **FR-014**: System MUST enforce state transition rules: draft → active → inactive (sequential only)
- **FR-015**: System MUST allow updating StartsAt if campaign hasn't started yet
- **FR-016**: System MUST auto-deactivate campaign when GlobalLimit is reached

### Key Entities

- **Campaign**: Promotional campaign with shipping discounts, translations, optional codes, and item associations
- **Campaign Translation**: Multi-language support for campaign names and descriptions
- **Campaign Code**: Optional promotional codes with usage limits
- **Store**: Associated store for the campaign

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Admins can successfully create campaigns with valid data in under 2 seconds
- **SC-002**: Campaign list endpoint returns results in under 500ms with pagination
- **SC-003**: 100% of admin-created campaigns have OwnerID set to null
- **SC-004**: All updates to admin campaigns invalidate cache within 100ms
- **SC-005**: Admins can retrieve campaigns by ID or code with 5-minute cache TTL
- **SC-006**: System prevents item discount modifications by admins (0% bypass rate)
- **SC-007**: 100% of campaigns created without codes get auto-generated codes when IsCodeBased is true

## Assumptions

- Existing authentication system will verify admin role
- Redis caching infrastructure is available for campaign caching
- Database schema supports OwnerID as nullable UUID field
- BuildCodes() shared service method already exists for code generation
- MapListToResponse() and ResolveTranslation() utilities exist for list operations
- GetCampaignByID() and GetCampaignByCode() repository methods exist
- InvalidateCampaignCache() method exists for cache management
- ApplyUpdateToModel() method exists for partial updates
