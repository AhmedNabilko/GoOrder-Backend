# Feature Specification: Categories Module

**Feature Branch**: `001-categories-module`
**Created**: 2026-03-09
**Status**: Draft
**Input**: User description: "i want to build the categories module where i can add a new category with translations and categories are only managed by the platform not by the shop and only shop can choose from avilable categories. focus only on categories module"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Platform Admin Creates a Category with Translations (Priority: P1)

A platform administrator creates a new product category (e.g., "Beverages") and provides its name in all supported languages (English and Arabic). The category becomes available for shops to select from.

**Why this priority**: Without categories existing in the system, shops cannot assign them. This is the foundational action that enables the entire module.

**Independent Test**: Can be fully tested by a platform admin creating a category with English and Arabic names, then verifying it appears in the list of available categories.

**Acceptance Scenarios**:

1. **Given** a platform admin is authenticated, **When** they submit a new category with a name in English and Arabic, **Then** the category is created and appears in the platform's category list.
2. **Given** a platform admin submits a category without providing all required language translations, **When** the form is submitted, **Then** the system rejects the request with a clear error indicating which translations are missing.
3. **Given** a category name already exists in the system (case-insensitive), **When** a platform admin attempts to create another with the same name, **Then** the system rejects the duplicate and returns an appropriate error.

---

### User Story 2 - Platform Admin Views and Manages Categories (Priority: P2)

A platform administrator can view all existing categories, update their translations, and deactivate categories that are no longer relevant. Shops cannot perform any of these management actions.

**Why this priority**: After creation, categories need to be maintained. Admin must be able to edit translations or retire outdated categories without breaking existing shop selections.

**Independent Test**: Can be fully tested by an admin listing all categories, editing the Arabic translation of one, and deactivating another, then verifying the changes are reflected.

**Acceptance Scenarios**:

1. **Given** categories exist in the system, **When** a platform admin requests the category list, **Then** all categories are returned with their translations in the requested language.
2. **Given** a category exists, **When** a platform admin updates its translations, **Then** the new translations are saved and returned in subsequent requests.
3. **Given** a shop user is authenticated, **When** they attempt to create, update, or deactivate a category, **Then** the system denies the request with an authorization error.

---

### User Story 3 - Shop Browses Available Categories (Priority: P3)

A shop owner views the list of active categories provided by the platform. The category names are displayed in the shop's preferred language. No association between the shop and a category is stored — browsing is read-only.

**Why this priority**: Shops are the consumers of this module. Once categories exist, shops must be able to discover them to inform their product setup, even if formal assignment is handled elsewhere.

**Independent Test**: Can be fully tested by a shop user fetching the available categories list and verifying it returns only active categories in the correct language.

**Acceptance Scenarios**:

1. **Given** active categories exist, **When** a shop user requests the categories list, **Then** only active categories are returned, each with its name in the shop's preferred language.
2. **Given** a category is deactivated by the platform, **When** a shop user fetches available categories, **Then** the deactivated category does not appear in the list.

---

### Edge Cases

- What happens when a platform admin tries to deactivate a category that shops have already selected? (System allows deactivation; existing shop associations remain but the category no longer appears in the available list for new selections.)
- What happens when a translation is provided in an unsupported language? (System rejects the request with a clear error listing supported languages.)
- What happens when a platform admin requests a category that does not exist? (System returns a not-found error.)
- How does the system handle concurrent creation of the same category name? (System enforces uniqueness at the data layer, returning a conflict error to the second request.)

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Platform admins MUST be able to create a new category by providing its name in all supported languages (English and Arabic).
- **FR-002**: Platform admins MUST be able to view a list of all categories with their translations.
- **FR-003**: Platform admins MUST be able to update the translations of an existing category.
- **FR-004**: Platform admins MUST be able to deactivate a category, making it unavailable for new shop selections.
- **FR-005**: Shop users MUST be able to retrieve a list of all active categories, with names returned in their preferred language.
- **FR-006**: Category names MUST be globally unique per language, case-insensitive — no two categories may share the same name in any given language (e.g., two categories named "Beverages" in English is invalid, regardless of their Arabic names).
- **FR-007**: Only users with the platform admin role MUST be permitted to create, update, or deactivate categories; all other roles (including shop users) MUST be denied these operations with an authorization error.
- **FR-008**: Each category MUST store translations for all supported languages; partial translations MUST be rejected.
- **FR-009**: Deactivating a category MUST NOT delete existing shop associations with that category.

### Key Entities

- **Category**: Represents a product grouping managed by the platform. Has an active/inactive status. Has one or more translations.
- **Category Translation**: The name of a category in a specific supported language. Stored as a dedicated record in a `category_translations` table, linked to its parent category. Each category has exactly one translation record per supported language. Not stored in the general i18n translation store.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A platform admin can create a fully-translated category in under 1 minute using the management interface.
- **SC-002**: Shop users only ever see active categories in the available list — deactivated categories never appear.
- **SC-003**: 100% of category management actions (create, update, deactivate) by shop users are rejected with an authorization error.
- **SC-004**: Category names are always returned in the requesting user's preferred language across all category endpoints.
- **SC-005**: Category creation with missing translations is rejected 100% of the time with a descriptive error message.

## Clarifications

### Session 2026-03-09

- Q: Is shop-category association (a shop selecting/assigning categories to itself) in scope for this module? → A: Out of scope — shop can only browse/read available categories; no assignment is stored.
- Q: Should category translations use the existing centralized i18n module or a dedicated translation table? → A: Dedicated `category_translations` table linked to each category record; no coupling to the general i18n string store.
- Q: Does the uniqueness rule for category names apply globally per language (no two categories share the same name in any given language)? → A: Yes — global per-language uniqueness; no two categories may share the same name within a given language, case-insensitive.
- Q: How is "platform admin" identity distinguished in the authorization system? → A: A role/flag on the existing user model (e.g., `role = "admin"`); no separate user type or API key scheme.

## Assumptions

- The system already supports two languages: English (`en`) and Arabic (`ar`). All categories must have translations for both.
- Platform admin is identified by a role/flag on the existing user model (e.g., `role = "admin"`). Shop users have a distinct role. Both roles exist in the current authentication/authorization system.
- "Selecting" a category for a shop (associating a shop with a category) is out of scope for this module; only the ability to browse available categories is in scope here.
- Soft deletion (deactivation) is preferred over hard deletion to preserve historical data integrity.
- A category has a simple flat structure — no parent/child hierarchy (no sub-categories) is in scope.
