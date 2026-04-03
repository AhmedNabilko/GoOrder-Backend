# CLI Interface Contract: Database Seeding Script

**Feature**: 001-db-seeding  
**Date**: 2026-04-01  
**Type**: Command-Line Interface

## Overview

This document defines the command-line interface contract for the database seeding script used to populate the GoOrder Backend with demo data for frontend development and testing.

---

## Command Specification

### Binary Name
`seed` (or `goorder-seed`)

### Location
- Source: `cmd/seed/main.go`
- Compiled: `bin/seed` (or `bin/goorder-seed`)

### Invocation

```bash
# Direct execution via go run
go run cmd/seed/main.go

# Compiled binary
./bin/seed

# Via Makefile (recommended)
make seed
```

---

## Command Arguments

### No Arguments (MVP)

The MVP version accepts **no command-line arguments**. All configuration is derived from environment variables (database connection settings loaded via existing `internal/config` and `.env` file).

**Future Enhancements** (not in MVP):
```bash
# Potential future flags (not implemented in initial version)
./bin/seed --clean        # Drop all data before seeding
./bin/seed --env staging  # Specify environment config
./bin/seed --verbose      # Detailed logging
./bin/seed --skip users   # Skip specific entity types
```

---

## Exit Codes

| Code | Meaning | Description |
|------|---------|-------------|
| `0` | Success | Seeding completed successfully, all entities created or already exist |
| `1` | Failure | One or more seeding operations failed (see stderr for details) |
| `2` | Configuration Error | Database connection failed or configuration missing |

---

## Input

### Environment Variables (via `.env`)

The script reads database configuration from environment variables (same as main API):

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=goorder_db
DB_SSLMODE=disable
```

**No additional environment variables required** for seeding.

---

## Output

### Standard Output (stdout)

Structured logging with summary-level messages:

```
INFO: Starting GoOrder database seeding...
INFO: Loaded configuration: database=goorder_db host=localhost
INFO: Checking for existing demo data...
INFO: Found existing demo users, skipping user creation
INFO: Created 3 cities with translations
INFO: Created 9 categories with 36 translations
INFO: Created 5 stores with translations
INFO: Created 25 menu items with images and translations
INFO: Created 50 option groups with 150 option values
INFO: Created 3 driver profiles
INFO: Created 4 user addresses
INFO: Created 20 system translation keys
INFO: ✓ Seeding completed successfully in 8.3s
INFO: Total entities created: 653
```

**Log Format**: `<LEVEL>: <message>`

**Log Levels**: `INFO`, `ERROR`, `FATAL`

### Standard Error (stderr)

Error messages with context (only on failures):

```
ERROR: Failed to create menu items: pq: foreign key violation (store_id)
ERROR: Failed to create driver profile for user demo-driver@goorder.local: duplicate key value
```

### Success Output Example

```
INFO: Starting GoOrder database seeding...
INFO: Database connection established
INFO: Checking for existing demo data (demo user: demo-customer@goorder.local)...
INFO: No existing demo data found, proceeding with seeding
INFO: [1/10] Creating 8 demo users...
INFO: ✓ Created 8 users
INFO: [2/10] Creating 3 cities with translations...
INFO: ✓ Created 3 cities + 6 translations
INFO: [3/10] Creating 9 hierarchical categories...
INFO: ✓ Created 9 categories + 36 translations
INFO: [4/10] Creating 5 stores with translations...
INFO: ✓ Created 5 stores + 20 translations
INFO: [5/10] Creating 25 menu items with images...
INFO: ✓ Created 25 menu items + 100 translations + 15 images
INFO: [6/10] Creating option groups and values...
INFO: ✓ Created 50 option groups + 150 option values + 400 translations
INFO: [7/10] Creating 3 driver profiles...
INFO: ✓ Created 3 driver profiles
INFO: [8/10] Creating 4 user addresses...
INFO: ✓ Created 4 addresses
INFO: [9/10] Creating 20 system translation keys...
INFO: ✓ Created 20 translations
INFO: [10/10] Finalizing seeding...
INFO: ✓ Seeding completed successfully in 8.3s
INFO: Total entities: 653
```

### Idempotency Output Example (Re-run)

```
INFO: Starting GoOrder database seeding...
INFO: Database connection established
INFO: Checking for existing demo data (demo user: demo-customer@goorder.local)...
INFO: ✓ Found existing demo users, skipping all seeding operations
INFO: Seeding check completed in 0.5s
INFO: Database already contains demo data
```

### Partial Failure Output Example

```
INFO: Starting GoOrder database seeding...
INFO: [1/10] Creating 8 demo users...
INFO: ✓ Created 8 users
INFO: [2/10] Creating 3 cities with translations...
ERROR: Failed to create cities: pq: duplicate key value violates unique constraint "cities_pkey"
INFO: [3/10] Creating 9 hierarchical categories...
INFO: ✓ Created 9 categories + 36 translations
...
INFO: Seeding completed with errors in 5.2s
INFO: Successfully created: users, categories, stores
INFO: Failed: cities
ERROR: Seeding completed with errors, see above for details
(exit code 1)
```

---

## Behavior Specification

### Idempotency

**Detection Method**: Check for existence of predefined demo user email: `demo-customer@goorder.local`

```sql
SELECT COUNT(*) FROM users WHERE email LIKE 'demo-%@goorder.local';
```

**Behavior**:
- If count > 0: Log "Demo data already exists" and exit successfully (code 0) without creating any entities
- If count = 0: Proceed with full seeding

**Rationale**: Prevents duplicate data on re-runs, allows safe execution in CI/CD pipelines.

### Partial Failure Handling

**Non-Transactional**: Each entity type is seeded independently (no single transaction wrapping all operations)

**Continuation Strategy**: If one entity type fails (e.g., cities), continue attempting to seed remaining types

**Error Accumulation**: Collect all errors and report at end

**Exit Code**: Return `1` if any entity type failed, even if others succeeded

**Rationale**: Allows re-run to complete missing entities without rolling back successfully created ones.

### Dependency Ordering

Entities are created in strict dependency order to satisfy foreign key constraints:

1. Users
2. Cities
3. Categories (parent categories first, then children)
4. Stores (requires Users, Cities, StoreCategories from migration)
5. Menu Items (requires Stores, Categories)
6. Option Groups (requires Menu Items)
7. Option Values (requires Option Groups)
8. Driver Profiles (requires Users, Cities)
9. Addresses (requires Users, Cities)
10. System Translations (independent, can be anytime)

**Guarantee**: All foreign key references point to already-created entities.

### Performance

**Target**: Complete seeding in <30 seconds for ~653 entities

**Optimization Techniques**:
- Batch inserts for large datasets (option values use `CreateInBatches(50)`)
- Minimize database round-trips (load UUIDs once, reuse in memory)
- Disable unnecessary GORM hooks if safe
- Single database connection (no connection pool overhead)

**Benchmark**: ~10-15 entities/second on standard development hardware.

---

## Database State Requirements

### Pre-Conditions

1. **Database exists**: PostgreSQL database specified in `DB_NAME` must exist
2. **Migrations applied**: All schema migrations must be up-to-date (tables, constraints, indexes exist)
3. **StoreCategories seeded**: Migration `20260318000003_seed_store_categories.sql` must have run (8 store categories exist)
4. **Database accessible**: Valid credentials, network reachable, PostgreSQL running

### Post-Conditions (Success)

1. **8 demo users** exist with emails matching `demo-*@goorder.local` pattern
2. **3 cities** exist (Cairo, Alexandria, Giza) with bilingual translations
3. **9 product categories** exist with hierarchical relationships
4. **5 stores** exist with approved status and bilingual content
5. **25 menu items** exist across stores with images and translations
6. **50 option groups + 150 option values** exist with price adjustments and translations
7. **3 driver profiles** exist assigned to cities
8. **4 user addresses** exist for customer accounts
9. **20 system translations** exist in translations table
10. **All foreign key relationships valid** (no orphaned records)
11. **100% translation coverage** (all entities with translatable fields have en + ar translations)

### Post-Conditions (Idempotent Re-run)

- **No duplicate records created**
- **Existing demo data unchanged**
- **Exit code 0** with log message indicating data already exists

---

## Error Handling

### Database Connection Errors

**Trigger**: Cannot connect to PostgreSQL

**Output**:
```
ERROR: Failed to connect to database: dial tcp [::1]:5432: connect: connection refused
FATAL: Database connection failed, cannot proceed with seeding
```

**Exit Code**: `2`

### Missing Migrations Errors

**Trigger**: Required table doesn't exist (e.g., `users` table missing)

**Output**:
```
ERROR: Failed to create users: relation "users" does not exist
FATAL: Database schema incomplete, please run migrations first
```

**Exit Code**: `2`

### Duplicate Key Constraint Violations

**Trigger**: Unique constraint violation (shouldn't happen with proper idempotency check)

**Output**:
```
ERROR: Failed to create user demo-customer@goorder.local: duplicate key value violates unique constraint "users_email_key"
```

**Exit Code**: `1`

**Mitigation**: Idempotency check should prevent this, but if it occurs, log and continue with other entities.

### Foreign Key Constraint Violations

**Trigger**: Attempting to create entity with invalid foreign key reference

**Output**:
```
ERROR: Failed to create store: insert or update on table "stores" violates foreign key constraint "fk_stores_owner"
ERROR: Detail: Key (owner_id)=(00000000-0000-0000-0000-000000000000) is not present in table "users"
```

**Exit Code**: `1`

**Mitigation**: Strict dependency ordering ensures this shouldn't occur. If it does, indicates logic bug.

---

## Security Considerations

### Password Hashing

**Requirement**: All demo user passwords MUST be hashed using `hash.HashPassword()` (bcrypt)

**Shared Password**: `Demo@123` (documented, non-secret)

**No Plain Text**: Never log or output plain text passwords

### Credentials Exposure

**Demo User Emails**: Publicly documented (intentional, for frontend testing)

**Database Credentials**: Read from `.env`, never logged or exposed in output

**No Sensitive Data**: Demo data contains only fictitious information (no real PII)

---

## Testing Contract

### Manual Test: Fresh Database

```bash
# Setup
dropdb goorder_db && createdb goorder_db
goose -dir migrations postgres "connection_string" up

# Execute
go run cmd/seed/main.go

# Verify
psql goorder_db -c "SELECT COUNT(*) FROM users WHERE email LIKE 'demo-%@goorder.local';"
# Expected: 8
```

**Exit Code**: `0`

### Manual Test: Re-run (Idempotency)

```bash
# Execute twice
go run cmd/seed/main.go
go run cmd/seed/main.go

# Verify no duplicates
psql goorder_db -c "SELECT COUNT(*) FROM users WHERE email LIKE 'demo-%@goorder.local';"
# Expected: Still 8
```

**Exit Code**: `0` (both runs)

### Manual Test: Partial Failure Recovery

```bash
# Seed initial data
go run cmd/seed/main.go

# Manually delete some entities (e.g., stores)
psql goorder_db -c "DELETE FROM stores;"

# Re-run
go run cmd/seed/main.go

# Verify
# Expected: Users still exist (not recreated), stores recreated
```

**Behavior**: Should skip users (already exist), attempt to recreate stores

---

## Integration with Makefile

### Recommended Makefile Target

```makefile
# Add to Makefile
seed: ## Seed database with demo data
	@echo "Seeding database with demo data..."
	@go run cmd/seed/main.go

seed-reset: ## Reset database and seed with demo data
	@echo "Resetting database..."
	@make db-reset
	@echo "Seeding demo data..."
	@go run cmd/seed/main.go

seed-build: ## Build seeding binary
	@echo "Building seed binary..."
	@go build -o bin/seed cmd/seed/main.go
```

**Usage**:
```bash
make seed           # Run seeding script
make seed-reset     # Drop all data, run migrations, then seed
make seed-build     # Build standalone binary
```

---

## Example Session Transcript

```bash
$ make seed
Seeding database with demo data...
INFO: Starting GoOrder database seeding...
INFO: Database connection established (database: goorder_db, host: localhost:5432)
INFO: Checking for existing demo data (demo-customer@goorder.local)...
INFO: No existing demo data found, proceeding with seeding
INFO: [1/10] Creating 8 demo users...
INFO: ✓ Created 8 users (2 customers, 3 store owners, 2 drivers, 1 admin)
INFO: [2/10] Creating 3 cities with translations...
INFO: ✓ Created 3 cities (Cairo, Alexandria, Giza) + 6 translations
INFO: [3/10] Creating 9 hierarchical categories...
INFO: ✓ Created 3 parent categories + 6 child categories + 36 translations
INFO: [4/10] Creating 5 stores with translations...
INFO: ✓ Created 5 stores (all approved) + 20 translations
INFO: [5/10] Creating 25 menu items with images...
INFO: ✓ Created 25 menu items + 100 translations + 15 images
INFO: [6/10] Creating option groups and values...
INFO: ✓ Created 50 option groups + 150 option values + 400 translations
INFO: [7/10] Creating 3 driver profiles...
INFO: ✓ Created 3 driver profiles (Cairo, Alexandria, Giza coverage)
INFO: [8/10] Creating 4 user addresses...
INFO: ✓ Created 4 addresses (2 per customer user)
INFO: [9/10] Creating 20 system translation keys...
INFO: ✓ Created 20 translations (auth, validation, error, notification)
INFO: [10/10] Finalizing seeding...
INFO: ✓ Database seeding completed successfully in 8.3s
INFO: Total entities created: 653

$ echo $?
0

$ make seed
Seeding database with demo data...
INFO: Starting GoOrder database seeding...
INFO: Database connection established
INFO: Checking for existing demo data (demo-customer@goorder.local)...
INFO: ✓ Found 8 existing demo users, skipping all seeding operations
INFO: Database already contains demo data
INFO: Seeding check completed in 0.5s

$ echo $?
0
```

---

## Future Enhancements (Out of Scope for MVP)

1. **Configurable data volume**: `--users 10 --stores 20` flags
2. **Entity-specific seeding**: `--only users,cities` flag
3. **Clean mode**: `--clean` to drop all data before seeding
4. **Verbose logging**: `--verbose` for per-entity logs
5. **JSON output**: `--format json` for CI/CD integration
6. **Dry run**: `--dry-run` to validate without writing
7. **Custom password**: `--password "CustomPass@123"` for demo accounts

---

## Contract Compliance

This CLI interface contract guarantees:

✅ **Deterministic behavior**: Same inputs → same outputs  
✅ **Idempotency**: Re-running is safe and produces no duplicates  
✅ **Clear success/failure signals**: Exit codes and logs unambiguous  
✅ **No user interaction required**: Fully automated, suitable for CI/CD  
✅ **Graceful error handling**: Failures are logged with context  
✅ **Performance SLA**: Completes in <30 seconds for 653 entities  
✅ **Zero configuration** (beyond existing .env): Works out of the box  
✅ **Consistent output format**: Structured logs, machine-parseable  

---

## Document History

- **2026-04-01**: Initial version (MVP scope)
