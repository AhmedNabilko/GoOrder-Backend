# Feature Specification: City Module with Multi-Language Support

**Feature Branch**: `001-city-module`
**Created**: 2026-03-10
**Status**: Draft
**Input**: User description: "i want to create the city module, city support multi-language like the categories module, also all returned from the backend are translated like the categories. each city have name, description, image(no upload just link), country_code, country_name, currency_code, latitude, longitude, boundary_polygon, status(default true), is_delivery_enabled(default true), base_delivery_fee, service_fee_rate, support_phone. also i want to create an endpoint so the user send his lat/long and send back if we deliver to his location or not and enable search with any lang with one search param"

---

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Browse Cities in Preferred Language (Priority: P1)

A customer opens the app and wants to see available cities in their native language. The system returns city names and descriptions translated into the language requested by the client (e.g., Arabic, English, French). This mirrors the same behavior as the categories module.

**Why this priority**: Core value proposition — without translated city data the feature is unusable for non-English speakers.

**Independent Test**: Can be tested by requesting a list of cities with a language header set to Arabic and verifying that name and description are returned in Arabic.

**Acceptance Scenarios**:

1. **Given** cities exist with translations, **When** a client requests the city list with `Accept-Language: ar`, **Then** each city's name and description are returned in Arabic.
2. **Given** a city has no translation for the requested language, **When** a client requests that language, **Then** the system falls back to the default language (English) for missing fields.
3. **Given** no language header is provided, **When** a client requests cities, **Then** the system returns data in the default language.

---

### User Story 2 - Check Delivery Availability by Location (Priority: P1)

A customer wants to know whether the service delivers to their current GPS location. They send their latitude and longitude to the system and receive a clear yes/no answer along with relevant city details if delivery is available.

**Why this priority**: This is a critical user-facing feature that gates whether the rest of the ordering flow can proceed.

**Independent Test**: Can be tested by submitting coordinates known to be inside a city's boundary polygon and verifying the response indicates delivery is available with correct city details, and by submitting coordinates outside all city boundaries to confirm a "not available" response.

**Acceptance Scenarios**:

1. **Given** a city exists with `is_delivery_enabled = true` and a defined boundary, **When** a user submits coordinates inside that boundary, **Then** the system responds that delivery is available and returns: a delivery-available flag, the city's translated name, `base_delivery_fee`, `service_fee_rate`, `support_phone`, and `currency_code`.
2. **Given** the user's coordinates are outside all defined city boundaries, **When** the user submits their location, **Then** the system responds that delivery is not available.
3. **Given** a city exists but `is_delivery_enabled = false`, **When** a user submits coordinates inside that city's boundary, **Then** the system responds that delivery is not available.
4. **Given** a city exists but `status = false` (inactive), **When** a user submits coordinates inside that city's boundary, **Then** the system treats the city as non-existent and responds that delivery is not available.

---

### User Story 3 - Search Cities Across Languages (Priority: P2)

An administrator or customer wants to search for a city using a single search term that works regardless of which language the city name or description was entered in (e.g., searching "القاهرة" or "Cairo" both return the same city).

**Why this priority**: Improves discoverability and usability for multilingual teams and users.

**Independent Test**: Can be tested by searching with an Arabic term that matches a city's Arabic translation and verifying the correct city is returned; then searching the same city's English name and verifying the same result.

**Acceptance Scenarios**:

1. **Given** a city has an English name "Cairo" and an Arabic name "القاهرة", **When** a user searches with the term "Cairo", **Then** the city is returned in the response list.
2. **Given** the same city above, **When** a user searches with the term "القاهرة", **Then** the same city is returned in the response list.
3. **Given** no city matches the search term, **When** a user submits a search, **Then** the system returns an empty list with no error.
4. **Given** a search term is provided, **When** results are returned, **Then** city data is translated into the language specified by the client's language header.

---

### User Story 4 - Manage Cities (Admin) (Priority: P2)

An administrator can create, update, and delete cities along with their multi-language translations.

**Why this priority**: Cities must be manageable without a database migration each time content changes.

**Independent Test**: Can be tested by creating a new city with translations, retrieving it to verify the data, updating a field, and then deleting it.

**Acceptance Scenarios**:

1. **Given** an admin provides all required city fields with at least one language translation, **When** they create the city, **Then** the city is persisted and retrievable.
2. **Given** an existing city, **When** an admin updates its translations or fields, **Then** the changes are reflected in subsequent reads.
3. **Given** an existing city, **When** an admin deletes it, **Then** it no longer appears in any listing or search.

---

### Edge Cases

- A city with an empty or missing `boundary_polygon` is treated as non-deliverable during a delivery check — it is skipped and the response indicates delivery is not available.
- Invalid, non-numeric, or out-of-range latitude/longitude values submitted to the delivery check endpoint are treated as "delivery not available" — no error is returned.
- How does the system handle a city with `status = false` — is it hidden from all endpoints or only delivery?
- What happens if two cities have overlapping boundary polygons and the user's location falls in the overlap?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST store each city with the following attributes (city `name` in the default language must be unique across all cities): `name` (translated), `description` (translated), `image` (URL link), `country_code`, `country_name`, `currency_code`, `latitude`, `longitude`, `boundary_polygon`, `status` (default: true), `is_delivery_enabled` (default: true), `base_delivery_fee`, `service_fee_rate`, `support_phone`.
- **FR-002**: The system MUST support multi-language translations for city `name` and `description`, following the same pattern used by the categories module.
- **FR-003**: All city responses returned to clients MUST include translated `name` and `description` based on the client's requested language.
- **FR-004**: The system MUST fall back to the default language (English) when a translation is not available for the requested language.
- **FR-005**: The system MUST expose an endpoint that accepts a user's `latitude` and `longitude` and returns whether delivery is available at that location. When delivery is available, the response MUST include: a delivery-available flag, the matched city's translated `name`, `base_delivery_fee`, `service_fee_rate`, `support_phone`, and `currency_code`. When delivery is not available, only the flag is returned.
- **FR-006**: The delivery availability check MUST use the city's `boundary_polygon` to determine if the submitted coordinates fall within a city's service area.
- **FR-007**: The delivery availability endpoint MUST return a negative result if the matched city has `is_delivery_enabled = false` or `status = false`.
- **FR-008**: If the coordinates fall outside all defined city boundaries, the delivery availability endpoint MUST indicate that delivery is not available.
- **FR-015**: If the submitted `latitude` or `longitude` values are non-numeric or outside valid ranges (latitude: −90 to 90, longitude: −180 to 180), the delivery check endpoint MUST return a "delivery not available" response with no error.
- **FR-014**: A city with an empty or missing `boundary_polygon` MUST be skipped during delivery checks and MUST NOT be matched as a deliverable location.
- **FR-009**: The system MUST expose a search endpoint that accepts a single search parameter and matches cities by `name` or `description` across all stored language translations.
- **FR-010**: Search results MUST be returned translated into the client's requested language.
- **FR-011**: Only cities with `status = true` MUST be returned in public listing and search endpoints.
- **FR-012**: The system MUST expose CRUD endpoints for managing cities and their translations (create, read, update, delete). These endpoints MUST be protected using the same middleware and role guard applied to category admin endpoints.
- **FR-013**: When two cities have overlapping boundary polygons, the system MUST return the first matched city (smallest bounding area takes priority); this behavior is considered acceptable for the current scope.

### Key Entities

- **City**: Represents a serviceable geographic area. Attributes: image URL, country code, country name, currency code, center coordinates (latitude/longitude), boundary polygon (geographic shape), operational status, delivery enablement flag, base delivery fee, service fee rate, support phone number.
- **City Translation**: A language-specific record linked to a City, containing translated name and description for a given locale code (e.g., `en`, `ar`). The default-language (English) `name` value MUST be unique across all cities.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users receive city names and descriptions in their requested language for 100% of cities that have that language's translation stored.
- **SC-002**: Users receive a fallback English response for 100% of cities where their requested language translation is missing.
- **SC-003**: The delivery availability check correctly identifies whether a given coordinate is inside a city boundary with no false positives or false negatives for valid polygon data.
- **SC-004**: A single search query returns matching cities regardless of which language the query term is written in.
- **SC-005**: All city listing, search, and delivery-check endpoints respond within acceptable performance thresholds under typical load (consistent with the categories module baseline).
- **SC-006**: Administrators can create, update, and delete cities without downtime or data loss.

## Clarifications

### Session 2026-03-10

- Q: Who can access city CRUD (admin) endpoints and how is access controlled? → A: Same middleware/role guard already used for category admin endpoints.
- Q: What should happen when a city's boundary_polygon is empty or not set during a delivery check? → A: Treat city as non-deliverable — skip it and return "delivery not available".
- Q: What data is returned when delivery is available at the user's location? → A: Flag + key city fields: translated name, base_delivery_fee, service_fee_rate, support_phone, currency_code.
- Q: Is there a uniqueness constraint on city data? → A: City name must be unique per default language (no two cities share the same English name).
- Q: What happens when the user submits invalid or out-of-range lat/long to the delivery check endpoint? → A: Silently treat as "delivery not available" with no error.

## Assumptions

- The multi-language translation mechanism (storage schema, language negotiation strategy, and fallback logic) is identical to the one used in the categories module. No new mechanism needs to be designed.
- `boundary_polygon` is stored as a list of coordinate pairs defining a closed polygon. Point-in-polygon logic is sufficient for delivery area checks (no complex GIS library required unless the project already uses one).
- When coordinates fall inside multiple overlapping city boundaries, the first matched city is returned. This edge case is considered acceptable for V1.
- `image` is stored as a plain URL string; there is no file upload capability in scope.
- Admin endpoints for city management use the same middleware and role guard already applied to category admin endpoints. No separate permission model is needed.
- `country_code` and `country_name` are stored as plain strings (no validation against an external country registry required).
- `currency_code` is stored as a plain string (e.g., "USD", "EGP"); no currency conversion logic is in scope.
- `status = false` hides a city from all public-facing endpoints (listing, search, delivery check).
