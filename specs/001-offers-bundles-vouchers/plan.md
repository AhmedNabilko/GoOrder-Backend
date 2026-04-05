# Implementation Plan: Production-Grade Offers, Bundles, and Vouchers

**Branch**: `001-offers-bundles-vouchers` | **Date**: 2026-04-01 | **Spec**: `/home/kira/Work/Side Projects/GoOrder Backend/specs/001-offers-bundles-vouchers/spec.md`
**Input**: Feature specification from `/specs/001-offers-bundles-vouchers/spec.md`

## Summary

Implement a production-grade promotions module that supports offers, bundles, and vouchers with two ownership scopes (store owner and system admin), deterministic checkout application, global first-order free-shipping campaigns, strong redemption controls, abuse detection, and measurable campaign performance insights.

## Technical Context

**Language/Version**: Go 1.21+  
**Primary Dependencies**: Fiber v2, GORM, go-playground/validator v10, zerolog, Viper, redis/go-redis/v9  
**Storage**: PostgreSQL 15+ (primary), Redis (rate limiting and optional evaluation caching)  
**Testing**: Go test (`go test -v ./...`), table-driven unit tests, integration tests for promotion evaluation and redemption consistency  
**Target Platform**: Linux server (containerized deployment)  
**Project Type**: Backend web-service (modular monolith)  
**Performance Goals**: 99% of promotion evaluations complete within 300 ms at checkout; support sustained peak campaign traffic without incorrect discount outcomes  
**Constraints**: Deterministic promotion outcomes for identical inputs; no redemption beyond configured caps; full auditability of lifecycle and redemption events; all routes under `/api/v1`  
**Scale/Scope**: Multi-store platform with application-wide campaigns, thousands of active campaigns, and high concurrent checkout attempts during peak events

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Modular Monolith Architecture**: PASS - plan introduces a dedicated promotions module under `internal/modules/` and keeps shared concerns in `internal/common` or `internal/pkg`.
- **II. Security by Default**: PASS - plan includes role-based ownership boundaries, abuse controls, deterministic rule evaluation, and secure operational defaults.
- **III. Layered Module Structure**: PASS - design maps cleanly to handlers -> service -> repository -> models.
- **IV. Explicit Error Handling**: PASS - contracts and quickstart assume standardized domain error mapping and response envelopes.
- **V. API Consistency**: PASS - endpoints are versioned under `/api/v1`, response envelope is preserved, and UUID-centric entity design is maintained.
- **VI. Observability**: PASS - explicit metrics and audit trail requirements are built into design artifacts.
- **VII. Simplicity & YAGNI**: PASS - single module with deterministic rule engine and minimal required abstractions.

No constitutional violations identified.

## Project Structure

### Documentation (this feature)

```text
specs/001-offers-bundles-vouchers/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── promotions-api.yaml
└── tasks.md
```

### Source Code (repository root)

```text
cmd/
└── api/
    └── main.go

internal/
├── common/
│   ├── errors/
│   ├── responses/
│   └── validators/
├── middleware/
└── modules/
    ├── admin/
    ├── auth/
    ├── store/
    └── promotions/
        ├── dto/
        ├── handlers/
        ├── models/
        ├── repository/
        └── service/

tests/
├── integration/
└── unit/
```

**Structure Decision**: Use a single backend modular-monolith structure and add a new `internal/modules/promotions/` module. Keep HTTP routing centralized in `cmd/api/main.go` and adhere to existing layered conventions.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| None | N/A | N/A |

## Constitution Check (Post-Design Re-check)

- **I. Modular Monolith Architecture**: PASS - module boundaries, shared concerns, and centralized route registration remain intact.
- **II. Security by Default**: PASS - ownership authorization, deterministic redemption controls, and abuse checks are included in design artifacts.
- **III. Layered Module Structure**: PASS - handlers/service/repository/models layering is preserved in planned structure.
- **IV. Explicit Error Handling**: PASS - contracts and quickstart assume standardized app error mapping and explicit rejection reasons.
- **V. API Consistency**: PASS - contract paths are under `/api/v1` and response envelope shape is preserved.
- **VI. Observability**: PASS - performance snapshots and fraud signal outputs are designed explicitly.
- **VII. Simplicity & YAGNI**: PASS - design uses a single promotions module with no unjustified abstractions.

No constitutional violations identified after design.
