# Store Menu Endpoints

This document covers two related endpoints for retrieving menu data from a store:

1. **GET /api/v1/stores/{store_id}/menu** - Get store menu grouped by category sections (Uber Eats / Talabat style)
2. **GET /api/v1/stores/{store_id}/menu-items** - List menu items with pagination and filters

---

# Get Store Menu (Sectioned)

## Overview

Returns the complete menu for a store grouped into category sections, similar to popular food delivery apps like Uber Eats or Talabat. Only available and active items are returned. Items without a category appear in an "Other" section at the end.

## Endpoint Details

**URL:** `GET /api/v1/stores/{store_id}/menu`

**Content-Type:** `application/json`

**Authentication:** Not required (public endpoint)

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Accept-Language` | No | Preferred language for response (`en` or `ar`). Default: `en` |

## Path Parameters

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `store_id` | string (UUID) | Yes | Store UUID | `550e8400-e29b-41d4-a716-446655440000` |

## Request Example

```bash
curl -X GET "http://localhost:8080/api/v1/stores/550e8400-e29b-41d4-a716-446655440000/menu" \
  -H "Accept-Language: en"
```

## Response

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Menu items fetched successfully",
  "data": {
    "sections": [
      {
        "category_id": "550e8400-e29b-41d4-a716-446655440001",
        "category_name": "Burgers",
        "items": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440010",
            "store_id": "550e8400-e29b-41d4-a716-446655440000",
            "category_id": "550e8400-e29b-41d4-a716-446655440001",
            "name": "Classic Burger",
            "description": "A delicious classic burger with fresh ingredients",
            "price": {
              "base": 15.00,
              "compare_at": 18.00
            },
            "is_available": true,
            "is_active": true,
            "sort_order": 1,
            "images": [
              {
                "id": "550e8400-e29b-41d4-a716-446655440011",
                "url": "https://cdn.goorder.com/items/classic-burger.jpg",
                "is_primary": true,
                "sort_order": 0
              }
            ],
            "variants": [
              {
                "id": "550e8400-e29b-41d4-a716-446655440021",
                "name": "Size",
                "is_required": true,
                "min_selections": 1,
                "max_selections": 1,
                "sort_order": 1,
                "values": [
                  {
                    "id": "550e8400-e29b-41d4-a716-446655440022",
                    "name": "Large",
                    "price_adjustment": 2.50,
                    "is_available": true,
                    "sort_order": 1
                  }
                ]
              }
            ],
            "options": [],
            "created_at": "2026-03-31T10:00:00Z",
            "updated_at": "2026-03-31T10:00:00Z"
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440012",
            "store_id": "550e8400-e29b-41d4-a716-446655440000",
            "category_id": "550e8400-e29b-41d4-a716-446655440001",
            "name": "Cheese Burger",
            "description": "Juicy beef patty with melted cheese",
            "price": {
              "base": 17.00,
              "compare_at": null
            },
            "is_available": true,
            "is_active": true,
            "sort_order": 2,
            "primary_image": {
              "id": "550e8400-e29b-41d4-a716-446655440013",
              "url": "https://cdn.goorder.com/items/cheese-burger.jpg",
              "is_primary": true,
              "sort_order": 0
            },
            "created_at": "2026-03-31T10:00:00Z",
            "updated_at": "2026-03-31T10:00:00Z"
          }
        ]
      },
      {
        "category_id": "550e8400-e29b-41d4-a716-446655440002",
        "category_name": "Drinks",
        "items": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440020",
            "store_id": "550e8400-e29b-41d4-a716-446655440000",
            "category_id": "550e8400-e29b-41d4-a716-446655440002",
            "name": "Fresh Juice",
            "description": "Mixed fresh fruits",
            "price": {
              "base": 5.00,
              "compare_at": null
            },
            "is_available": true,
            "is_active": true,
            "sort_order": 1,
            "primary_image": {
              "id": "550e8400-e29b-41d4-a716-446655440021",
              "url": "https://cdn.goorder.com/items/juice.jpg",
              "is_primary": true,
              "sort_order": 0
            },
            "created_at": "2026-03-31T10:00:00Z",
            "updated_at": "2026-03-31T10:00:00Z"
          }
        ]
      },
      {
        "category_id": null,
        "category_name": "Other",
        "items": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440030",
            "store_id": "550e8400-e29b-41d4-a716-446655440000",
            "category_id": null,
            "name": "Fries",
            "description": "Crispy golden fries",
            "price": {
              "base": 4.00,
              "compare_at": null
            },
            "is_available": true,
            "is_active": true,
            "sort_order": 1,
            "primary_image": null,
            "created_at": "2026-03-31T10:00:00Z",
            "updated_at": "2026-03-31T10:00:00Z"
          }
        ]
      }
    ]
  }
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `sections` | MenuSection[] | Array of category sections |

### MenuSection Fields

| Field | Type | Description |
|-------|------|-------------|
| `category_id` | string \| null | Category UUID (null for "Other") |
| `category_name` | string | Category name or "Other" |
| `items` | MenuItemResponse[] | Array of full menu items in this category |

### MenuItemResponse Fields

See the menu item endpoint documentation for the full nested response shape. This endpoint returns the same item payload, including `images`, `variants`, and `options`.

### ImageResponse Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Image identifier |
| `url` | string | Image URL |
| `is_primary` | boolean | Whether this is the primary image |
| `sort_order` | integer | Display order |

## Error Responses

### 400 Bad Request - Invalid Store ID

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid store ID format"
  }
}
```

### 500 Internal Server Error

```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Failed to fetch store menu"
  }
}
```

## Usage Examples

### Fetch Store Menu (JavaScript)

```javascript
async function getStoreMenu(storeId, language = 'en') {
  const response = await fetch(
    `https://api.goorder.com/api/v1/stores/${storeId}/menu`,
    {
      headers: {
        'Accept-Language': language
      }
    }
  );

  const data = await response.json();
  
  if (data.success) {
    return data.data.sections;
  }
  
  throw new Error(data.error.message);
}

// Usage
const sections = await getStoreMenu('550e8400-e29b-41d4-a716-446655440000', 'en');

// Render menu
sections.forEach(section => {
  console.log(`\n=== ${section.category_name} ===`);
  section.items.forEach(item => {
    console.log(`${item.name} - $${item.price.base}`);
  });
});
```

### Fetch Store Menu (Axios)

```typescript
interface ImageResponse {
  id: string;
  url: string;
  is_primary: boolean;
  sort_order: number;
}

interface MenuItemListResponse {
  id: string;
  store_id: string;
  category_id: string | null;
  name: string;
  description: string | null;
  price: { base: number; compare_at: number | null };
  is_available: boolean;
  is_active: boolean;
  sort_order: number;
  primary_image: ImageResponse | null;
  created_at: string;
  updated_at: string;
}

interface MenuSection {
  category_id: string | null;
  category_name: string;
  items: MenuItemListResponse[];
}

interface StoreSectionedMenuResponse {
  sections: MenuSection[];
}

async function getStoreMenu(storeId: string): Promise<StoreSectionedMenuResponse> {
  const response = await axios.get(
    `/api/v1/stores/${storeId}/menu`,
    {
      headers: { 'Accept-Language': 'en' }
    }
  );

  return response.data.data;
}
```

### Render Menu in React

```typescript
function StoreMenu({ storeId }) {
  const [sections, setSections] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetch(`/api/v1/stores/${storeId}/menu`)
      .then(res => res.json())
      .then(data => {
        setSections(data.data.sections);
        setLoading(false);
      });
  }, [storeId]);

  if (loading) return <div>Loading menu...</div>;

  return (
    <div className="menu">
      {sections.map(section => (
        <div key={section.category_id || 'other'} className="menu-section">
          <h2>{section.category_name}</h2>
          <div className="menu-items">
            {section.items.map(item => (
              <MenuItemCard key={item.id} item={item} />
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}
```

### Display Discounted Price

```typescript
function formatPrice(item: MenuItemListResponse) {
  if (item.price.compare_at && item.price.compare_at > item.price.base) {
    return (
      <span className="price">
        <span className="original-price">${item.price.compare_at}</span>
        <span className="sale-price">${item.price.base}</span>
      </span>
    );
  }
  return <span className="price">${item.price.base}</span>;
}
```

---

# List Menu Items

## Overview

Returns a paginated list of menu items for a specific store. This endpoint provides more filtering options than the sectioned menu endpoint. Customers only see available and active items, while store owners and admins see all items.

## Endpoint Details

**URL:** `GET /api/v1/stores/{store_id}/menu-items`

**Content-Type:** `application/json`

**Authentication:** Optional (public endpoint for customers; required for store owners/admins to see all items)

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Accept-Language` | No | Preferred language for response (`en` or `ar`). Default: `en` |
| `Authorization` | No | Bearer token (JWT) - required to see unavailable/inactive items |

## Path Parameters

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `store_id` | string (UUID) | Yes | Store UUID | `550e8400-e29b-41d4-a716-446655440000` |

## Query Parameters

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `category_id` | string | No | - | Filter by category UUID |
| `is_available` | boolean | No | `true` | Filter by availability |
| `is_active` | boolean | No | `true` | Filter by active status |
| `page` | integer | No | `1` | Page number |
| `limit` | integer | No | `20` | Items per page (max: 100) |

## Request Examples

### Basic Request (Public)

```bash
curl -X GET "http://localhost:8080/api/v1/stores/550e8400-e29b-41d4-a716-446655440000/menu-items" \
  -H "Accept-Language: en"
```

### With Filters

```bash
curl -X GET "http://localhost:8080/api/v1/stores/550e8400-e29b-41d4-a716-446655440000/menu-items?category_id=550e8400-e29b-41d4-a716-446655440001&page=1&limit=10" \
  -H "Accept-Language: en"
```

### As Store Owner (Show All Items)

```bash
curl -X GET "http://localhost:8080/api/v1/stores/550e8400-e29b-41d4-a716-446655440000/menu-items?is_available=false&is_active=false" \
  -H "Accept-Language: en" \
  -H "Authorization: Bearer <jwt-token>"
```

## Response

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Menu items fetched successfully",
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440010",
      "store_id": "550e8400-e29b-41d4-a716-446655440000",
      "category_id": "550e8400-e29b-41d4-a716-446655440001",
      "name": "Classic Burger",
      "description": "A delicious classic burger with fresh ingredients",
      "price": {
        "base": 15.00,
        "compare_at": 18.00
      },
      "is_available": true,
      "is_active": true,
      "sort_order": 1,
      "primary_image": {
        "id": "550e8400-e29b-41d4-a716-446655440011",
        "url": "https://cdn.goorder.com/items/classic-burger.jpg",
        "is_primary": true,
        "sort_order": 0
      },
      "created_at": "2026-03-31T10:00:00Z",
      "updated_at": "2026-03-31T10:00:00Z"
    },
    {
      "id": "550e8400-e29b-41d4-a716-446655440012",
      "store_id": "550e8400-e29b-41d4-a716-446655440000",
      "category_id": "550e8400-e29b-41d4-a716-446655440001",
      "name": "Cheese Burger",
      "description": "Juicy beef patty with melted cheese",
      "price": {
        "base": 17.00,
        "compare_at": null
      },
      "is_available": true,
      "is_active": true,
      "sort_order": 2,
      "primary_image": {
        "id": "550e8400-e29b-41d4-a716-446655440013",
        "url": "https://cdn.goorder.com/items/cheese-burger.jpg",
        "is_primary": true,
        "sort_order": 0
      },
      "created_at": "2026-03-31T10:00:00Z",
      "updated_at": "2026-03-31T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 45,
    "total_pages": 3
  }
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `data` | MenuItemListResponse[] | Array of menu items |
| `meta` | Meta | Pagination information |

### Meta Fields

| Field | Type | Description |
|-------|------|-------------|
| `page` | integer | Current page number |
| `limit` | integer | Items per page |
| `total` | integer | Total number of items |
| `total_pages` | integer | Total number of pages |

### MenuItemListResponse Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Unique menu item identifier |
| `store_id` | UUID (string) | Store identifier |
| `category_id` | string \| null | Category UUID |
| `name` | string | Item name |
| `description` | string \| null | Item description |
| `price.base` | number | Base price |
| `price.compare_at` | number \| null | Compare-at price |
| `is_available` | boolean | Whether item is available |
| `is_active` | boolean | Whether item is active |
| `sort_order` | integer | Display order |
| `primary_image` | ImageResponse \| null | Primary image |
| `created_at` | ISO 8601 datetime | Creation timestamp |
| `updated_at` | ISO 8601 datetime | Last update timestamp |

## Error Responses

### 400 Bad Request - Invalid Store ID

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid store ID format"
  }
}
```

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

### 500 Internal Server Error

```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Failed to list menu items"
  }
}
```

## Usage Examples

### Fetch Menu Items with Pagination (JavaScript)

```javascript
async function getMenuItems(storeId, options = {}) {
  const params = new URLSearchParams();
  
  if (options.categoryId) params.append('category_id', options.categoryId);
  if (options.page) params.append('page', options.page);
  if (options.limit) params.append('limit', options.limit);
  
  // Note: is_available and is_active are set to true by default
  
  const response = await fetch(
    `https://api.goorder.com/api/v1/stores/${storeId}/menu-items?${params}`,
    {
      headers: { 'Accept-Language': 'en' }
    }
  );

  const data = await response.json();
  
  if (data.success) {
    return {
      items: data.data,
      meta: data.meta
    };
  }
  
  throw new Error(data.error.message);
}

// Usage
const { items, meta } = await getMenuItems(
  '550e8400-e29b-41d4-a716-446655440000',
  { page: 1, limit: 10 }
);

console.log(`Total items: ${meta.total}, Pages: ${meta.total_pages}`);
```

### Fetch All Menu Items (Paginated)

```javascript
async function getAllMenuItems(storeId) {
  const allItems = [];
  let page = 1;
  let hasMore = true;

  while (hasMore) {
    const { items, meta } = await getMenuItems(storeId, { page, limit: 100 });
    allItems.push(...items);
    
    if (page >= meta.total_pages) {
      hasMore = false;
    } else {
      page++;
    }
  }

  return allItems;
}
```

### Axios Example

```typescript
interface ListMenuItemsFilter {
  category_id?: string;
  is_available?: boolean;
  is_active?: boolean;
  page?: number;
  limit?: number;
}

interface MenuItemListResponse {
  id: string;
  store_id: string;
  category_id: string | null;
  name: string;
  description: string | null;
  price: { base: number; compare_at: number | null };
  is_available: boolean;
  is_active: boolean;
  sort_order: number;
  primary_image: { id: string; url: string; is_primary: boolean; sort_order: number } | null;
  created_at: string;
  updated_at: string;
}

interface Meta {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

interface ListMenuItemsResponse {
  data: MenuItemListResponse[];
  meta: Meta;
}

async function listMenuItems(
  storeId: string,
  filter: ListMenuItemsFilter = {},
  accessToken?: string
): Promise<ListMenuItemsResponse> {
  const response = await axios.get(
    `/api/v1/stores/${storeId}/menu-items`,
    {
      params: filter,
      headers: {
        'Accept-Language': 'en',
        ...(accessToken && { 'Authorization': `Bearer ${accessToken}` })
      }
    }
  );

  return response.data;
}

// Usage - Public (customers see only available/active)
const publicMenu = await listMenuItems(
  '550e8400-e29b-41d4-a716-446655440000',
  { category_id: '550e8400-e29b-41d4-a716-446655440001', page: 1, limit: 20 }
);

// Usage - As Store Owner (see all items)
const ownerMenu = await listMenuItems(
  '550e8400-e29b-41d4-a716-446655440000',
  { is_available: false, is_active: false, page: 1, limit: 50 },
  'your-jwt-token'
);
```

### React Hook with Pagination

```typescript
function useMenuItems(storeId: string) {
  const [items, setItems] = useState<MenuItemListResponse[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [meta, setMeta] = useState<Meta | null>(null);

  const fetchItems = async (filter: ListMenuItemsFilter = {}) => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await listMenuItems(storeId, filter);
      setItems(response.data);
      setMeta(response.meta);
    } catch (err: any) {
      setError(err.response?.data?.error?.message || 'Failed to fetch menu items');
    } finally {
      setLoading(false);
    }
  };

  const goToPage = (page: number) => fetchItems({ page });

  return { items, meta, loading, error, fetchItems, goToPage };
}

// Usage in component
function MenuItemsList({ storeId }) {
  const { items, meta, loading, error, goToPage } = useMenuItems(storeId);

  if (loading) return <Spinner />;
  if (error) return <ErrorMessage message={error} />;

  return (
    <div>
      <div className="items-grid">
        {items.map(item => (
          <MenuItemCard key={item.id} item={item} />
        ))}
      </div>
      
      {meta && (
        <Pagination
          currentPage={meta.page}
          totalPages={meta.total_pages}
          onPageChange={goToPage}
        />
      )}
    </div>
  );
}
```

### Filter by Category

```typescript
async function getMenuByCategory(storeId: string, categoryId: string) {
  const { items, meta } = await listMenuItems(storeId, {
    category_id: categoryId,
    page: 1,
    limit: 100
  });
  
  return items;
}

// Get all categories first, then fetch items for each
const categories = await listCategories();
for (const category of categories) {
  const items = await getMenuByCategory(storeId, category.id);
  console.log(`${category.name}: ${items.length} items`);
}
```

### Store Owner: View Unavailable Items

```typescript
async function getAllItemsIncludingUnavailable(storeId: string, accessToken: string) {
  const { items } = await listMenuItems(
    storeId,
    {
      is_available: false,
      is_active: false,
      page: 1,
      limit: 100
    },
    accessToken
  );
  
  return items;
}

// Separate available vs unavailable
const allItems = await getAllItemsIncludingUnavailable(storeId, token);
const unavailableItems = allItems.filter(item => !item.is_available);
const inactiveItems = allItems.filter(item => !item.is_active);

console.log(`${unavailableItems.length} unavailable items`);
console.log(`${inactiveItems.length} inactive items`);
```

## Important Notes

1. **Public Access**: Both endpoints are publicly accessible without authentication for customers.

2. **Default Filters**: For the list endpoint, customers automatically see only `is_available=true` and `is_active=true` items. Store owners/admins can see all items by providing a JWT token.

3. **Language Fallback**: Names and descriptions are resolved based on the `Accept-Language` header. If the requested language is unavailable, it falls back to English.

4. **Primary Image**: The sectioned menu (`GET /menu`) returns `primary_image` (thumbnail), while the list endpoint returns the same. This is the image marked as `is_primary: true`.

5. **Pagination**: The list endpoint supports pagination. Default is 20 items per page, maximum is 100.

6. **Categories**: Items without a category in the sectioned menu appear in an "Other" section at the end.

## API Base URL

- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting

Both endpoints have rate limiting enabled. Excessive requests will return `429 Too Many Requests`.
