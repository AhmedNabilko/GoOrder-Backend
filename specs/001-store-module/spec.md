# Feature Specification: Store Module

**Feature Branch**: `001-store-module`  
**Created**: 2026-03-18  
**Status**: Draft  
**Input**: User description: "I want to implement Store Module (Week 6) which is sprint 6 in sprint_plan.md file. Take a look at the codebase and plan this feature."

## Clarifications

### Session 2026-03-18

- Q: Image upload maximum file size (affects storage costs, UX) → A: 5 MB maximum (Option B)
- Q: Default behavior for stores without operating hours → A: Keep as optional display-only data (Option B) - Operating hours shown to customers but availability controlled solely by is_open flag
- Q: Old image handling when replacing logo/cover → A: Delete old image from storage (Option A)
- Q: Pagination defaults for store search results → A: 20 default, 100 max (Option B)
- Q: Store rejection notification method → A: In-app only (Option A)

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Store Owner Registration (Priority: P1)

A store owner needs to register their business on the platform to start accepting orders. They provide essential business information including name, location, contact details, and category. The store enters a pending approval status awaiting admin review.

**Why this priority**: This is the absolute foundation - without the ability to create stores, the entire delivery platform cannot function. This is the entry point for the supply side of the marketplace.

**Independent Test**: Can be fully tested by a user upgrading their role to store_owner, submitting store registration with bilingual information, and verifying the store appears in the database with "pending" status. Delivers the value of onboarding new stores to the platform.

**Acceptance Scenarios**:

1. **Given** a user has store_owner role, **When** they submit store registration with valid bilingual data (English/Arabic names, address, coordinates, phone, category), **Then** the store is created with "pending" status and owner receives confirmation
2. **Given** a user submits store registration, **When** required fields (name, phone, address, coordinates, category) are missing, **Then** registration fails with clear validation error messages
3. **Given** a user submits store registration with invalid coordinates, **When** latitude/longitude are out of valid range, **Then** registration fails with geolocation validation error
4. **Given** a store owner already has a registered store, **When** they attempt to create another store, **Then** the system prevents duplicate store creation for the same owner

---

### User Story 2 - Store Profile Management (Priority: P1)

Store owners need to update their store information including business details, operating hours (optional display-only), delivery settings, and contact information. Changes should support both English and Arabic content for bilingual customers.

**Why this priority**: Stores must be able to keep their information current (hours, fees, contact details) to maintain accurate customer expectations. This directly impacts customer experience and trust.

**Independent Test**: Can be tested by a store owner logging in, navigating to their store profile, updating various fields (hours, delivery fee, minimum order), and verifying changes persist and display correctly in both languages.

**Acceptance Scenarios**:

1. **Given** a store owner is authenticated, **When** they update store details (name, description, phone, email), **Then** changes are saved and reflected in both public and owner views
2. **Given** a store owner sets operating hours, **When** they specify open/close times and closed days for each weekday, **Then** hours are saved as informational data for customer display (availability is controlled by is_open flag only)
3. **Given** a store owner updates delivery settings, **When** they change delivery radius, delivery fee, minimum order, or estimated delivery time, **Then** new settings apply to future orders
4. **Given** a store owner attempts to modify another owner's store, **When** they try to access or update it, **Then** the system denies access with authorization error

---

### User Story 3 - Store Discovery & Search (Priority: P1)

Customers need to find stores by searching, filtering by category, location proximity, and other criteria. Results should be relevant, display in the customer's language, and show essential information like ratings and delivery details.

**Why this priority**: Store discovery is the primary customer entry point - without effective search, customers cannot find stores to order from. This is essential for the demand side of the marketplace.

**Independent Test**: Can be tested by searching for stores with various filters (text search, category, location radius), verifying results are relevant, localized, and sorted correctly (by distance, rating, or name).

**Acceptance Scenarios**:

1. **Given** a customer searches for stores, **When** they provide search text, **Then** system returns stores matching name or description in customer's language
2. **Given** a customer filters by category, **When** they select a category (restaurant, pharmacy, grocery, etc.), **Then** only stores in that category are displayed
3. **Given** a customer provides location coordinates and radius, **When** they search for nearby stores, **Then** system returns stores within specified radius sorted by distance
4. **Given** a customer filters by minimum rating, **When** they set rating threshold, **Then** only stores meeting or exceeding the rating are shown
5. **Given** a customer wants only open stores, **When** they enable "open now" filter, **Then** only stores with is_open flag set to true appear (operating hours are informational only)

---

### User Story 4 - Store Status Management (Priority: P2)

Administrators need to review pending store registrations and approve, reject, or suspend stores. Store owners need to toggle their store between open and closed states for operational control.

**Why this priority**: Quality control through admin approval ensures only legitimate businesses join the platform. Daily open/close toggle gives owners operational flexibility. However, this can be partially automated or deferred in MVP.

**Independent Test**: Can be tested by admin reviewing pending stores and changing status to approved/rejected, and by store owners toggling their approved stores between open/closed states during business hours.

**Acceptance Scenarios**:

1. **Given** a new store registration exists with "pending" status, **When** admin reviews and approves it, **Then** store status becomes "approved" and appears in customer searches
2. **Given** a pending store registration, **When** admin rejects it with reason, **Then** store status becomes "rejected" and rejection reason is stored for owner to view in-app
3. **Given** an approved store, **When** admin suspends it for policy violations, **Then** store status becomes "suspended" and is hidden from customer searches
4. **Given** a store owner with approved store, **When** they toggle store to "open", **Then** is_open flag is set and store appears in "open now" searches
5. **Given** a store is currently open, **When** owner toggles to "closed", **Then** is_open flag is cleared and store no longer appears in "open now" searches
6. **Given** a store with "pending" or "rejected" status, **When** owner attempts to toggle open, **Then** system prevents action and requires approval first

---

### User Story 5 - Store Image Management (Priority: P2)

Store owners need to upload logo and cover images to make their store visually appealing and recognizable. Images should be stored securely and optimized for web delivery.

**Why this priority**: Visual branding significantly improves customer engagement and store recognition, but basic store functionality can work without images initially.

**Independent Test**: Can be tested by a store owner uploading logo and cover images, verifying they are stored in cloud storage, and checking they display correctly in store profile and search results.

**Acceptance Scenarios**:

1. **Given** a store owner wants to add branding, **When** they upload a logo image (JPG/PNG), **Then** image is uploaded to cloud storage and logo URL is saved to store profile
2. **Given** a store owner uploads a cover image, **When** the image meets validation criteria (format, size), **Then** image is stored and cover URL is updated
3. **Given** a store owner uploads an invalid image, **When** file format is unsupported or size exceeds 5 MB, **Then** upload fails with clear validation error
4. **Given** a store already has a logo or cover, **When** owner uploads a new image, **Then** old image is deleted from cloud storage and replaced with the new image URL

---

### User Story 6 - Multilingual Store Content (Priority: P1)

All store information (name, description, category names) must be available in both English and Arabic. Customers see content in their preferred language automatically.

**Why this priority**: This is a core requirement for the target market (MENA region). Without Arabic support, the platform cannot serve its primary customer base effectively.

**Independent Test**: Can be tested by creating a store with English and Arabic content, then viewing the store as different users with language preferences set to "en" and "ar", verifying correct language content displays.

**Acceptance Scenarios**:

1. **Given** a store owner registers a store, **When** they provide name and description in both English and Arabic, **Then** both language versions are stored
2. **Given** a customer with English preference views stores, **When** they browse or search, **Then** store names and descriptions display in English
3. **Given** a customer with Arabic preference views stores, **When** they browse or search, **Then** store names and descriptions display in Arabic
4. **Given** store categories exist, **When** displayed to customers, **Then** category names appear in customer's language preference

---

### Edge Cases

- What happens when a store owner provides coordinates that place the store far from the stated city or address?
- How does the system handle a store with no operating hours specified?
- What happens when a customer searches with coordinates outside any store's delivery radius?
- How does the system behave when a store's category is deleted or deactivated?
- What happens if a store owner uploads an image exceeding 5 MB or a corrupted file?
- How does the system handle a store owner attempting to set a negative delivery fee or minimum order?
- What happens when operating hours overlap midnight (e.g., open 22:00, close 02:00) - are these purely informational?
- How does the system handle concurrent store status changes (owner toggles open while admin suspends)?
- What happens when a store is deleted - should it be soft-deleted to preserve order history?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST allow users with store_owner role to create a store with bilingual name (English/Arabic), description, category, phone, email, address, city, state, country, postal code, and geolocation coordinates
- **FR-002**: System MUST validate phone numbers in international format (E.164), email addresses, and geolocation coordinates (latitude -90 to 90, longitude -180 to 180)
- **FR-003**: System MUST require unique store registration per owner (one store per store owner account)
- **FR-004**: System MUST set new stores to "pending" status by default, requiring admin approval before appearing in customer searches
- **FR-005**: System MUST allow store owners to update their store's bilingual name, description, contact information, delivery settings (radius, fee, minimum order, estimated time), and optional operating hours (display-only, not used for availability control)
- **FR-006**: System MUST prevent store owners from modifying other owners' stores (authorization check based on owner_id)
- **FR-007**: System MUST allow administrators to change store status between pending, approved, rejected (with reason stored for in-app display), and suspended
- **FR-008**: System MUST allow store owners with approved stores to toggle their store's operational status (is_open flag) between open and closed
- **FR-009**: System MUST prevent pending, rejected, or suspended stores from being toggled open
- **FR-010**: System MUST support store search by text query (matching name or description in customer's language), category filter, city filter, location proximity (latitude/longitude + radius), minimum rating filter, and open status filter
- **FR-011**: System MUST calculate distance between customer location and stores using geolocation coordinates (Haversine formula)
- **FR-012**: System MUST support sorting search results by distance (nearest first), rating (highest first), or name (alphabetical)
- **FR-013**: System MUST return paginated search results with default page size of 20 stores and maximum page size of 100 stores
- **FR-014**: System MUST allow store owners to upload logo and cover images in supported formats (JPEG, PNG) with size validation (maximum 5 MB per file)
- **FR-015**: System MUST store uploaded images in cloud storage with organized folder structure (stores/{store_id}/logo.jpg, stores/{store_id}/cover.jpg) and delete replaced images to manage storage costs
- **FR-016**: System MAY support setting operating hours per weekday with open time, close time, and closed flag (JSON structure) as optional informational data for customer display only (not used to determine store availability)
- **FR-017**: System MUST display store information in customer's preferred language (English or Arabic) using Accept-Language header or language query parameter
- **FR-018**: System MUST support predefined store categories with bilingual names (Restaurants, Fast Food, Groceries, Pharmacy, Bakery, Desserts, Coffee, etc.)
- **FR-019**: System MUST provide public API endpoints for listing/searching stores and viewing store details without authentication
- **FR-020**: System MUST provide protected API endpoints for store creation, updates, deletion, and image uploads requiring store owner authentication
- **FR-021**: System MUST soft-delete stores to preserve relationships with orders and maintain historical data
- **FR-022**: System MUST track store statistics including rating (0.0-5.0), total reviews count, and total orders count (initialized to zero, updated by future modules)
- **FR-023**: System MUST store rejection reason when admin rejects a store, making it available for store owner to view in their store details

### Key Entities

- **Store**: Represents a business/restaurant on the platform with bilingual name and description, owner reference, category reference, contact information (phone, email), physical address (address, city, state, country, postal code), geolocation coordinates (latitude, longitude), operational settings (delivery radius, minimum order, delivery fee, estimated delivery time), status (pending, approved, rejected, suspended), rejection reason (stored when rejected by admin), operational flag (is_open - controls actual availability), optional operating hours (JSON per weekday - informational display only), branding assets (logo URL, cover URL), and statistics (rating, total reviews, total orders, is_featured flag)

- **StoreCategory**: Represents a business category/type with bilingual name (English/Arabic), optional icon URL, display order for UI sorting, and active status flag

- **StoreTranslation**: Represents translatable store fields (name, description) using EAV pattern with store reference, field name (e.g., "name", "description"), language code (en, ar), and translated value text

- **User**: Existing entity extended to support store_owner role and one-to-one relationship with Store via owner_id foreign key

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Store owners can complete store registration providing all required information in under 5 minutes
- **SC-002**: Customers can find relevant stores using search filters and receive results in under 2 seconds for searches covering up to 1000 stores
- **SC-003**: System accurately calculates distances between customer location and stores within 1% margin of error using Haversine formula
- **SC-004**: Store information displays correctly in both English and Arabic based on customer's language preference 100% of the time
- **SC-005**: Store owners can successfully upload logo and cover images in supported formats, with files stored securely in cloud storage
- **SC-006**: Store status changes (approval, rejection, suspension, open/close toggle) take effect immediately and reflect in search results within seconds
- **SC-007**: Search results are properly paginated and sorted according to customer's selected criteria (distance, rating, name)
- **SC-008**: Authorization rules prevent store owners from accessing or modifying other owners' stores 100% of the time
- **SC-009**: Image uploads validate file type and size, rejecting invalid files with clear error messages
- **SC-010**: Operating hours (when provided) correctly display to customers as informational data showing expected business hours
