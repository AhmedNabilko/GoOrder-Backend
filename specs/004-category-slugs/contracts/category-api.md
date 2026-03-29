# API Contract: Category Slug Endpoints

**Feature**: 004-category-slugs
**Date**: 2026-03-29
**Base Path**: `/api/v1/categories`

## Endpoints

### GET /api/v1/categories/:identifier

**Description**: Fetch a single category by UUID or slug identifier.

**Path Parameters**:

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| identifier | string | Yes | Category UUID (v4) or slug (e.g., "electronics") |

**Detection Logic**:
- If `identifier` parses as valid UUIDv4 → query by `id`
- Otherwise → query by `slug`

**Headers**:

| Header | Type | Required | Description |
|--------|------|----------|-------------|
| Accept-Language | string | No | Preferred language (en or ar). Default: en |

**Response: 200 OK**

```json
{
  "status": "success",
  "message": "Category fetched successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "slug": "electronics",
    "parent_id": null,
    "image_url": "https://cdn.goorder.com/categories/electronics.webp",
    "href": "/categories/electronics",
    "color": "#FF5733",
    "is_new": false,
    "is_coming_soon": false,
    "is_published": true,
    "sort_order": 1,
    "name": "Electronics",
    "description": "All electronic devices and accessories",
    "children": [],
    "created_at": "2026-03-01T12:00:00Z",
    "updated_at": "2026-03-10T08:30:00Z"
  }
}
```

**Response: 404 Not Found**

```json
{
  "status": "error",
  "message": "Category not found"
}
```

---

### POST /api/v1/categories

**Description**: Create a new category with optional custom slug.

**Content-Type**: `multipart/form-data`

**Form Fields**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| slug | string | No | Custom URL-friendly slug. Auto-generated if omitted. |
| parent_id | string (UUID) | No | Parent category UUID |
| image | file | No | Category image (JPEG, PNG, WebP, max 5MB) |
| href | string | No | Category URL path |
| color | string | No | Hex color code |
| is_new | bool | No | Mark as new (default: false) |
| is_coming_soon | bool | No | Mark as coming soon (default: false) |
| is_published | bool | No | Publish the category (default: true) |
| sort_order | int | No | Sort order (default: 0) |
| translations | string (JSON) | Yes | JSON array of translation objects |

**Slug Validation** (if provided):
- Lowercase alphanumeric + hyphens only
- No leading/trailing hyphens
- 1-255 characters
- Must be unique among non-deleted categories

**Response: 201 Created**

```json
{
  "status": "success",
  "message": "Category created successfully",
  "data": {
    "id": "new-uuid",
    "slug": "electronics",
    "name": "Electronics",
    "created_at": "2026-03-29T12:00:00Z",
    "updated_at": "2026-03-29T12:00:00Z"
  }
}
```

**Response: 409 Conflict** (slug already exists)

```json
{
  "status": "error",
  "message": "Slug already exists"
}
```

---

### PUT /api/v1/categories/:id

**Description**: Update an existing category. Slug is immutable and ignored in updates.

**Path Parameters**:

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| id | string (UUID) | Yes | Category UUID |

**Form Fields**: Same as POST, excluding `slug`.

**Behavior**:
- Any `slug` value in the request payload is silently ignored
- The database UPDATE excludes the slug column entirely
- Other fields are updated normally

**Response: 200 OK**

```json
{
  "status": "success",
  "message": "Category updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "slug": "electronics",
    "name": "Tech Gadgets"
  }
}
```

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| category.not_found | 404 | Category not found or soft-deleted |
| category.slug_conflict | 409 | Slug already exists |
| category.slug_invalid | 422 | Slug format invalid |
| category.name_conflict | 409 | Category name already exists |
| category.invalid_parent | 400 | Parent category not found |
