# Store Owner Endpoints

**Authentication**: Required (JWT token)  
**Authorization**: `store_owner` role required  
**Base Path**: `/api/v1/stores`

---

## 1. Create Store (Register Business)

**Endpoint**: `POST /api/v1/stores`

**Purpose**: Register a new store on the platform (requires store_owner role).

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: application/json
Accept-Language: en
```

**Request Body**:
```json
{
  "category_id": "uuid-cat-123",
  "name_en": "Pizza Palace",
  "name_ar": "قصر البيتزا",
  "description_en": "Authentic Italian pizza with fresh ingredients",
  "description_ar": "بيتزا إيطالية أصيلة مع مكونات طازجة",
  "phone": "+201234567890",
  "email": "contact@pizzapalace.com",
  "address": "123 Main Street, Nasr City",
  "city": "Cairo",
  "state": "Cairo Governorate",
  "country": "Egypt",
  "postal_code": "11371",
  "latitude": 30.0500,
  "longitude": 31.2400,
  "delivery_radius_km": 5.0,
  "delivery_fee": 15.0,
  "minimum_order": 50.0,
  "estimated_delivery_time_minutes": 30,
  "operating_hours": {
    "monday": {"open": "09:00", "close": "22:00", "closed": false},
    "tuesday": {"open": "09:00", "close": "22:00", "closed": false},
    "wednesday": {"open": "09:00", "close": "22:00", "closed": false},
    "thursday": {"open": "09:00", "close": "22:00", "closed": false},
    "friday": {"open": "11:00", "close": "23:00", "closed": false},
    "saturday": {"open": "11:00", "close": "23:00", "closed": false},
    "sunday": {"open": "", "close": "", "closed": true}
  }
}
```

**Validation Rules**:

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| `category_id` | UUID | Yes | Must be valid, active category |
| `name_en` | string | Yes | 2-100 characters |
| `name_ar` | string | Yes | 2-100 characters |
| `description_en` | string | Yes | 10-5000 characters |
| `description_ar` | string | Yes | 10-5000 characters |
| `phone` | string | Yes | E.164 format (e.g., +1234567890) |
| `email` | string | No | Valid email format |
| `address` | string | Yes | 5-500 characters |
| `city` | string | Yes | 2-100 characters |
| `state` | string | No | 2-100 characters |
| `country` | string | Yes | 2-100 characters |
| `postal_code` | string | No | 2-20 characters |
| `latitude` | float64 | Yes | -90 to 90 |
| `longitude` | float64 | Yes | -180 to 180 |
| `delivery_radius_km` | float64 | Yes | 1-50 |
| `delivery_fee` | float64 | Yes | 0-1000 |
| `minimum_order` | float64 | Yes | 0-10000 |
| `estimated_delivery_time_minutes` | int | Yes | 10-180 |
| `operating_hours` | object | No | Valid time format (HH:MM) |

**Response Example** (201 Created):
```json
{
  "success": true,
  "message": "Store registered successfully. Awaiting admin approval.",
  "data": {
    "id": "uuid-new-store",
    "status": "pending",
    "owner_id": "uuid-owner",
    "name": "Pizza Palace",
    "created_at": "2026-03-18T14:30:00Z"
  }
}
```

**Error Responses**:

```json
// 409 Conflict - Owner already has a store
{
  "success": false,
  "message": "You already have a registered store",
  "error": {
    "code": "STORE_ALREADY_EXISTS",
    "details": {
      "existing_store_id": "uuid-existing"
    }
  }
}

// 400 Bad Request - Validation errors
{
  "success": false,
  "message": "Invalid request data",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": [
      {
        "field": "phone",
        "message": "Phone must be in E.164 format (e.g., +1234567890)"
      },
      {
        "field": "latitude",
        "message": "Latitude must be between -90 and 90"
      }
    ]
  }
}

// 401 Unauthorized
{
  "success": false,
  "message": "Authentication required",
  "error": {
    "code": "UNAUTHORIZED"
  }
}

// 403 Forbidden - Wrong role
{
  "success": false,
  "message": "Store owner role required",
  "error": {
    "code": "FORBIDDEN"
  }
}
```

**Notes**:
- New stores automatically set to `status = 'pending'` (requires admin approval)
- `owner_id` extracted from JWT token (not in request body)
- One store per owner enforced (database unique constraint)
- All four translation fields (name_en, name_ar, description_en, description_ar) are required

---

## 2. Get My Store

**Endpoint**: `GET /api/v1/stores/me`

**Purpose**: Retrieve authenticated store owner's store details.

**Headers**:
```http
Authorization: Bearer <jwt_token>
Accept-Language: en
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store retrieved successfully",
  "data": {
    "id": "uuid-store",
    "status": "approved",
    "rejection_reason": null,
    "owner_id": "uuid-owner",
    "name": "Pizza Palace",
    "description": "Authentic Italian pizza",
    "category": {
      "id": "uuid-cat",
      "name": "Restaurants",
      "slug": "restaurant"
    },
    "phone": "+201234567890",
    "email": "contact@pizzapalace.com",
    "address": "123 Main St",
    "city": "Cairo",
    "country": "Egypt",
    "latitude": 30.0500,
    "longitude": 31.2400,
    "delivery_radius_km": 5.0,
    "delivery_fee": 15.0,
    "minimum_order": 50.0,
    "estimated_delivery_time_minutes": 30,
    "operating_hours": {...},
    "logo_url": "https://...",
    "cover_url": "https://...",
    "rating": 4.5,
    "total_reviews": 120,
    "total_orders": 450,
    "is_open": true,
    "is_featured": false,
    "created_at": "2026-01-15T10:30:00Z",
    "updated_at": "2026-03-18T14:20:00Z"
  }
}
```

**Error Responses**:

```json
// 404 Not Found - Owner has no store
{
  "success": false,
  "message": "You have not registered a store yet",
  "error": {
    "code": "STORE_NOT_FOUND"
  }
}

// 401 Unauthorized
{
  "success": false,
  "message": "Authentication required",
  "error": {
    "code": "UNAUTHORIZED"
  }
}
```

**Notes**:
- Returns store regardless of status (pending, approved, rejected, suspended)
- Includes `rejection_reason` if status is `rejected`

---

## 3. Update Store

**Endpoint**: `PUT /api/v1/stores/:id`

**Purpose**: Update store details (only allowed for own store).

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Path Parameters**:

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | UUID | Yes | Store ID (must be owner's store) |

**Request Body** (all fields optional):
```json
{
  "name_en": "Updated Pizza Palace",
  "name_ar": "قصر البيتزا المحدث",
  "description_en": "Updated description",
  "description_ar": "وصف محدث",
  "phone": "+201234567899",
  "email": "newemail@pizzapalace.com",
  "address": "456 New Street",
  "city": "Alexandria",
  "state": "Alexandria Governorate",
  "postal_code": "21500",
  "delivery_radius_km": 7.0,
  "delivery_fee": 20.0,
  "minimum_order": 75.0,
  "estimated_delivery_time_minutes": 45,
  "operating_hours": {
    "monday": {"open": "10:00", "close": "23:00", "closed": false}
  }
}
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store updated successfully",
  "data": {
    "id": "uuid-store",
    "name": "Updated Pizza Palace",
    "updated_at": "2026-03-18T15:00:00Z"
  }
}
```

**Error Responses**:

```json
// 403 Forbidden - Not the owner
{
  "success": false,
  "message": "You can only update your own store",
  "error": {
    "code": "FORBIDDEN"
  }
}

// 404 Not Found
{
  "success": false,
  "message": "Store not found",
  "error": {
    "code": "STORE_NOT_FOUND"
  }
}

// 400 Bad Request - Validation errors
{
  "success": false,
  "message": "Invalid request data",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": [...]
  }
}
```

**Notes**:
- Only the store owner can update their store
- Category and owner cannot be changed after creation
- Coordinates (latitude/longitude) cannot be changed (requires admin action)
- Status changes use separate endpoints

---

## 4. Toggle Store Open/Closed

**Endpoint**: `PATCH /api/v1/stores/:id/toggle-open`

**Purpose**: Open or close the store for orders (daily operational control).

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body**:
```json
{
  "is_open": true
}
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store status updated successfully",
  "data": {
    "id": "uuid-store",
    "is_open": true,
    "updated_at": "2026-03-18T15:30:00Z"
  }
}
```

**Error Responses**:

```json
// 400 Bad Request - Store not approved
{
  "success": false,
  "message": "Only approved stores can be opened",
  "error": {
    "code": "STORE_NOT_APPROVED",
    "details": {
      "current_status": "pending"
    }
  }
}

// 403 Forbidden - Not the owner
{
  "success": false,
  "message": "You can only toggle your own store",
  "error": {
    "code": "FORBIDDEN"
  }
}
```

**Notes**:
- Only stores with `status = 'approved'` can be toggled
- Pending, rejected, and suspended stores cannot be opened
- Operating hours are informational only - this flag controls actual availability

---

## 5. Upload Store Logo

**Endpoint**: `POST /api/v1/stores/:id/logo`

**Purpose**: Upload or replace store logo image.

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: multipart/form-data
```

**Request Body** (multipart/form-data):
```
logo: <file> (JPEG or PNG, max 5 MB)
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Logo uploaded successfully",
  "data": {
    "logo_url": "https://bucket.s3.region.amazonaws.com/stores/uuid-store/logo.jpg",
    "uploaded_at": "2026-03-18T16:00:00Z"
  }
}
```

**Error Responses**:

```json
// 400 Bad Request - Invalid file
{
  "success": false,
  "message": "Invalid image file",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": [
      {
        "field": "logo",
        "message": "File size exceeds 5 MB limit"
      }
    ]
  }
}

// 400 Bad Request - Unsupported format
{
  "success": false,
  "message": "Only JPEG and PNG images are supported",
  "error": {
    "code": "INVALID_FILE_FORMAT"
  }
}
```

**Notes**:
- Accepts JPEG and PNG formats only
- Maximum file size: 5 MB
- Validates actual image format (prevents MIME spoofing)
- Old logo deleted from S3 when replaced
- Image stored at: `stores/{store_id}/logo.jpg`

---

## 6. Upload Store Cover Image

**Endpoint**: `POST /api/v1/stores/:id/cover`

**Purpose**: Upload or replace store cover image.

**Headers**:
```http
Authorization: Bearer <jwt_token>
Content-Type: multipart/form-data
```

**Request Body** (multipart/form-data):
```
cover: <file> (JPEG or PNG, max 5 MB)
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Cover image uploaded successfully",
  "data": {
    "cover_url": "https://bucket.s3.region.amazonaws.com/stores/uuid-store/cover.jpg",
    "uploaded_at": "2026-03-18T16:05:00Z"
  }
}
```

**Error Responses**: Same as logo upload endpoint.

**Notes**:
- Same validation rules as logo upload
- Old cover image deleted from S3 when replaced
- Image stored at: `stores/{store_id}/cover.jpg`

---

## 7. Delete Store

**Endpoint**: `DELETE /api/v1/stores/:id`

**Purpose**: Soft-delete store (preserves order history).

**Headers**:
```http
Authorization: Bearer <jwt_token>
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store deleted successfully",
  "data": {
    "id": "uuid-store",
    "deleted_at": "2026-03-18T17:00:00Z"
  }
}
```

**Error Responses**:

```json
// 403 Forbidden - Not the owner
{
  "success": false,
  "message": "You can only delete your own store",
  "error": {
    "code": "FORBIDDEN"
  }
}

// 400 Bad Request - Active orders exist
{
  "success": false,
  "message": "Cannot delete store with active orders",
  "error": {
    "code": "STORE_HAS_ACTIVE_ORDERS",
    "details": {
      "active_orders_count": 3
    }
  }
}
```

**Notes**:
- Soft delete (sets `deleted_at` timestamp)
- Store disappears from public searches immediately
- Preserves data for historical orders
- Images remain in S3 (for order history)
- Cannot delete store with active/pending orders
