# Feature Specification: Database Demo Data Seeding

**Feature Branch**: `001-db-seeding`  
**Created**: 2026-04-01  
**Status**: Draft  
**Input**: User description: "i want to make a deeding script to fill db with demo data in en and ar to start connecting the frontend"

## Clarifications

### Session 2026-04-01

- Q: Should demo user passwords be stored securely (hashed like production) or as plain text for simplicity? → A: Hash passwords using production algorithm with documented shared password (e.g., "Demo@123")
- Q: Should the script roll back all changes on any failure, or leave partial data and allow re-run to complete? → A: Leave partial data, allow re-run to resume (idempotent continuation)
- Q: Should demo data prioritize realism (useful for performance/UX testing) or speed/simplicity (just structurally valid)? → A: Structurally valid with reasonable variety (balanced)
- Q: What level of logging detail is needed for debugging and progress tracking? → A: Summary - counts per entity type plus error details
- Q: How should the script detect that seeding has already been performed? → A: Check for predefined demo user emails (e.g., demo-customer@goorder.local)

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Core Demo Data Foundation (Priority: P1)

As a **frontend developer**, I need a database populated with basic demo users, stores, and products in both English and Arabic, so that I can test the frontend application with realistic data without manually creating test accounts and content.

**Why this priority**: This is the foundation for all frontend development. Without basic users, stores, and products with bilingual content, frontend developers cannot test authentication flows, store browsing, or product display. This delivers immediate value by unblocking frontend integration work.

**Independent Test**: Can be fully tested by running the seeding script and verifying that a customer user can log in, browse stores filtered by city, and view products with English and Arabic names displayed correctly based on language preference.

**Acceptance Scenarios**:

1. **Given** a fresh database with migrations applied, **When** the seeding script is executed, **Then** at least 3 users (1 customer, 1 store owner, 1 admin) are created with known credentials
2. **Given** the seeding script has completed, **When** querying the database for cities, **Then** at least 2 active cities exist with bilingual names (en, ar)
3. **Given** the seeding script has completed, **When** querying stores, **Then** at least 3 approved stores exist with bilingual names and descriptions, assigned to different categories
4. **Given** the seeding script has completed, **When** querying menu items for a store, **Then** at least 5 products per store exist with bilingual names, descriptions, and prices
5. **Given** a seeded user with language preference set to 'ar', **When** the frontend fetches store data, **Then** all store names and descriptions are available in Arabic

---

### User Story 2 - Advanced Menu Features (Priority: P2)

As a **frontend developer**, I need stores with complex menu items including images, option groups (variants and add-ons), and hierarchical categories, so that I can test the product customization UI and cart functionality.

**Why this priority**: Once basic browsing works (P1), the next critical feature is product customization and ordering. This requires option groups (e.g., sizes, extras) with price adjustments and bilingual labels. Without this, frontend cannot test cart calculations or order placement flows.

**Independent Test**: Can be tested independently by running the seeding script, then verifying that a specific seeded product (e.g., "Margherita Pizza") displays at least 2 option groups (one required variant like "Size", one optional add-on like "Extra Toppings") with correct price adjustments and bilingual labels.

**Acceptance Scenarios**:

1. **Given** the seeding script has completed, **When** querying menu items, **Then** at least 30% of products have option groups with both required variants (min/max selections enforced) and optional add-ons
2. **Given** a product with option groups, **When** selecting different option values, **Then** price adjustments (positive and negative) are correctly applied in both languages
3. **Given** the seeding script has completed, **When** querying menu item images, **Then** at least 50% of products have primary images with valid S3-compatible URLs
4. **Given** stores with menu categories, **When** browsing products, **Then** products are organized into at least 2 levels of hierarchical categories per store (e.g., "Food > Pizza", "Food > Burgers")

---

### User Story 3 - Driver and City Assignment (Priority: P3)

As a **frontend developer**, I need driver profiles assigned to cities with availability statuses and vehicle information, so that I can test the driver management and order assignment interfaces.

**Why this priority**: Driver features are lower priority than customer-facing flows. However, they're essential for testing the complete order lifecycle. This provides realistic driver data for admin panels and order tracking UIs.

**Independent Test**: Can be tested independently by running the seeding script, then verifying that at least 2 driver users exist with complete profiles (assigned city, vehicle info, availability status) and can be assigned to test orders.

**Acceptance Scenarios**:

1. **Given** the seeding script has completed, **When** querying driver profiles, **Then** at least 3 drivers exist with different availability statuses (online, offline)
2. **Given** seeded drivers, **When** checking driver assignments, **Then** each driver is assigned to a specific city matching stores in that city
3. **Given** a driver profile, **When** querying driver details, **Then** vehicle information (type, license plate) is populated for at least 50% of drivers

---

### User Story 4 - System Translations and Preferences (Priority: P4)

As a **frontend developer**, I need system-wide translation keys (validation messages, error messages, notifications) in both English and Arabic, so that I can test multilingual error handling and UI messages without hardcoding strings.

**Why this priority**: While important for a polished user experience, system translations can be added incrementally. Core functionality (P1-P3) can be tested with English-only error messages initially. This is valuable for final QA and localization testing.

**Independent Test**: Can be tested independently by triggering a validation error (e.g., invalid email format) and verifying the error message is returned in both English and Arabic based on the user's language preference.

**Acceptance Scenarios**:

1. **Given** the seeding script has completed, **When** querying the translations table, **Then** at least 20 common translation keys exist in both English and Arabic across categories (validation, error, notification, auth)
2. **Given** seeded users with different language preferences, **When** the frontend requests error messages, **Then** messages are returned in the correct language matching user preference
3. **Given** a new user without language preference, **When** the system returns messages, **Then** English is used as the default fallback language

---

### Edge Cases

- What happens when the seeding script is run multiple times on the same database?
  - **Expected**: Script should be idempotent - detect existing seeded data by checking for predefined demo user email addresses (e.g., demo-customer@goorder.local, demo-owner@goorder.local) and skip creation or update existing records gracefully
  
- What happens if the script fails partway through execution?
  - **Expected**: Script should leave partial data in place and allow re-run to resume from where it failed. The idempotent design ensures re-running will detect already-created entities and continue creating missing ones without duplicates or errors
  
- How does the system handle seeding data when required foreign key relationships don't exist yet?
  - **Expected**: Seeding script should create entities in dependency order (cities → categories → users → stores → menu items → option groups → option values)
  
- What happens if bilingual content is missing for a language?
  - **Expected**: All seeded entities with translatable fields must have complete translations in both English and Arabic - no missing translations allowed
  
- How does the system handle seeding when S3/file storage is not configured?
  - **Expected**: Script should gracefully handle missing file storage by using placeholder URLs or skipping image uploads, allowing seeding to complete successfully without external dependencies

- What happens when the database schema changes (migrations run) after seeding?
  - **Expected**: Seeded data should follow current schema exactly - script must be updated when model changes occur

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST provide a command-line executable script that seeds demo data into the database with a single command invocation
- **FR-002**: System MUST create demo data in dependency order to satisfy foreign key constraints (cities → categories → users → stores → menu items → option groups → option values)
- **FR-003**: System MUST create at least 3 demo users covering different roles: customer, store_owner, admin (all with known, documented credentials for frontend testing). Passwords must be hashed using the production password hashing algorithm with a shared, well-documented password (e.g., "Demo@123") for all demo accounts
- **FR-004**: System MUST create at least 2 demo cities with complete bilingual translations and valid geospatial coordinates
- **FR-005**: System MUST create at least 3 demo store categories with bilingual names and slugs
- **FR-006**: System MUST create at least 5 demo stores with approved status, covering different categories, assigned to different cities, with complete bilingual content (names, descriptions)
- **FR-007**: System MUST create at least 5 menu items per store with bilingual names, descriptions, base prices, and availability status
- **FR-008**: System MUST create at least 2 option groups per menu item, including both required variants (e.g., size) and optional add-ons (e.g., extras), with bilingual labels
- **FR-009**: System MUST create at least 3 option values per option group with price adjustments (positive and negative) and bilingual names
- **FR-010**: System MUST create demo driver profiles assigned to cities with vehicle information and availability statuses
- **FR-011**: System MUST create system-wide translation keys in the translations table covering validation, error, notification, and auth categories in both English and Arabic
- **FR-012**: System MUST set language preferences for demo users (mix of 'en' and 'ar' preferences)
- **FR-013**: System MUST create realistic demo data with logical relationships (stores in their assigned cities, drivers in cities with stores, products in appropriate store categories). Data should be structurally valid with reasonable variety (mix of prices, simple but realistic product names, basic descriptions) rather than maximum realism, balancing the performance constraint with frontend testing needs
- **FR-014**: System MUST be idempotent - running the script multiple times should detect existing seeded data by checking for predefined demo user email addresses (e.g., demo-customer@goorder.local) and avoid duplicates or fail gracefully. On partial execution failure, the script should leave already-created data in place and allow re-run to resume creation of remaining entities
- **FR-015**: System MUST log progress during seeding with clear messages indicating what entities are being created and any errors encountered. Logging should include summary counts per entity type (e.g., "Created 5 stores", "Created 25 menu items") plus detailed error messages when failures occur
- **FR-016**: System MUST validate that all created entities meet model validation requirements (required fields, unique constraints, enum values)
- **FR-017**: System MUST create hierarchical product categories (parent-child relationships) for stores with at least 2 levels of depth
- **FR-018**: System MUST assign primary images to at least 50% of menu items with valid URLs (placeholder URLs acceptable if S3 not configured)
- **FR-019**: System MUST create user addresses for customer accounts with delivery addresses in the seeded cities
- **FR-020**: System MUST set reasonable default values for store operational fields (delivery fees, minimum order amounts, estimated delivery times, operating hours)

### Key Entities *(include if feature involves data)*

- **User**: Demo users with known credentials (predefined email addresses like demo-customer@goorder.local, demo-owner@goorder.local, demo-driver@goorder.local, demo-admin@goorder.local), different roles (customer, store_owner, driver, admin), language preferences, email verified status
- **City**: Demo cities with bilingual names, country information, geospatial coordinates, delivery settings, currency codes
- **StoreCategory**: Store categories (e.g., Restaurants, Pharmacy, Groceries) with bilingual names and slugs
- **Store**: Demo stores with bilingual content, assigned to owners, cities, and categories, with approved status, operational settings, and ratings
- **MenuItem**: Products with bilingual names/descriptions, base prices, availability, images, assigned to stores
- **MenuItemOptionGroup**: Product customization groups (variants and add-ons) with bilingual names, selection constraints (min/max)
- **MenuItemOptionValue**: Individual option choices (e.g., "Small", "Large", "Extra Cheese") with bilingual names and price adjustments
- **DriverProfile**: Driver users with assigned cities, vehicle information, availability status, commission rates
- **Translation**: System-wide message translations for validation errors, auth messages, notifications in English and Arabic
- **Category**: Hierarchical product categories with bilingual names, parent-child relationships, slugs
- **Address**: User delivery addresses linked to demo customers and seeded cities

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Frontend developer can run a single command to populate a fresh database with demo data in under 30 seconds
- **SC-002**: Seeded database contains at least 50 total entities across all models (users, stores, products, cities, categories, etc.)
- **SC-003**: 100% of entities with translatable fields have complete translations in both English and Arabic
- **SC-004**: Demo users can authenticate successfully using documented credentials via the existing auth endpoints
- **SC-005**: Frontend can browse and display at least 5 stores filtered by city with bilingual names/descriptions
- **SC-006**: Frontend can display at least 25 products with bilingual content, images, and customization options
- **SC-007**: Product option groups correctly calculate price adjustments for at least 10 different configuration scenarios
- **SC-008**: Script is idempotent - running twice consecutively creates no duplicate records and completes without errors
- **SC-009**: All seeded foreign key relationships are valid - no orphaned records or broken references
- **SC-010**: Frontend developers can switch language preference and see all UI content (store names, product names, error messages) reflect the selected language without missing translations
