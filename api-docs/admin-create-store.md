# Create a Store with Owner Assignment (Admin) Endpoint

## Overview
The create store endpoint allows an administrator to create a new store and assign an existing user as its owner. This is an admin-only endpoint that handles store creation with owner assignment, including automatic role upgrade if the assigned user has the `Customer` role (upgraded to `StoreOwner`). The endpoint accepts multipart form data including optional image uploads for store branding (logo and cover).

**Key Features:**
- Admin-only store creation with owner assignment
- Automatic role upgrade from `Customer` to `StoreOwner` if needed
- Multi-language support for store name and description (English and Arabic)
- Optional image uploads for logo and cover (JPEG/PNG/WebP, max 5 MB each)
- Comprehensive validation for all fields
- Rejection of incompatible user roles (`Driver` or `Admin` cannot be store owners)

## Endpoint Details

**URL:** `POST /api/v1/admin/stores`

**Content-Type:** `multipart/form-data`

**Authorization Required:** Yes (Admin role only)

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | Bearer token: `Bearer <access_token>` |
| `Content-Type` | **Yes** | `multipart/form-data` |
| `Accept-Language` | No | Preferred language for response messages (`en` or `ar`). Default: `en` |

## Form Fields

### Required Fields

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `owner_id` | UUID (string) | Valid UUID format | UUID of the user to assign as store owner |
| `category_id` | UUID (string) | Valid UUID format | UUID of the store category |
| `city_id` | UUID (string) | Valid UUID format | UUID of the city where the store is located |
| `translations` | JSON string | Valid JSON array, min 1 item | Array of translation objects with `lang`, `name`, and `description` |
| `phone` | string | E.164 format (e.g., `+201001234567`) | Store contact phone number |
| `address` | string | Min 5, max 500 characters | Physical street address of the store |
| `country` | string | Min 2, max 100 characters | Country name |

### Optional Fields

| Field | Type | Validation | Default | Description |
|-------|------|------------|---------|-------------|
| `email` | string | Valid email format | `null` | Store contact email |
| `state` | string | Min 2, max 100 characters | `null` | State / governorate |
| `postal_code` | string | Min 2, max 20 characters | `null` | Postal code |
| `latitude` | number | Min -90, max 90 | `null` | Latitude coordinate |
| `longitude` | number | Min -180, max 180 | `null` | Longitude coordinate |
| `delivery_fee` | number | Min 0, max 1000 | `0` | Delivery fee in local currency |
| `minimum_order` | number | Min 0, max 10000 | `0` | Minimum order amount required |
| `estimated_delivery_time_minutes` | integer | Min 10, max 180 | `30` | Estimated delivery time in minutes |
| `status` | string | One of: `Pending`, `Approved` | `Pending` | Initial store status |
| `store_ui_type` | string | One of: `normal`, `quick` | `normal` | Store UI type |
| `operating_hours` | JSON string | Valid JSON object | `null` | Operating hours by day of week |
| `logo` | file | JPEG/PNG/WebP, max 5 MB | `null` | Store logo image |
| `cover` | file | JPEG/PNG/WebP, max 5 MB | `null` | Store cover image |

## Translations Format

The `translations` field must be a JSON array string containing translation objects. Each object must have:

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `lang` | string | One of: `en`, `ar` | Language code |
| `name` | string | Min 2, max 100 characters | Store name in the specified language |
| `description` | string | Min 10, max 5000 characters | Store description in the specified language |

**Example:**
```json
[
  {
    "lang": "en",
    "name": "Cairo Grill",
    "description": "Authentic Egyptian grilled meats and sides delivered fast."
  },
  {
    "lang": "ar",
    "name": "القاهرة جريل",
    "description": "لحوم مشوية مصرية أصيلة وأطباق جانبية تُ delivered بسرعة."
  }
]
```

**Note:** At least one translation is required. It is recommended to provide both English and Arabic translations for better user experience.

## Operating Hours Format

The `operating_hours` field (optional) should be a JSON object with days of the week as keys. Each day can have `open` and `close` times in 24-hour format (`HH:MM`).

**Example:**
```json
{
  "monday": { "open": "09:00", "close": "22:00" },
  "tuesday": { "open": "09:00", "close": "22:00" },
  "wednesday": { "open": "09:00", "close": "22:00" },
  "thursday": { "open": "09:00", "close": "22:00" },
  "friday": { "open": "14:00", "close": "23:00" },
  "saturday": { "open": "09:00", "close": "23:00" },
  "sunday": { "open": "09:00", "close": "22:00" }
}
```

## Image Upload Specifications

| Image | Format | Max Size | Recommended Dimensions | Description |
|-------|--------|----------|------------------------|-------------|
| `logo` | JPEG, PNG, WebP | 5 MB | 500x500 px (square) | Store logo, displayed in search results and store header |
| `cover` | JPEG, PNG, WebP | 5 MB | 1920x600 px (wide) | Store cover image, displayed at the top of the store page |

**Notes:**
- Images are uploaded to AWS S3 (or configured storage provider)
- Image URLs are automatically generated and stored in the database
- Images are optimized and resized on upload
- Invalid image formats or oversized files will be rejected

## Request Examples

### cURL Example (Complete)

```bash
curl -X POST "http://localhost:8080/api/v1/admin/stores" \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN" \
  -H "Accept-Language: en" \
  -F "owner_id=00000000-0000-0000-0000-000000000001" \
  -F "category_id=b3e1c2d4-1234-5678-abcd-ef0123456789" \
  -F "city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab" \
  -F 'translations=[{"lang":"en","name":"Cairo Grill","description":"Authentic Egyptian grilled meats and sides delivered fast."},{"lang":"ar","name":"القاهرة جريل","description":"لحوم مشوية مصرية أصيلة وأطباق جانبية تُسلم بسرعة."}]' \
  -F "phone=+201001234567" \
  -F "email=contact@cairogrill.com" \
  -F "address=12 Tahrir Square, Downtown" \
  -F "state=Cairo Governorate" \
  -F "country=Egypt" \
  -F "postal_code=11511" \
  -F "latitude=30.0444" \
  -F "longitude=31.2357" \
  -F "delivery_fee=15.00" \
  -F "minimum_order=50.00" \
  -F "estimated_delivery_time_minutes=30" \
  -F "status=Pending" \
  -F "store_ui_type=normal" \
  -F 'operating_hours={"monday":{"open":"09:00","close":"22:00"},"tuesday":{"open":"09:00","close":"22:00"},"wednesday":{"open":"09:00","close":"22:00"},"thursday":{"open":"09:00","close":"22:00"},"friday":{"open":"14:00","close":"23:00"},"saturday":{"open":"09:00","close":"23:00"},"sunday":{"open":"09:00","close":"22:00"}}' \
  -F "logo=@/path/to/logo.jpg" \
  -F "cover=@/path/to/cover.jpg"
```

### cURL Example (Minimal Required Fields)

```bash
curl -X POST "http://localhost:8080/api/v1/admin/stores" \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN" \
  -H "Accept-Language: en" \
  -F "owner_id=00000000-0000-0000-0000-000000000001" \
  -F "category_id=b3e1c2d4-1234-5678-abcd-ef0123456789" \
  -F "city_id=a1b2c3d4-5678-90ab-cdef-1234567890ab" \
  -F 'translations=[{"lang":"en","name":"My Store","description":"This is my store description with at least 10 characters."}]' \
  -F "phone=+201001234567" \
  -F "address=5 Nile Corniche, Garden City" \
  -F "country=Egypt"
```

### JavaScript/TypeScript (Axios with FormData)

```typescript
import axios from 'axios';

interface TranslationInput {
  lang: 'en' | 'ar';
  name: string;
  description: string;
}

interface CreateStoreRequest {
  owner_id: string;
  category_id: string;
  city_id: string;
  translations: TranslationInput[];
  phone: string;
  email?: string;
  address: string;
  state?: string;
  country: string;
  postal_code?: string;
  latitude?: number;
  longitude?: number;
  delivery_fee?: number;
  minimum_order?: number;
  estimated_delivery_time_minutes?: number;
  status?: 'Pending' | 'Approved';
  store_ui_type?: 'normal' | 'quick';
  operating_hours?: Record<string, { open: string; close: string }>;
  logo?: File;
  cover?: File;
}

async function createStore(data: CreateStoreRequest, accessToken: string) {
  const formData = new FormData();
  
  formData.append('owner_id', data.owner_id);
  formData.append('category_id', data.category_id);
  formData.append('city_id', data.city_id);
  formData.append('translations', JSON.stringify(data.translations));
  formData.append('phone', data.phone);
  if (data.email) formData.append('email', data.email);
  formData.append('address', data.address);
  if (data.state) formData.append('state', data.state);
  formData.append('country', data.country);
  if (data.postal_code) formData.append('postal_code', data.postal_code);
  if (data.latitude) formData.append('latitude', data.latitude.toString());
  if (data.longitude) formData.append('longitude', data.longitude.toString());
  if (data.delivery_fee) formData.append('delivery_fee', data.delivery_fee.toString());
  if (data.minimum_order) formData.append('minimum_order', data.minimum_order.toString());
  if (data.estimated_delivery_time_minutes) {
    formData.append('estimated_delivery_time_minutes', data.estimated_delivery_time_minutes.toString());
  }
  if (data.status) formData.append('status', data.status);
  if (data.store_ui_type) formData.append('store_ui_type', data.store_ui_type);
  if (data.operating_hours) {
    formData.append('operating_hours', JSON.stringify(data.operating_hours));
  }
  if (data.logo) formData.append('logo', data.logo);
  if (data.cover) formData.append('cover', data.cover);

  const response = await axios.post('/api/v1/admin/stores', formData, {
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'Accept-Language': 'en',
      'Content-Type': 'multipart/form-data'
    }
  });

  return response.data;
}

// Usage example
const createStoreData = async () => {
  try {
    const result = await createStore({
      owner_id: '00000000-0000-0000-0000-000000000001',
      category_id: 'b3e1c2d4-1234-5678-abcd-ef0123456789',
      city_id: 'a1b2c3d4-5678-90ab-cdef-1234567890ab',
      translations: [
        {
          lang: 'en',
          name: 'Cairo Grill',
          description: 'Authentic Egyptian grilled meats and sides delivered fast.'
        },
        {
          lang: 'ar',
          name: 'القاهرة جريل',
          description: 'لحوم مشوية مصرية أصيلة وأطباق جانبية تُسلم بسرعة.'
        }
      ],
      phone: '+201001234567',
      email: 'contact@cairogrill.com',
      address: '12 Tahrir Square, Downtown',
      state: 'Cairo Governorate',
      country: 'Egypt',
      postal_code: '11511',
      latitude: 30.0444,
      longitude: 31.2357,
      delivery_fee: 15.00,
      minimum_order: 50.00,
      estimated_delivery_time_minutes: 30,
      status: 'Pending',
      store_ui_type: 'normal',
      operating_hours: {
        monday: { open: '09:00', close: '22:00' },
        tuesday: { open: '09:00', close: '22:00' },
        wednesday: { open: '09:00', close: '22:00' },
        thursday: { open: '09:00', close: '22:00' },
        friday: { open: '14:00', close: '23:00' },
        saturday: { open: '09:00', close: '23:00' },
        sunday: { open: '09:00', close: '22:00' }
      }
      // logo and cover can be added as File objects from file input
    }, 'YOUR_ADMIN_ACCESS_TOKEN');

    console.log('Store created:', result);
  } catch (error) {
    console.error('Error creating store:', error.response?.data);
  }
};
```

### React Component Example

```typescript
import React, { useState } from 'react';
import axios from 'axios';

interface TranslationInput {
  lang: 'en' | 'ar';
  name: string;
  description: string;
}

function CreateStoreForm() {
  const [formData, setFormData] = useState({
    owner_id: '',
    category_id: '',
    city_id: '',
    phone: '',
    email: '',
    address: '',
    state: '',
    country: '',
    postal_code: '',
    latitude: '',
    longitude: '',
    delivery_fee: '15',
    minimum_order: '50',
    estimated_delivery_time_minutes: '30',
    status: 'Pending' as 'Pending' | 'Approved',
    store_ui_type: 'normal' as 'normal' | 'quick',
  });
  
  const [translations, setTranslations] = useState<TranslationInput[]>([
    { lang: 'en', name: '', description: '' },
    { lang: 'ar', name: '', description: '' }
  ]);
  
  const [logo, setLogo] = useState<File | null>(null);
  const [cover, setCover] = useState<File | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setSuccess(false);

    const form = new FormData();
    form.append('owner_id', formData.owner_id);
    form.append('category_id', formData.category_id);
    form.append('city_id', formData.city_id);
    form.append('translations', JSON.stringify(translations));
    form.append('phone', formData.phone);
    if (formData.email) form.append('email', formData.email);
    form.append('address', formData.address);
    if (formData.state) form.append('state', formData.state);
    form.append('country', formData.country);
    if (formData.postal_code) form.append('postal_code', formData.postal_code);
    if (formData.latitude) form.append('latitude', formData.latitude);
    if (formData.longitude) form.append('longitude', formData.longitude);
    form.append('delivery_fee', formData.delivery_fee);
    form.append('minimum_order', formData.minimum_order);
    form.append('estimated_delivery_time_minutes', formData.estimated_delivery_time_minutes);
    form.append('status', formData.status);
    form.append('store_ui_type', formData.store_ui_type);
    if (logo) form.append('logo', logo);
    if (cover) form.append('cover', cover);

    try {
      const response = await axios.post('/api/v1/admin/stores', form, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('accessToken')}`,
          'Accept-Language': 'en',
          'Content-Type': 'multipart/form-data'
        }
      });
      setSuccess(true);
      console.log('Store created:', response.data);
    } catch (err: any) {
      setError(err.response?.data?.error?.message || 'Failed to create store');
    } finally {
      setLoading(false);
    }
  };

  return (
    <form onSubmit={handleSubmit}>
      <h2>Create New Store</h2>
      
      {error && <div className="error">{error}</div>}
      {success && <div className="success">Store created successfully!</div>}

      {/* Owner Selection */}
      <div className="form-group">
        <label htmlFor="owner_id">Owner User ID *</label>
        <input
          type="text"
          id="owner_id"
          value={formData.owner_id}
          onChange={(e) => setFormData({ ...formData, owner_id: e.target.value })}
          placeholder="00000000-0000-0000-0000-000000000000"
          required
        />
      </div>

      {/* Category Selection */}
      <div className="form-group">
        <label htmlFor="category_id">Category ID *</label>
        <input
          type="text"
          id="category_id"
          value={formData.category_id}
          onChange={(e) => setFormData({ ...formData, category_id: e.target.value })}
          placeholder="b3e1c2d4-1234-5678-abcd-ef0123456789"
          required
        />
      </div>

      {/* City Selection */}
      <div className="form-group">
        <label htmlFor="city_id">City ID *</label>
        <input
          type="text"
          id="city_id"
          value={formData.city_id}
          onChange={(e) => setFormData({ ...formData, city_id: e.target.value })}
          placeholder="a1b2c3d4-5678-90ab-cdef-1234567890ab"
          required
        />
      </div>

      {/* Translations */}
      <div className="form-group">
        <label>Translations *</label>
        {translations.map((t, idx) => (
          <div key={idx} className="translation-group">
            <select
              value={t.lang}
              onChange={(e) => {
                const newTranslations = [...translations];
                newTranslations[idx].lang = e.target.value as 'en' | 'ar';
                setTranslations(newTranslations);
              }}
            >
              <option value="en">English</option>
              <option value="ar">Arabic</option>
            </select>
            <input
              type="text"
              placeholder="Store name"
              value={t.name}
              onChange={(e) => {
                const newTranslations = [...translations];
                newTranslations[idx].name = e.target.value;
                setTranslations(newTranslations);
              }}
              required
            />
            <textarea
              placeholder="Store description (min 10 characters)"
              value={t.description}
              onChange={(e) => {
                const newTranslations = [...translations];
                newTranslations[idx].description = e.target.value;
                setTranslations(newTranslations);
              }}
              required
            />
          </div>
        ))}
      </div>

      {/* Contact Information */}
      <div className="form-group">
        <label htmlFor="phone">Phone *</label>
        <input
          type="tel"
          id="phone"
          value={formData.phone}
          onChange={(e) => setFormData({ ...formData, phone: e.target.value })}
          placeholder="+201001234567"
          required
        />
      </div>

      <div className="form-group">
        <label htmlFor="email">Email</label>
        <input
          type="email"
          id="email"
          value={formData.email}
          onChange={(e) => setFormData({ ...formData, email: e.target.value })}
          placeholder="store@example.com"
        />
      </div>

      {/* Address */}
      <div className="form-group">
        <label htmlFor="address">Address *</label>
        <input
          type="text"
          id="address"
          value={formData.address}
          onChange={(e) => setFormData({ ...formData, address: e.target.value })}
          placeholder="12 Tahrir Square, Downtown"
          required
        />
      </div>

      <div className="form-group">
        <label htmlFor="country">Country *</label>
        <input
          type="text"
          id="country"
          value={formData.country}
          onChange={(e) => setFormData({ ...formData, country: e.target.value })}
          placeholder="Egypt"
          required
        />
      </div>

      <div className="form-group">
        <label htmlFor="state">State / Governorate</label>
        <input
          type="text"
          id="state"
          value={formData.state}
          onChange={(e) => setFormData({ ...formData, state: e.target.value })}
          placeholder="Cairo Governorate"
        />
      </div>

      <div className="form-group">
        <label htmlFor="postal_code">Postal Code</label>
        <input
          type="text"
          id="postal_code"
          value={formData.postal_code}
          onChange={(e) => setFormData({ ...formData, postal_code: e.target.value })}
          placeholder="11511"
        />
      </div>

      {/* Location */}
      <div className="form-row">
        <div className="form-group">
          <label htmlFor="latitude">Latitude</label>
          <input
            type="number"
            id="latitude"
            value={formData.latitude}
            onChange={(e) => setFormData({ ...formData, latitude: e.target.value })}
            placeholder="30.0444"
            step="any"
          />
        </div>

        <div className="form-group">
          <label htmlFor="longitude">Longitude</label>
          <input
            type="number"
            id="longitude"
            value={formData.longitude}
            onChange={(e) => setFormData({ ...formData, longitude: e.target.value })}
            placeholder="31.2357"
            step="any"
          />
        </div>
      </div>

      {/* Delivery Settings */}
      <div className="form-row">
        <div className="form-group">
          <label htmlFor="delivery_fee">Delivery Fee</label>
          <input
            type="number"
            id="delivery_fee"
            value={formData.delivery_fee}
            onChange={(e) => setFormData({ ...formData, delivery_fee: e.target.value })}
            placeholder="15.00"
            step="0.01"
            min="0"
            max="1000"
          />
        </div>

        <div className="form-group">
          <label htmlFor="minimum_order">Minimum Order</label>
          <input
            type="number"
            id="minimum_order"
            value={formData.minimum_order}
            onChange={(e) => setFormData({ ...formData, minimum_order: e.target.value })}
            placeholder="50.00"
            step="0.01"
            min="0"
            max="10000"
          />
        </div>

        <div className="form-group">
          <label htmlFor="estimated_delivery_time_minutes">Est. Delivery Time (min)</label>
          <input
            type="number"
            id="estimated_delivery_time_minutes"
            value={formData.estimated_delivery_time_minutes}
            onChange={(e) => setFormData({ ...formData, estimated_delivery_time_minutes: e.target.value })}
            placeholder="30"
            min="10"
            max="180"
          />
        </div>
      </div>

      {/* Store Settings */}
      <div className="form-row">
        <div className="form-group">
          <label htmlFor="status">Initial Status</label>
          <select
            id="status"
            value={formData.status}
            onChange={(e) => setFormData({ ...formData, status: e.target.value as 'Pending' | 'Approved' })}
          >
            <option value="Pending">Pending</option>
            <option value="Approved">Approved</option>
          </select>
        </div>

        <div className="form-group">
          <label htmlFor="store_ui_type">Store UI Type</label>
          <select
            id="store_ui_type"
            value={formData.store_ui_type}
            onChange={(e) => setFormData({ ...formData, store_ui_type: e.target.value as 'normal' | 'quick' })}
          >
            <option value="normal">Normal</option>
            <option value="quick">Quick</option>
          </select>
        </div>
      </div>

      {/* Image Uploads */}
      <div className="form-group">
        <label htmlFor="logo">Store Logo</label>
        <input
          type="file"
          id="logo"
          accept="image/jpeg,image/png,image/webp"
          onChange={(e) => setLogo(e.target.files?.[0] || null)}
        />
        <small>JPEG, PNG, or WebP (max 5 MB)</small>
      </div>

      <div className="form-group">
        <label htmlFor="cover">Store Cover</label>
        <input
          type="file"
          id="cover"
          accept="image/jpeg,image/png,image/webp"
          onChange={(e) => setCover(e.target.files?.[0] || null)}
        />
        <small>JPEG, PNG, or WebP (max 5 MB)</small>
      </div>

      <button type="submit" disabled={loading}>
        {loading ? 'Creating Store...' : 'Create Store'}
      </button>
    </form>
  );
}

export default CreateStoreForm;
```

## Response

### Success Response (201 Created)

When a store is successfully created, the endpoint returns a `201 Created` status with the store details and optional role upgrade metadata.

```json
{
  "success": true,
  "message": "Store created successfully",
  "data": {
    "data": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "owner_id": "660e8400-e29b-41d4-a716-446655440001",
      "category_id": "770e8400-e29b-41d4-a716-446655440002",
      "category_name": "Italian Cuisine",
      "status": "pending",
      "store_ui_type": "normal",
      "is_open": false,
      "name": "Cairo Grill",
      "description": "Authentic Egyptian grilled meats and sides delivered fast.",
      "phone": "+201001234567",
      "email": "contact@cairogrill.com",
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
        "total_orders": 0,
        "is_featured": false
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
      "created_at": "2026-03-30T10:30:00Z",
      "updated_at": "2026-03-30T10:30:00Z"
    },
    "meta": {
      "role_upgraded": true,
      "previous_role": "customer",
      "new_role": "store_owner"
    }
  }
}
```

### Response Fields

**AdminStoreResponse:**
| Field | Type | Description |
|-------|------|-------------|
| `data` | StoreResponse | The created store object |
| `meta` | RoleUpgradeMeta\|null | Role upgrade information (only if owner role was upgraded) |

**StoreResponse:**
| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Unique store identifier |
| `owner_id` | UUID (string) | Store owner's user ID |
| `category_id` | UUID (string) | Category UUID |
| `category_name` | string | Category name (from translation in requested language) |
| `status` | string | Store status: `pending`, `approved`, `rejected`, or `suspended` |
| `store_ui_type` | string | UI type: `normal` or `quick` |
| `is_open` | boolean | Whether store is currently open (always `false` on creation) |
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

**RoleUpgradeMeta:**
| Field | Type | Description |
|-------|------|-------------|
| `role_upgraded` | boolean | Whether the owner's role was upgraded |
| `previous_role` | string | Previous role (e.g., `customer`) |
| `new_role` | string | New role (e.g., `store_owner`) |

**Note:** The `meta` field is only included when the owner's role was upgraded from `customer` to `store_owner`. If the user already had the `store_owner` role, `meta` will be `null` or omitted.

## Error Responses

### 400 Bad Request - Invalid Form Data

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid multipart form"
  }
}
```

### 400 Bad Request - Validation Error

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Validation failed",
    "details": [
      {
        "field": "owner_id",
        "message": "owner_id is a required field"
      },
      {
        "field": "phone",
        "message": "phone must be in E.164 format"
      }
    ]
  }
}
```

### 400 Bad Request - Invalid Translations Format

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid translations format - must be valid JSON"
  }
}
```

### 400 Bad Request - Missing Translations

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "At least one translation is required"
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

### 404 Not Found - User Not Found

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "User not found"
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

### 404 Not Found - City Not Found

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "City not found"
  }
}
```

### 409 Conflict - User Already Owns a Store

```json
{
  "success": false,
  "error": {
    "code": "CONFLICT",
    "message": "User already owns a store"
  }
}
```

### 422 Unprocessable Entity - Incompatible User Role

```json
{
  "success": false,
  "error": {
    "code": "UNPROCESSABLE_ENTITY",
    "message": "User has incompatible role for store ownership"
  }
}
```

**Note:** Users with `driver` or `admin` roles cannot be assigned as store owners. Only `customer` and `store_owner` roles are compatible.

### 500 Internal Server Error

```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Failed to create store"
  }
}
```

## Important Notes for Frontend Implementation

### 1. Admin-Only Endpoint
This endpoint requires admin role authorization. Ensure the user has proper authentication before attempting to create a store.

### 2. Owner Assignment Rules
- The assigned user must exist in the system
- Users with `customer` role will be automatically upgraded to `store_owner`
- Users who already have `store_owner` role can own additional stores (if business logic allows)
- Users with `driver` or `admin` roles **cannot** be assigned as store owners
- Each user can only own one store at a time (unless business rules change)

### 3. Translations Requirements
- At least one translation is required (English or Arabic)
- It is recommended to provide both English and Arabic translations
- Each translation must have a unique language code (`en` or `ar`)
- Store name must be 2-100 characters
- Store description must be 10-5000 characters

### 4. Image Upload Guidelines
- Images are optional but recommended for better store presentation
- Supported formats: JPEG, PNG, WebP
- Maximum file size: 5 MB per image
- Recommended dimensions:
  - Logo: 500x500 px (square aspect ratio)
  - Cover: 1920x600 px (wide aspect ratio)
- Images are automatically optimized and resized on upload
- Image URLs are returned in the response `branding` object

### 5. Phone Number Format
- Phone numbers must be in E.164 international format
- Example: `+201001234567` (Egypt), `+12025551234` (USA)
- Include the country code prefix (e.g., `+` followed by country code)

### 6. Initial Store Status
- `Pending`: Store requires admin approval before going live (recommended default)
- `Approved`: Store is immediately visible to customers
- Use `Pending` for user-submitted stores that require verification
- Use `Approved` for admin-created stores that are ready to go live

### 7. Store UI Type
- `normal`: Standard store layout with full menu browsing
- `quick`: Simplified, fast-ordering layout for quick commerce
- Choose based on the store's business model

### 8. Operating Hours
- Operating hours are informational only in the MVP
- The `is_open` status is calculated based on current time and operating hours
- Format: JSON object with day names as keys
- Each day can have `open` and `close` times in `HH:MM` 24-hour format
- Omit a day to indicate the store is closed that day

### 9. Geolocation
- Latitude and longitude are optional but recommended for delivery zone calculations
- Latitude range: -90 to 90
- Longitude range: -180 to 180
- Use a map picker or geocoding service to obtain accurate coordinates

### 10. Delivery Settings Validation
- `delivery_fee`: 0 to 1000 (local currency units)
- `minimum_order`: 0 to 10000 (local currency units)
- `estimated_delivery_time_minutes`: 10 to 180 minutes
- Set `delivery_fee` to 0 for free delivery
- Set `minimum_order` to 0 for no minimum order requirement

### 11. Error Handling
- Always validate form data client-side before submission
- Display validation errors next to the corresponding fields
- Handle 409 Conflict errors by prompting admin to select a different owner
- Handle 422 Unprocessable Entity errors by informing admin of role incompatibility

### 12. Success Handling
- On success, display the created store details
- If `meta.role_upgraded` is `true`, inform the admin that the user's role was upgraded
- Redirect to the store management page or store list

### 13. File Upload Progress
- Consider implementing upload progress indicators for large image files
- Use axios `onUploadProgress` callback or XMLHttpRequest for progress tracking

### 14. Form Reset
- Clear the form after successful store creation
- Allow admin to create another store immediately

## Related Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/admin/stores` | GET | List all stores with filtering and pagination (Admin) |
| `/api/v1/admin/stores/{id}` | PUT | Update store operational data (Admin) |
| `/api/v1/admin/stores/{id}/status` | PATCH | Update store status (approve / reject / suspend) (Admin) |
| `/api/v1/admin/stores/{id}/featured` | PATCH | Toggle store featured status (Admin) |
| `/api/v1/stores/{id}` | PUT | Store owner updates their own store |
| `/api/v1/categories` | GET | List available store categories |
| `/api/v1/cities` | GET | List available cities |
| `/api/v1/users` | GET | List users (for owner selection) |

## API Base URL
- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting
This endpoint may have rate limiting enabled to prevent abuse. Excessive requests will return `429 Too Many Requests`.

## Security Considerations

1. **Authentication**: Always use HTTPS in production to protect bearer tokens
2. **Authorization**: Verify admin role before processing requests
3. **Input Validation**: All inputs are validated server-side; client-side validation is for UX only
4. **File Upload Security**: Images are validated for type and size; malicious files are rejected
5. **UUID Validation**: All UUIDs are validated to prevent SQL injection
6. **Role Upgrade Audit**: Role upgrades are logged for audit purposes
