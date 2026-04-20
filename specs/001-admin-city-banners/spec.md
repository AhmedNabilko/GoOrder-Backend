# Feature Specification: Admin City Banners

**Feature Branch**: `001-admin-city-banners`  
**Created**: 2026-04-19  
**Status**: Draft  
**Input**: User description: "i want to create a new module for banners, only admin and create banners and assign for a city, banner can have image, action, heading, description, overlay color, all are optional. make sure to follow the same localization used in other modules. also all endpoints should be added to the swagger docs with examples and upload image in the same endpoint for create not a seperate endpoint invstigate how the bunny upload images works, also all api messages should be translated"

## Clarifications

### Session 2026-04-19

- Q: How many banners can a city have concurrently? -> A: A city can have multiple banners at the same time, and the UI will use a carousel.
- Q: How should carousel ordering be defined? -> A: Admin-defined order is supported per city, and order is optional.
- Q: How should banner removal work? -> A: Support active/inactive status, with delete still allowed.
- Q: What minimum banner content is required? -> A: At least one of image or heading is required.
- Q: What is the banner action format? -> A: `action` is an optional URL/deep link string.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Admin creates city banner in one step (Priority: P1)

As an administrator, I can create a banner for a selected city in a single create action, including optional text, optional action target, optional overlay color, and optional image, so that campaigns can be launched quickly without separate media upload steps.

**Why this priority**: This is the core business capability and delivers immediate operational value for city-specific marketing.

**Independent Test**: Can be fully tested by creating banners for a city with different optional field combinations (with and without image) and confirming each banner is saved and retrievable.

**Acceptance Scenarios**:

1. **Given** an authenticated admin user and an existing city, **When** the admin creates a banner with city assignment and heading only, **Then** the system creates the banner successfully.
2. **Given** an authenticated admin user and an existing city, **When** the admin creates a banner with image, action, heading, description, and overlay color in the same request, **Then** the system creates the banner and links the stored image to that banner.
3. **Given** an authenticated non-admin user, **When** the user attempts to create a banner, **Then** the request is denied with a localized authorization error.

---

### User Story 2 - Admin manages banner lifecycle per city (Priority: P2)

As an administrator, I can view, update, and remove city-assigned banners so that banner content stays current and relevant per location.

**Why this priority**: Once creation exists, lifecycle management is required to keep content accurate and avoid stale campaigns.

**Independent Test**: Can be fully tested by creating a banner, updating selected fields, listing banners by city, and deleting a banner, then verifying result consistency.

**Acceptance Scenarios**:

1. **Given** an authenticated admin user and existing banners, **When** the admin lists banners for a city, **Then** only banners assigned to that city are returned.
2. **Given** an authenticated admin user, **When** the admin updates one or more optional banner fields, **Then** only submitted fields are changed and other existing values remain intact.
3. **Given** an authenticated admin user, **When** the admin deletes a banner, **Then** the banner no longer appears in active banner listings.

---

### User Story 3 - API consumers get localized and documented banner APIs (Priority: P3)

As an API consumer, I can use complete banner endpoint documentation with request/response examples and receive localized API messages, so that integration is fast and behavior is predictable across supported languages.

**Why this priority**: Documentation and translated messages reduce integration time and support overhead while aligning with existing platform localization standards.

**Independent Test**: Can be fully tested by reviewing published API documentation for every banner endpoint and validating that success/error messages return in supported languages.

**Acceptance Scenarios**:

1. **Given** published API documentation, **When** a developer opens any banner endpoint, **Then** the endpoint includes clear request and response examples for typical and validation-error cases.
2. **Given** a banner API request in each supported language context, **When** the operation succeeds or fails, **Then** the returned user-facing message is translated using the same localization pattern used by existing modules.

---

### Edge Cases

- Admin submits a create request with both image and heading omitted; request fails with a localized validation message.
- Admin submits an image that cannot be processed by the existing platform image-storage workflow; request fails with a localized actionable error and no partial banner record is created.
- Admin references a city that does not exist or is not eligible for banner assignment; request fails with localized validation feedback.
- Admin provides an invalid overlay color format; request fails with localized validation feedback.
- Admin updates a banner by explicitly clearing optional fields (for example heading or action); system persists the cleared values correctly.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST provide a dedicated banner management capability where only administrators can create, read, update, and delete banners.
- **FR-002**: The system MUST require each banner to be assigned to exactly one city at creation time.
- **FR-003**: The system MUST allow banner fields (image, action, heading, description, and overlay color) to be optional individually, while enforcing cross-field validation rules.
- **FR-004**: The system MUST accept banner image upload within the same create-banner request, without requiring a separate image-upload operation.
- **FR-005**: The system MUST store banner images through the same established media-storage workflow already used elsewhere in the platform.
- **FR-006**: The system MUST support create, list, retrieve, update, and delete endpoints for banners, with list capabilities that support city-based retrieval.
- **FR-007**: The system MUST apply the platform's existing localization pattern for banner-related content and messages, including success, validation, authorization, and not-found responses.
- **FR-008**: The system MUST provide translated API messages for all banner endpoint responses in all currently supported languages.
- **FR-009**: The system MUST publish all banner endpoints in API documentation, and each endpoint MUST include at least one valid request example and representative success and error response examples.
- **FR-010**: The system MUST prevent unauthorized roles from performing any banner management action and return a localized access-denied message.
- **FR-011**: The system MUST validate city assignment, `action` as a URL/deep link string format, and overlay color format before saving changes, and return localized validation messages for invalid input.
- **FR-012**: The system MUST allow multiple banners to be assigned to the same city concurrently so client applications can present them as a carousel.
- **FR-013**: The system MUST support an optional admin-defined display order for banners within a city.
- **FR-014**: The system MUST support active and inactive banner status management, while still allowing administrators to delete banners when needed.
- **FR-015**: The system MUST return only active banners in end-user city banner retrievals unless an administrative listing explicitly requests otherwise.
- **FR-016**: The system MUST require at least one of `image` or `heading` when creating or updating a banner.

### Key Entities *(include if feature involves data)*

- **Banner**: Promotional content item assigned to a city; includes optional image, optional URL/deep link action, optional heading, optional description, optional overlay color, optional display order, active/inactive status, and audit timestamps.
- **City**: Geographic target for banner visibility; each banner references one city.
- **Localized Message**: User-facing response text returned by banner endpoints in the active language context for success and error outcomes.

### Assumptions

- Supported languages for banner messages match the same language set already enabled by the platform.
- When optional display order is omitted, ordering follows the platform's default listing behavior.
- Action value is an optional URL/deep link string.
- City-facing clients are expected to consume city banners as a multi-item carousel experience.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of banner management endpoints reject non-admin access and return a localized authorization message.
- **SC-002**: Administrators can create a city banner in one request with at least a 95% first-attempt success rate during acceptance testing, as long as at least one of image or heading is provided.
- **SC-003**: 100% of banner endpoint responses provide translated user-facing messages in each supported language context.
- **SC-004**: 100% of banner endpoints are present in published API documentation with complete request/response examples for successful and invalid requests.
- **SC-005**: In UAT, at least 90% of integrators report they can complete banner API integration tasks without clarification beyond the published documentation.
