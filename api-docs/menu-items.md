# Menu Items API

Base URL: `/api/v1`

---

## Response envelope

Every response — success or error — uses the same wrapper:

```json
{
  "message": "...",
  "data": { ... }
}
```

Paginated list responses include a `meta` object alongside `data`:

```json
{
  "message": "Menu items fetched successfully",
  "data": [ ... ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 84
  }
}
```

---

## Language

Pass the `Accept-Language` header (or `?lang=` query param) to receive localized content.
Supported values: `en` (default), `ar`.

```
Accept-Language: ar
```

---

## Authentication

| Role | How to authenticate |
|---|---|
| Public / anonymous | No token — omit the `Authorization` header |
| Store Owner | `Authorization: Bearer <access_token>` |
| Admin | `Authorization: Bearer <access_token>` |

> **Important:** The public `GET /stores/{store_id}/menu-items` endpoint accepts an optional Bearer token. When a valid token belonging to a store owner or admin is provided, the filter behavior changes — see the endpoint section below for details.

---

## Endpoint index

| Method | Path | Auth | Purpose |
|---|---|---|---|
| `GET` | `/stores/{store_id}/menu` | Public | Full menu grouped by category |
| `GET` | `/stores/{store_id}/menu-items` | Public (optional token) | Paginated list with filters |
| `GET` | `/stores/{store_id}/menu-items/{id}` | Public | Single item full details |
| `GET` | `/stores/{store_id}/menu-items/{id}/edit` | Store Owner | Item with ALL translations (edit form) |
| `POST` | `/stores/{store_id}/menu-items` | Store Owner | Create item |
| `PUT` | `/stores/{store_id}/menu-items/{id}` | Store Owner | Update item |
| `DELETE` | `/stores/{store_id}/menu-items/{id}` | Store Owner | Soft-delete item |
| `PATCH` | `/stores/{store_id}/menu-items/{id}/toggle` | Store Owner | Toggle one item's availability |
| `PATCH` | `/stores/{store_id}/menu-items/bulk-toggle` | Store Owner | Toggle multiple items |
| `PATCH` | `/stores/{store_id}/menu-items/reorder` | Store Owner | Update sort order |
| `POST` | `/menu-items/upload-image` | Store Owner | Upload image → get URL |
| `GET` | `/admin/stores/{store_id}/menu-items` | Admin | Admin list with full filters |
| `DELETE` | `/admin/menu-items/{id}` | Admin | Hard (permanent) delete |

---

## Shared types

### Price object

```json
{
  "base": 15.00,
  "compare_at": 18.00
}
```

| Field | Type | Notes |
|---|---|---|
| `base` | `number` | Actual selling price |
| `compare_at` | `number \| null` | Strikethrough / original price — omitted when not set |

### Image object

```json
{
  "id": "uuid",
  "url": "https://cdn.example.com/menu-items/abc.jpg",
  "is_primary": true,
  "sort_order": 0
}
```

### OptionValue object

```json
{
  "id": "uuid",
  "name": "Large",
  "price_adjustment": 2.50,
  "is_available": true,
  "sort_order": 1
}
```

`price_adjustment` is added to the base item price when this value is chosen.

### OptionGroup object

Option groups come in two flavours controlled by `is_required`:

- **Variants** (`is_required: true`) — customer **must** choose (e.g. Size). Returned in `variants[]`.
- **Options** (`is_required: false`) — customer **may** choose extras (e.g. Toppings). Returned in `options[]`.

```json
{
  "id": "uuid",
  "name": "Size",
  "is_required": true,
  "min_selections": 1,
  "max_selections": 1,
  "sort_order": 0,
  "values": [ /* OptionValue[] */ ]
}
```

`max_selections: null` means unlimited.

---

## Public endpoints

### `GET /stores/{store_id}/menu`

Returns the complete store menu **grouped into category sections** — the main browse screen for customers.

**Rules:**
- Only `is_available: true` and `is_active: true` items are included — no filters accepted.
- Items without a category appear in an **"Other"** section at the end.

**Response `data`:**

```json
{
  "sections": [
    {
      "category_id": "uuid",
      "category_name": "Burgers",
      "items": [ /* MenuItemListResponse[] */ ]
    },
    {
      "category_id": null,
      "category_name": "Other",
      "items": [ /* MenuItemListResponse[] */ ]
    }
  ]
}
```

Each item inside `items[]` has the shape described in the List endpoint below.

---

### `GET /stores/{store_id}/menu-items`

Paginated, filterable list of menu items.

#### Auth-dependent behaviour

This endpoint accepts an **optional** Bearer token and changes what is returned based on the caller's role:

| Caller | `is_available` / `is_active` filters | Other filters |
|---|---|---|
| Anonymous (no token) | **Always forced to `true`** — customers see only visible items | All filters work normally |
| Store owner (valid token, owns the store) | Filters work — owner can see unavailable/inactive items | All filters work normally |
| Admin (valid token) | Filters work | All filters work normally |

> If you send `?is_available=false` without a valid store-owner or admin token, it is ignored and only available items are returned.

#### Query parameters — all optional

| Param | Type | Default | Description |
|---|---|---|---|
| `search` | `string` | — | Case-insensitive substring search on item **name or description** across all languages (en + ar). Example: `?search=برجر` works for Arabic names. |
| `category_id` | `uuid` | — | Return only items belonging to this category. |
| `is_available` | `boolean` | — | `true` = only available, `false` = only unavailable. **Ignored for anonymous callers** (always `true`). |
| `is_active` | `boolean` | — | `true` = only active, `false` = only inactive. **Ignored for anonymous callers** (always `true`). |
| `min_price` | `number` | — | Base price ≥ this value (inclusive). Example: `?min_price=10` |
| `max_price` | `number` | — | Base price ≤ this value (inclusive). Example: `?max_price=50` |
| `sort_by` | `price` \| `sort_order` \| `created_at` | `sort_order` | Field to sort by. |
| `sort_dir` | `asc` \| `desc` | `asc` | Sort direction. |
| `page` | `integer ≥ 1` | `1` | Page number. |
| `limit` | `integer 1–100` | `20` | Items per page. |

**Example requests:**

```
# Customer — search + price range
GET /api/v1/stores/{store_id}/menu-items?search=burger&min_price=10&max_price=40&sort_by=price&sort_dir=asc

# Owner — see all unavailable items in a category
GET /api/v1/stores/{store_id}/menu-items?category_id=uuid&is_available=false
Authorization: Bearer <owner_token>

# Owner — all items sorted by newest first
GET /api/v1/stores/{store_id}/menu-items?sort_by=created_at&sort_dir=desc&limit=50
Authorization: Bearer <owner_token>
```

**Response `data`:** array of `MenuItemListResponse`

```json
{
  "id": "uuid",
  "store_id": "uuid",
  "category_id": "uuid",
  "name": "Classic Burger",
  "description": "A delicious classic burger",
  "price": {
    "base": 15.00,
    "compare_at": 18.00
  },
  "is_available": true,
  "is_active": true,
  "sort_order": 1,
  "primary_image": {
    "id": "uuid",
    "url": "https://cdn.example.com/img.jpg",
    "is_primary": true,
    "sort_order": 0
  },
  "created_at": "2026-03-24T00:00:00Z",
  "updated_at": "2026-03-24T00:00:00Z"
}
```

> `primary_image` is `null` when the item has no images. `description` and `category_id` are omitted when not set.

**Response `meta`:**

```json
{
  "page": 1,
  "limit": 20,
  "total": 84
}
```

---

### `GET /stores/{store_id}/menu-items/{id}`

Full details for a single item — use this on the item detail or cart page.

No auth required. Returns the item regardless of its availability status (so it can be shown in an existing cart even if the owner disabled it).

**Path params:**

| Param | Type | Description |
|---|---|---|
| `store_id` | `uuid` | Store UUID |
| `id` | `uuid` | Menu item UUID |

**Response `data`:** `MenuItemResponse`

```json
{
  "id": "uuid",
  "store_id": "uuid",
  "category_id": "uuid",
  "name": "Classic Burger",
  "description": "A delicious classic burger",
  "price": { "base": 15.00, "compare_at": 18.00 },
  "is_available": true,
  "is_active": true,
  "sort_order": 1,
  "images": [
    { "id": "uuid", "url": "https://...", "is_primary": true, "sort_order": 0 },
    { "id": "uuid", "url": "https://...", "is_primary": false, "sort_order": 1 }
  ],
  "variants": [
    {
      "id": "uuid",
      "name": "Size",
      "is_required": true,
      "min_selections": 1,
      "max_selections": 1,
      "sort_order": 0,
      "values": [
        { "id": "uuid", "name": "Small",  "price_adjustment": 0.00, "is_available": true, "sort_order": 0 },
        { "id": "uuid", "name": "Large",  "price_adjustment": 2.50, "is_available": true, "sort_order": 1 }
      ]
    }
  ],
  "options": [
    {
      "id": "uuid",
      "name": "Extra Toppings",
      "is_required": false,
      "min_selections": 0,
      "max_selections": 3,
      "sort_order": 1,
      "values": [
        { "id": "uuid", "name": "Extra Cheese", "price_adjustment": 1.00, "is_available": true, "sort_order": 0 }
      ]
    }
  ],
  "created_at": "2026-03-24T00:00:00Z",
  "updated_at": "2026-03-24T00:00:00Z"
}
```

> `variants` = required groups (must choose). `options` = optional add-ons. Both are always present as `[]` when empty.

---

## Store Owner endpoints

All require `Authorization: Bearer <access_token>` where the user is the owner of the store in the path.

---

### `GET /stores/{store_id}/menu-items/{id}/edit`

Returns the item with **all language translations** for name and description — use this to pre-populate the edit form.

**Response `data`:** `MenuItemEditResponse`

```json
{
  "id": "uuid",
  "store_id": "uuid",
  "category_id": "uuid",
  "price": { "base": 15.00, "compare_at": 18.00 },
  "is_available": true,
  "is_active": true,
  "sort_order": 1,
  "images": [ /* Image[] */ ],
  "translations": [
    { "lang": "en", "name": "Classic Burger", "description": "A delicious classic burger" },
    { "lang": "ar", "name": "برجر كلاسيك",    "description": "برجر كلاسيكي لذيذ" }
  ],
  "variants": [
    {
      "id": "uuid",
      "is_required": true,
      "min_selections": 1,
      "max_selections": 1,
      "sort_order": 0,
      "translations": [
        { "lang": "en", "name": "Size" },
        { "lang": "ar", "name": "الحجم" }
      ],
      "values": [
        {
          "id": "uuid",
          "price_adjustment": 0,
          "is_available": true,
          "sort_order": 0,
          "translations": [
            { "lang": "en", "name": "Small" },
            { "lang": "ar", "name": "صغير" }
          ]
        }
      ]
    }
  ],
  "options": [ /* same shape as variants */ ],
  "created_at": "2026-03-24T00:00:00Z",
  "updated_at": "2026-03-24T00:00:00Z"
}
```

> Keep the `id` fields from this response — pass them back in the `PUT` update request so existing records are updated in-place instead of recreated.

---

### `POST /menu-items/upload-image`

Upload an image before creating or updating an item. Returns the CDN URL to include in the item payload.

**Content-Type:** `multipart/form-data`

| Field | Type | Rules |
|---|---|---|
| `image` | file | Required. JPEG, PNG, or WebP. Max 5 MB. |

**Response `data`:**

```json
{ "url": "https://cdn.example.com/menu-items/abc123.jpg" }
```

> Upload all images first, collect the URLs, then pass them in the create/update payload.

---

### `POST /stores/{store_id}/menu-items`

Create a new menu item.

**Request body:**

```json
{
  "category_id": "uuid",
  "price": {
    "base": 15.00,
    "compare_at": 18.00
  },
  "is_available": true,
  "is_active": true,
  "sort_order": 1,
  "translations": [
    { "lang": "en", "name": "Classic Burger", "description": "A delicious classic burger" },
    { "lang": "ar", "name": "برجر كلاسيك",    "description": "برجر كلاسيكي لذيذ" }
  ],
  "images": [
    { "url": "https://cdn.example.com/img.jpg", "is_primary": true }
  ],
  "variants": [
    {
      "min_selections": 1,
      "max_selections": 1,
      "sort_order": 0,
      "translations": [
        { "lang": "en", "name": "Size" },
        { "lang": "ar", "name": "الحجم" }
      ],
      "values": [
        {
          "price_adjustment": 0,
          "is_available": true,
          "sort_order": 0,
          "translations": [
            { "lang": "en", "name": "Small" },
            { "lang": "ar", "name": "صغير" }
          ]
        },
        {
          "price_adjustment": 2.50,
          "is_available": true,
          "sort_order": 1,
          "translations": [
            { "lang": "en", "name": "Large" },
            { "lang": "ar", "name": "كبير" }
          ]
        }
      ]
    }
  ],
  "options": []
}
```

**Validation rules:**

| Rule | Detail |
|---|---|
| `translations` | Both `en` and `ar` entries required |
| `variants[].translations` | Both `en` and `ar` required per group |
| `variants[].values[].translations` | Both `en` and `ar` required per value |
| `options` — same rules | Same as variants |
| `images` — if provided | Exactly one image must have `"is_primary": true` |
| `variants[].min_selections` | Must be ≥ 1 (required groups) |
| `max_selections` | Omit or set to `null` for unlimited |
| `category_id` | Optional — omit to leave item uncategorized |
| `compare_at` | Optional — omit to show no strikethrough price |

**Response:** `201 Created` with full `MenuItemResponse`.

---

### `PUT /stores/{store_id}/menu-items/{id}`

Update an existing item. **Only the fields you include are changed.** Nested arrays (`translations`, `images`, `variants`, `options`) are **fully replaced** when provided — omit them entirely to leave them unchanged.

**Request body** (all fields optional):

```json
{
  "category_id": "uuid",
  "price": { "base": 12.00, "compare_at": null },
  "is_available": false,
  "is_active": true,
  "sort_order": 2,
  "translations": [
    { "lang": "en", "name": "Updated Burger", "description": "Now even better" },
    { "lang": "ar", "name": "برجر محسّن",      "description": "أفضل من ذي قبل" }
  ],
  "images": [
    { "url": "https://cdn.example.com/new.jpg", "is_primary": true }
  ],
  "variants": [
    {
      "id": "existing-group-uuid",
      "min_selections": 1,
      "max_selections": 1,
      "sort_order": 0,
      "translations": [
        { "lang": "en", "name": "Size" },
        { "lang": "ar", "name": "الحجم" }
      ],
      "values": [
        {
          "id": "existing-value-uuid",
          "price_adjustment": 0,
          "is_available": true,
          "sort_order": 0,
          "translations": [
            { "lang": "en", "name": "Small" },
            { "lang": "ar", "name": "صغير" }
          ]
        }
      ]
    }
  ]
}
```

**Important update rules:**

| Rule | Detail |
|---|---|
| Groups / values with `id` | Updated in-place |
| Groups / values without `id` | Created as new |
| Groups / values missing from payload | **Deleted** |
| `"category_id": ""` (empty string) | Clears the category |
| `"compare_at": null` | Removes the strikethrough price |
| Omitting `translations` entirely | Translations are NOT changed |
| Providing `translations` | All existing translations are replaced |

**Response:** `200 OK` with full `MenuItemResponse`.

---

### `DELETE /stores/{store_id}/menu-items/{id}`

**Soft-deletes** the item (`deleted_at` is set). The item disappears from all public and owner lists immediately but order and cart history is preserved.

**Response:** `200 OK` — no `data`.

---

### `PATCH /stores/{store_id}/menu-items/{id}/toggle`

Toggle `is_available` and/or `is_active` for **a single item**. At least one field must be provided.

**Request body:**

```json
{
  "is_available": false,
  "is_active": true
}
```

**Response `data`:**

```json
{ "updated_count": 1 }
```

Returns `404` if the item does not belong to the store.

---

### `PATCH /stores/{store_id}/menu-items/bulk-toggle`

Toggle `is_available` and/or `is_active` for **multiple items at once**. At least one field must be provided.

**Request body:**

```json
{
  "ids": ["uuid-1", "uuid-2", "uuid-3"],
  "is_available": false
}
```

**Response `data`:**

```json
{ "updated_count": 3 }
```

> Items whose IDs belong to a different store are silently skipped.

---

### `PATCH /stores/{store_id}/menu-items/reorder`

Update the `sort_order` of multiple items in one call — designed for drag-and-drop reordering in the dashboard.

**Request body:**

```json
{
  "items": [
    { "id": "uuid-1", "sort_order": 0 },
    { "id": "uuid-2", "sort_order": 1 },
    { "id": "uuid-3", "sort_order": 2 }
  ]
}
```

**Response `data`:**

```json
{ "updated_count": 3 }
```

> Items not belonging to the store are silently skipped.
> The default list sort (`sort_by=sort_order`) reflects the new order immediately.

---

## Admin endpoints

All require `Authorization: Bearer <access_token>` with the admin role.

---

### `GET /admin/stores/{store_id}/menu-items`

Same shape as the public list with the following differences:

- No automatic override of `is_available` / `is_active` — all filters work as-is.
- Extra `include_deleted` filter to see soft-deleted items.

#### Query parameters — all optional

| Param | Type | Default | Description |
|---|---|---|---|
| `search` | `string` | — | Case-insensitive search on name or description across all languages |
| `category_id` | `uuid` | — | Filter by category |
| `is_available` | `boolean` | — | Filter by availability |
| `is_active` | `boolean` | — | Filter by active status |
| `min_price` | `number` | — | Base price ≥ value (inclusive) |
| `max_price` | `number` | — | Base price ≤ value (inclusive) |
| `sort_by` | `price` \| `sort_order` \| `created_at` | `sort_order` | Sort field |
| `sort_dir` | `asc` \| `desc` | `asc` | Sort direction |
| `page` | `integer ≥ 1` | `1` | Page number |
| `limit` | `integer 1–100` | `20` | Items per page |
| `include_deleted` | `boolean` | `false` | When `true`, soft-deleted items are included |

**Response `data`:** array of `MenuItemListResponse` + `meta` (same shape as public list).

---

### `DELETE /admin/menu-items/{id}`

**Permanently** removes a menu item and all related records (translations, images, option groups, values). This cannot be undone.

**Response:** `200 OK` — no `data`.

---

## Error responses

All errors use the same envelope:

```json
{
  "message": "Menu item not found",
  "error": {
    "code": "menu_item.not_found"
  }
}
```

| HTTP status | When |
|---|---|
| `400` | Invalid UUID, malformed JSON, validation failed |
| `401` | Missing or invalid Bearer token |
| `403` | Token valid but wrong role (e.g. not the store owner) |
| `404` | Item or store not found |
| `500` | Internal server error |

---

## Filter quick reference

| Filter | Public list | Admin list | Notes |
|---|---|---|---|
| `search` | ✅ | ✅ | Searches name + description, all languages |
| `category_id` | ✅ | ✅ | |
| `is_available` | ⚠️ Owner/admin token required | ✅ | Forced to `true` for anonymous callers |
| `is_active` | ⚠️ Owner/admin token required | ✅ | Forced to `true` for anonymous callers |
| `min_price` | ✅ | ✅ | |
| `max_price` | ✅ | ✅ | |
| `sort_by` | ✅ | ✅ | `price`, `sort_order`, `created_at` |
| `sort_dir` | ✅ | ✅ | `asc`, `desc` |
| `page` / `limit` | ✅ | ✅ | |
| `include_deleted` | ❌ | ✅ | Admin only |
