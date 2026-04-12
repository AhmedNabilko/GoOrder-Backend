# Research: Catalog Bulk Import API

**Date**: 2026-04-01

## Research Tasks

### 1. CSV Parsing Library

**Decision**: Use Go stdlib `encoding/csv`
**Rationale**: No external dependency needed. Stdlib CSV parser handles quoted fields, newlines in fields, and custom delimiters. Sufficient for the four well-defined CSV files (items, groups, values, translations).
**Alternatives considered**:
- `gocarina/gocsv` — struct-tag based parsing, but adds dependency for minimal benefit since CSV schemas are fixed
- `jszwec/csvutil` — higher-level mapping, but stdlib is adequate with manual row-to-struct conversion

### 2. Concurrent Image Download Strategy

**Decision**: Use `errgroup.Group` with configurable concurrency limit (default 10)
**Rationale**: `golang.org/x/sync/errgroup` is already a transitive dependency. Provides context cancellation on first error, semaphore via `SetLimit()`. Images download before DB transaction opens — failures are collected, not fatal.
**Alternatives considered**:
- Worker pool pattern — more code, same result
- Sequential download — too slow for 500 images target
- `panjf2000/ants` — heavyweight goroutine pool for this use case

### 3. Import Locking Mechanism

**Decision**: PostgreSQL advisory lock keyed by store ID (`pg_advisory_xact_lock(storeID)`)
**Rationale**: Advisory locks are lightweight, automatically released on transaction end or connection close. No migration needed. Prevents concurrent imports for same store without blocking reads. Use `pg_try_advisory_xact_lock` for non-blocking check → return 409 Conflict if lock held.
**Alternatives considered**:
- Redis-based lock — adds Redis dependency complexity; advisory locks are simpler and transaction-bound
- DB row lock on a `import_locks` table — table bloat, cleanup complexity
- `SELECT ... FOR UPDATE` on store row — blocks unrelated store updates

### 4. Atomic Transaction Design

**Decision**: Single GORM transaction wrapping all inserts (items, groups, values, translations, images). Image downloads happen *before* the transaction.
**Rationale**: Spec requires "either all data records are created or none are" (SC-003), but image download failures are explicitly excluded from this atomicity. Two-phase approach: (1) download images + collect failures, (2) open transaction + insert all DB records + commit.
**Alternatives considered**:
- Single transaction including image downloads — can't roll back S3 uploads
- Saga pattern — overkill for single-service operation
- Database savepoints — unnecessary complexity

### 5. Handle-Based Relational Mapping

**Decision**: In-memory maps keyed by handle string → UUID. Parse all CSVs first, build maps, then resolve references.
**Rationale**: Handles are transient semantic identifiers used only within the CSV payload (not persisted). Process: (1) parse all CSVs into structs, (2) validate cross-references using handle maps, (3) resolve handles to new UUIDs during insert.
**Alternatives considered**:
- Store handles in DB — violates spec assumption that handles are not persisted
- Two-pass DB approach — unnecessary complexity

### 6. CSV Row Validation Strategy

**Decision**: Two-pass validation — (1) structural validation per row (required fields, types, ranges), (2) relational validation across all rows after parsing complete
**Rationale**: Spec requires all errors in single response (FR-012). Structural errors found during parse, relational errors (missing references, missing en translations) found after all CSVs parsed. All errors collected before returning.
**Alternatives considered**:
- Fail-fast on first error — violates FR-012
- Database validation pass — unnecessary roundtrip; all relationships are within the CSV payload or category slugs

### 7. File Size Validation

**Decision**: Check `Content-Length` header before reading body; also track cumulative bytes during multipart parsing
**Rationale**: Fiber's body limit can be configured per route, but we need combined 15MB limit across 4 files. Check each file header's size field before reading content.
**Alternatives considered**:
- Fiber global body limit — applies to total body, not individual files
- Read all files then check size — wastes memory on oversized payloads
