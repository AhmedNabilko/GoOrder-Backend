# Data Model: Category CSV Export

## Entities

### ExportRow (DTO — not persisted)

The export produces rows from a join of existing tables. No new database entities are created.

| Field | Source | Type | Description |
|-------|--------|------|-------------|
| `id` | `categories.id` | UUID | Category primary key |
| `name` | `category_translations.value` | string | English name (empty string if missing) |
| `slug` | `categories.slug` | string | URL-friendly identifier |

### Source Tables

#### categories (existing)
- `id` UUID PK
- `slug` VARCHAR(255) UNIQUE NOT NULL
- `is_published` BOOLEAN NOT NULL DEFAULT true
- `deleted_at` TIMESTAMP NULL (soft delete)

#### category_translations (existing)
- `id` UUID PK
- `category_id` UUID FK → categories.id
- `field` VARCHAR(100) NOT NULL (e.g., "name")
- `lang` VARCHAR(10) NOT NULL (e.g., "en")
- `value` TEXT NOT NULL

## Query Logic

```sql
SELECT c.id, COALESCE(ct.value, '') AS name, c.slug
FROM categories c
LEFT JOIN category_translations ct
  ON ct.category_id = c.id
  AND ct.field = 'name'
  AND ct.lang = 'en'
WHERE c.deleted_at IS NULL
  AND ($1 = false OR c.is_published = true)
ORDER BY c.sort_order ASC
LIMIT 500 OFFSET $2;
```

## Validation Rules

- `published` query param: optional boolean; defaults to `false` (export all)
- No entity-level validation needed (read-only operation)
- If zero rows returned: still write header row (`id,name,slug`) and return 200 OK

## Context Cancellation Handling

The batching loop must check `ctx.Err()` between batch iterations. If the client disconnects (broken pipe), Fiber cancels the request context. The repository/service layer must detect this and exit the loop immediately to free database connections and memory.

```go
for offset := 0; ; offset += batchSize {
    if ctx.Err() != nil {
        return // client disconnected — stop batching
    }
    // fetch batch and write to stream...
}
```

## State Transitions

N/A — this is a read-only export operation with no state changes.
