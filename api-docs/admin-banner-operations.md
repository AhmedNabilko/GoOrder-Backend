# Banner Management (Admin) API

This document covers the following admin banner endpoints:

1. **POST** `/api/v1/admin/banners` - Create a new city banner
2. **GET** `/api/v1/admin/banners/{id}` - Get banner by ID
3. **PUT** `/api/v1/admin/banners/{id}` - Update banner

---

## 1. Create City Banner (Admin)

### Endpoint Details

**URL:** `POST /api/v1/admin/banners`

**Content-Type:** `multipart/form-data`

**Authorization Required:** Yes (Admin role only)

### Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | Bearer token: `Bearer <access_token>` |
| `Accept-Language` | No | Preferred language for response messages (`en` or `ar`). Default: `en` |

### Form Parameters

| Parameter | Type | Required | Validation | Description |
|-----------|------|----------|-------------|-------------|
| `city_id` | string | **Yes** | Valid UUID | City UUID this banner belongs to |
| `image` | file | No | JPEG/PNG/WebP, max 5 MB | Banner image file |
| `action` | string | No | Max 2048 characters | URL or deep link action (e.g., `app://stores/123`) |
| `heading` | string | No* | Max 255 characters | Default heading text |
| `description` | string | No* | Max 2000 characters | Default description text |
| `translations` | string | No* | JSON array | Localized content (see below) |
| `overlay_color` | string | No | Max 32 characters | Overlay color (e.g., `#1A1A1A99` with alpha) |
| `display_order` | integer | No | Min 0 | Carousel order (0 = first) |
| `is_active` | boolean | No | Default: `true` | Banner active status |

> **Note:** At least one of `image`, `heading`, or a localized `heading` in `translations` is required.

### Translations JSON Format

```json
[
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
]
```

### Request Examples

#### cURL with Image
```bash
curl -X POST "http://localhost:8080/api/v1/admin/banners" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Accept-Language: en" \
  -F "city_id=880e8400-e29b-41d4-a716-446655440003" \
  -F "image=@banner.jpg" \
  -F "action=app://stores/123" \
  -F "heading=Weekend Offers" \
  -F "description=Up to 30 percent off in your city." \
  -F "cta_action_text=Shop now" \
  -F "overlay_color=#1A1A1A99" \
  -F "display_order=1" \
  -F "is_active=true"
```

#### cURL with Translations Only
```bash
curl -X POST "http://localhost:8080/api/v1/admin/banners" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Accept-Language: en" \
  -F "city_id=880e8400-e29b-41d4-a716-446655440003" \
  -F 'translations=[{"lang":"en","heading":"Weekend Offers","description":"Up to 30% off"},{"lang":"ar","heading":"عروض نهاية الأسبوع","description":"خصومات 30%"}]'
```

### Success Response (201 Created)

```json
{
  "success": true,
  "message": "Banner created successfully",
  "data": {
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
    "updated_at": "2026-01-15T10:30:00Z",
    "deleted_at": null
  }
}
```

### Error Responses

| Status | Code | Scenario |
|--------|------|----------|
| 400 | BAD_REQUEST | Missing city_id |
| 400 | BAD_REQUEST | No image or heading provided |
| 400 | BAD_REQUEST | Image file too large (>5MB) |
| 400 | BAD_REQUEST | Unsupported image format |
| 401 | UNAUTHORIZED | Missing authentication token |
| 401 | UNAUTHORIZED | Invalid or expired token |
| 403 | FORBIDDEN | Admin role required |
| 404 | NOT_FOUND | City not found |
| 500 | INTERNAL_SERVER_ERROR | Failed to create banner |

---

## 2. Get Banner by ID (Admin)

### Endpoint Details

**URL:** `GET /api/v1/admin/banners/{id}`

**Content-Type:** `application/json`

**Authorization Required:** Yes (Admin role only)

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | UUID | **Yes** | Banner UUID |

### Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | Bearer token: `Bearer <access_token>` |
| `Accept-Language` | No | Response language (`en` or `ar`). Default: `en` |

### Request Examples

```bash
# Get banner by ID
curl -X GET "http://localhost:8080/api/v1/admin/banners/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Accept-Language: en"
```

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Banner retrieved successfully",
  "data": {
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
  }
}
```

### Error Responses

| Status | Code | Scenario |
|--------|------|----------|
| 400 | BAD_REQUEST | Invalid banner ID format |
| 401 | UNAUTHORIZED | Missing authentication token |
| 401 | UNAUTHORIZED | Invalid or expired token |
| 403 | FORBIDDEN | Admin role required |
| 404 | NOT_FOUND | Banner not found |
| 500 | INTERNAL_SERVER_ERROR | Failed to fetch banner |

---

## 3. Update Banner (Admin)

### Endpoint Details

**URL:** `PUT /api/v1/admin/banners/{id}`

**Content-Type:** `multipart/form-data`

**Authorization Required:** Yes (Admin role only)

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | UUID | **Yes** | Banner UUID |

### Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | Bearer token: `Bearer <access_token>` |
| `Accept-Language` | No | Response language (`en` or `ar`). Default: `en` |

### Form Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `city_id` | string | No | New City UUID |
| `image` | file | No | New banner image (replaces existing) |
| `image_url` | string | No | Image URL override (or empty to clear) |
| `action` | string | No | URL or deep link action |
| `heading` | string | No | Default heading text (send empty to clear) |
| `description` | string | No | Default description text (send empty to clear) |
| `translations` | string | No | JSON array of localized content patches |
| `overlay_color` | string | No | Overlay color (send empty to clear) |
| `display_order` | integer | No | Carousel order (send empty to clear) |
| `is_active` | boolean | No | Active status |

> **Note:** 
> - Sending an empty value (`""`) clears clearable optional fields (`heading`, `description`, `overlay_color`, `display_order`, `image_url`).
> - The `translations` field uses PATCH semantics: include only fields you want to update.

### Request Examples

#### Update heading and description
```bash
curl -X PUT "http://localhost:8080/api/v1/admin/banners/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -F "heading=Summer Sale Updated" \
  -F "description=Amazing deals for summer"
```

#### Update translations
```bash
curl -X PUT "http://localhost:8080/api/v1/admin/banners/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -F 'translations=[{"lang":"en","heading":"Summer Sale Updated","cta_action_text":"Order Now"},{"lang":"ar","heading":"تخفيضات الصيف","cta_action_text":"اطلب الآن"}]'
```

#### Clear optional fields
```bash
curl -X PUT "http://localhost:8080/api/v1/admin/banners/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -F "heading=" \
  -F "overlay_color=" \
  -F "display_order="
```

#### Deactivate banner
```bash
curl -X PUT "http://localhost:8080/api/v1/admin/banners/550e8400-e29b-41d4-a716-446655440000" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -F "is_active=false"
```

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Banner updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "city_id": "880e8400-e29b-41d4-a716-446655440003",
    "city_name": "Cairo",
    "image_url": "https://cdn.goorder.com/banners/550e8400-banner.jpg",
    "action": "app://stores/123",
    "heading": "Weekend Offers Updated",
    "description": "Amazing deals this weekend",
    "cta_action_text": "Shop now",
    "translations": [
      {
        "lang": "en",
        "heading": "Weekend Offers Updated",
        "description": "Amazing deals this weekend",
        "cta_action_text": "Shop now"
      },
      {
        "lang": "ar",
        "heading": "عروض محدثة",
        "description": "صفقات مذهلة هذا الأسبوع",
        "cta_action_text": "تسوق الآن"
      }
    ],
    "overlay_color": "#1A1A1A99",
    "display_order": 1,
    "is_active": true,
    "created_at": "2026-01-15T10:30:00Z",
    "updated_at": "2026-03-28T14:20:00Z",
    "deleted_at": null
  }
}
```

### Error Responses

| Status | Code | Scenario |
|--------|------|----------|
| 400 | BAD_REQUEST | Invalid banner ID format |
| 400 | BAD_REQUEST | Invalid translations JSON |
| 401 | UNAUTHORIZED | Missing authentication token |
| 401 | UNAUTHORIZED | Invalid or expired token |
| 403 | FORBIDDEN | Admin role required |
| 404 | NOT_FOUND | Banner or city not found |
| 500 | INTERNAL_SERVER_ERROR | Failed to update banner |

---

## Response Field Definitions

### BannerResponse Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (UUID) | Unique banner identifier |
| `city_id` | string (UUID) | City UUID |
| `city_name` | string\|null | City name in requested language |
| `image_url` | string\|null | Banner image URL |
| `action` | string\|null | Action URL or deep link |
| `heading` | string\|null | Resolved heading in requested language |
| `description` | string\|null | Resolved description in requested language |
| `cta_action_text` | string\|null | Resolved CTA text in requested language |
| `translations` | array | All translation entries (for admin editing) |
| `overlay_color` | string\|null | Overlay color hex |
| `display_order` | integer\|null | Carousel order (0 = first) |
| `is_active` | boolean | Active status |
| `created_at` | ISO 8601 datetime | Creation timestamp |
| `updated_at` | ISO 8601 datetime | Last update timestamp |
| `deleted_at` | ISO 8601 datetime\|null | Soft delete timestamp |

### BannerTranslationResponse

| Field | Type | Description |
|-------|------|-------------|
| `lang` | string | Language code (`en` or `ar`) |
| `heading` | string\|null | Localized heading |
| `description` | string\|null | Localized description |
| `cta_action_text` | string\|null | Localized CTA text |

---

## Implementation Examples

### TypeScript/React
```typescript
interface CreateBannerRequest {
  city_id: string;
  image?: File;
  action?: string;
  heading?: string;
  description?: string;
  cta_action_text?: string;
  translations?: Translation[];
  overlay_color?: string;
  display_order?: number;
  is_active?: boolean;
}

interface Translation {
  lang: 'en' | 'ar';
  heading?: string;
  description?: string;
  cta_action_text?: string;
}

// Create banner
async function createBanner(data: CreateBannerRequest): Promise<Banner> {
  const formData = new FormData();
  formData.append('city_id', data.city_id);
  if (data.image) formData.append('image', data.image);
  if (data.action) formData.append('action', data.action);
  if (data.heading) formData.append('heading', data.heading);
  if (data.description) formData.append('description', data.description);
  if (data.translations) {
    formData.append('translations', JSON.stringify(data.translations));
  }
  if (data.overlay_color) formData.append('overlay_color', data.overlay_color);
  if (data.display_order !== undefined) {
    formData.append('display_order', data.display_order.toString());
  }
  if (data.is_active !== undefined) {
    formData.append('is_active', data.is_active.toString());
  }

  const response = await axios.post('/api/v1/admin/banners', formData, {
    headers: {
      'Authorization': `Bearer ${token}`,
      'Accept-Language': lang
    }
  });
  return response.data.data;
}

// Get banner by ID
async function getBanner(id: string): Promise<Banner> {
  const response = await axios.get(`/api/v1/admin/banners/${id}`, {
    headers: {
      'Authorization': `Bearer ${token}`,
      'Accept-Language': lang
    }
  });
  return response.data.data;
}

// Update banner
async function updateBanner(id: string, data: Partial<CreateBannerRequest>): Promise<Banner> {
  const formData = new FormData();
  // Append only non-undefined values
  Object.entries(data).forEach(([key, value]) => {
    if (value !== undefined) {
      if (value instanceof File) {
        formData.append(key, value);
      } else if (typeof value === 'object') {
        formData.append(key, JSON.stringify(value));
      } else {
        formData.append(key, String(value));
      }
    }
  });

  const response = await axios.put(`/api/v1/admin/banners/${id}`, formData, {
    headers: {
      'Authorization': `Bearer ${token}`,
      'Accept-Language': lang
    }
  });
  return response.data.data;
}
```

### React Query Hook Example
```typescript
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';

function useBanner(id: string) {
  return useQuery({
    queryKey: ['banner', id],
    queryFn: () => getBanner(id)
  });
}

function useCreateBanner() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: createBanner,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['banners'] });
    }
  });
}

function useUpdateBanner() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<CreateBannerRequest> }) =>
      updateBanner(id, data),
    onSuccess: (_, { id }) => {
      queryClient.invalidateQueries({ queryKey: ['banners'] });
      queryClient.invalidateQueries({ queryKey: ['banner', id] });
    }
  });
}

// Usage in component
function BannerForm() {
  const createBanner = useCreateBanner();
  const [form, setForm] = useState<CreateBannerRequest>({
    city_id: '',
    is_active: true
  });

  const handleSubmit = async (e) => {
    e.preventDefault();
    await createBanner.mutateAsync(form);
  };

  return (
    <form onSubmit={handleSubmit}>
      {/* Form fields */}
    </form>
  );
}
```

---

## Related Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/admin/banners` | GET | List all banners (Admin) |
| `/api/v1/admin/banners/{id}` | DELETE | Delete banner (Admin - soft delete) |
| `/api/v1/cities/{city_id}/banners` | GET | List active banners for a city (Public) |

## API Base URL
- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting
These endpoints may have rate limiting enabled. Excessive requests will return `429 Too Many Requests`.