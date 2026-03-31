# Create Menu Item Endpoint

## Overview

The create menu item endpoint allows store owners to add new menu items to their store. The endpoint supports full menu item creation including translations, images, variants (required option groups), and options (optional option groups) in a single request. All operations are wrapped in a database transaction to ensure data consistency.

## Endpoint Details

**URL:** `POST /api/v1/stores/{store_id}/menu-items`

**Content-Type:** `application/json`

**Authentication:** Required - Bearer Token (JWT)

**Authorization:** Store owner only (must own the store)

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Accept-Language` | No | Preferred language for response (`en` or `ar`). Default: `en` |
| `Authorization` | Yes | Bearer token (JWT) with store owner privileges |

## Path Parameters

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `store_id` | string (UUID) | Yes | Store UUID | `550e8400-e29b-41d4-a716-446655440000` |

## Request Body

### Required Fields

| Field | Type | Validation | Example |
|-------|------|-------------|---------|
| `translations` | array | Required, non-empty array with at least one translation | See below |
| `price` | object | Required | See below |
| `price.base` | number | Required, >= 0 | `15.00` |

### Optional Fields

| Field | Type | Validation | Default | Example |
|-------|------|------------|---------|---------|
| `category_id` | string | UUID format | - | `550e8400-e29b-41d4-a716-446655440001` |
| `price.compare_at` | number | >= 0 | - | `18.00` |
| `is_available` | boolean | - | `true` | `true` |
| `is_active` | boolean | - | `true` | `true` |
| `sort_order` | integer | >= 0 | `0` | `1` |
| `images` | array | Array of image objects | - | See below |
| `variants` | array | Array of required option groups | - | See below |
| `options` | array | Array of optional option groups | - | See below |

### Translation Object

| Field | Type | Required | Validation | Example |
|-------|------|----------|------------|---------|
| `lang` | string | Yes | Must be `en` or `ar` | `en` |
| `name` | string | Yes | 1-200 characters | `Classic Burger` |
| `description` | string | No | Max 1000 characters | `A delicious classic burger` |

### Image Object

| Field | Type | Required | Validation | Example |
|-------|------|----------|------------|---------|
| `url` | string | Yes | Valid URL | `https://cdn.goorder.com/items/burger.jpg` |
| `is_primary` | boolean | - | - | `true` |

### Option Group Object (Variants/Options)

| Field | Type | Required | Validation | Example |
|-------|------|----------|------------|---------|
| `id` | string | No | UUID (for updating existing) | `550e8400-e29b-41d4-a716-446655440002` |
| `min_selections` | integer | Yes | >= 0 | `1` |
| `max_selections` | integer | No | >= min_selections | `1` |
| `sort_order` | integer | - | >= 0 | `1` |
| `translations` | array | Yes | Non-empty array | See below |
| `values` | array | Yes | Non-empty array | See below |

### Option Group Translation Object

| Field | Type | Required | Validation | Example |
|-------|------|----------|------------|---------|
| `lang` | string | Yes | Must be `en` or `ar` | `en` |
| `name` | string | Yes | 1-200 characters | `Size` |

### Option Value Object

| Field | Type | Required | Validation | Example |
|-------|------|----------|------------|---------|
| `id` | string | No | UUID (for updating existing) | `550e8400-e29b-41d4-a716-446655440003` |
| `price_adjustment` | number | Yes | - | `2.50` |
| `is_available` | boolean | - | - | `true` |
| `sort_order` | integer | - | >= 0 | `1` |
| `translations` | array | Yes | Non-empty array | See below |

### Option Value Translation Object

| Field | Type | Required | Validation | Example |
|-------|------|----------|------------|---------|
| `lang` | string | Yes | Must be `en` or `ar` | `en` |
| `name` | string | Yes | 1-200 characters | `Large` |

## Complete Request Example

### Simple Menu Item (Basic)

```json
{
  "category_id": "550e8400-e29b-41d4-a716-446655440001",
  "price": {
    "base": 15.00,
    "compare_at": 18.00
  },
  "is_available": true,
  "is_active": true,
  "sort_order": 1,
  "translations": [
    {
      "lang": "en",
      "name": "Classic Burger",
      "description": "A delicious classic burger with fresh ingredients"
    },
    {
      "lang": "ar",
      "name": "برغر كلاسيك",
      "description": "برغر كلاسيك لذيذ مع مكونات طازجة"
    }
  ],
  "images": [
    {
      "url": "https://cdn.goorder.com/items/classic-burger.jpg",
      "is_primary": true
    }
  ]
}
```

### Menu Item with Variants (Required Options)

```json
{
  "category_id": "550e8400-e29b-41d4-a716-446655440001",
  "price": {
    "base": 15.00
  },
  "is_available": true,
  "translations": [
    {
      "lang": "en",
      "name": "Burger Combo",
      "description": "Choose your size and drink"
    },
    {
      "lang": "ar",
      "name": "وجبة برغر",
      "description": "اختر حجمك ومشروبك"
    }
  ],
  "images": [
    {
      "url": "https://cdn.goorder.com/items/burger-combo.jpg",
      "is_primary": true
    }
  ],
  "variants": [
    {
      "min_selections": 1,
      "max_selections": 1,
      "sort_order": 1,
      "translations": [
        { "lang": "en", "name": "Size" },
        { "lang": "ar", "name": "الحجم" }
      ],
      "values": [
        {
          "price_adjustment": 0,
          "is_available": true,
          "sort_order": 1,
          "translations": [
            { "lang": "en", "name": "Regular" },
            { "lang": "ar", "name": "عادي" }
          ]
        },
        {
          "price_adjustment": 3.00,
          "is_available": true,
          "sort_order": 2,
          "translations": [
            { "lang": "en", "name": "Large" },
            { "lang": "ar", "name": "كبير" }
          ]
        }
      ]
    },
    {
      "min_selections": 1,
      "max_selections": 1,
      "sort_order": 2,
      "translations": [
        { "lang": "en", "name": "Drink" },
        { "lang": "ar", "name": "مشروب" }
      ],
      "values": [
        {
          "price_adjustment": 0,
          "is_available": true,
          "sort_order": 1,
          "translations": [
            { "lang": "en", "name": "Coke" },
            { "lang": "ar", "name": "كوكا" }
          ]
        },
        {
          "price_adjustment": 0,
          "is_available": true,
          "sort_order": 2,
          "translations": [
            { "lang": "en", "name": "Fanta" },
            { "lang": "ar", "name": "فانتا" }
          ]
        },
        {
          "price_adjustment": 1.50,
          "is_available": true,
          "sort_order": 3,
          "translations": [
            { "lang": "en", "name": "Fresh Juice" },
            { "lang": "ar", "name": "عصير طازج" }
          ]
        }
      ]
    }
  ]
}
```

### Menu Item with Options (Optional Add-ons)

```json
{
  "category_id": "550e8400-e29b-41d4-a716-446655440001",
  "price": {
    "base": 12.00
  },
  "is_available": true,
  "translations": [
    {
      "lang": "en",
      "name": "Pizza",
      "description": "Customize your pizza with extra toppings"
    },
    {
      "lang": "ar",
      "name": "بيتزا",
      "description": "خصص بيتزا مع الإضافات"
    }
  ],
  "options": [
    {
      "min_selections": 0,
      "max_selections": 5,
      "sort_order": 1,
      "translations": [
        { "lang": "en", "name": "Extra Toppings" },
        { "lang": "ar", "name": "إضافات إضافية" }
      ],
      "values": [
        {
          "price_adjustment": 1.50,
          "is_available": true,
          "sort_order": 1,
          "translations": [
            { "lang": "en", "name": "Extra Cheese" },
            { "lang": "ar", "name": "جبن إضافي" }
          ]
        },
        {
          "price_adjustment": 2.00,
          "is_available": true,
          "sort_order": 2,
          "translations": [
            { "lang": "en", "name": "Mushrooms" },
            { "lang": "ar", "name": "فطر" }
          ]
        },
        {
          "price_adjustment": 2.50,
          "is_available": true,
          "sort_order": 3,
          "translations": [
            { "lang": "en", "name": "Pepperoni" },
            { "lang": "ar", "name": "بيبروني" }
          ]
        }
      ]
    }
  ]
}
```

## Response

### Success Response (201 Created)

```json
{
  "success": true,
  "message": "Menu item created successfully",
  "data": {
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
    "variants": [],
    "options": [],
    "created_at": "2026-03-31T10:00:00Z",
    "updated_at": "2026-03-31T10:00:00Z"
  }
}
```

### Response with Variants/Options

```json
{
  "success": true,
  "message": "Menu item created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440010",
    "store_id": "550e8400-e29b-41d4-a716-446655440000",
    "category_id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "Burger Combo",
    "description": "Choose your size and drink",
    "price": {
      "base": 15.00,
      "compare_at": null
    },
    "is_available": true,
    "is_active": true,
    "sort_order": 1,
    "images": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440011",
        "url": "https://cdn.goorder.com/items/burger-combo.jpg",
        "is_primary": true,
        "sort_order": 0
      }
    ],
    "variants": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440012",
        "name": "Size",
        "is_required": true,
        "min_selections": 1,
        "max_selections": 1,
        "sort_order": 1,
        "values": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440013",
            "name": "Regular",
            "price_adjustment": 0,
            "is_available": true,
            "sort_order": 1
          },
          {
            "id": "550e8400-e29b-41d4-a716-446655440014",
            "name": "Large",
            "price_adjustment": 3.00,
            "is_available": true,
            "sort_order": 2
          }
        ]
      },
      {
        "id": "550e8400-e29b-41d4-a716-446655440015",
        "name": "Drink",
        "is_required": true,
        "min_selections": 1,
        "max_selections": 1,
        "sort_order": 2,
        "values": [
          {
            "id": "550e8400-e29b-41d4-a716-446655440016",
            "name": "Coke",
            "price_adjustment": 0,
            "is_available": true,
            "sort_order": 1
          }
        ]
      }
    ],
    "options": [],
    "created_at": "2026-03-31T10:00:00Z",
    "updated_at": "2026-03-31T10:00:00Z"
  }
}
```

### MenuItemResponse Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Unique menu item identifier |
| `store_id` | UUID (string) | Store identifier |
| `category_id` | string \| null | Category UUID |
| `name` | string | Item name (in requested language, fallback to English) |
| `description` | string \| null | Item description |
| `price.base` | number | Base price |
| `price.compare_at` | number \| null | Compare-at price (for discounts) |
| `is_available` | boolean | Whether item is available for ordering |
| `is_active` | boolean | Whether item is active |
| `sort_order` | integer | Display order |
| `images` | ImageResponse[] | Array of images |
| `variants` | OptionGroupResponse[] | Required option groups |
| `options` | OptionGroupResponse[] | Optional add-ons |
| `created_at` | ISO 8601 datetime | Creation timestamp |
| `updated_at` | ISO 8601 datetime | Last update timestamp |

### OptionGroupResponse Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Option group identifier |
| `name` | string | Group name |
| `is_required` | boolean | Whether selection is required |
| `min_selections` | integer | Minimum selections |
| `max_selections` | integer \| null | Maximum selections |
| `sort_order` | integer | Display order |
| `values` | OptionValueResponse[] | Available options |

### OptionValueResponse Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Option value identifier |
| `name` | string | Option name |
| `price_adjustment` | number | Price adjustment |
| `is_available` | boolean | Whether option is available |
| `sort_order` | integer | Display order |

## Error Responses

### 400 Bad Request - Invalid Input

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid request body"
  }
}
```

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

### 401 Unauthorized - Missing or Invalid Token

```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid or expired token"
  }
}
```

### 403 Forbidden - Not Store Owner

```json
{
  "success": false,
  "error": {
    "code": "FORBIDDEN",
    "message": "You do not have permission to manage this store"
  }
}
```

### 404 Not Found - Store Not Found

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "Store not found"
  }
}
```

### 404 Not Found - Category Not Found

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "Category not found"
  }
}
```

### 422 Unprocessable Entity - Validation Error

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": [
      {
        "field": "translations",
        "message": "translations is required"
      },
      {
        "field": "price.base",
        "message": "price.base is required"
      }
    ]
  }
}
```

### 422 Unprocessable Entity - Missing Translation

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Missing required translation for language: en"
  }
}
```

## Important Notes for Frontend Implementation

1. **Content-Type**: Use `application/json` for this endpoint.

2. **Authentication**: The endpoint requires a valid JWT access token with store owner privileges. The user must own the store specified in the URL.

3. **Translations**: 
   - At least one translation is required
   - English translation (`lang: "en"`) should always be included
   - Both "en" and "ar" translations are recommended for full multilingual support

4. **Image Upload**: 
   - Images must be pre-uploaded via `POST /api/v1/menu-items/upload-image`
   - Only provide the returned URL in the `url` field

5. **Variants vs Options**:
   - **Variants**: Required option groups (e.g., Size, Drink in a combo). Customers must select one.
   - **Options**: Optional add-ons (e.g., Extra cheese, Extra toppings). Customers can select zero or more.

6. **Price Calculations**:
   - Final price = base price + sum of all selected option price adjustments
   - Use `compare_at` for displaying original price vs. discounted price

7. **Language Fallback**: The `name` and `description` in the response are resolved based on the `Accept-Language` header. If the requested language is unavailable, it falls back to English.

8. **Transaction**: The entire operation (menu item + translations + images + variants + options) is wrapped in a database transaction. If any part fails, the entire operation is rolled back.

## Usage Examples

### TypeScript Interface

```typescript
interface TranslationInput {
  lang: 'en' | 'ar';
  name: string;
  description?: string;
}

interface PriceInput {
  base: number;
  compare_at?: number;
}

interface ImageInput {
  url: string;
  is_primary: boolean;
}

interface OptionValueTranslationInput {
  lang: 'en' | 'ar';
  name: string;
}

interface OptionValueInput {
  id?: string;
  price_adjustment: number;
  is_available: boolean;
  sort_order: number;
  translations: OptionValueTranslationInput[];
}

interface OptionGroupTranslationInput {
  lang: 'en' | 'ar';
  name: string;
}

interface OptionGroupInput {
  id?: string;
  min_selections: number;
  max_selections?: number;
  sort_order: number;
  translations: OptionGroupTranslationInput[];
  values: OptionValueInput[];
}

interface CreateMenuItemRequest {
  category_id?: string;
  price: PriceInput;
  is_available?: boolean;
  is_active?: boolean;
  sort_order?: number;
  translations: TranslationInput[];
  images?: ImageInput[];
  variants?: OptionGroupInput[];
  options?: OptionGroupInput[];
}

interface MenuItemResponse {
  id: string;
  store_id: string;
  category_id: string | null;
  name: string;
  description: string | null;
  price: { base: number; compare_at: number | null };
  is_available: boolean;
  is_active: boolean;
  sort_order: number;
  images: Array<{ id: string; url: string; is_primary: boolean; sort_order: number }>;
  variants: Array<{
    id: string;
    name: string;
    is_required: boolean;
    min_selections: number;
    max_selections: number | null;
    sort_order: number;
    values: Array<{ id: string; name: string; price_adjustment: number; is_available: boolean; sort_order: number }>;
  }>;
  options: Array<{
    id: string;
    name: string;
    is_required: boolean;
    min_selections: number;
    max_selections: number | null;
    sort_order: number;
    values: Array<{ id: string; name: string; price_adjustment: number; is_available: boolean; sort_order: number }>;
  }>;
  created_at: string;
  updated_at: string;
}
```

### Axios Example

```typescript
async function createMenuItem(
  storeId: string,
  data: CreateMenuItemRequest,
  accessToken: string
): Promise<MenuItemResponse> {
  const response = await axios.post(
    `/api/v1/stores/${storeId}/menu-items`,
    data,
    {
      headers: {
        'Authorization': `Bearer ${accessToken}`,
        'Accept-Language': 'en',
        'Content-Type': 'application/json',
      }
    }
  );

  return response.data.data;
}

// Example usage
const menuItem = await createMenuItem(
  '550e8400-e29b-41d4-a716-446655440000',
  {
    category_id: '550e8400-e29b-41d4-a716-446655440001',
    price: { base: 15.00, compare_at: 18.00 },
    is_available: true,
    is_active: true,
    sort_order: 1,
    translations: [
      { lang: 'en', name: 'Classic Burger', description: 'A delicious classic burger' },
      { lang: 'ar', name: 'برغر كلاسيك', description: 'برغر كلاسيك لذيذ' }
    ],
    images: [
      { url: 'https://cdn.goorder.com/items/burger.jpg', is_primary: true }
    ]
  },
  'your-jwt-token'
);
```

### React Hook Example

```typescript
function useCreateMenuItem() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const createMenuItem = async (storeId: string, data: CreateMenuItemRequest) => {
    setLoading(true);
    setError(null);
    try {
      const result = await createMenuItemApi(storeId, data);
      return result;
    } catch (err: any) {
      const message = err.response?.data?.error?.message || 'Failed to create menu item';
      setError(message);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  return { createMenuItem, loading, error };
}

// Usage in component
const { createMenuItem, loading, error } = useCreateMenuItem();

const handleCreate = async () => {
  try {
    const item = await createMenuItem(storeId, menuItemData);
    console.log('Created:', item);
  } catch (err) {
    console.error('Error:', error);
  }
};
```

### Creating Menu Item with Variants

```typescript
async function createPizzaMenuItem(storeId: string, accessToken: string) {
  const response = await axios.post(
    `/api/v1/stores/${storeId}/menu-items`,
    {
      category_id: '550e8400-e29b-41d4-a716-446655440001',
      price: { base: 12.00 },
      is_available: true,
      translations: [
        { lang: 'en', name: 'Custom Pizza', description: 'Build your own pizza' },
        { lang: 'ar', name: 'بيتزا مخصصة', description: 'اصنع بيتزا الخاصة بك' }
      ],
      images: [
        { url: 'https://cdn.goorder.com/items/pizza.jpg', is_primary: true }
      ],
      variants: [
        {
          min_selections: 1,
          max_selections: 1,
          sort_order: 1,
          translations: [
            { lang: 'en', name: 'Size' },
            { lang: 'ar', name: 'الحجم' }
          ],
          values: [
            {
              price_adjustment: 0,
              is_available: true,
              sort_order: 1,
              translations: [
                { lang: 'en', name: 'Medium (12")' },
                { lang: 'ar', name: 'متوسط (12 بوصة)' }
              ]
            },
            {
              price_adjustment: 4.00,
              is_available: true,
              sort_order: 2,
              translations: [
                { lang: 'en', name: 'Large (14")' },
                { lang: 'ar', name: 'كبير (14 بوصة)' }
              ]
            },
            {
              price_adjustment: 8.00,
              is_available: true,
              sort_order: 3,
              translations: [
                { lang: 'en', name: 'Family (16")' },
                { lang: 'ar', name: 'عائلي (16 بوصة)' }
              ]
            }
          ]
        }
      ],
      options: [
        {
          min_selections: 0,
          max_selections: 8,
          sort_order: 1,
          translations: [
            { lang: 'en', name: 'Extra Toppings' },
            { lang: 'ar', name: 'إضافات إضافية' }
          ],
          values: [
            {
              price_adjustment: 1.50,
              is_available: true,
              sort_order: 1,
              translations: [
                { lang: 'en', name: 'Extra Cheese' },
                { lang: 'ar', name: 'جبن إضافي' }
              ]
            },
            {
              price_adjustment: 2.00,
              is_available: true,
              sort_order: 2,
              translations: [
                { lang: 'en', name: 'Mushrooms' },
                { lang: 'ar', name: 'فطر' }
              ]
            },
            {
              price_adjustment: 2.00,
              is_available: true,
              sort_order: 3,
              translations: [
                { lang: 'en', name: 'Pepperoni' },
                { lang: 'ar', name: 'بيبروني' }
              ]
            },
            {
              price_adjustment: 2.50,
              is_available: true,
              sort_order: 4,
              translations: [
                { lang: 'en', name: 'Chicken' },
                { lang: 'ar', name: 'دجاج' }
              ]
            }
          ]
        }
      ]
    },
    {
      headers: {
        'Authorization': `Bearer ${accessToken}`,
        'Accept-Language': 'en'
      }
    }
  );

  return response.data.data;
}
```

## API Base URL

- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting

The `/api/v1/stores/{store_id}/menu-items` endpoint has rate limiting enabled. Excessive requests will return `429 Too Many Requests`.

## Image Upload Endpoint

Before creating a menu item, upload images using:

**URL:** `POST /api/v1/menu-items/upload-image`

**Content-Type:** `multipart/form-data`

**Request:**
```javascript
const formData = new FormData();
formData.append('image', imageFile);

const response = await axios.post('/api/v1/menu-items/upload-image', formData, {
  headers: { 'Authorization': `Bearer ${token}` }
});

// Returns: { "url": "https://cdn.goorder.com/items/filename.jpg" }
```

Use the returned URL in the `images` array when creating the menu item.
