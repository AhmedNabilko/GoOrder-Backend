# Research: City Module

**Branch**: `001-city-module` | **Date**: 2026-03-10

---

## Decision 1: Translation Storage Pattern

**Decision**: EAV (Entity–Attribute–Value) table identical to `category_translations` schema.

**Rationale**: The project already uses this pattern in `category_translations` (and `product_translations`, `store_translations` in the i18n module). Reusing it keeps schema consistency, allows the same `UpsertTranslations` + `GetTranslations` repository helpers, and lets the existing `resolveTranslation` / `buildResponse` logic be copied directly. No new mechanism is needed.

**Alternatives considered**:
- Inline columns (`name_en`, `name_ar`): Rejected — breaks when a third language is added; not consistent with existing modules.
- JSONB column: Rejected — harder to query and index per-language; not used anywhere else in the project.

---

## Decision 2: Point-in-Polygon Algorithm

**Decision**: Pure Go ray-casting algorithm implemented in `internal/common/geo/polygon.go` (no external GIS library).

**Rationale**: The project has no existing GIS library in `go.mod`. PostGIS is not configured. The boundary polygons for city delivery zones are simple convex/concave shapes that are well-handled by ray-casting. Introducing a GIS library (e.g., `paulmach/orb`) adds a heavy dependency for a straightforward geometric check.

**Implementation**:
```
BoundaryPolygon stored as JSONB in PostgreSQL.
Go type: []GeoPoint where GeoPoint = {Lat float64, Lng float64}.
Algorithm: Ray casting (even-odd rule) — O(n) per check.
Edge case: polygon with < 3 points → treated as invalid → city skipped (non-deliverable).
```

**Alternatives considered**:
- PostGIS `ST_Contains`: Rejected — requires PostGIS extension which is not in the current Docker setup.
- `paulmach/orb` library: Rejected — unnecessary dependency for simple polygon check.
- Radius-based check: Rejected — inaccurate for irregular city boundaries; overridden by clarification Q2.

---

## Decision 3: Delivery Check Response Shape

**Decision**: `{is_available: bool, city?: {name, base_delivery_fee, service_fee_rate, support_phone, currency_code}}` — city object only present when `is_available = true`.

**Rationale**: Confirmed in clarification Q3. Gives the client everything needed to display delivery info (fee summary, contact) without exposing internal fields (polygon, coordinates, raw IDs).

---

## Decision 4: Search Implementation

**Decision**: Single `q` query parameter on the `GET /api/v1/cities` list endpoint. Matched against `city_translations.value` (all languages, all fields) using `ILIKE '%q%'`.

**Rationale**: The spec requires a single search param that works across all language translations. The EAV table stores all translation values in a single `value` column, so a single `ILIKE` query on that column naturally covers all languages and fields (name + description). This avoids full-text search complexity for V1.

**Alternatives considered**:
- Separate `GET /api/v1/cities/search` endpoint: Considered but search is just a filtered list — merging into the list endpoint avoids duplication and route conflicts with `/:id`.
- Full-text search with `tsvector` columns: Deferred — the i18n module has this pattern (`tsv_en`, `tsv_ar` on `product_translations`) but it requires additional index setup. Not needed for V1 at city data scale.

---

## Decision 5: Admin Authorization

**Decision**: Same `AuthMiddleware` + `RequireAdmin()` middleware chain already applied to category admin routes.

**Rationale**: Confirmed in clarification Q1. The constitution (Principle III) mandates RBAC via middleware. City admin routes use the identical guard — no new permission model.

---

## Decision 6: Invalid Coordinate Handling

**Decision**: Non-numeric or out-of-range lat/lng → return `{is_available: false}` silently (no error response).

**Rationale**: Confirmed in clarification Q5. Consistent with the delivery check semantics — "we don't deliver here" is the correct user-facing answer regardless of why the check failed.

---

## Decision 7: Boundary Polygon Storage Format

**Decision**: JSONB column in PostgreSQL; Go struct field typed as `json.RawMessage`; deserialized to `[]GeoPoint` at service layer before polygon check.

**Rationale**: JSONB allows flexible polygon shapes, is natively supported by PostgreSQL 15+, and integrates cleanly with GORM using `type:jsonb` tag. The geo utility package handles deserialization.

---

## Decision 8: City Name Uniqueness

**Decision**: Unique constraint on (city_id=*, field='name', lang='en') — enforced at repository layer via `NameExists(ctx, "en", name, excludeID)` check before insert/update, matching the categories module pattern exactly.

**Rationale**: Confirmed in clarification Q4. Using the same pre-check pattern avoids complex DB-level constraint on the EAV table (which would require a filtered unique index on value where field='name' and lang='en').

---

## Decision 9: Module File Structure

**Decision**: `internal/modules/cities/` with sub-layers `dto/`, `models/`, `repository/`, `service/`, `handlers/` — identical to categories module layout.

**Rationale**: Required by Constitution Principle I (Modular Monolith Architecture). Every module MUST have exactly these five sub-layers.

---

## Decision 10: Geo Utility Placement

**Decision**: `internal/common/geo/polygon.go` — shared utility package.

**Rationale**: Constitution Principle I states shared utilities belong in `internal/common/` or `internal/pkg/`. Point-in-polygon is a pure geometric utility with no module-specific dependencies; placing it in `common/geo` makes it reusable if other modules (e.g., driver module) need geofencing.
