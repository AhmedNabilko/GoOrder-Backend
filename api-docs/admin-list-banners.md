# List City Banners (Admin) Endpoint

## Overview
The list banners endpoint retrieves a paginated list of all city banners in the system with optional filtering by city UUID and active status. This is an admin-only endpoint that returns banners in all statuses. Each banner includes the associated city name for easy identification.

## Endpoint Details

**URL:** `GET /api/v1/admin/banners`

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
| `city_id` | UUID | No | - | Valid UUID format | Filter by exact city UUID |
| `is_active` | boolean | No | - | `true` or `false` | Filter by active status |
| `page` | integer | No | `1` | Min 1 | Page number for pagination |
| `limit` | integer | No | `20` | Min 1, max 100 | Number of items per page |

### Query Parameter Examples

```
# Get first page of all banners (default)
/api/v1/admin/banners

# Filter by active status
/api/v1/admin/banners?is_active=true

# Filter by inactive banners
/api/v1/admin/banners?is_active=false

# Filter by city UUID
/api/v1/admin/banners?city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab

# Combined filters (active banners for a specific city)
/api/v1/admin/banners?city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab&is_active=true

# Custom pagination
/api/v1/admin/banners?page=2&limit=50
```

## Response

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Banners retrieved successfully",
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "city_id": "880e8400-e29b-41d4-a716-446655440003",
      "city_name": "Cairo",
      "image_url": "https://cdn.goorder.com/banners/550e8400-banner.jpg",
      "action": "app://stores/123",
      "heading": "Weekend Offers",
      "description": "Up to 30 percent off in your city.",
      "cta_action_text": "Shop now",
      "translations": [
        {
          "lang": "en",
          "heading": "Weekend Offers",
          "description": "Up to 30 percent off in your city.",
          "cta_action_text": "Shop now"
        },
        {
          "lang": "ar",
          "heading": "عروض نهاية الأسبوع",
          "description": "خصومات حتى 30 بالمائة في مدينتك.",
          "cta_action_text": "تسوق الآن"
        }
      ],
      "overlay_color": "#1A1A1A99",
      "display_order": 1,
      "is_active": true,
      "created_at": "2026-01-15T10:30:00Z",
      "updated_at": "2026-03-28T14:20:00Z",
      "deleted_at": null
    },
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "city_id": "990e8400-e29b-41d4-a716-446655440004",
      "city_name": "Alexandria",
      "image_url": "https://cdn.goorder.com/banners/660e8400-banner.jpg",
      "action": null,
      "heading": "Summer Sale",
      "description": "Hot deals this summer",
      "cta_action_text": "Order now",
      "translations": [],
      "overlay_color": null,
      "display_order": 2,
      "is_active": true,
      "created_at": "2026-02-10T08:00:00Z",
      "updated_at": "2026-02-10T08:00:00Z",
      "deleted_at": null
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 15,
    "total_pages": 1
  }
}
```

### Response Fields

**BannerResponse:**
| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Unique banner identifier |
| `city_id` | UUID (string) | City UUID |
| `city_name` | string\|null | City name (resolved in requested language) |
| `image_url` | string\|null | Banner image URL or null |
| `action` | string\|null | Action URL or deep link, or null |
| `heading` | string\|null | Heading text in requested language (fallback to English) |
| `description` | string\|null | Description text in requested language (fallback to English) |
| `cta_action_text` | string\|null | CTA button text in requested language (fallback to English) |
| `translations` | array | Array of all translation entries (for admin editing) |
| `overlay_color` | string\|null | Overlay color hex string or null |
| `display_order` | integer\|null | Carousel display order (0 = first) |
| `is_active` | boolean | Whether banner is active |
| `created_at` | ISO 8601 datetime | Banner creation timestamp |
| `updated_at` | ISO 8601 datetime | Last update timestamp |
| `deleted_at` | ISO 8601 datetime\|null | Soft delete timestamp or null |

**BannerTranslationResponse:**
| Field | Type | Description |
|-------|------|-------------|
| `lang` | string | Language code (`en` or `ar`) |
| `heading` | string\|null | Localized heading or null |
| `description` | string\|null | Localized description or null |
| `cta_action_text` | string\|null | Localized CTA text or null |

**PaginationMeta:**
| Field | Type | Description |
|-------|------|-------------|
| `page` | integer | Current page number |
| `limit` | integer | Items per page |
| `total` | integer | Total number of banners matching filter |
| `total_pages` | integer | Total number of pages |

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
    "message": "Invalid city_id UUID format"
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
    "message": "Failed to list banners"
  }
}
```

## Important Notes for Frontend Implementation

1. **Admin-Only Endpoint**: This endpoint requires admin role. Ensure the user has proper authorization before calling.

2. **city_name Field**: Each banner now includes `city_name` for easy display in admin dashboards. The name is resolved in the language specified by `Accept-Language` header, falling back to English if not available.

3. **Filtering by City**: Use `city_id` to filter banners for a specific city. This does an exact match on the city's UUID.

4. **Filtering by Active Status**: Use `is_active=true` to get only active banners, or `is_active=false` for inactive ones.

5. **Display Order**: Banners with `display_order` set are sorted first (ascending), then unsorted ones by creation date (newest first).

6. **Translations Array**: The `translations` field contains all localized content entries and is useful for admin edit forms. Use the resolved fields (`heading`, `description`, `cta_action_text`) for display.

7. **Deleted Banners**: Soft-deleted banners are excluded by default (deleted_at IS NULL).

8. **Pagination**: Default page size is 20, maximum is 100.

## Usage Examples

### JavaScript/TypeScript (Axios)
```typescript
interface BannerListRequest {
  city_id?: string;
  is_active?: boolean;
  page?: number;
  limit?: number;
}

interface Banner {
  id: string;
  city_id: string;
  city_name: string;
  image_url: string | null;
  action: string | null;
  heading: string | null;
  description: string | null;
  cta_action_text: string | null;
  translations: BannerTranslation[];
  overlay_color: string | null;
  display_order: number | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
  deleted_at: string | null;
}

interface BannerTranslation {
  lang: string;
  heading: string | null;
  description: string | null;
  cta_action_text: string | null;
}

interface PaginationMeta {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

interface BannerListResponse {
  banners: Banner[];
  pagination: PaginationMeta;
}

async function listBanners(params: BannerListRequest): Promise<BannerListResponse> {
  const response = await axios.get('/api/v1/admin/banners', {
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
function useBannerList(filters: BannerListRequest) {
  const [banners, setBanners] = useState<Banner[]>([]);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchBanners = async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await listBanners(filters);
      setBanners(result.banners);
      setPagination(result.pagination);
    } catch (err) {
      setError(err.response?.data?.error?.message || 'Failed to fetch banners');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchBanners();
  }, [filters]);

  return { banners, pagination, loading, error, refetch: fetchBanners };
}

// Usage in component
function AdminBannersPage() {
  const [filters, setFilters] = useState<BannerListRequest>({
    page: 1,
    limit: 20
  });

  const { banners, pagination, loading, error } = useBannerList(filters);

  return (
    <div>
      {/* Filters */}
      <select
        value={filters.is_active === undefined ? '' : filters.is_active.toString()}
        onChange={(e) => setFilters({
          ...filters,
          is_active: e.target.value === '' ? undefined : e.target.value === 'true',
          page: 1
        })}
      >
        <option value="">All Status</option>
        <option value="true">Active</option>
        <option value="false">Inactive</option>
      </select>

      {/* Banner list */}
      {loading ? (
        <Spinner />
      ) : error ? (
        <Error message={error} />
      ) : (
        <BannerGrid banners={banners} />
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
# Get all banners (first page)
curl -X GET "http://localhost:8080/api/v1/admin/banners" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Accept-Language: en"

# Filter by active status
curl -X GET "http://localhost:8080/api/v1/admin/banners?is_active=true" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Filter by inactive banners
curl -X GET "http://localhost:8080/api/v1/admin/banners?is_active=false" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Filter by city UUID
curl -X GET "http://localhost:8080/api/v1/admin/banners?city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Combined filters
curl -X GET "http://localhost:8080/api/v1/admin/banners?city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab&is_active=true&page=1&limit=50" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Arabic response
curl -X GET "http://localhost:8080/api/v1/admin/banners" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Accept-Language: ar"
```

---

## Related Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/admin/banners` | POST | Create a new banner (Admin) |
| `/api/v1/admin/banners/{id}` | GET | Get banner by ID (Admin) |
| `/api/v1/admin/banners/{id}` | PUT | Update banner (Admin) |
| `/api/v1/admin/banners/{id}` | DELETE | Delete banner (Admin - soft delete) |
| `/api/v1/cities/{city_id}/banners` | GET | List active banners for a city (Public) |

## API Base URL
- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting
This endpoint may have rate limiting enabled. Excessive requests will return `429 Too Many Requests`.