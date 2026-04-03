# List All Stores (Admin) Endpoint

## Overview
The list stores endpoint retrieves a paginated list of all stores in the system with optional filtering by status, city (UUID or name), category, search query, featured status, open status, date range, and branding completeness. This is an admin-only endpoint that returns stores in all statuses (pending, approved, rejected, suspended) and includes summary counts. Default sort order is most recent first (by `created_at` descending).

## Endpoint Details

**URL:** `GET /api/v1/admin/stores`

**Content-Type:** `application/json`

**Authorization Required:** Yes (Admin role only)

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | Bearer token: `Bearer <access_token>` |
| `Accept-Language` | No | Preferred language for response messages (`en` or `ar`). Default: `en` |

## Query Parameters

| Parameter | Type | Required | Default | Validation | Description |
|-----------|------|----------|---------|------------|-------------|
| `status` | string | No | `all` | One of: `pending`, `approved`, `rejected`, `suspended`, `all` | Filter stores by status |
| `city_id` | UUID | No | - | Valid UUID format | Filter by exact city UUID |
| `city` | string | No | - | Min 1, max 100 characters | Filter by city name (partial, case-insensitive match) |
| `category` | UUID | No | - | Valid UUID format | Filter by category UUID |
| `search` | string | No | - | Min 1, max 100 characters | Search in store name or description |
| `is_featured` | boolean | No | - | `true` or `false` | Filter by featured status |
| `is_open` | boolean | No | - | `true` or `false` | Filter by open/closed status |
| `has_images` | boolean | No | - | `true` or `false` | `true` = has both logo and cover; `false` = missing either |
| `created_from` | string | No | - | `YYYY-MM-DD` format | Return stores created on or after this date (inclusive) |
| `created_to` | string | No | - | `YYYY-MM-DD` format | Return stores created on or before this date (inclusive) |
| `page` | integer | No | `1` | Min 1 | Page number for pagination |
| `limit` | integer | No | `20` | Min 1, max 100 | Number of items per page |
| `sort` | string | No | `created_at` | One of: `created_at`, `name` | Sort field |
| `order` | string | No | `desc` | One of: `asc`, `desc` | Sort order |

### Notes on city filtering
- `city_id` and `city` can be used independently or together (AND logic).
- `city_id` does an exact match on the store's city UUID.
- `city` does a partial, case-insensitive match against city names in all languages.

### Query Parameter Examples

```
# Get first page of all stores (default)
/api/v1/admin/stores

# Filter by pending status
/api/v1/admin/stores?status=pending

# Filter by approved stores in Cairo (by name)
/api/v1/admin/stores?status=approved&city=Cairo

# Filter by city UUID
/api/v1/admin/stores?city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab

# Search for pizza stores
/api/v1/admin/stores?search=pizza

# Filter by category
/api/v1/admin/stores?category=b3e1c2d4-1234-5678-abcd-ef0123456789

# Only featured stores that are currently open
/api/v1/admin/stores?is_featured=true&is_open=true

# Stores missing branding (admin follow-up)
/api/v1/admin/stores?has_images=false

# Stores registered in January 2026
/api/v1/admin/stores?created_from=2026-01-01&created_to=2026-01-31

# Custom pagination and sorting
/api/v1/admin/stores?page=2&limit=50&sort=name&order=asc

# Combined filters
/api/v1/admin/stores?status=approved&city=Cairo&search=grill&is_open=true&page=1&limit=20&sort=name&order=asc
```

## Response

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Stores retrieved successfully",
  "data": {
    "stores": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "owner_id": "660e8400-e29b-41d4-a716-446655440001",
        "category_id": "770e8400-e29b-41d4-a716-446655440002",
        "category_name": "Italian Cuisine",
        "status": "approved",
        "store_ui_type": "normal",
        "is_open": true,
        "name": "Bella Italia",
        "description": "Authentic Italian pasta and pizza delivered fresh to your door",
        "phone": "+201001234567",
        "email": "contact@bellaitalia.com",
        "city_id": "880e8400-e29b-41d4-a716-446655440003",
        "city_name": "Cairo",
        "address": "12 Tahrir Square, Downtown",
        "state": "Cairo Governorate",
        "country": "Egypt",
        "postal_code": "11511",
        "latitude": 30.0444,
        "longitude": 31.2357,
        "delivery_info": {
          "fee": 15.00,
          "minimum_order": 50.00,
          "estimated_delivery_time_minutes": 30
        },
        "branding": {
          "logo_url": "https://cdn.goorder.com/stores/550e8400/logo.jpg",
          "cover_url": "https://cdn.goorder.com/stores/550e8400/cover.jpg"
        },
        "stats": {
          "rating": 0,
          "total_reviews": 0,
          "total_orders": 543,
          "is_featured": true
        },
        "operating_hours": {
          "monday": { "open": "09:00", "close": "22:00" },
          "tuesday": { "open": "09:00", "close": "22:00" },
          "wednesday": { "open": "09:00", "close": "22:00" },
          "thursday": { "open": "09:00", "close": "22:00" },
          "friday": { "open": "14:00", "close": "23:00" },
          "saturday": { "open": "09:00", "close": "23:00" },
          "sunday": { "open": "09:00", "close": "22:00" }
        },
        "created_at": "2026-01-15T10:30:00Z",
        "updated_at": "2026-03-28T14:20:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 150,
      "total_pages": 8
    },
    "summary": {
      "pending": 5,
      "approved": 120,
      "rejected": 8,
      "suspended": 2
    }
  }
}
```

### Response Fields

**AdminStoreListResponse:**
| Field | Type | Description |
|-------|------|-------------|
| `stores` | array | Array of store objects |
| `pagination` | object | Pagination metadata |
| `summary` | object\|null | Summary counts by status (optional) |

**Store Object:**
| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Unique store identifier |
| `owner_id` | UUID (string) | Store owner's user ID |
| `category_id` | UUID (string) | Category UUID |
| `category_name` | string | Category name (from translation) |
| `status` | string | Store status: `pending`, `approved`, `rejected`, or `suspended` |
| `store_ui_type` | string | UI type: `normal` or `quick` |
| `is_open` | boolean | Whether store is currently open for orders |
| `name` | string | Store name (from translation in requested language) |
| `description` | string | Store description (from translation in requested language) |
| `phone` | string | Store phone number (E.164 format) |
| `email` | string\|null | Store contact email or null |
| `city_id` | UUID (string) | City UUID |
| `city_name` | string | City name |
| `address` | string | Physical street address |
| `state` | string\|null | State/governorate or null |
| `country` | string | Country name |
| `postal_code` | string\|null | Postal code or null |
| `latitude` | number\|null | Latitude coordinate or null |
| `longitude` | number\|null | Longitude coordinate or null |
| `delivery_info` | object | Delivery settings object |
| `branding` | object | Branding assets object |
| `stats` | object | Statistics object |
| `operating_hours` | object\|null | Operating hours by day or null |
| `created_at` | ISO 8601 datetime | Store creation timestamp |
| `updated_at` | ISO 8601 datetime | Last update timestamp |

**DeliveryInfo:**
| Field | Type | Description |
|-------|------|-------------|
| `fee` | number | Delivery fee in local currency |
| `minimum_order` | number | Minimum order amount required |
| `estimated_delivery_time_minutes` | integer | Estimated delivery time in minutes |

**Branding:**
| Field | Type | Description |
|-------|------|-------------|
| `logo_url` | string\|null | Store logo image URL or null |
| `cover_url` | string\|null | Store cover image URL or null |

**Stats:**
| Field | Type | Description |
|-------|------|-------------|
| `rating` | number | Reserved for future use — always `0` in this MVP |
| `total_reviews` | integer | Reserved for future use — always `0` in this MVP |
| `total_orders` | integer | Total number of orders |
| `is_featured` | boolean | Whether store is marked as featured |

**PaginationMeta:**
| Field | Type | Description |
|-------|------|-------------|
| `page` | integer | Current page number |
| `limit` | integer | Items per page |
| `total` | integer | Total number of stores matching filter |
| `total_pages` | integer | Total number of pages |

**StoreStatusSummary:**
| Field | Type | Description |
|-------|------|-------------|
| `pending` | integer | Count of pending stores |
| `approved` | integer | Count of approved stores |
| `rejected` | integer | Count of rejected stores |
| `suspended` | integer | Count of suspended stores |

## Error Responses

### 400 Bad Request - Invalid Query Parameters
```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid query parameters"
  }
}
```

### 400 Bad Request - Invalid UUID Format
```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid category UUID format"
  }
}
```

### 401 Unauthorized - Missing Token
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Missing authentication token"
  }
}
```

### 401 Unauthorized - Invalid Token
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid or expired token"
  }
}
```

### 403 Forbidden - Admin Role Required
```json
{
  "success": false,
  "error": {
    "code": "FORBIDDEN",
    "message": "Admin role required to access this resource"
  }
}
```

### 500 Internal Server Error
```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Failed to fetch stores"
  }
}
```

## Important Notes for Frontend Implementation

1. **Admin-Only Endpoint**: This endpoint requires admin role. Ensure the user has proper authorization before calling.

2. **Status Filter Behavior**:
   - `status=all` or omitting the parameter returns stores in all statuses.
   - Use specific status values to filter (e.g., `status=pending` for the approvals queue).

3. **City Filtering — Two Options**:
   - `city_id` (UUID): exact match, use when you have a city selector dropdown that returns UUIDs.
   - `city` (string): partial name match across all languages, use for free-text search inputs.
   - Both can be combined (AND logic), though in practice you would use only one at a time.

4. **Search Functionality**: The `search` parameter searches in store name and description (via translations in the requested language).

5. **Date Range Filtering**:
   - `created_from` and `created_to` accept dates in `YYYY-MM-DD` format.
   - Both ends are inclusive: `created_from=2026-01-01&created_to=2026-01-31` returns all stores registered in January 2026.
   - Either parameter can be used alone.

6. **Branding Completeness** (`has_images`):
   - `has_images=false` is useful for an admin follow-up workflow: find stores that haven't uploaded a logo or cover and prompt the owner.
   - `has_images=true` returns only stores with both logo and cover uploaded.

7. **Sort Options**: `sort=created_at` (default) or `sort=name` (alphabetical by translated store name in the requested language). `rating` sort has been removed — rating is not supported in this MVP.

8. **Default Sorting**: Stores are sorted by `created_at` descending (newest first) by default.

9. **Pagination Limits**: Maximum `limit` is 100 items per page.

10. **Summary Object**: The `summary` field provides quick counts for dashboard badges/tabs.

11. **Language Support**: Store `name`, `description`, and `category_name` are returned in the language specified by the `Accept-Language` header.

## Usage Examples

### JavaScript/TypeScript (Axios)
```typescript
interface StoreListRequest {
  status?: 'pending' | 'approved' | 'rejected' | 'suspended' | 'all';
  city_id?: string;
  city?: string;
  category?: string;
  search?: string;
  is_featured?: boolean;
  is_open?: boolean;
  has_images?: boolean;
  created_from?: string; // YYYY-MM-DD
  created_to?: string;   // YYYY-MM-DD
  page?: number;
  limit?: number;
  sort?: 'created_at' | 'name';
  order?: 'asc' | 'desc';
}

interface Store {
  id: string;
  owner_id: string;
  category_id: string;
  category_name: string;
  status: 'pending' | 'approved' | 'rejected' | 'suspended';
  store_ui_type: 'normal' | 'quick';
  is_open: boolean;
  name: string;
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
    rating: number;       // always 0 in MVP
    total_reviews: number; // always 0 in MVP
    total_orders: number;
    is_featured: boolean;
  };
  operating_hours: Record<string, { open: string; close: string }> | null;
  created_at: string;
  updated_at: string;
}

interface PaginationMeta {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

interface StoreStatusSummary {
  pending: number;
  approved: number;
  rejected: number;
  suspended: number;
}

interface StoreListResponse {
  stores: Store[];
  pagination: PaginationMeta;
  summary?: StoreStatusSummary;
}

async function listStores(params: StoreListRequest): Promise<StoreListResponse> {
  const response = await axios.get('/api/v1/admin/stores', {
    params,
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'Accept-Language': language || 'en'
    }
  });
  return response.data.data;
}
```

### React Hook Example
```typescript
function useStoreList(filters: StoreListRequest) {
  const [stores, setStores] = useState<Store[]>([]);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [summary, setSummary] = useState<StoreStatusSummary | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchStores = async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await listStores(filters);
      setStores(result.stores);
      setPagination(result.pagination);
      setSummary(result.summary || null);
    } catch (err) {
      setError(err.response?.data?.error?.message || 'Failed to fetch stores');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchStores();
  }, [filters]);

  return { stores, pagination, summary, loading, error, refetch: fetchStores };
}

// Usage in component
function AdminStoresPage() {
  const [filters, setFilters] = useState<StoreListRequest>({
    status: 'all',
    page: 1,
    limit: 20,
    sort: 'created_at',
    order: 'desc'
  });

  const { stores, pagination, summary, loading, error } = useStoreList(filters);

  return (
    <div>
      {/* Status tabs with counts */}
      <div className="status-tabs">
        <button onClick={() => setFilters({ ...filters, status: 'all', page: 1 })}>
          All ({summary ? summary.pending + summary.approved + summary.rejected + summary.suspended : '-'})
        </button>
        <button onClick={() => setFilters({ ...filters, status: 'pending', page: 1 })}>
          Pending ({summary?.pending || 0})
        </button>
        <button onClick={() => setFilters({ ...filters, status: 'approved', page: 1 })}>
          Approved ({summary?.approved || 0})
        </button>
        <button onClick={() => setFilters({ ...filters, status: 'rejected', page: 1 })}>
          Rejected ({summary?.rejected || 0})
        </button>
        <button onClick={() => setFilters({ ...filters, status: 'suspended', page: 1 })}>
          Suspended ({summary?.suspended || 0})
        </button>
      </div>

      {/* Search and filters */}
      <input
        type="text"
        placeholder="Search stores..."
        onChange={(e) => setFilters({ ...filters, search: e.target.value, page: 1 })}
      />
      <input
        type="text"
        placeholder="City name..."
        onChange={(e) => setFilters({ ...filters, city: e.target.value, page: 1 })}
      />
      <label>
        <input
          type="checkbox"
          onChange={(e) => setFilters({ ...filters, is_featured: e.target.checked || undefined, page: 1 })}
        />
        Featured only
      </label>
      <label>
        <input
          type="checkbox"
          onChange={(e) => setFilters({ ...filters, has_images: e.target.checked ? false : undefined, page: 1 })}
        />
        Missing branding
      </label>

      {/* Store list */}
      {loading ? (
        <Spinner />
      ) : error ? (
        <Error message={error} />
      ) : (
        <StoreGrid stores={stores} />
      )}

      {/* Pagination */}
      {pagination && (
        <Pagination
          currentPage={pagination.page}
          totalPages={pagination.total_pages}
          onPageChange={(page) => setFilters({ ...filters, page })}
        />
      )}
    </div>
  );
}
```

### cURL Examples
```bash
# Get all stores (first page)
curl -X GET "http://localhost:8080/api/v1/admin/stores" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Accept-Language: en"

# Filter by pending status
curl -X GET "http://localhost:8080/api/v1/admin/stores?status=pending" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Filter by city name
curl -X GET "http://localhost:8080/api/v1/admin/stores?city=Cairo" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Filter by city UUID
curl -X GET "http://localhost:8080/api/v1/admin/stores?city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Stores missing branding
curl -X GET "http://localhost:8080/api/v1/admin/stores?has_images=false" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Stores registered in Q1 2026
curl -X GET "http://localhost:8080/api/v1/admin/stores?created_from=2026-01-01&created_to=2026-03-31" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Search with pagination
curl -X GET "http://localhost:8080/api/v1/admin/stores?search=pizza&page=2&limit=10" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Combined filters
curl -X GET "http://localhost:8080/api/v1/admin/stores?status=approved&city=Cairo&is_open=true&sort=name&order=asc" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

---

## Update Store Status Endpoint

**URL:** `PATCH /api/v1/admin/stores/{id}/status`

**Authorization Required:** Yes (Admin role only)

### Request Body

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `status` | string | **Yes** | Target status: `approved`, `rejected`, or `suspended` |
| `reason` | string | Conditional | Required for `rejected` and `suspended` (min 10, max 500 chars). Optional notes for `approved`. |

### Status Transition Rules

| Current Status | Allowed Target Status |
|----------------|-----------------------|
| `pending` | `approved`, `rejected` |
| `approved` | `suspended` |
| `suspended` | `approved` (restore) |
| `rejected` | *(no transitions — must create new store)* |

> **Note:** To restore a suspended store, send `status: "approved"`. The same endpoint handles both initial approval and restore.

### Request Examples

```json
// Approve a pending store (or restore a suspended store)
{ "status": "approved" }

// Approve with optional notes
{ "status": "approved", "reason": "All documents verified and compliant." }

// Reject a pending store
{ "status": "rejected", "reason": "Incomplete documentation submitted. Please resubmit with valid trade license." }

// Suspend an approved store
{ "status": "suspended", "reason": "Multiple customer complaints received. Store suspended pending review." }
```

### cURL Examples

```bash
# Approve a store
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/{id}/status" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "approved"}'

# Reject a store
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/{id}/status" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "rejected", "reason": "Incomplete documentation submitted. Please resubmit."}'

# Suspend a store
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/{id}/status" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "suspended", "reason": "Multiple customer complaints received."}'

# Restore a suspended store
curl -X PATCH "http://localhost:8080/api/v1/admin/stores/{id}/status" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "approved"}'
```

### Success Response (200 OK)

Returns the updated store object (same shape as the store object in the list response).

```json
{
  "success": true,
  "message": "Store status updated successfully",
  "data": { /* StoreResponse object */ }
}
```

### Error Responses

| Code | Scenario |
|------|----------|
| 400 | Invalid status value, invalid transition, or missing required reason |
| 401 | Missing or invalid token |
| 403 | Not an admin |
| 404 | Store not found |
| 500 | Internal server error |

---

## Related Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/admin/stores/{id}` | PUT | Update store operational data (Admin) |
| `/api/v1/admin/stores/{id}/status` | PATCH | Update store status (approve / reject / suspend / restore) |
| `/api/v1/admin/stores/{id}/featured` | PATCH | Toggle store featured status |
| `/api/v1/admin/stores` | POST | Create a store with owner assignment |
| `/api/v1/stores` | GET | List approved stores (Public) |

## API Base URL
- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting
This endpoint may have rate limiting enabled. Excessive requests will return `429 Too Many Requests`.
