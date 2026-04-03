# Update Store Data (Admin) Endpoint

## Overview
The admin update store endpoint allows an administrator to update **any** store field via a single `multipart/form-data` request. All fields are optional — only include what needs to change.

**Key Features:**
- Admin-only endpoint with full update privileges
- `multipart/form-data` — supports file uploads alongside text fields
- Owner reassignment with automatic role upgrade (customer → store_owner)
- Logo and cover image replacement (old images deleted from S3 automatically)
- Translations upsert per language
- Contact info, delivery settings, location, category, featured status

## Endpoint Details

**URL:** `PUT /api/v1/admin/stores/{id}`

**Content-Type:** `multipart/form-data`

**Authorization Required:** Yes (Admin role only)

## Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | UUID (string) | **Yes** | Store UUID to update |

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | Bearer token: `Bearer <access_token>` |
| `Content-Type` | **Yes** | `multipart/form-data` |
| `Accept-Language` | No | Response language: `en` or `ar`. Default: `en` |

## Form Fields

All fields are **optional**. Only include the fields you want to update.

### Owner

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `owner_id` | UUID string | Valid UUID | Reassign store to this user. Must not be a driver or admin. Must not already own another store. If the user has the Customer role it will be auto-upgraded to StoreOwner. |

### Images

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `logo` | file | JPEG/PNG/WebP, max 5 MB | Replaces the current logo. Old logo is deleted from S3. |
| `cover` | file | JPEG/PNG/WebP, max 5 MB | Replaces the current cover. Old cover is deleted from S3. |

### Translations

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `translations` | JSON string | Array of `{lang, name, description}` | Upserts translations for the provided languages. Other language translations are preserved. |

Translation object structure:

| Field | Required | Validation | Description |
|-------|----------|------------|-------------|
| `lang` | Yes | `en` or `ar` | Language code |
| `name` | Yes | Min 2, max 100 chars | Store name in this language |
| `description` | Yes | Min 10, max 5000 chars | Store description in this language |

### Contact Info

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `phone` | string | E.164 format (e.g. `+201001234567`) | Store phone number |
| `email` | string | Valid email format | Store contact email |

### Category & Location

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `category_id` | UUID string | Must reference an active category | Store category |
| `city_id` | UUID string | Must reference an active city | City where the store is located |
| `address` | string | Min 5, max 500 chars | Physical street address |
| `state` | string | Min 2, max 100 chars | State / governorate |
| `country` | string | Min 2, max 100 chars | Country name |
| `postal_code` | string | Min 2, max 20 chars | Postal code |
| `latitude` | number | -90 to 90 | Latitude coordinate |
| `longitude` | number | -180 to 180 | Longitude coordinate |

### Delivery Settings

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `delivery_fee` | number | 0–1000 | Delivery fee amount |
| `minimum_order` | number | 0–10000 | Minimum order amount |
| `estimated_delivery_time_minutes` | integer | 10–180 | Estimated delivery time |

### Store Config

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `store_ui_type` | string | `normal` or `quick` | Store UI display type |
| `operating_hours` | JSON string | Object keyed by day name | Operating hours per day |
| `is_featured` | boolean string | `true` or `false` | Featured status |

## Request Examples

### cURL — Update owner and images

```bash
curl -X PUT "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -H "Accept-Language: en" \
  -F "owner_id=660e8400-e29b-41d4-a716-446655440001" \
  -F "logo=@/path/to/logo.png" \
  -F "cover=@/path/to/cover.jpg"
```

### cURL — Update translations

```bash
curl -X PUT "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -H "Accept-Language: en" \
  -F 'translations=[{"lang":"en","name":"Bella Italia","description":"Authentic Italian pasta and pizza delivered fresh to your door"},{"lang":"ar","name":"بيلا إيطاليا","description":"باستا وبيتزا إيطالية أصيلة تُوصّل طازجة إلى بابك"}]'
```

### cURL — Update delivery settings

```bash
curl -X PUT "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -H "Accept-Language: en" \
  -F "delivery_fee=12.50" \
  -F "minimum_order=40.00" \
  -F "estimated_delivery_time_minutes=25"
```

### cURL — Update location

```bash
curl -X PUT "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -H "Accept-Language: en" \
  -F "city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab" \
  -F "address=5 Nile Corniche, Garden City" \
  -F "state=Cairo Governorate" \
  -F "country=Egypt" \
  -F "postal_code=11451" \
  -F "latitude=30.0500" \
  -F "longitude=31.2300"
```

### cURL — Full update (all fields)

```bash
curl -X PUT "http://localhost:8080/api/v1/admin/stores/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -H "Accept-Language: en" \
  -F "owner_id=660e8400-e29b-41d4-a716-446655440001" \
  -F 'translations=[{"lang":"en","name":"Bella Italia","description":"Authentic Italian pasta and pizza."},{"lang":"ar","name":"بيلا إيطاليا","description":"باستا وبيتزا إيطالية أصيلة."}]' \
  -F "phone=+201009876543" \
  -F "email=contact@bellaitalia.com" \
  -F "category_id=b3e1c2d4-1234-5678-abcd-ef0123456789" \
  -F "city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab" \
  -F "address=5 Nile Corniche, Garden City" \
  -F "state=Cairo Governorate" \
  -F "country=Egypt" \
  -F "postal_code=11451" \
  -F "latitude=30.0500" \
  -F "longitude=31.2300" \
  -F "delivery_fee=12.50" \
  -F "minimum_order=40.00" \
  -F "estimated_delivery_time_minutes=25" \
  -F "store_ui_type=normal" \
  -F 'operating_hours={"monday":{"open":"09:00","close":"22:00"},"friday":{"open":"14:00","close":"23:00"}}' \
  -F "is_featured=true" \
  -F "logo=@/path/to/logo.png" \
  -F "cover=@/path/to/cover.jpg"
```

### JavaScript/TypeScript (Axios)

```typescript
async function adminUpdateStore(
  storeId: string,
  data: {
    owner_id?: string;
    translations?: { lang: "en" | "ar"; name: string; description: string }[];
    phone?: string;
    email?: string;
    category_id?: string;
    city_id?: string;
    address?: string;
    state?: string;
    country?: string;
    postal_code?: string;
    latitude?: number;
    longitude?: number;
    delivery_fee?: number;
    minimum_order?: number;
    estimated_delivery_time_minutes?: number;
    store_ui_type?: "normal" | "quick";
    operating_hours?: Record<string, { open: string; close: string }>;
    is_featured?: boolean;
    logo?: File;
    cover?: File;
  },
  accessToken: string
) {
  const form = new FormData();

  if (data.owner_id)     form.append("owner_id", data.owner_id);
  if (data.translations) form.append("translations", JSON.stringify(data.translations));
  if (data.phone)        form.append("phone", data.phone);
  if (data.email)        form.append("email", data.email);
  if (data.category_id)  form.append("category_id", data.category_id);
  if (data.city_id)      form.append("city_id", data.city_id);
  if (data.address)      form.append("address", data.address);
  if (data.state)        form.append("state", data.state);
  if (data.country)      form.append("country", data.country);
  if (data.postal_code)  form.append("postal_code", data.postal_code);
  if (data.latitude  != null) form.append("latitude",  String(data.latitude));
  if (data.longitude != null) form.append("longitude", String(data.longitude));
  if (data.delivery_fee  != null) form.append("delivery_fee",  String(data.delivery_fee));
  if (data.minimum_order != null) form.append("minimum_order", String(data.minimum_order));
  if (data.estimated_delivery_time_minutes != null)
    form.append("estimated_delivery_time_minutes", String(data.estimated_delivery_time_minutes));
  if (data.store_ui_type)    form.append("store_ui_type", data.store_ui_type);
  if (data.operating_hours)  form.append("operating_hours", JSON.stringify(data.operating_hours));
  if (data.is_featured != null) form.append("is_featured", String(data.is_featured));
  if (data.logo)   form.append("logo",  data.logo);
  if (data.cover)  form.append("cover", data.cover);

  const response = await axios.put(
    `/api/v1/admin/stores/${storeId}`,
    form,
    { headers: { Authorization: `Bearer ${accessToken}` } }
  );
  return response.data.data;
}

// Examples
await adminUpdateStore(storeId, { is_featured: true }, token);

await adminUpdateStore(storeId, {
  owner_id: "660e8400-e29b-41d4-a716-446655440001",
  logo: logoFileInput.files[0],
  translations: [{ lang: "en", name: "New Name", description: "New description for the store" }],
}, token);
```

## Response

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Store updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "owner_id": "660e8400-e29b-41d4-a716-446655440001",
    "category_id": "b3e1c2d4-1234-5678-abcd-ef0123456789",
    "category_name": "Italian Cuisine",
    "status": "approved",
    "store_ui_type": "normal",
    "is_open": true,
    "name": "Bella Italia",
    "description": "Authentic Italian pasta and pizza delivered fresh to your door",
    "phone": "+201009876543",
    "email": "contact@bellaitalia.com",
    "city_id": "a1b2c3d4-5678-90ab-cdef-1234567890ab",
    "city_name": "Cairo",
    "address": "5 Nile Corniche, Garden City",
    "state": "Cairo Governorate",
    "country": "Egypt",
    "postal_code": "11451",
    "latitude": 30.05,
    "longitude": 31.23,
    "delivery_info": {
      "fee": 12.50,
      "minimum_order": 40.00,
      "estimated_delivery_time_minutes": 25
    },
    "branding": {
      "logo_url": "https://cdn.goorder.com/store/logos/abc123.png",
      "cover_url": "https://cdn.goorder.com/store/covers/def456.jpg"
    },
    "stats": {
      "rating": 4.5,
      "total_reviews": 120,
      "total_orders": 543,
      "is_featured": true
    },
    "operating_hours": {
      "monday":    { "open": "09:00", "close": "22:00" },
      "friday":    { "open": "14:00", "close": "23:00" }
    },
    "created_at": "2026-01-15T10:30:00Z",
    "updated_at": "2026-03-30T14:20:00Z"
  }
}
```

## Error Responses

| Status | Code | When |
|--------|------|------|
| 400 | `BAD_REQUEST` | Invalid UUID, validation failure, invalid JSON in `translations` or `operating_hours`, invalid image format/size |
| 401 | `UNAUTHORIZED` | Missing or invalid token |
| 403 | `FORBIDDEN` | Non-admin token |
| 404 | `NOT_FOUND` | Store not found, new owner user not found |
| 409 | `CONFLICT` | New owner already owns another store |
| 422 | `UNPROCESSABLE_ENTITY` | New owner has driver or admin role |
| 500 | `INTERNAL_SERVER_ERROR` | Upload failure, DB error |

### Example — 409 New owner already has a store

```json
{
  "success": false,
  "error": {
    "code": "CONFLICT",
    "message": "New owner already owns a store"
  }
}
```

### Example — 422 Incompatible role

```json
{
  "success": false,
  "error": {
    "code": "UNPROCESSABLE_ENTITY",
    "message": "User with driver or admin role cannot be assigned as store owner"
  }
}
```

## Important Notes

### Partial Updates
All fields are optional. Omitted fields keep their current values.

### Owner Reassignment
- The new owner must have `Customer` or `StoreOwner` role — `Driver` and `Admin` roles are rejected.
- If the new owner currently has the `Customer` role it is automatically upgraded to `StoreOwner`.
- The previous owner's role is **not** downgraded automatically.
- The new owner must not already own a different store.

### Translations
Providing `translations` upserts only the languages included. Other languages are preserved.

```
# Only English updated — Arabic stays unchanged
translations=[{"lang":"en","name":"New Name","description":"New description text here"}]
```

### Images
- Provide `logo` and/or `cover` as file fields.
- Old images are deleted from S3 in the background after the new ones are saved.
- Supported formats: JPEG, PNG, WebP — max 5 MB each.

### Geocoordinates
Both `latitude` and `longitude` must be provided together. Providing only one has no effect.

### `is_featured`
Send the string `"true"` or `"false"` (standard form-data boolean). Also available via `PATCH /api/v1/admin/stores/{id}/featured`.

## Related Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `GET /api/v1/admin/stores` | GET | List all stores with filtering |
| `POST /api/v1/admin/stores` | POST | Create a store with owner assignment |
| `GET /api/v1/admin/stores/{id}` | GET | Get full store details |
| `PATCH /api/v1/admin/stores/{id}/status` | PATCH | Approve / reject / suspend store |
| `PATCH /api/v1/admin/stores/{id}/featured` | PATCH | Toggle featured status |
| `PUT /api/v1/stores/{id}` | PUT | Store owner updates their own store |

## API Base URL
- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable
