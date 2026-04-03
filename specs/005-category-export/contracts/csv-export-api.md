# API Contract: Category CSV Export

## Endpoint

```
GET /api/v1/categories/export
```

> **Implementation note**: The spec defines the path as `GET /api/v1/admin/categories/export`, but the current codebase uses middleware-based admin protection on `/api/v1/categories` routes (not a `/admin/` prefix). To follow existing patterns, the export will be registered under the `categoriesAdmin` group at `/api/v1/categories/export` with `RequireAdmin()` middleware.

## Authentication

Required — JWT Bearer token with Admin role.

## Request

### Query Parameters

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `published` | boolean | No | `false` | `true` = only published categories; `false` or omitted = all categories |

### Headers

| Header | Value | Notes |
|--------|-------|-------|
| `Authorization` | `Bearer <token>` | Required |
| `Accept-Language` | `en` or `ar` | Optional (not used for export — always English) |

## Response

### Success (200 OK)

**Content-Type**: `text/csv; charset=utf-8`
**Content-Disposition**: `attachment; filename="categories_export_20260330_1430.csv"`
**Transfer-Encoding**: `chunked`

```csv
id,name,slug
550e8400-e29b-41d4-a716-446655440000,Electronics,electronics
6ba7b810-9dad-11d1-80b4-00c04fd430c8,Food & Drinks,food-drinks
7c9e6679-7425-40de-944b-e07fc1f90ae7,,no-name-category
```

**Edge Cases**:
- Missing English translation → empty `name` field (`""`)
- Zero categories → header row only
- Special characters → RFC 4180 quoting applied automatically

### Error Responses

| Status | Condition | Body Format |
|--------|-----------|-------------|
| 401 | Missing/invalid JWT | JSON `{"success":false,"error":{"code":"error.unauthorized","message":"..."}}` |
| 403 | Non-admin role | JSON `{"success":false,"error":{"code":"error.forbidden","message":"..."}}` |
| 500 | Database error mid-stream | Stream may be partially sent; connection closed |

## cURL Example

```bash
# Export all categories
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/categories/export \
  -o categories.csv

# Export only published categories
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/categories/export?published=true" \
  -o categories_published.csv
```
