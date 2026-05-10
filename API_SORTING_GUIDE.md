# API Sorting Filters Guide

This document provides a comprehensive guide for all GET endpoints that support sorting in the GoOrder Backend API.

## Overview

All paginated GET endpoints support optional sorting via query parameters:
- `sort_by`: The field to sort by (field-specific; see endpoint details below)
- `sort_dir`: The sort direction - either `asc` (ascending) or `desc` (descending)

When neither parameter is provided, endpoints use their default sort order. Case-insensitive.

---

## Sorting by Module

### Activities
**Endpoint:** `GET /api/v1/activities`
- **Sort Fields:** `date`, `created_at`, `name`
- **Default:** `date` (descending)

### Banners
**Admin Endpoint:** `GET /api/v1/admin/banners`
- **Sort Fields:** `display_order`, `created_at`
- **Default:** `display_order ASC NULLS LAST, created_at DESC`
- **Filter Parameters:** `city_id`, `store_id`, `is_active`, `page`, `limit`

### Categories
**Endpoint:** `GET /api/v1/categories`
- **Sort Fields:** `created_at`, `name` (configured per endpoint)
- **Default:** `created_at` (descending)
- **Special:** Supports `tree` parameter for hierarchical view (disables pagination)

### Cities
**Endpoint:** `GET /api/v1/cities`
- **Sort Fields:** `created_at`, `name`
- **Default:** `created_at` (descending)
- **Filter Parameters:** `page`, `limit`, `q` (search term)

### Menu Items
**Public Endpoint:** `GET /api/v1/stores/{store_id}/menu-items`
- **Sort Fields:** `price`, `sort_order`, `created_at`
- **Default:** `sort_order` (ascending)
- **Filter Parameters:** `search`, `category_id`, `is_available`, `is_active`, `min_price`, `max_price`, `page`, `limit`

**Admin Endpoint:** `GET /api/v1/admin/stores/{store_id}/menu-items`
- **Sort Fields:** `price`, `sort_order`, `created_at`
- **Default:** `sort_order` (ascending)

### Orders
**Customer Orders:** `GET /api/v1/orders`
- **Sort Fields:** `created_at`, `order_number`, `total`, `status`
- **Default:** `created_at` (descending)
- **Authentication:** Required (BearerAuth)

**Store Orders (Admin/Owner):** `GET /api/v1/stores/{store_id}/orders`
- **Sort Fields:** `created_at`, `order_number`, `total`, `status`
- **Default:** `created_at` (descending)
- **Filter Parameters:** `order_number`, `status`, `payment_status`, `page`, `page_size`
- **Authentication:** Required (BearerAuth) - Admin/Store Owner only

### Reviews
**Store Reviews:** `GET /api/v1/stores/{store_id}/reviews`
- **Sort Fields:** `created_at`, `rating`
- **Default:** `created_at` (descending)
- **Filter Parameters:** `page`, `page_size`

**Mall Reviews:** `GET /api/v1/malls/{mall_id}/reviews`
- **Sort Fields:** `created_at`, `rating`
- **Default:** `created_at` (descending)
- **Filter Parameters:** `page`, `page_size`

### Stores
**Public Endpoint:** `GET /api/v1/stores`
- **Sort Fields:** `created_at`, `name`
- **Default:** `created_at` (descending)
- **Special Features:** Supports proximity-based sorting via `latitude`, `longitude`, `radius_km`
- **Filter Parameters:** `query`, `city`, `category_id`, `page`, `limit`

**Admin Endpoint:** `GET /api/v1/admin/stores`
- **Sort Fields:** `created_at`, `name`
- **Default:** `created_at` (descending)

### Zones
**Endpoint:** `GET /api/v1/zones`
- **Sort Fields:** `created_at`, `name`
- **Default:** `created_at` (descending)
- **Filter Parameters:** `q` (search term), `city_id`, `page`, `limit`

---

## Query Parameter Format

### Standard Format
```
GET /api/v1/[endpoint]?sort_by=field&sort_dir=asc&page=1&limit=20
```

### Examples

#### Sort by creation date (newest first)
```
GET /api/v1/stores?sort_by=created_at&sort_dir=desc
```

#### Sort by name (ascending)
```
GET /api/v1/cities?sort_by=name&sort_dir=asc&page=1&limit=50
```

#### Sort menu items by price (highest first)
```
GET /api/v1/stores/{store_id}/menu-items?sort_by=price&sort_dir=desc
```

#### Sort orders by order number
```
GET /api/v1/orders?sort_by=order_number&sort_dir=asc
```

---

## Implementation Details

### Code Pattern
All sorting implementations follow this secure pattern:

```go
// Define allowed sort fields
allowed := map[string]bool{"created_at": true, "name": true}

// Validate user input
if sortBy != "" && allowed[sortBy] {
    // Use the field
} else {
    // Use default
    sortBy = "created_at"
}

// Validate direction
if sortDir != "asc" && sortDir != "ASC" {
    sortDir = "DESC"
}
```

### Security
- **Whitelist Validation:** Only whitelisted fields are allowed for sorting (prevents SQL injection)
- **Case-Insensitive Direction:** Both `asc`/`ASC` and `desc`/`DESC` are accepted
- **Default Behavior:** Invalid sort fields are silently ignored in favor of defaults

### Pagination
Most endpoints support pagination alongside sorting:
- `page`: Page number (default: 1)
- `limit` or `page_size`: Items per page (default: 20, max: 100)

---

## Common Patterns in Responses

### Standard Response with Metadata
```json
{
    "status": 200,
    "message": "Records retrieved",
    "data": [...],
    "meta": {
        "page": 1,
        "limit": 20,
        "total": 150
    }
}
```

### Sorting with Search Example
```
GET /api/v1/cities?q=cairo&sort_by=name&sort_dir=asc&page=1&limit=10
```
Returns cities matching "cairo" sorted alphabetically.

---

## Swagger Documentation

All sorting parameters are documented in the Swagger/OpenAPI specifications:
- **File:** `docs/swagger.json` or `docs/swagger.yaml`
- **Tool:** Auto-generated by swaggo from handler annotations

Each endpoint's Swagger documentation includes:
```
@Param sort_by query string false "Sort field: field1, field2, field3" default(field1)
@Param sort_dir query string false "Sort direction: asc, desc" default(desc)
```

---

## Notes & Considerations

1. **Default Sort Direction:** Most endpoints default to `desc` (descending), showing newest/highest first
2. **Menu Items Exception:** Menu items default to `asc` (ascending) for `sort_order` field
3. **Composite Sorting:** Banners use composite sorts (e.g., `display_order ASC, created_at DESC`)
4. **Null Handling:** Some fields include explicit null handling (e.g., `display_order ASC NULLS LAST`)
5. **Geospatial Sorting:** Stores support proximity-based sorting via coordinates
6. **Multi-Language:** Translated fields (e.g., city/zone names) are sorted by translated values

---

## Migration Notes

This guide documents the current state of sorting implementation across all modules. All endpoints now have:
- ✅ Consistent sorting implementation
- ✅ Whitelisted field validation
- ✅ Detailed Swagger documentation
- ✅ Standard query parameter format

