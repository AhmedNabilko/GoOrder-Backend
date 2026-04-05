# Research: Production-Grade Offers, Bundles, and Vouchers

## Decision 1: Unified campaign model with explicit ownership and scope

- **Decision**: Use one promotion campaign domain model that supports offer, bundle, and voucher with explicit owner entity (`system_admin` or `store_owner`) and scope (`application_wide` or `store_scoped`).
- **Rationale**: Avoids duplicated business logic across separate campaign types while preserving strict authorization and predictable ownership semantics.
- **Alternatives considered**:
  - Separate models/modules for admin and store campaigns (clear separation but duplicates lifecycle and evaluation logic).
  - Ad hoc scope flags per campaign type without normalized ownership model (simpler initially, harder to enforce consistently).

## Decision 2: Deterministic conflict resolution policy

- **Decision**: When application-wide and store-scoped offers conflict, apply the single highest-value eligible offer; preserve explicit compatibility rules for stackable scenarios.
- **Rationale**: Matches clarified business decision, creates predictable and testable outcomes, and reduces customer support disputes.
- **Alternatives considered**:
  - Always prioritize admin offers (simple but may disadvantage store-specific strategy).
  - Always prioritize store offers (simple but weakens platform-wide campaigns).

## Decision 3: First-order eligibility semantics

- **Decision**: Define first-order eligibility globally at application level and consume eligibility on first completed order.
- **Rationale**: Aligns with clarified assumption and prevents abuse through canceled or failed order attempts.
- **Alternatives considered**:
  - Per-store first-order logic (conflicts with application-wide campaign intent).
  - Consume on order placement (higher abuse risk).

## Decision 4: Concurrency-safe caps and budget enforcement

- **Decision**: Enforce usage and budget caps with atomic database updates in transaction boundaries and idempotent redemption finalization.
- **Rationale**: Provides correctness under concurrent checkout load and prevents over-redemption near limits.
- **Alternatives considered**:
  - Cache-first counters only (fast but can drift under failure and race conditions).
  - Fully serialized broad transactions (safe but excessive contention risk).

## Decision 5: Abuse prevention baseline

- **Decision**: Implement configurable threshold checks and suspicious-pattern flagging for repeated redemption concentration (customer/account/device/order context), with review visibility.
- **Rationale**: Balances risk control and customer friction while meeting production-grade fraud posture.
- **Alternatives considered**:
  - Strict hard-block-only approach (higher false positive risk).
  - Post-factum analysis only (higher financial leakage risk).

## Decision 6: API contract split between management and checkout runtime

- **Decision**: Separate campaign lifecycle management endpoints from checkout evaluation and redemption commit endpoints.
- **Rationale**: Keeps operational management concerns independent from high-frequency checkout execution and supports deterministic replay/explainability.
- **Alternatives considered**:
  - Single mutating apply endpoint (simpler but less auditable and less predictable).
  - Highly dynamic rule API with no explicit lifecycle transitions (flexible but hard to validate and govern).

## Quickstart Validation Outcomes

- Added first implementation pass with management endpoints for campaign create/activate/pause/retire and checkout evaluate/commit contract wiring.
- Added deterministic highest-value conflict resolution service to align with clarification decision.
- Added ownership and first-order eligibility service scaffolding to support application-wide admin offers and store-scoped owner offers.
- Added cap and abuse-related migration/model/service scaffolding for concurrency and risk control foundations.
