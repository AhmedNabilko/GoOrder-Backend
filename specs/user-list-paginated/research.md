# Research: List Users (Paginated & Searchable)

Research findings resolving all technical unknowns from the feature specification.

---

## Decision Summary

| Unknown | Decision |
|---|---|
| Pagination logic | Page defaults to 1, limit defaults to 20; calculate offset = (page-1)*limit |
| Search query | ILIKE for case-insensitive on first_name, last_name, email; LIKE for phone |
| Individual filters | Apply AND logic; Email/Phone use ILIKE/LIKE partial match; Name uses first_name OR last_name ILIKE |
| Role/Status filter | Exact match on role, status enums |
| Soft deletes | GORM automatically excludes DeletedAt via `Where("deleted_at IS NULL")` |
| DTO mapping | Map `models.User` → `dto.UserResponse` to strip PasswordHash, FCMToken, TokenVersion |
| TotalPages calc | (totalItems + limit - 1) / limit |
| HasNext/HasPrevious | page < totalPages / page > 1 |

---

## Detailed Research

### 1. Pagination Logic

**Decision**: Use standard offset-based pagination with configurable page/limit.

- Default page: 1
- Default limit: 20
- Max limit: 100 (hard cap to prevent OOM)
- Offset calculation: `(page - 1) * limit`
- TotalPages: `(total + limit - 1) / limit` (ceiling division)
- HasNext: `page < totalPages`
- HasPrevious: `page > 1`

**Alternative considered**: Cursor-based pagination — rejected because:
- Users need to navigate to specific pages (e.g., page 5 of 10)
- Simple page numbers are more intuitive for admin dashboards
- Current dataset size doesn't require cursor-based optimization

### 2. Search Query Construction

**Decision**: Use GORM Where clauses with ILIKE (PostgreSQL case-insensitive) for text fields.

```go
if req.Search != "" {
    search := "%" + req.Search + "%"
    query = query.Where(
        "(first_name ILIKE ? OR last_name ILIKE ? OR email ILIKE ? OR phone LIKE ?)",
        search, search, search, search,
    )
}
```

**Rationale**:
- `ILIKE` is PostgreSQL-specific case-insensitive LIKE
- GORM automatically handles `DeletedAt IS NULL` for soft delete
- Combining conditions with OR requires parentheses for correct precedence

### 3. Individual Filter Application

**Decision**: Apply each filter as an AND condition, allowing combinations.

- `email`: `WHERE email ILIKE '%' || ? || '%'`
- `phone`: `WHERE phone LIKE '%' || ? || '%'` (no ILIKE since phone numbers are case-insensitive by nature)
- `name`: `WHERE first_name ILIKE '%' || ? || '%' OR last_name ILIKE '%' || ? || '%'`
- `role`: `WHERE role = ?` (exact match from enum)
- `status`: `WHERE status = ?` (exact match from enum)

**Rationale**: Users can combine filters (e.g., all "active" drivers) for precise queries.

### 4. Role and Status Enums

**Decision**: Use case-insensitive enum validation.

From `internal/modules/user/models/user.go`:
- Roles: `customer`, `store_owner`, `driver`, `admin`
- Statuses: `active`, `inactive`, `suspended`, `pending`

The spec uses capitalized versions in the validation table; mapping:
- Spec "Customer" → model "customer"
- Spec "StoreOwner" → model "store_owner"
- Spec "Driver" → model "driver"
- Spec "Admin" → model "admin"
- Spec "Active" → model "active"
- Spec "Inactive" → model "inactive"
- Spec "Suspended" → model "suspended"
- Spec "Pending" → model "pending"

**Implementation**: The DTO validation uses lowercase enum values; the handler will normalize input to lowercase before querying.

### 5. DTO Mapping for Security

**Decision**: Explicitly map only required fields to response DTO.

Fields to **include** in `UserResponse`:
- `id` (UUID)
- `email`
- `first_name`
- `last_name`
- `phone`
- `role`
- `status`
- `email_verified`
- `avatar`
- `language`
- `created_at`

Fields to **exclude** (never expose):
- `password_hash`
- `fcm_token`
- `token_version`
- `provider_id`
- `last_login_at`
- `date_of_birth`
- `gender`
- `street`, `city`, `state`, `postal_code`, `country`
- `latitude`, `longitude`

**Rationale**: Prevents data leakage of sensitive/security fields in admin list views.

### 6. Performance Considerations

**Index Verification**:
Check if indexes exist on commonly filtered columns:
- `email` — should have unique index (exists)
- `phone` — should have index (exists)
- `first_name` — verify exists or add
- `last_name` — verify exists or add
- `role` — should have index (exists per model definition)
- `status` — verify exists

**Max Limit Cap**:
- Hard cap of 100 prevents malicious requests from loading entire table
- Even compromised admin accounts cannot cause OOM

---

## Alternatives Considered

### Alternative 1: Cursor-based pagination

Rejected because:
- Admin users need page navigation (e.g., "go to page 10")
- Current scale doesn't warrant cursor optimization
- More complex implementation

### Alternative 2: Full-text search (PostgreSQL tsvector)

Deferred because:
- Requires new migration for GIN index
- Overkill for admin dashboard use case
- ILIKE with wildcards sufficient for 10k-100k users

### Alternative 3: Separate search endpoint

Rejected because:
- Single endpoint with query params is more RESTful
- Consistent with existing API patterns in project

---

## Conclusion

All technical unknowns resolved. Implementation can proceed with the documented approach.
