# Research: Immutable Category Slugs

**Feature**: 004-category-slugs
**Date**: 2026-03-29

## Slug Generation Algorithm

**Decision**: Use `golang.org/x/text` for Unicode normalization, then regex-based sanitization
**Rationale**: The spec requires lowercase, alphanumeric + hyphens. The existing project already uses Go standard library and common packages. Using `x/text/transform` with `unicode/norm` ensures proper handling of accented characters (e.g., "Café" → "cafe") before stripping non-ASCII.
**Alternatives considered**:
- Pure regex without Unicode normalization: Would leave accented chars or strip them entirely (e.g., "Café" → "caf" losing the 'e')
- Third-party slug libraries (goslug): Adds unnecessary dependency for a simple, well-defined algorithm

## Slug Collision Prevention

**Decision**: Append 4-character alphanumeric suffix (`-xxxx`) using `crypto/rand` when collision detected
**Rationale**: The spec requires random suffix for auto-generated slugs. `crypto/rand` provides better distribution than `math/rand` for collision avoidance. 4 characters (36^4 = 1.6M combinations) is sufficient for category-scale data.
**Alternatives considered**:
- Sequential numeric suffix (`-1`, `-2`): Predictable, less SEO-friendly
- Longer suffix (6+ chars): Unnecessary overhead for category count

## UUID vs String Identifier Detection

**Decision**: Use `uuid.Parse()` to determine identifier type in the handler
**Rationale**: The existing codebase already uses `github.com/google/uuid` extensively. `uuid.Parse()` returns an error for non-UUID strings, making it a natural discriminator. If parse succeeds → query by ID; if fails → query by slug.
**Alternatives considered**:
- Regex-based UUID detection: Redundant when uuid.Parse already does this
- Separate endpoints (`/categories/id/:id` and `/categories/slug/:slug`): Violates spec requirement for unified endpoint

## Database Migration Strategy

**Decision**: Three-phase migration using goose: (1) ADD nullable column, (2) UPDATE with generated slugs, (3) ALTER to NOT NULL + UNIQUE
**Rationale**: The spec explicitly requires this approach. The existing project uses goose with `+goose StatementBegin/End` for complex SQL. The populate step will join with `category_translations` to get the English name.
**Alternatives considered**:
- Single migration with default value: Cannot generate meaningful slugs from existing data
- Application-level backfill: Adds deployment complexity; SQL is more reliable for bulk operations

## Slug Immutability Enforcement

**Decision**: Exclude slug from update queries at the service layer (not DB-level constraint)
**Rationale**: The service already controls which fields are updated. Adding a DB trigger would add complexity without clear benefit since the service layer is the single point of writes. The handler simply doesn't accept a slug field in the update DTO.
**Alternatives considered**:
- DB trigger to reject slug changes: Adds DB complexity; harder to debug
- GORM callback (`BeforeUpdate`): Works but less explicit than service-layer control

## Soft-Delete Consideration

**Decision**: Slug uniqueness constraint applies only to non-deleted records (partial unique index)
**Rationale**: If a category is soft-deleted, its slug should be available for reuse. The existing pattern uses `deleted_at IS NULL` for active records.
**Alternatives considered**:
- Global unique constraint including deleted: Would permanently block slug reuse after deletion

## Empty Slug Handling (FR-011)

**Decision**: Reject category creation with 400 error when the English name produces an empty slug after sanitization
**Rationale**: Requires admin to provide a meaningful manual slug rather than generating opaque fallback identifiers. This ensures all slugs are human-readable and SEO-friendly, which is the primary goal of the feature.
**Alternatives considered**:
- UUID-based fallback slug (e.g., `cat-550e8400`): Always unique but defeats SEO/readability purpose
- Generic prefix with random suffix (e.g., `category-a7x9`): Opaque, not meaningful to users
- Sequential ID (e.g., `category-42`): Predictable, not SEO-friendly

## Long Slug Truncation (FR-012)

**Decision**: Truncate auto-generated slugs to 255 characters at the nearest hyphen boundary
**Rationale**: Preserves word boundaries for readability. Truncating at hyphens avoids splitting words mid-character (e.g., "electro" instead of "electronics"). This follows common URL-slug conventions (WordPress, GitHub).
**Alternatives considered**:
- Hard-cut at 255 characters: May split a word, producing unreadable slugs like "best-smartphones-and-acce" instead of "best-smartphones-and-accessories"
- Truncate to 200 chars leaving room for collision suffix: Adds complexity; 255 is already generous and collisions at that length are negligible
- Reject creation if slug exceeds 255: Forces admin to rename category unnecessarily
