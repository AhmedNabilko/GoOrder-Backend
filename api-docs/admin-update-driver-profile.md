# Admin Update Driver Profile Endpoint

## Overview

The admin update driver profile endpoint allows administrators to configure or update a driver's operational profile. This endpoint requires admin authentication and supports both profile data updates and optional document image uploads.

**Key Features:**
- Create or update driver operational profiles
- Upload identity verification documents (ID card, driving license)
- Validate driver role before profile creation
- Automatic S3 storage for document images

---

## Endpoint Details

**URL:** `PUT /api/v1/admin/drivers/{driverId}/profile`

**Method:** `PUT`

**Authentication:** Required (Admin role)

**Content-Type:** `multipart/form-data`

---

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | `Bearer <access_token>` - JWT access token with admin role |
| `Content-Type` | **Yes** | Must be `multipart/form-data` (automatically set by form submission) |
| `Accept-Language` | No | Preferred language for error messages (`en` or `ar`). Default: `en` |

---

## Path Parameters

| Parameter | Required | Description |
|-----------|----------|-------------|
| `driverId` | **Yes** | Driver's User ID in UUID format (e.g., `f47ac10b-58cc-4372-a567-0e02b2c3d479`) |

---

## Request Form Data

All form fields are sent as `multipart/form-data`. Profile fields are **REQUIRED**, image fields are **OPTIONAL**.

### Profile Fields (Required)

| Field | Type | Validation | Description | Example |
|-------|------|------------|-------------|---------|
| `assigned_city_id` | UUID (string) | Required, valid UUID | City UUID for driver assignment | `550e8400-e29b-41d4-a716-446655440000` |
| `max_concurrent_orders` | Integer | Required, ≥ 1 | Maximum simultaneous orders driver can handle | `5` |
| `platform_commission` | Number (float) | Required, 0-100 | Platform commission percentage | `15.5` |
| `vehicle_type` | String | Required, max 50 chars | Type of vehicle (e.g., motorcycle, car, van) | `motorcycle` |
| `license_plate` | String | Required, max 50 chars | Vehicle license plate number | `ABC-1234` |

### Image Fields (Optional)

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `id_image_front` | File | JPEG/PNG, max 5MB | Front side of national ID card |
| `id_image_back` | File | JPEG/PNG, max 5MB | Back side of national ID card |
| `driving_licence_image` | File | JPEG/PNG, max 5MB | Driving license document |

**Image Requirements:**
- **Format:** JPEG or PNG only
- **Maximum Size:** 5MB per image
- **Content-Type:** `image/jpeg` or `image/png`

---

## Request Example

### cURL Example

```bash
curl -X PUT "http://localhost:8080/api/v1/admin/drivers/f47ac10b-58cc-4372-a567-0e02b2c3d479/profile" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Accept-Language: en" \
  -F "assigned_city_id=550e8400-e29b-41d4-a716-446655440000" \
  -F "max_concurrent_orders=5" \
  -F "platform_commission=15.5" \
  -F "vehicle_type=motorcycle" \
  -F "license_plate=ABC-1234" \
  -F "id_image_front=@/path/to/id_front.jpg" \
  -F "id_image_back=@/path/to/id_back.png" \
  -F "driving_licence_image=@/path/to/license.jpg"
```

### Form Data Example (JavaScript FormData)

```javascript
const formData = new FormData();
formData.append('assigned_city_id', '550e8400-e29b-41d4-a716-446655440000');
formData.append('max_concurrent_orders', '5');
formData.append('platform_commission', '15.5');
formData.append('vehicle_type', 'motorcycle');
formData.append('license_plate', 'ABC-1234');
formData.append('id_image_front', idFrontFile); // File object
formData.append('id_image_back', idBackFile); // File object
formData.append('driving_licence_image', licenseFile); // File object

const response = await fetch('/api/v1/admin/drivers/f47ac10b-58cc-4372-a567-0e02b2c3d479/profile', {
  method: 'PUT',
  headers: {
    'Authorization': `Bearer ${accessToken}`,
    'Accept-Language': 'en'
    // Don't set Content-Type - browser sets it automatically with boundary
  },
  body: formData
});
```

---

## Response

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Driver profile configured successfully",
  "data": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "user_id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "assigned_city_id": "550e8400-e29b-41d4-a716-446655440000",
    "assigned_city_name": "Cairo",
    "max_concurrent_orders": 5,
    "availability_status": "offline",
    "platform_commission": 15.5,
    "vehicle_type": "motorcycle",
    "license_plate": "ABC-1234",
    "id_image_front": "https://s3.amazonaws.com/bucket/driver-documents/abc123.jpg",
    "id_image_back": "https://s3.amazonaws.com/bucket/driver-documents/def456.jpg",
    "driving_licence_image": "https://s3.amazonaws.com/bucket/driver-documents/ghi789.jpg"
  }
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Driver profile unique identifier |
| `user_id` | UUID (string) | Linked user ID (same as path parameter) |
| `assigned_city_id` | UUID (string) \| null | Assigned city UUID |
| `assigned_city_name` | String \| null | Human-readable city name (localized based on Accept-Language) |
| `max_concurrent_orders` | Integer | Maximum simultaneous orders allowed |
| `availability_status` | String | Current status: `"online"` or `"offline"` (default: `"offline"`) |
| `platform_commission` | Number \| null | Commission percentage (0-100) |
| `vehicle_type` | String \| null | Vehicle type |
| `license_plate` | String \| null | License plate number |
| `id_image_front` | String (URL) \| null | S3 URL for ID front image |
| `id_image_back` | String (URL) \| null | S3 URL for ID back image |
| `driving_licence_image` | String (URL) \| null | S3 URL for driving license image |

---

## Error Responses

### 400 Bad Request - Invalid Driver ID Format

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid driver ID"
  }
}
```

### 400 Bad Request - Invalid Image File

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Image must be JPEG or PNG"
  }
}
```

### 400 Bad Request - Image Too Large

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Image file size must be <= 5MB"
  }
}
```

### 401 Unauthorized - Missing or Invalid Token

```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid token"
  }
}
```

### 403 Forbidden - Non-Admin User

```json
{
  "success": false,
  "error": {
    "code": "FORBIDDEN",
    "message": "Authenticated user does not have admin role"
  }
}
```

### 404 Not Found - User Does Not Exist

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "Driver not found"
  }
}
```

### 404 Not Found - User Does Not Have Driver Role

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "User does not have the driver role"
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
        "field": "assigned_city_id",
        "message": "assigned_city_id is required"
      },
      {
        "field": "platform_commission",
        "message": "platform_commission must be <= 100"
      }
    ]
  }
}
```

### 500 Internal Server Error

```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Failed to update driver profile"
  }
}
```

```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Failed to upload image"
  }
}
```

---

## Validation Rules

### Field-Level Validation

| Field | Rule | Error Message |
|-------|------|---------------|
| `assigned_city_id` | Required, valid UUID | "assigned_city_id is required" |
| `max_concurrent_orders` | Required, integer ≥ 1 | "max_concurrent_orders must be >= 1" |
| `platform_commission` | Required, 0 ≤ value ≤ 100 | "platform_commission must be <= 100" |
| `vehicle_type` | Required, max 50 characters | "vehicle_type must be <= 50 characters" |
| `license_plate` | Required, max 50 characters | "license_plate must be <= 50 characters" |

### Image Validation

| Rule | Error Message |
|------|---------------|
| File size ≤ 5MB | "Image file size must be <= 5MB" |
| Content-Type is image/jpeg or image/png | "Image must be JPEG or PNG" |

---

## Behavior Details

### Profile Creation vs Update

- **Create:** If no driver profile exists for the given user ID, a new profile is automatically created with:
  - `availability_status` set to `"offline"`
  - All provided form data fields populated
  
- **Update:** If a profile already exists, all provided fields are updated. Old images are automatically deleted from S3 when replaced.

### Image Upload Behavior

1. **Optional Upload:** Image fields are optional. If not provided, existing images remain unchanged.
2. **Replacement:** When a new image is uploaded for a field that already has an image:
   - Old image is deleted from S3
   - New image is uploaded with a unique UUID-based filename
   - Database is updated with new URL
3. **Partial Upload:** You can upload only some images (e.g., only `id_image_front`) without affecting other fields.

### Role Validation

The endpoint validates that the target user (specified by `driverId`) has the `driver` role:
- If user doesn't exist → 404 Not Found
- If user exists but role is not `driver` → 404 Not Found with message "User does not have the driver role"

### City Name Localization

The `assigned_city_name` in the response is localized based on the `Accept-Language` header:
- `Accept-Language: en` → English city name (e.g., "Cairo")
- `Accept-Language: ar` → Arabic city name (e.g., "القاهرة")

---

## Usage Examples

### JavaScript/TypeScript (Axios with FormData)

```typescript
interface DriverProfileResponse {
  id: string;
  user_id: string;
  assigned_city_id?: string;
  assigned_city_name?: string;
  max_concurrent_orders: number;
  availability_status: 'online' | 'offline';
  platform_commission?: number;
  vehicle_type?: string;
  license_plate?: string;
  id_image_front?: string;
  id_image_back?: string;
  driving_licence_image?: string;
}

interface UpdateDriverProfileRequest {
  assigned_city_id: string;
  max_concurrent_orders: number;
  platform_commission: number;
  vehicle_type: string;
  license_plate: string;
  id_image_front?: File;
  id_image_back?: File;
  driving_licence_image?: File;
}

async function updateDriverProfile(
  accessToken: string,
  driverId: string,
  data: UpdateDriverProfileRequest
): Promise<DriverProfileResponse> {
  const formData = new FormData();
  
  // Required fields
  formData.append('assigned_city_id', data.assigned_city_id);
  formData.append('max_concurrent_orders', data.max_concurrent_orders.toString());
  formData.append('platform_commission', data.platform_commission.toString());
  formData.append('vehicle_type', data.vehicle_type);
  formData.append('license_plate', data.license_plate);
  
  // Optional images
  if (data.id_image_front) {
    formData.append('id_image_front', data.id_image_front);
  }
  if (data.id_image_back) {
    formData.append('id_image_back', data.id_image_back);
  }
  if (data.driving_licence_image) {
    formData.append('driving_licence_image', data.driving_licence_image);
  }

  const response = await axios.put(
    `/api/v1/admin/drivers/${driverId}/profile`,
    formData,
    {
      headers: {
        'Authorization': `Bearer ${accessToken}`,
        'Accept-Language': 'en'
        // Don't set Content-Type - Axios sets it automatically with boundary
      }
    }
  );
  
  return response.data.data;
}
```

### React Component Example

```typescript
import React, { useState } from 'react';

interface FormData {
  assigned_city_id: string;
  max_concurrent_orders: number;
  platform_commission: number;
  vehicle_type: string;
  license_plate: string;
}

function UpdateDriverProfileForm({ driverId }: { driverId: string }) {
  const [formData, setFormData] = useState<FormData>({
    assigned_city_id: '',
    max_concurrent_orders: 5,
    platform_commission: 15,
    vehicle_type: 'motorcycle',
    license_plate: ''
  });
  const [idFront, setIdFront] = useState<File | null>(null);
  const [idBack, setIdBack] = useState<File | null>(null);
  const [license, setLicense] = useState<File | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    const data = new FormData();
    data.append('assigned_city_id', formData.assigned_city_id);
    data.append('max_concurrent_orders', formData.max_concurrent_orders.toString());
    data.append('platform_commission', formData.platform_commission.toString());
    data.append('vehicle_type', formData.vehicle_type);
    data.append('license_plate', formData.license_plate);
    
    if (idFront) data.append('id_image_front', idFront);
    if (idBack) data.append('id_image_back', idBack);
    if (license) data.append('driving_licence_image', license);

    try {
      const token = localStorage.getItem('access_token');
      const response = await fetch(
        `/api/v1/admin/drivers/${driverId}/profile`,
        {
          method: 'PUT',
          headers: {
            'Authorization': `Bearer ${token}`,
            'Accept-Language': 'en'
          },
          body: data
        }
      );

      const result = await response.json();
      
      if (!response.ok) {
        throw new Error(result.error?.message || 'Failed to update profile');
      }

      alert('Driver profile updated successfully!');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  };

  return (
    <form onSubmit={handleSubmit}>
      {/* Form fields */}
      <input
        type="text"
        value={formData.assigned_city_id}
        onChange={(e) => setFormData({ ...formData, assigned_city_id: e.target.value })}
        placeholder="Assigned City ID"
        required
      />
      
      <input
        type="number"
        value={formData.max_concurrent_orders}
        onChange={(e) => setFormData({ ...formData, max_concurrent_orders: parseInt(e.target.value) })}
        min="1"
        required
      />
      
      <input
        type="number"
        value={formData.platform_commission}
        onChange={(e) => setFormData({ ...formData, platform_commission: parseFloat(e.target.value) })}
        min="0"
        max="100"
        step="0.1"
        required
      />
      
      <input
        type="text"
        value={formData.vehicle_type}
        onChange={(e) => setFormData({ ...formData, vehicle_type: e.target.value })}
        placeholder="Vehicle Type"
        maxLength={50}
        required
      />
      
      <input
        type="text"
        value={formData.license_plate}
        onChange={(e) => setFormData({ ...formData, license_plate: e.target.value })}
        placeholder="License Plate"
        maxLength={50}
        required
      />

      {/* File inputs */}
      <input
        type="file"
        accept="image/jpeg,image/png"
        onChange={(e) => setIdFront(e.target.files?.[0] || null)}
      />
      <span>ID Front (JPEG/PNG, max 5MB)</span>

      <input
        type="file"
        accept="image/jpeg,image/png"
        onChange={(e) => setIdBack(e.target.files?.[0] || null)}
      />
      <span>ID Back (JPEG/PNG, max 5MB)</span>

      <input
        type="file"
        accept="image/jpeg,image/png"
        onChange={(e) => setLicense(e.target.files?.[0] || null)}
      />
      <span>Driving License (JPEG/PNG, max 5MB)</span>

      {error && <div className="error">{error}</div>}
      
      <button type="submit" disabled={loading}>
        {loading ? 'Updating...' : 'Update Profile'}
      </button>
    </form>
  );
}
```

### Form Validation with Zod

```typescript
import { z } from 'zod';

const updateDriverProfileSchema = z.object({
  assigned_city_id: z.string().uuid('Invalid UUID format'),
  max_concurrent_orders: z.number().int().min(1, 'Must be at least 1'),
  platform_commission: z.number().min(0).max(100, 'Must be between 0 and 100'),
  vehicle_type: z.string().min(1).max(50, 'Max 50 characters'),
  license_plate: z.string().min(1).max(50, 'Max 50 characters'),
});

const imageSchema = z.instanceof(File).optional().refine(
  (file) => {
    if (!file) return true;
    const validTypes = ['image/jpeg', 'image/png'];
    return validTypes.includes(file.type);
  },
  { message: 'Image must be JPEG or PNG' }
).refine(
  (file) => {
    if (!file) return true;
    return file.size <= 5 * 1024 * 1024; // 5MB
  },
  { message: 'Image must be <= 5MB' }
);

type UpdateDriverProfileFormData = z.infer<typeof updateDriverProfileSchema>;

// Usage
function validateFormData(data: unknown) {
  const result = updateDriverProfileSchema.safeParse(data);
  if (!result.success) {
    return {
      error: 'VALIDATION_ERROR',
      details: result.error.errors.map((err) => ({
        field: err.path.join('.'),
        message: err.message
      }))
    };
  }
  return { data: result.data };
}
```

---

## Important Notes

1. **Admin Authentication Required**: Only users with the `admin` role can access this endpoint.

2. **All Profile Fields Required**: Unlike typical update endpoints, all profile fields are required on every request. This ensures data consistency.

3. **Driver Role Validation**: The endpoint validates that the target user has the `driver` role. If not, it returns 404 (not 403) for security reasons.

4. **Automatic Profile Creation**: If no profile exists for the driver, one is automatically created. You don't need a separate "create" endpoint.

5. **Image Replacement**: When uploading a new image for a field that already has an image, the old image is automatically deleted from S3.

6. **Partial Image Updates**: You can update only some images without affecting others. Unchanged images remain in the profile.

7. **File Size Limit**: Each image must be ≤ 5MB. Larger files will be rejected with a 400 error.

8. **Supported Image Formats**: Only JPEG and PNG formats are accepted. Other formats (GIF, WebP, etc.) will be rejected.

9. **UUID Format**: The `driverId` path parameter and `assigned_city_id` form field must be valid UUIDs.

10. **Commission Range**: Platform commission must be between 0 and 100 (inclusive), representing a percentage.

11. **Default Availability**: New profiles are created with `availability_status` set to `"offline"`. Drivers can toggle this via a separate endpoint.

12. **City Name Localization**: The `assigned_city_name` in the response respects the `Accept-Language` header.

---

## Related Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/admin/drivers/{driverId}/profile` | GET | Retrieve a driver's profile |
| `/api/v1/driver/status` | PATCH | Update driver's own availability status |
| `/api/v1/auth/profile` | PUT | Update user's own profile (non-admin) |

---

## API Base URL

- **Development:** `http://localhost:8080`
- **Production:** Configure via environment variable

## Rate Limiting

Admin endpoints may have rate limiting enabled. Excessive requests will return `429 Too Many Requests`.
