# Research: Admin and Owner Analytics

## Decision 1: Module placement

- Decision: Create `internal/modules/analytics/` as a dedicated read-only module.
- Rationale: The feature spans admin-wide and store-scoped analytics, so it should not live inside `store` or `admin` as a dumping ground.
- Alternatives considered: `internal/modules/admin/analytics` and `internal/modules/store/analytics`; both were too narrow for shared analytics.

## Decision 2: Query strategy

- Decision: Use repository-owned aggregate queries with bounded date filters and purpose-built DTOs.
- Rationale: Analytics is aggregation-heavy, so direct read queries are easier to tune and avoid in-memory scans.
- Alternatives considered: ORM chaining and service-layer iteration over rows; both are less predictable at scale.

## Decision 3: Date boundaries and timezone

- Decision: Remove timezone from the final contract and use UTC half-open intervals.
- Rationale: Ignored timezone inputs create ambiguous behavior; UTC boundaries are deterministic and reduce off-by-one errors.
- Alternatives considered: Accepting timezone from the client or silently ignoring it; both were rejected.

## Decision 4: Contract shape

- Decision: Return typed analytics DTOs with explicit scope, range, granularity, and summary/chart sections.
- Rationale: Stable response shapes are easier to document, test, and extend later.
- Alternatives considered: Loose JSON maps and direct domain entities; both increase future coupling.
