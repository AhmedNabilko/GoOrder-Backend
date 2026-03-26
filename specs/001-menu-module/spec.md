# Feature Specification: Menu Module with Multi-Language Support

**Feature Branch**: `001-menu-module`  
**Created**: 2026-03-24  
**Status**: Draft  
**Input**: User description: "i want to create the menu module so i can add menu items to each store with full multi language support like the categories module, each item can have options(some are required and some are not) and store owner can toggle the avilability easily"

## Clarifications

### Session 2026-03-24

- Q: When a store owner soft-deletes a menu item that customers have already added to their shopping carts, what should happen to those cart items? → A: Cart items remain in cart but prevent checkout; customers must remove them to proceed with order
- Q: When all individual options within a required option group become unavailable, what should happen to the parent menu item? → A: Menu item's main availability toggle controls everything - when item is unavailable, individual option availability is ignored; option availability only matters when item itself is available
- Q: What is the relationship between menu item categories and the existing categories module? → A: Menu items reference categories from the existing categories module (cross-module FK)
- Q: How should image upload for menu items be handled? → A: Reuse the existing upload-images service, same pattern as the categories module
- Q: What happens when a store owner changes a required option group to optional or vice versa while active cart items exist? → A: Allow the change freely; cart validation (required option selection enforcement) is only enforced at checkout time
- Q: How should price/currency be handled in the data model? → A: Single global currency; price stored as decimal with no currency field — currency symbol is a display/frontend concern
- Q: Should hard limits be enforced on option groups per item or options per group? → A: No limits for now; defer to post-MVP if abuse patterns emerge

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Store Owner Creates Menu Item (Priority: P1)

A store owner needs to add a new menu item (e.g., "Margherita Pizza") to their store's menu with names and descriptions in both English and Arabic, so customers can browse items in their preferred language.

**Why this priority**: This is the core functionality that enables the entire menu system. Without the ability to create menu items, the feature has no value.

**Independent Test**: Can be fully tested by creating a store, adding a menu item with English and Arabic translations, and verifying the item appears correctly in both languages when viewing the menu.

**Acceptance Scenarios**:

1. **Given** a logged-in store owner with an active store, **When** they create a menu item with name "Margherita Pizza" (EN) / "بيتزا مارغريتا" (AR), description, price $12.99, and set it as available, **Then** the item is created successfully and appears in the menu for both languages with all provided details.

2. **Given** a store owner attempts to create a menu item, **When** they provide translations for only English but not Arabic, **Then** the system rejects the request with a validation error indicating all supported languages (EN, AR) are required.

3. **Given** a store owner creates a menu item, **When** they provide a negative price or invalid data, **Then** the system rejects the request with appropriate validation errors.

4. **Given** a store owner creates a menu item with an image, **When** they upload a valid image file, **Then** the image is stored and associated with the menu item for display to customers.

---

### User Story 2 - Store Owner Toggles Item Availability (Priority: P1)

A store owner needs to quickly mark menu items as unavailable (e.g., when ingredients run out) or available again, so customers only see items that can actually be ordered right now.

**Why this priority**: This is essential for day-to-day operations. Without availability toggling, stores would show items they can't fulfill, leading to poor customer experience and cancelled orders.

**Independent Test**: Can be tested by creating a menu item, toggling its availability status from available to unavailable and back, and verifying customers see the correct status when browsing the menu.

**Acceptance Scenarios**:

1. **Given** a store owner has an available menu item, **When** they toggle the item to unavailable, **Then** the item is immediately marked unavailable and customers can no longer see or order it.

2. **Given** a store owner has an unavailable menu item, **When** they toggle it back to available, **Then** the item becomes visible and orderable to customers again.

3. **Given** a store owner toggles item availability, **When** customers are currently viewing the menu, **Then** they see the updated availability status upon refreshing or when they attempt to add the item to their cart.

---

### User Story 3 - Store Owner Adds Item Options/Modifiers (Priority: P2)

A store owner needs to add customization options to menu items (e.g., Pizza Size: Small/Medium/Large, Extra Toppings: Cheese/Pepperoni/Mushrooms), with some options required (like size) and others optional (like toppings), so customers can customize their orders.

**Why this priority**: This enables product customization which significantly increases average order value and customer satisfaction. However, a basic menu without options is still functional for simple stores.

**Independent Test**: Can be tested by creating a menu item, adding a required option group (e.g., Size) and an optional option group (e.g., Toppings), and verifying customers must select from required groups and can optionally select from optional groups when ordering.

**Acceptance Scenarios**:

1. **Given** a store owner has created a menu item, **When** they add a required option group "Size" with options "Small ($0)", "Medium (+$2)", "Large (+$4)" with multi-language names, **Then** customers must select exactly one size option before adding the item to cart.

2. **Given** a store owner has created a menu item, **When** they add an optional option group "Extra Toppings" allowing multiple selections, **Then** customers can select zero, one, or multiple toppings as desired.

3. **Given** a store owner configures option groups, **When** they set minimum and maximum selection limits (e.g., "Choose 1-3 toppings"), **Then** customers can only select within those limits when customizing the item.

4. **Given** a store owner adds options with price adjustments, **When** a customer selects those options, **Then** the item's total price reflects the base price plus all selected option prices.

---

### User Story 4 - Customer Views Menu in Preferred Language (Priority: P1)

A customer browsing a store's menu needs to see all menu items, descriptions, and options in their preferred language (English or Arabic), so they can understand what they're ordering regardless of their language preference.

**Why this priority**: Multi-language support is a core requirement specified by the user and is essential for serving diverse customer bases in bilingual markets.

**Independent Test**: Can be tested by setting the language preference to English or Arabic and verifying all menu content (item names, descriptions, option names) appears in the selected language.

**Acceptance Scenarios**:

1. **Given** a customer has their language preference set to English, **When** they view a store's menu, **Then** all menu item names, descriptions, and option labels appear in English.

2. **Given** a customer has their language preference set to Arabic, **When** they view the same store's menu, **Then** all menu item names, descriptions, and option labels appear in Arabic.

3. **Given** a customer switches their language preference while viewing a menu, **When** they refresh or navigate to another page, **Then** the menu content updates to display in the newly selected language.

---

### User Story 5 - Store Owner Updates Menu Item Details (Priority: P2)

A store owner needs to update menu item information (price changes, description updates, image replacement, translation corrections) after creation, so the menu stays accurate and up-to-date.

**Why this priority**: Important for maintaining menu accuracy, but not required for the initial MVP. Items can be created correctly from the start.

**Independent Test**: Can be tested by creating a menu item, then updating various fields (price, translations, image, availability), and verifying the changes are saved and reflected in customer-facing views.

**Acceptance Scenarios**:

1. **Given** a store owner has an existing menu item, **When** they update the price from $12.99 to $14.99, **Then** the new price is saved and customers see the updated price.

2. **Given** a store owner has a menu item with translations, **When** they update only the Arabic description without changing English, **Then** the Arabic description is updated while English remains unchanged.

3. **Given** a store owner has a menu item with an image, **When** they upload a new image to replace the old one, **Then** the old image is replaced and the new image is displayed.

---

### User Story 6 - Store Owner Organizes Menu Items (Priority: P3)

A store owner needs to organize menu items by category or order, so customers can easily browse through a well-structured menu.

**Why this priority**: Enhances user experience but not essential for basic functionality. Items can exist without explicit categorization for the MVP.

**Independent Test**: Can be tested by assigning menu items to categories or setting display order, then verifying items appear grouped by category or in the specified order when customers view the menu.

**Acceptance Scenarios**:

1. **Given** a store owner has menu items and categories, **When** they assign items to specific categories (e.g., "Pizzas", "Drinks"), **Then** customers see items grouped by category when browsing the menu.

2. **Given** a store owner has multiple items in a category, **When** they set a custom sort order, **Then** items appear in that order to customers.

---

### Edge Cases

- What happens when a store owner deletes a menu item that is currently in active customer shopping carts? Deleted items remain in cart but prevent checkout; customers must remove them to proceed with order
- What happens when a store owner changes a required option group to optional or vice versa? The change is allowed freely; cart validation (required option selection enforcement) is enforced only at checkout time, not at option group modification time
- What happens when a customer's language preference is set to an unsupported language? (System should fall back to default language, e.g., English)
- What happens when a store owner uploads an oversized or invalid image format? (System should reject with clear validation error)
- What happens when a store owner tries to create a menu item with a duplicate name in the same language? (System should allow duplicates as items may legitimately have the same name in different categories)
- What happens when an option group has no options defined? (System should prevent creating empty option groups)
- What happens when all options in a required option group are marked unavailable? Individual option availability only applies when the menu item itself is available; the item's main availability toggle takes precedence
- What happens when a menu item has options but the customer tries to order without selecting required options? (Order creation should fail with validation error)

## Requirements *(mandatory)*

### Functional Requirements

**Menu Items**:

- **FR-001**: System MUST allow store owners to create menu items for their stores with base price, availability status, optional image, and optional category assignment; categories are sourced from the existing categories module (cross-module foreign key reference)
- **FR-002**: System MUST require menu item names and descriptions to be provided in all supported languages (English and Arabic)
- **FR-003**: System MUST validate that menu item prices are non-negative decimal values with 2 decimal places precision; no currency field is stored — the platform operates in a single global currency with the symbol handled by the frontend
- **FR-004**: System MUST allow store owners to mark menu items as available or unavailable
- **FR-005**: System MUST prevent customers from viewing or ordering unavailable menu items
- **FR-006**: System MUST allow store owners to update menu item details including price, translations, image, availability, and category after creation
- **FR-007**: System MUST support soft deletion of menu items (retain data but hide from customer views); deleted items in customer carts prevent checkout until removed
- **FR-008**: System MUST allow store owners to upload and associate images with menu items using the existing upload-images service (same integration pattern as the categories module)
- **FR-009**: System MUST validate uploaded images for file type, size, and dimensions using the same rules enforced by the existing upload-images service
- **FR-010**: System MUST store menu items with unique identifiers and associate them with their owning store

**Multi-Language Support**:

- **FR-011**: System MUST store translatable fields (item name, description, option group names, option names) in a separate translation table using the same EAV pattern as the categories module
- **FR-012**: System MUST require translations for all supported languages (English, Arabic) when creating menu items, option groups, and options
- **FR-013**: System MUST allow partial translation updates (updating one language without affecting others)
- **FR-014**: System MUST resolve and return translations based on customer's language preference (from query parameter, header, user profile, or default to English)
- **FR-015**: System MUST support upsert operations for translations using unique constraints on (entity_id, field, language) to prevent duplicates
- **FR-016**: System MUST cascade delete translations when parent entities (items, option groups, options) are deleted

**Item Options/Modifiers**:

- **FR-017**: System MUST allow store owners to create option groups (e.g., "Size", "Toppings") for menu items with multi-language names
- **FR-018**: System MUST allow marking option groups as required or optional
- **FR-019**: System MUST allow setting minimum and maximum selection limits for each option group (e.g., "Choose 1-3 toppings")
- **FR-020**: System MUST allow store owners to create individual options within option groups (e.g., "Small", "Medium", "Large" within "Size" group)
- **FR-021**: System MUST support price adjustments (positive or negative) for each option
- **FR-022**: System MUST validate that required option groups have at least one option defined
- **FR-023**: System MUST enforce selection limits when customers customize items (e.g., exactly 1 for required single-choice, 1-3 for limited multi-choice)
- **FR-024**: System MUST calculate final item price as base price plus sum of selected option price adjustments
- **FR-025**: System MUST allow store owners to mark individual options as available or unavailable within an option group
- **FR-026**: System MUST display only available options to customers when customizing items
- **FR-027**: System MUST allow reordering options within option groups for display purposes

**Authorization & Access Control**:

- **FR-028**: System MUST allow only authenticated store owners to create, update, or delete menu items for their own stores
- **FR-029**: System MUST prevent store owners from modifying menu items belonging to other stores
- **FR-030**: System MUST allow unauthenticated customers to view available menu items and their options
- **FR-031**: System MUST allow platform administrators to view and manage all menu items across all stores

**Data Retrieval**:

- **FR-032**: System MUST provide endpoints to retrieve all menu items for a specific store with filtering by availability and category
- **FR-033**: System MUST provide endpoint to retrieve detailed information for a single menu item including all option groups and options
- **FR-034**: System MUST support pagination for menu item listings
- **FR-035**: System MUST preload translations and related entities (option groups, options) efficiently to minimize database queries
- **FR-036**: System MUST return menu items with resolved translations in the customer's requested language

### Key Entities

- **Menu Item**: Represents a product/dish available at a store. Key attributes: unique identifier, store reference, base price as decimal(10,2) (non-translatable, no currency field), availability status (boolean), image URL, category reference (optional FK to the existing categories module), sort order, timestamps, soft delete marker. Translatable fields: name, description.

- **Menu Item Translation**: Stores translated content for menu items using EAV pattern. Key attributes: unique identifier, menu item reference, field name ("name" or "description"), language code ("en" or "ar"), translated value, timestamps, soft delete marker. Unique constraint on (menu_item_id, field, language).

- **Option Group**: Represents a customization category for a menu item (e.g., "Size", "Toppings"). Key attributes: unique identifier, menu item reference, is_required flag (boolean), minimum selections (integer), maximum selections (integer), sort order, timestamps, soft delete marker. Translatable fields: name.

- **Option Group Translation**: Stores translated names for option groups using EAV pattern. Key attributes: unique identifier, option group reference, field name ("name"), language code, translated value, timestamps, soft delete marker. Unique constraint on (option_group_id, field, language).

- **Option**: Represents an individual choice within an option group (e.g., "Small", "Medium"). Key attributes: unique identifier, option group reference, price adjustment (decimal, can be negative), availability status (boolean), sort order, timestamps, soft delete marker. Translatable fields: name.

- **Option Translation**: Stores translated names for options using EAV pattern. Key attributes: unique identifier, option reference, field name ("name"), language code, translated value, timestamps, soft delete marker. Unique constraint on (option_id, field, language).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Store owners can create a complete menu item with multi-language translations, image, and at least one option group in under 5 minutes
- **SC-002**: Store owners can toggle menu item availability in under 10 seconds, with changes reflecting immediately in customer-facing views
- **SC-003**: Customers viewing a store menu see all content (item names, descriptions, options) correctly displayed in their selected language with 100% accuracy
- **SC-004**: System supports concurrent menu browsing by at least 1,000 customers per store without performance degradation (sub-second response times)
- **SC-005**: 95% of menu item creation requests complete successfully on first attempt without validation errors (measured after user training)
- **SC-006**: Menu item updates (price changes, translation edits, image replacement) complete in under 2 seconds
- **SC-007**: Zero data inconsistencies between languages (if item exists in English, it must exist in Arabic with same structure)
- **SC-008**: Store owners can successfully add required and optional option groups to menu items with 100% of required options enforced during customer ordering
