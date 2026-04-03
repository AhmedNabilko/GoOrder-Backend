---
title: Toggle Store Open/Closed Status
description: API reference for opening or closing a store — accessible by store owners and admins
---

# Toggle Store Open/Closed Status

## Overview

Opens or closes a store for accepting new orders. Only approved stores can be toggled.

**Key behaviors:**
- Store owners can toggle their own store only
- Admins can toggle any store regardless of ownership
- Only `approved` stores can be opened or closed — `pending`, `rejected`, and `suspended` stores return 400
- When closed, the store is hidden from customer search results
- When open, the store appears in search results and accepts orders

---

## Endpoint Details

**URL:** `PATCH /api/v1/stores/{id}/toggle-open`

**Authorization:** Required (`store_owner` or `admin` role)

## Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | UUID | Yes | Store UUID to toggle |

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | Yes | `Bearer <access_token>` |
| `Accept-Language` | No | Response language: `en` or `ar` (default: `en`) |

## Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `is_open` | boolean | Yes | `true` to open the store, `false` to close it |

---

## Response (200 OK)

```json
{
  "success": true,
  "message": "Store status updated successfully",
  "data": {
    "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "owner_id": "a1b2c3d4-5678-90ab-cdef-1234567890ab",
    "category_id": "b3e1c2d4-1234-5678-abcd-ef0123456789",
    "category_name": "Fast Food",
    "status": "approved",
    "store_ui_type": "normal",
    "is_open": true,
    "name": "Cairo Grill",
    "description": "Authentic Egyptian grilled meats and sides delivered fast.",
    "phone": "+201001234567",
    "email": "contact@cairogrill.com",
    "city_id": "c4d5e6f7-8901-2345-bcde-f67890123456",
    "city_name": "Cairo",
    "address": "12 Tahrir Square, Downtown",
    "delivery_info": {
      "fee": 15.0,
      "minimum_order": 50.0,
      "estimated_delivery_time_minutes": 30
    },
    "branding": {
      "logo_url": "https://s3.amazonaws.com/bucket/stores/logo-uuid.jpg",
      "cover_url": "https://s3.amazonaws.com/bucket/stores/cover-uuid.jpg"
    },
    "stats": {
      "rating": 4.5,
      "total_reviews": 128,
      "total_orders": 2450,
      "is_featured": false
    },
    "created_at": "2026-01-15T10:30:00Z",
    "updated_at": "2026-03-31T10:00:00Z"
  }
}
```

---

## Errors

| Status | Code | Description |
|--------|------|-------------|
| 400 | `BAD_REQUEST` | Missing/invalid `is_open` parameter, or store is not `approved` |
| 401 | `UNAUTHORIZED` | Missing or invalid token |
| 403 | `FORBIDDEN` | Store owner trying to toggle a store they don't own |
| 404 | `NOT_FOUND` | Store not found |
| 500 | `INTERNAL_SERVER_ERROR` | Server error |

---

## Usage Examples

### cURL — Store Owner opens their store

```bash
curl -X PATCH "http://localhost:8080/api/v1/stores/f47ac10b-58cc-4372-a567-0e02b2c3d479/toggle-open?is_open=true" \
  -H "Authorization: Bearer <access_token>"
```

### cURL — Admin closes a store

```bash
curl -X PATCH "http://localhost:8080/api/v1/stores/f47ac10b-58cc-4372-a567-0e02b2c3d479/toggle-open?is_open=false" \
  -H "Authorization: Bearer <admin_access_token>"
```

### TypeScript

```typescript
async function toggleStoreOpen(
  accessToken: string,
  storeId: string,
  isOpen: boolean
): Promise<StoreResponse> {
  const res = await fetch(
    `/api/v1/stores/${storeId}/toggle-open?is_open=${isOpen}`,
    {
      method: 'PATCH',
      headers: {
        'Authorization': `Bearer ${accessToken}`,
        'Accept-Language': 'en',
      },
    }
  );
  const body = await res.json();
  if (!body.success) throw new Error(body.error.message);
  return body.data;
}
```

---

## Role Behavior

| Role | Can toggle | Ownership enforced |
|------|------------|--------------------|
| `store_owner` | Own store only | Yes |
| `admin` | Any store | No |

---

## Related Endpoints

- [Get My Store](./my-store.md) — View current store state including `is_open`
- [Admin Update Store Status](./admin-update-store-status.md) — Approve, reject, or suspend a store
