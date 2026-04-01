# Research: Multi-App Update Status Management

## Decision 1: Public update-check endpoint with admin-only management
- Decision: Keep update-check endpoint public and protect configuration endpoints with JWT + admin RBAC.
- Rationale: Mobile apps must check updates before login, while configuration changes are sensitive and must remain restricted.
- Alternatives considered:
  - Require authenticated user session for checks (rejected: blocks pre-login checks).
  - Require app-level secret for checks (rejected for now: adds key distribution complexity not required by spec).

## Decision 2: Canonical identifier is stable app key
- Decision: Use stable app key as the unique identifier across read and admin flows.
- Rationale: App keys remain stable when display names change and prevent ambiguous lookup across multiple apps.
- Alternatives considered:
  - Display name as identifier (rejected: mutable/non-unique risk).
  - Bundle/package ID as identifier (rejected: platform coupling and migration complexity).

## Decision 3: Versioning and comparison policy
- Decision: Enforce strict semantic versioning (`major.minor.patch`) for configured and client-reported versions.
- Rationale: Deterministic comparison logic is required for consistent update decisions and testability.
- Alternatives considered:
  - Flexible version strings (rejected: ambiguous ordering semantics).
  - Numeric build-only versions (rejected: less expressive and inconsistent with current app release practices).

## Decision 4: One active configuration per app
- Decision: Maintain exactly one active update configuration per app key.
- Rationale: Simplifies reads, avoids conflict between parallel rules, and aligns with clarified requirement.
- Alternatives considered:
  - Multiple active rules by channel/platform (rejected: out of scope for this feature).
  - Version-range rule sets (rejected: increases complexity and ambiguity).

## Decision 5: Conflict handling for concurrent admin edits
- Decision: Last successful write becomes active state; always update `last_updated_at` for audit visibility.
- Rationale: Deterministic behavior satisfies edge-case expectations and keeps implementation straightforward.
- Alternatives considered:
  - Optimistic locking with version token (rejected for initial scope; can be added later if contention rises).
  - Manual conflict resolution workflow (rejected: unnecessary complexity for current scope).

## Decision 6: Module and API contract shape
- Decision: Implement a dedicated `update` module in the existing modular monolith and expose REST endpoints under `/api/v1`.
- Rationale: Matches constitution principles, existing routing patterns, and contract documentation norms in the repository.
- Alternatives considered:
  - Extend existing module (rejected: unclear ownership and coupling risk).
  - Internal-only service without endpoints (rejected: mobile app and admin interface both require API access).
