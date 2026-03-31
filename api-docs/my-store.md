---
title: Store Owner - Store Management
description: API reference for store owners to view and update their store information
---

# Store Owner — Store Management

## Overview

Endpoints for store owners to manage their store's representational data:

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/stores/my-store` | Retrieve authenticated owner's store |
| `PUT` | `/api/v1/stores/{id}` | Update store details |

Both endpoints require a valid Bearer token and `store_owner` role. All fields support partial updates—only provided fields are modified.

---

## GET /api/v1/stores/my-store

Retrieve the authenticated store owner's complete store information.

### Request

**Authentication:** Required (`store_owner` role)

| Header | Type | Required | Description |
|--------|------|----------|-------------|
| `Authorization` | string | Yes | `Bearer <access_token>` |
| `Accept-Language` | string | No | Response language: `en` or `ar` (default: `en`) |

### Response (200 OK)

```json
{
  "success": true,
  "message": "Store fetched successfully",
  "data": {
    "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "owner_id": "a1b2c3d4-5678-90ab-cdef-1234567890ab",
    "category_id": "b3e1c2d4-1234-5678-abcd-ef0123456789",
    "category_name": "Fast Food",
    "status": "approved",
    "store_ui_type": "normal",
    "is_open": true,
    "translations": [
      {
        "lang": "en",
        "name": "Cairo Grill",
        "description": "Authentic Egyptian grilled meats and sides delivered fast."
      },
      {
        "lang": "ar",
        "name": "كايرو جريل",
        "description": "لحوم مشوية مصرية أصيلة تُسلَّم بسرعة."
      }
    ],
    "name": "Cairo Grill",
    "description": "Authentic Egyptian grilled meats and sides delivered fast.",
    "phone": "+201001234567",
    "email": "contact@cairogrill.com",
    "city_id": "c4d5e6f7-8901-2345-bcde-f67890123456",
    "city_name": "Cairo",
    "address": "12 Tahrir Square, Downtown",
    "state": "Cairo Governorate",
    "country": "Egypt",
    "postal_code": "11511",
    "latitude": 30.0444,
    "longitude": 31.2357,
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
    "operating_hours": {
      "monday": { "open": "09:00", "close": "22:00" },
      "tuesday": { "open": "09:00", "close": "22:00" },
      "wednesday": { "open": "09:00", "close": "22:00" },
      "thursday": { "open": "09:00", "close": "22:00" },
      "friday": { "open": "14:00", "close": "23:00" },
      "saturday": { "open": "09:00", "close": "22:00" },
      "sunday": { "open": "09:00", "close": "22:00" }
    },
    "created_at": "2026-01-15T10:30:00Z",
    "updated_at": "2026-03-29T14:20:00Z"
  }
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID | Unique store identifier |
| `owner_id` | UUID | Store owner's user ID |
| `category_id` | UUID | Store category ID |
| `category_name` | string | Category name (translated per `Accept-Language`) |
| `status` | string | `pending` / `approved` / `rejected` / `suspended` |
| `store_ui_type` | string | `normal` or `quick` — owner-editable |
| `is_open` | boolean | Whether store accepts orders |
| `translations` | array | All language variants for editable text fields (see below) |
| `translations[].lang` | string | Language code: `en` or `ar` |
| `translations[].name` | string | Store name in that language |
| `translations[].description` | string | Store description in that language |
| `name` | string | Store name in requested language (convenience field) |
| `description` | string | Store description in requested language (convenience field) |
| `phone` | string | Contact phone (E.164 format) — owner-editable |
| `email` | string | Contact email |
| `city_id` | UUID | City identifier |
| `city_name` | string | City name (translated) |
| `address` | string | Physical address |
| `state` | string | State or governorate |
| `country` | string | Country name |
| `postal_code` | string | Postal/ZIP code |
| `latitude` | number | Geographic latitude |
| `longitude` | number | Geographic longitude |
| `delivery_info` | object | Delivery settings |
| `branding` | object | Logo and cover URLs |
| `stats` | object | Rating, reviews, orders, featured |
| `operating_hours` | object | Weekly schedule |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last update timestamp |

### Errors

| Status | Code | Description |
|--------|------|-------------|
| 401 | `UNAUTHORIZED` | Missing or invalid token |
| 403 | `FORBIDDEN` | User is not a store owner |
| 404 | `NOT_FOUND` | No store registered for this owner |
| 500 | `INTERNAL_SERVER_ERROR` | Server error |

---

## PUT /api/v1/stores/{id}

Update store representational data. All fields are **optional**—only provided fields are updated.

### Request

**Authentication:** Required (`store_owner` role)  
**Content-Type:** `multipart/form-data`

| Header | Type | Required | Description |
|--------|------|----------|-------------|
| `Authorization` | string | Yes | `Bearer <access_token>` |
| `Accept-Language` | string | No | Response language: `en` or `ar` |

**Path Parameters**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | UUID | Yes | Store UUID to update |

### Form Fields

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `translations` | string (JSON) | Optional | JSON array of translation objects |
| `translations[].lang` | string | Required if translations provided | `en` or `ar` |
| `translations[].name` | string | Required if translations provided | 2–100 characters |
| `translations[].description` | string | Required if translations provided | 10–5000 characters |
| `phone` | string | E.164 format | Contact phone (e.g. `+201001234567`) |
| `email` | string | Valid email | Contact email |
| `delivery_fee` | number | 0–1000 | Delivery fee amount |
| `minimum_order` | number | 0–10000 | Minimum order amount |
| `estimated_delivery_time_minutes` | integer | 10–180 | Estimated delivery time |
| `store_ui_type` | string | `normal` or `quick` | Store UI layout type |
| `operating_hours` | string (JSON) | — | JSON object of weekly schedule |
| `logo` | file | JPEG/PNG/WebP, max 5MB | Replaces existing logo |
| `cover` | file | JPEG/PNG/WebP, max 5MB | Replaces existing cover |

> Old logo/cover images are automatically deleted from S3 when replaced.

#### Operating Hours Format

```json
{"monday":{"open":"09:00","close":"22:00"},"friday":{"open":"14:00","close":"23:00"}}
```

> Set a day to `null` to indicate the store is closed on that day.

### Example Request (cURL)

```bash
curl -X PUT "http://localhost:8080/api/v1/stores/f47ac10b-58cc-4372-a567-0e02b2c3d479" \
  -H "Authorization: Bearer <access_token>" \
  -H "Accept-Language: en" \
  -F 'translations=[{"lang":"en","name":"Cairo Grill","description":"Authentic Egyptian grilled meats and sides delivered fast."},{"lang":"ar","name":"كايرو جريل","description":"لحوم مشوية مصرية أصيلة تُسلَّم بسرعة."}]' \
  -F "phone=+201009876543" \
  -F "email=newcontact@cairogrill.com" \
  -F "delivery_fee=12.50" \
  -F "minimum_order=40.00" \
  -F "estimated_delivery_time_minutes=25" \
  -F "store_ui_type=quick" \
  -F 'operating_hours={"monday":{"open":"08:00","close":"23:00"},"friday":{"open":"14:00","close":"00:00"}}' \
  -F "logo=@/path/to/logo.jpg" \
  -F "cover=@/path/to/cover.jpg"
```

### Response (200 OK)

```json
{
  "success": true,
  "message": "Store updated successfully",
  "data": {
    "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "owner_id": "a1b2c3d4-5678-90ab-cdef-1234567890ab",
    "category_id": "b3e1c2d4-1234-5678-abcd-ef0123456789",
    "category_name": "Fast Food",
    "status": "approved",
    "store_ui_type": "quick",
    "is_open": true,
    "translations": [
      {
        "lang": "en",
        "name": "Cairo Grill",
        "description": "Authentic Egyptian grilled meats and sides delivered fast."
      },
      {
        "lang": "ar",
        "name": "كايرو جريل",
        "description": "لحوم مشوية مصرية أصيلة تُسلَّم بسرعة."
      }
    ],
    "name": "Cairo Grill",
    "description": "Authentic Egyptian grilled meats and sides delivered fast.",
    "phone": "+201009876543",
    "email": "newcontact@cairogrill.com",
    "city_id": "c4d5e6f7-8901-2345-bcde-f67890123456",
    "city_name": "Cairo",
    "address": "12 Tahrir Square, Downtown",
    "state": "Cairo Governorate",
    "country": "Egypt",
    "postal_code": "11511",
    "latitude": 30.0444,
    "longitude": 31.2357,
    "delivery_info": {
      "fee": 12.50,
      "minimum_order": 40.00,
      "estimated_delivery_time_minutes": 25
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
    "operating_hours": {
      "monday": { "open": "08:00", "close": "23:00" },
      "tuesday": { "open": "08:00", "close": "23:00" },
      "wednesday": { "open": "08:00", "close": "23:00" },
      "thursday": { "open": "08:00", "close": "23:00" },
      "friday": { "open": "14:00", "close": "00:00" },
      "saturday": { "open": "08:00", "close": "00:00" },
      "sunday": { "open": "08:00", "close": "23:00" }
    },
    "created_at": "2026-01-15T10:30:00Z",
    "updated_at": "2026-03-30T09:15:00Z"
  }
}
```

### Errors

| Status | Code | Description |
|--------|------|-------------|
| 400 | `BAD_REQUEST` | Invalid request data |
| 401 | `UNAUTHORIZED` | Missing or invalid token |
| 403 | `FORBIDDEN` | Not store owner or updating rejected store |
| 404 | `NOT_FOUND` | Store not found |
| 422 | `VALIDATION_ERROR` | Field validation failed |
| 500 | `INTERNAL_SERVER_ERROR` | Server error |

#### 422 Validation Error Example

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": [
      { "field": "phone", "message": "phone must be a valid E.164 phone number" },
      { "field": "delivery_fee", "message": "delivery_fee must be less than or equal to 1000" }
    ]
  }
}
```

---

## Usage Examples

### cURL — Get My Store

```bash
curl -X GET "http://localhost:8080/api/v1/stores/my-store" \
  -H "Authorization: Bearer <access_token>" \
  -H "Accept-Language: en"
```

### cURL — Update Store (text fields only)

```bash
curl -X PUT "http://localhost:8080/api/v1/stores/f47ac10b-58cc-4372-a567-0e02b2c3d479" \
  -H "Authorization: Bearer <access_token>" \
  -H "Accept-Language: en" \
  -F 'translations=[{"lang":"en","name":"Cairo Grill","description":"Updated description here."}]' \
  -F "phone=+201009876543" \
  -F "delivery_fee=12.50" \
  -F "minimum_order=40.00"
```

### cURL — Update Store (with images)

```bash
curl -X PUT "http://localhost:8080/api/v1/stores/f47ac10b-58cc-4372-a567-0e02b2c3d479" \
  -H "Authorization: Bearer <access_token>" \
  -H "Accept-Language: en" \
  -F "phone=+201009876543" \
  -F "logo=@/path/to/logo.jpg" \
  -F "cover=@/path/to/cover.jpg"
```

### TypeScript — Get My Store

```typescript
interface StoreTranslation {
  lang: 'en' | 'ar';
  name: string;
  description: string;
}

interface StoreResponse {
  id: string;
  owner_id: string;
  category_id: string;
  category_name: string;
  status: 'pending' | 'approved' | 'rejected' | 'suspended';
  store_ui_type: 'normal' | 'quick';
  is_open: boolean;
  /** All language variants — use this to pre-populate the edit form */
  translations: StoreTranslation[];
  /** Store name in the requested Accept-Language (convenience field) */
  name: string;
  /** Store description in the requested Accept-Language (convenience field) */
  description: string;
  phone: string;
  email: string | null;
  city_id: string;
  city_name: string;
  address: string;
  state: string | null;
  country: string;
  postal_code: string | null;
  latitude: number | null;
  longitude: number | null;
  delivery_info: {
    fee: number;
    minimum_order: number;
    estimated_delivery_time_minutes: number;
  };
  branding: {
    logo_url: string | null;
    cover_url: string | null;
  };
  stats: {
    rating: number;
    total_reviews: number;
    total_orders: number;
    is_featured: boolean;
  };
  operating_hours: Record<string, { open: string; close: string } | null>;
  created_at: string;
  updated_at: string;
}

async function getMyStore(accessToken: string): Promise<StoreResponse> {
  const res = await fetch('/api/v1/stores/my-store', {
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'Accept-Language': 'en',
    },
  });
  const body = await res.json();
  if (!body.success) throw new Error(body.error.message);
  return body.data;
}
```

### TypeScript — Update Store

```typescript
interface UpdateStoreFields {
  translations?: TranslationInput[];
  phone?: string;
  email?: string;
  delivery_fee?: number;
  minimum_order?: number;
  estimated_delivery_time_minutes?: number;
  store_ui_type?: 'normal' | 'quick';
  operating_hours?: Record<string, { open: string; close: string } | null>;
  logo?: File;
  cover?: File;
}

async function updateStore(
  accessToken: string,
  storeId: string,
  updates: UpdateStoreFields
): Promise<StoreResponse> {
  const form = new FormData();
  if (updates.translations) form.append('translations', JSON.stringify(updates.translations));
  if (updates.phone) form.append('phone', updates.phone);
  if (updates.email) form.append('email', updates.email);
  if (updates.delivery_fee != null) form.append('delivery_fee', String(updates.delivery_fee));
  if (updates.minimum_order != null) form.append('minimum_order', String(updates.minimum_order));
  if (updates.estimated_delivery_time_minutes != null) form.append('estimated_delivery_time_minutes', String(updates.estimated_delivery_time_minutes));
  if (updates.store_ui_type) form.append('store_ui_type', updates.store_ui_type);
  if (updates.operating_hours) form.append('operating_hours', JSON.stringify(updates.operating_hours));
  if (updates.logo) form.append('logo', updates.logo);
  if (updates.cover) form.append('cover', updates.cover);

  const res = await fetch(`/api/v1/stores/${storeId}`, {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'Accept-Language': 'en',
    },
    body: form,
  });
  const body = await res.json();
  if (!body.success) throw new Error(body.error.message);
  return body.data;
}
```

### Zod Validation Schema

```typescript
import { z } from 'zod';

const translationSchema = z.object({
  lang: z.enum(['en', 'ar']),
  name: z.string().min(2).max(100),
  description: z.string().min(10).max(5000),
});

const operatingHoursDaySchema = z.object({
  open: z.string().regex(/^\d{2}:\d{2}$/),
  close: z.string().regex(/^\d{2}:\d{2}$/),
}).nullable();

const updateStoreSchema = z.object({
  translations: z.array(translationSchema).optional(),
  phone: z.string().regex(/^\+[1-9]\d{1,14}$/).optional(),
  email: z.string().email().optional(),
  delivery_fee: z.number().min(0).max(1000).optional(),
  minimum_order: z.number().min(0).max(10000).optional(),
  estimated_delivery_time_minutes: z.number().int().min(10).max(180).optional(),
  store_ui_type: z.enum(['normal', 'quick']).optional(),
  operating_hours: z.record(operatingHoursDaySchema).optional(),
  logo: z.instanceof(File).optional(),
  cover: z.instanceof(File).optional(),
});

type UpdateStoreInput = z.infer<typeof updateStoreSchema>;
```

---

## Important Notes

1. **Partial updates** — All fields are optional. Only send fields you want to change.

2. **Translations in GET response** — `GET /api/v1/stores/my-store` always returns the full `translations` array with all stored language variants. Use this to pre-populate edit forms for all languages. The top-level `name` and `description` fields are a convenience copy in the language requested via `Accept-Language`.

3. **Translations in PUT request** — When updating translations, provide the full array for each language you want to keep. Missing languages will be removed.

4. **Phone format** — Use E.164 format (`+201001234567`). Include the country code.

5. **Rejected stores** — Cannot update a rejected store. Contact admin for re-approval.

6. **What owners CANNOT update** — Location (lat/lng), category, city, and featured status are admin-only. Use the admin endpoint for those fields.

7. **Store UI type** — `normal` is the standard layout; `quick` is optimized for fast ordering.

---

## Related Endpoints

- [Create Store](./create-store.md) — Register a new store
- [Toggle Store Open](./toggle-store-open.md) — Open/close store for orders
- [Get Store Status Reason](./get-store-status-reason.md) — Get suspension/rejection reason
- [Upload Store Image](./upload-store-image.md) — Upload logo or cover
- [Admin Update Store](./admin-update-store.md) — Admin-only full update
