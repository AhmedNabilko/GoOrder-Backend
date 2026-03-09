# Feature Specification: Backend Translations (i18n)

**Feature Branch**: `001-add-translations`  
**Created**: 2026-03-04  
**Status**: Draft  
**Input**: User description: "I want to create translations accross my backend, we will start with english and arabic."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Content Displayed in User's Language (Priority: P1)

An end user interacts with the application and receives all messages, errors, and notifications in their preferred language. When a customer submits a form with invalid data, the validation error they see is in Arabic if they're using the Arabic interface, or in English otherwise.

**Why this priority**: This is the core value of the feature — ensuring every user-facing text is surfaced in the right language. All other stories build on this foundation.

**Independent Test**: Can be fully tested by triggering a validation error or API error response with an Arabic language preference set, and verifying the returned message is in Arabic.

**Acceptance Scenarios**:

1. **Given** a user has their language preference set to Arabic, **When** they submit a request that triggers a validation error, **Then** the error message is returned in Arabic.
2. **Given** a user has their language preference set to English (or no preference set), **When** they receive any error or informational response, **Then** the message is in English.
3. **Given** a user passes `?lang=ar` as a query parameter, **When** any response is returned, **Then** the message uses Arabic regardless of their saved preference.
4. **Given** a user passes an unsupported language code (e.g., `?lang=fr`), **When** any response is returned, **Then** the system falls back to English.

---

### User Story 2 - Language Preference Persisted Per User (Priority: P2)

A registered user can save their preferred language so they don't have to specify it on every request. Once saved, every subsequent response they receive uses that language automatically.

**Why this priority**: Persistence removes friction for repeat users. Without it, the feature requires manual language selection on every request.

**Independent Test**: Can be tested by saving a language preference via the preferences endpoint, then making a request without a language parameter and verifying the response language matches the saved preference.

**Acceptance Scenarios**:

1. **Given** an authenticated user saves `ar` as their language preference, **When** they make any subsequent request without a `lang` parameter, **Then** responses are returned in Arabic.
2. **Given** an authenticated user updates their preference from `ar` to `en`, **When** they make a subsequent request, **Then** responses are in English.
3. **Given** a user passes `?lang=en` explicitly, **When** their saved preference is `ar`, **Then** the explicit parameter takes precedence and the response is in English.

---

### User Story 3 - Admin Manages Translation Entries (Priority: P3)

An administrator can create, update, and delete translation entries for any text key in the system. This allows non-developers to update copy and add new languages without a code deployment.

**Why this priority**: Operational flexibility for content management. Important for long-term maintenance but not required for the initial user-facing language switch to work.

**Independent Test**: Can be tested by creating a new translation entry via the admin API, then requesting a response that uses that key and verifying the new text appears.

**Acceptance Scenarios**:

1. **Given** an admin creates a new translation entry with key `order.confirmed`, English value "Order confirmed", and Arabic value "تم تأكيد الطلب", **When** a user with Arabic preference triggers a response using that key, **Then** they see "تم تأكيد الطلب".
2. **Given** an admin updates the English value of an existing key, **When** an English-language user triggers that response, **Then** they see the updated text.
3. **Given** an admin deletes a translation entry, **When** any user triggers a response using that key, **Then** the system returns the key name itself as a fallback (not an error).
4. **Given** a non-admin user attempts to access the translation management endpoints, **When** the request is made, **Then** the request is rejected with an authorization error.

---

### User Story 4 - Bilingual Content for Store and Product Entities (Priority: P4)

Store owners can provide names and descriptions in both English and Arabic when creating or updating stores and products. These translations are stored in dedicated per-entity translation tables (`store_translations`, `product_translations`), each keyed by entity ID, field name, and language. Each entity module owns its own translation lookup in its own repository — there is no shared polymorphic helper. Records are fully queryable and filterable via standard SQL. Consumers receive the value in their preferred language.

**Why this priority**: Future stores and products will need bilingual content. Establishing the per-entity translation table pattern now prevents costly data migrations later and provides optimal query performance with entity-specific indexes — but it does not block the core translation engine.

**Independent Test**: Can be tested by inserting translation records into `store_translations` for a store's `name` field in both `en` and `ar`, then fetching the store as an Arabic-language user and verifying the Arabic name is returned.

**Acceptance Scenarios**:

1. **Given** a store has records in `store_translations` for `name` in both `en` and `ar`, **When** an Arabic-language user fetches the store, **Then** the Arabic name is returned in the `name` field.
2. **Given** a store has a record in `store_translations` for `name` in `en` only, **When** an Arabic-language user fetches the store, **Then** the English name is returned as a fallback.
3. **Given** a store is created without providing a name translation in any language, **When** the creation request is submitted, **Then** the request is rejected with a validation error.
4. **Given** translation records exist in `store_translations` for a store's `name` field, **When** a query filters stores by name in Arabic, **Then** the filter operates directly against the stored Arabic value without requiring JSON parsing.

---

### Edge Cases

- What happens when a translation key exists in the system but has no Arabic value — the English value is used as fallback.
- What happens when an entity has no translation record for the requested language in its translation table — the English record for that field is returned as fallback; if no English record exists either, an empty string is returned (not an error).
- What happens when the `Accept-Language` header contains a complex locale string (e.g., `ar-EG, en;q=0.9`) — the system extracts the primary language tag (`ar`) and uses it.
- What happens when the translation store is unavailable at startup — the system loads a hardcoded baseline set of translations so it can still start up and serve responses.
- What happens when two admin requests attempt to update the same translation key simultaneously — the last write wins; no partial updates occur.
- What happens when a user's saved preference references a language that is no longer supported — the system falls back to English and does not error.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST support English (`en`) and Arabic (`ar`) as active languages.
- **FR-002**: The system MUST determine the language for a response using the following priority order: explicit `lang` query parameter → `Accept-Language` request header → authenticated user's saved preference → default (`en`).
- **FR-003**: All user-facing messages (errors, validation failures, success notifications) MUST be served in the resolved language.
- **FR-004**: The system MUST fall back to English for any text that has no translation in the requested language.
- **FR-005**: Authenticated users MUST be able to save, retrieve, and update their language preference. Unauthenticated (guest) users MUST use the `lang` query parameter or `Accept-Language` header per-request; no session-based persistence is provided for guests.
- **FR-006**: Administrators MUST be able to create, read, update, and delete translation entries via a dedicated API.
- **FR-007**: Each translation entry MUST have a unique key, an English value, and an Arabic value.
- **FR-008**: Deleting a translation key MUST NOT cause errors in consuming code — a fallback (the key itself) MUST be returned.
- **FR-009**: The system MUST support bilingual text fields for store and product entities via dedicated per-entity translation tables (`store_translations`, `product_translations`). Each record identifies the entity (by its own ID column, e.g., `store_id`), the field name, the language code, and the translated value. Each entity module owns its translation lookup in its own repository — no shared polymorphic helper exists. This allows querying, filtering, and indexing on translated fields without JSON parsing overhead.
- **FR-010**: When fetching a bilingual entity, the system MUST return the language-appropriate value from that entity's translation table for each bilingual field, falling back to the English value if no record exists for the requested language.
- **FR-011**: Translation management endpoints MUST be restricted to users with the admin role.
- **FR-012**: The system MUST load translations at startup so that language resolution is available immediately without a database round-trip per request.
- **FR-013**: The system MUST refresh its in-memory translation cache via a periodic background reload at most every 60 seconds, ensuring admin changes to translation entries are reflected in live responses within that window without a service restart.

### Key Entities

- **Translation Entry**: A named piece of text identified by a unique key. Has an English value, an Arabic value, and a category (e.g., `validation`, `error`, `notification`, `general`). Managed by admins. Loaded into memory at startup and refreshed every 60 seconds.
- **User Preference**: A record linked one-to-one with a user account that stores language preference, timezone, and currency. Created automatically on first save; updated on subsequent calls. Applies to authenticated users only.
- **Entity Translation**: Per-entity translation tables (`store_translations`, `product_translations`) that store a single translated value for a specific field on a specific entity. Each table is keyed by its own entity ID column (e.g., `store_id`, `product_id`), field name (e.g., `name`, `description`), and language code. Each entity module owns its own translation repository and lookup logic — no shared polymorphic table or helper is used. Supports standard SQL querying, filtering, sorting, and indexing on translated fields.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of user-facing error and validation messages are available in both English and Arabic with no untranslated keys in the baseline set.
- **SC-002**: Language resolution adds no perceptible latency — responses with language resolution complete within the same time bounds as equivalent responses without it (under 50ms overhead per request at normal load).
- **SC-003**: A user who sets their language preference to Arabic receives Arabic-language responses on all subsequent requests without specifying the language again.
- **SC-004**: Admins can add or update a translation entry and see it reflected in live responses within 60 seconds, without a service restart.
- **SC-005**: Bilingual store and product content stored in per-entity translation tables (`store_translations`, `product_translations`) is correctly returned in the requesting user's language in 100% of test cases, and translated fields can be filtered and sorted via standard queries without additional transformation.
- **SC-006**: All translation management operations are inaccessible to non-admin roles — 0% unauthorized access in access control tests.

## Clarifications

### Session 2026-03-04

- Q: When an admin updates or creates a translation entry at runtime, how should the in-memory translation cache be refreshed? → A: Periodic background reload (every 60 seconds)
- Q: Should unauthenticated (guest) users also have their language preference persisted across requests, or is persistence strictly limited to authenticated users? → A: Authenticated users only (guests use query param / header per-request)
- Q: Which storage pattern should be used for bilingual content on store/product entities? → A: Per-entity translation tables (`store_translations`, `product_translations`), each with its own entity ID column. Each entity module owns its own translation lookup — no shared polymorphic table or helper.

## Assumptions

- The initial set of translation keys covers all existing error messages, validation failures, and common notifications already present in the codebase.
- "Arabic" refers to Modern Standard Arabic (MSA); no dialect-specific variants are required at this stage.
- Right-to-left (RTL) rendering direction is a concern for frontend clients; the backend only needs to return content in the correct language — it does not apply RTL formatting.
- The admin role already exists in the system; no new role is introduced for this feature.
- Currency and timezone fields in user preferences are stored but not actively used by this feature — they are included in the preferences entity for future use.
- Translation keys follow a dot-notation namespace convention (e.g., `auth.invalid_credentials`, `order.not_found`) to keep them organized by domain.
