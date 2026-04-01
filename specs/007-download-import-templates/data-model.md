# Data Model: Download Import Templates API

## Overview

This feature does not introduce new database entities or schema changes. The implementation serves a static, embedded file and relies on existing entities for authentication and authorization.

## Existing Entities Used

### User (from user module)

**Purpose**: Identifies the authenticated user and their role for access control and rate limiting.

**Relevant Fields**:
| Field | Type | Usage |
|-------|------|-------|
| `id` | UUID | Primary identifier for rate limiting key and audit logging |
| `role` | UserRole | Must be `admin` to access the endpoint |

**Relationships**: N/A (read-only access for this feature)

**State Transitions**: N/A

### Template Archive (Static Asset)

**Purpose**: Pre-built ZIP file containing CSV templates for catalog bulk import.

**Characteristics**:
- Not a database entity
- Embedded in binary at compile time via `go:embed`
- Located at `internal/modules/catalogimport/templates/templates.zip`
- Size: < 10KB

**Contents**:
| File Name | Purpose |
|-----------|---------|
| `items_template.csv` | CSV headers and sample data for catalog items |
| `modifier_groups_template.csv` | CSV headers and sample data for modifier groups |
| `modifier_values_template.csv` | CSV headers and sample data for modifier values |
| `translations_template.csv` | CSV headers and sample data for item translations |

## Rate Limit Tracking (In-Memory)

**Purpose**: Track download attempts per user to enforce 10 downloads/hour limit.

**Structure** (in-memory, not persisted):
```go
type downloadTracker struct {
    mu       sync.Mutex
    attempts map[string]*windowEntry
}

type windowEntry struct {
    count    int
    resetAt  time.Time
}
```

**Key**: User ID (string)
**Value**: Count of downloads in current 1-hour window
**Lifecycle**: Resets when window expires, cleared on server restart

## Download Audit Log (Application Logs)

**Purpose**: Record all download attempts for compliance and debugging.

**Log Entry Fields**:
| Field | Type | Description |
|-------|------|-------------|
| `user_id` | UUID | Authenticated user's ID |
| `timestamp` | Time | When the download was attempted |
| `status` | string | "success", "forbidden", "unauthorized", "rate_limited" |
| `ip` | string | Client IP address |
| `action` | string | "download_import_templates" |

**Storage**: Application logs (zerolog), not database table

## Validation Rules

### Access Control
1. Request must include valid JWT token (handled by `middleware.AuthMiddleware`)
2. User must have `admin` role (handled by `middleware.RequireAdmin()`)
3. User account must be active

### Rate Limiting
1. Maximum 10 downloads per user per hour
2. Rate limit key: user ID
3. Window: Fixed 1-hour windows
4. Response on exceed: HTTP 429 with `RATE_LIMIT_EXCEEDED` error code

### Response Validation
1. Content-Type must be `application/zip`
2. Content-Disposition must be `attachment; filename="catalog_import_templates.zip"`
3. ZIP must contain exactly 4 CSV files as specified

## No New Database Migrations Required

This feature adds no new tables, columns, or indexes. It operates entirely on existing infrastructure.
