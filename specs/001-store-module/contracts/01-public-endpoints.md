# Public Store Endpoints

**Authentication**: None required  
**Base Path**: `/api/v1/stores`

---

## 1. List Stores (with Search & Filters)

**Endpoint**: `GET /api/v1/stores`

**Purpose**: Search and filter stores with pagination, sorting, and multiple criteria.

**Query Parameters**:

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `query` | string | No | Text search (name/description) | `pizza` |
| `category` | UUID | No | Filter by category ID | `uuid-123` |
| `city` | string | No | Filter by city | `Cairo` |
| `lat` | float64 | No* | Customer latitude | `30.0444` |
| `lng` | float64 | No* | Customer longitude | `31.2357` |
| `radius` | float64 | No | Radius in km (requires lat/lng) | `5.0` |
| `min_rating` | float64 | No | Minimum rating filter | `4.0` |
| `open_only` | boolean | No | Show only open stores | `true` |
| `featured` | boolean | No | Show only featured stores | `true` |
| `sort` | string | No | Sort order: `distance`, `rating`, `name` | `distance` |
| `page` | int | No | Page number (default: 1) | `2` |
| `limit` | int | No | Items per page (default: 20, max: 100) | `50` |
| `lang` | string | No | Language preference: `en` or `ar` | `en` |

*Note: `lat` and `lng` are required together if `radius` is specified or if `sort=distance`.

**Request Example**:
```http
GET /api/v1/stores?query=pizza&city=Cairo&lat=30.0444&lng=31.2357&radius=5&open_only=true&sort=distance&page=1&limit=20&lang=en
Accept: application/json
Accept-Language: en
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Stores retrieved successfully",
  "data": {
    "stores": [
      {
        "id": "uuid-123",
        "name": "Pizza Palace",
        "description": "Authentic Italian pizza with fresh ingredients",
        "category": {
          "id": "uuid-cat-1",
          "name": "Restaurants",
          "slug": "restaurant"
        },
        "phone": "+201234567890",
        "email": "contact@pizzapalace.com",
        "address": "123 Main St, Cairo",
        "city": "Cairo",
        "country": "Egypt",
        "latitude": 30.0500,
        "longitude": 31.2400,
        "delivery_radius_km": 5.0,
        "delivery_fee": 15.0,
        "minimum_order": 50.0,
        "estimated_delivery_time_minutes": 30,
        "operating_hours": {
          "monday": {"open": "09:00", "close": "22:00", "closed": false},
          "sunday": {"open": "", "close": "", "closed": true}
        },
        "logo_url": "https://bucket.s3.region.amazonaws.com/stores/uuid-123/logo.jpg",
        "cover_url": "https://bucket.s3.region.amazonaws.com/stores/uuid-123/cover.jpg",
        "rating": 4.5,
        "total_reviews": 120,
        "is_open": true,
        "is_featured": false,
        "distance_km": 2.3
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 45,
      "total_pages": 3
    }
  }
}
```

**Error Responses**:

```json
// 400 Bad Request - Invalid parameters
{
  "success": false,
  "message": "Invalid request parameters",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": [
      {
        "field": "radius",
        "message": "radius requires both lat and lng parameters"
      }
    ]
  }
}
```

**Notes**:
- Only returns approved stores with `status = 'approved'`
- Soft-deleted stores (`deleted_at IS NOT NULL`) are excluded
- Distance calculation uses Haversine formula (accurate within 1%)
- Text search is case-insensitive and searches name + description
- Returns stores in customer's preferred language (from `Accept-Language` header or `lang` parameter)

---

## 2. Get Store by ID

**Endpoint**: `GET /api/v1/stores/:id`

**Purpose**: Retrieve detailed information about a specific store.

**Path Parameters**:

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | UUID | Yes | Store ID |

**Query Parameters**:

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `lang` | string | No | Language preference: `en` or `ar` (default: `en`) |

**Request Example**:
```http
GET /api/v1/stores/550e8400-e29b-41d4-a716-446655440000?lang=en
Accept: application/json
Accept-Language: en
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Store retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Pizza Palace",
    "description": "Authentic Italian pizza with fresh ingredients delivered to your door",
    "category": {
      "id": "cat-uuid-1",
      "name": "Restaurants",
      "slug": "restaurant"
    },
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
    },
    "logo_url": "https://bucket.s3.region.amazonaws.com/stores/uuid-123/logo.jpg",
    "cover_url": "https://bucket.s3.region.amazonaws.com/stores/uuid-123/cover.jpg",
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
// 404 Not Found
{
  "success": false,
  "message": "Store not found",
  "error": {
    "code": "STORE_NOT_FOUND"
  }
}

// 400 Bad Request - Invalid UUID
{
  "success": false,
  "message": "Invalid store ID format",
  "error": {
    "code": "VALIDATION_ERROR"
  }
}
```

**Notes**:
- Only returns stores with `status = 'approved'` (pending/rejected/suspended stores return 404)
- Soft-deleted stores return 404
- Language determined by `Accept-Language` header or `lang` query parameter

---

## 3. List Store Categories

**Endpoint**: `GET /api/v1/stores/categories`

**Purpose**: Retrieve all active store categories with localized names.

**Query Parameters**:

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `lang` | string | No | Language preference: `en` or `ar` (default: `en`) |

**Request Example**:
```http
GET /api/v1/stores/categories?lang=ar
Accept: application/json
Accept-Language: ar
```

**Response Example** (200 OK):
```json
{
  "success": true,
  "message": "Categories retrieved successfully",
  "data": {
    "categories": [
      {
        "id": "uuid-cat-1",
        "slug": "restaurant",
        "name": "مطاعم",
        "icon_url": "https://cdn.example.com/icons/restaurant.svg",
        "sort_order": 1
      },
      {
        "id": "uuid-cat-2",
        "slug": "fast-food",
        "name": "وجبات سريعة",
        "icon_url": "https://cdn.example.com/icons/fast-food.svg",
        "sort_order": 2
      },
      {
        "id": "uuid-cat-3",
        "slug": "cafe",
        "name": "مقاهي",
        "icon_url": "https://cdn.example.com/icons/cafe.svg",
        "sort_order": 3
      }
    ]
  }
}
```

**Notes**:
- Only returns active categories (`is_active = true`)
- Sorted by `sort_order` ascending
- Soft-deleted categories excluded
- Category name localized based on `lang` parameter or `Accept-Language` header
