# Admin Get Driver Profile Endpoint

## Overview

The admin get driver profile endpoint allows administrators to retrieve a driver's operational profile information. This endpoint returns comprehensive details about a driver's configuration, including assigned city, vehicle information, commission rates, and uploaded verification documents.

**Key Features:**
- Retrieve complete driver operational profile
- Get localized city name based on language preference
- Access uploaded verification document URLs
- View driver availability status and capacity settings

---

## Endpoint Details

**URL:** `GET /api/v1/admin/drivers/{driverId}/profile`

**Method:** `GET`

**Authentication:** Required (Admin role)

**Content-Type:** `application/json`

---

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | `Bearer <access_token>` - JWT access token with admin role |
| `Accept-Language` | No | Preferred language for city name (`en` or `ar`). Default: `en` |

---

## Path Parameters

| Parameter | Required | Description |
|-----------|----------|-------------|
| `driverId` | **Yes** | Driver's User ID in UUID format (e.g., `f47ac10b-58cc-4372-a567-0e02b2c3d479`) |

---

## Request Example

### cURL Example

```bash
curl -X GET "http://localhost:8080/api/v1/admin/drivers/f47ac10b-58cc-4372-a567-0e02b2c3d479/profile" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Accept-Language: en"
```

### JavaScript/TypeScript (Axios)

```typescript
async function getDriverProfile(
  accessToken: string,
  driverId: string,
  language: 'en' | 'ar' = 'en'
): Promise<DriverProfileResponse> {
  const response = await axios.get(
    `/api/v1/admin/drivers/${driverId}/profile`,
    {
      headers: {
        'Authorization': `Bearer ${accessToken}`,
        'Accept-Language': language
      }
    }
  );
  return response.data.data;
}
```

### Fetch API Example

```typescript
async function getDriverProfile(
  accessToken: string,
  driverId: string,
  language: string = 'en'
): Promise<DriverProfileResponse> {
  const response = await fetch(
    `/api/v1/admin/drivers/${driverId}/profile`,
    {
      method: 'GET',
      headers: {
        'Authorization': `Bearer ${accessToken}`,
        'Accept-Language': language,
        'Content-Type': 'application/json'
      }
    }
  );

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error?.message || 'Failed to fetch profile');
  }

  const result = await response.json();
  return result.data;
}
```

---

## Response

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Driver profile retrieved successfully",
  "data": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "user_id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "assigned_city_id": "550e8400-e29b-41d4-a716-446655440000",
    "assigned_city_name": "Cairo",
    "max_concurrent_orders": 5,
    "availability_status": "online",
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

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | UUID (string) | No | Driver profile unique identifier |
| `user_id` | UUID (string) | No | Linked user ID (same as path parameter) |
| `assigned_city_id` | UUID (string) | Yes | Assigned city UUID (null if not set) |
| `assigned_city_name` | String | Yes | Human-readable city name (localized based on Accept-Language) |
| `max_concurrent_orders` | Integer | No | Maximum simultaneous orders the driver can handle |
| `availability_status` | String | No | Current availability: `"online"` or `"offline"` |
| `platform_commission` | Number | Yes | Commission percentage (0-100) |
| `vehicle_type` | String | Yes | Type of vehicle (e.g., motorcycle, car, van) |
| `license_plate` | String | Yes | Vehicle license plate number |
| `id_image_front` | String (URL) | Yes | S3 URL for front side of national ID |
| `id_image_back` | String (URL) | Yes | S3 URL for back side of national ID |
| `driving_licence_image` | String (URL) | Yes | S3 URL for driving license document |

### Field Details

#### `availability_status`
Indicates whether the driver is currently available to accept orders:
- `"online"` - Driver is available and can receive order assignments
- `"offline"` - Driver is unavailable and will not receive new orders

#### `max_concurrent_orders`
The maximum number of orders the driver can handle simultaneously:
- Minimum value: `1`
- Typical range: `1-10` depending on vehicle type and city policies

#### `platform_commission`
The percentage commission the platform takes from each order:
- Range: `0-100`
- Example: `15.5` means 15.5% commission

#### `assigned_city_name` Localization
The city name is localized based on the `Accept-Language` header:

**English (`Accept-Language: en`):**
```json
{
  "assigned_city_name": "Cairo"
}
```

**Arabic (`Accept-Language: ar`):**
```json
{
  "assigned_city_name": "القاهرة"
}
```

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

### 404 Not Found - Driver Profile Not Found

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "Driver profile not found"
  }
}
```

### 500 Internal Server Error

```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Failed to fetch driver profile"
  }
}
```

---

## Usage Examples

### JavaScript/TypeScript (Axios)

```typescript
interface DriverProfile {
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

interface ApiResponse<T> {
  success: boolean;
  message: string;
  data: T;
}

async function getDriverProfile(
  accessToken: string,
  driverId: string,
  language: 'en' | 'ar' = 'en'
): Promise<ApiResponse<DriverProfile>> {
  try {
    const response = await axios.get(
      `/api/v1/admin/drivers/${driverId}/profile`,
      {
        headers: {
          'Authorization': `Bearer ${accessToken}`,
          'Accept-Language': language
        }
      }
    );
    return response.data;
  } catch (error) {
    if (axios.isAxiosError(error)) {
      throw error.response?.data?.error || { message: 'Failed to fetch profile' };
    }
    throw error;
  }
}

// Usage
async function displayDriverProfile(driverId: string) {
  const token = localStorage.getItem('access_token');
  
  try {
    const response = await getDriverProfile(token, driverId, 'en');
    console.log('Driver Profile:', response.data);
    
    // Display profile information
    const profile = response.data;
    console.log(`Driver: ${profile.user_id}`);
    console.log(`City: ${profile.assigned_city_name || 'Not assigned'}`);
    console.log(`Status: ${profile.availability_status}`);
    console.log(`Max Orders: ${profile.max_concurrent_orders}`);
    console.log(`Vehicle: ${profile.vehicle_type || 'N/A'}`);
    console.log(`License Plate: ${profile.license_plate || 'N/A'}`);
    
    // Display document URLs
    if (profile.id_image_front) {
      console.log('ID Front:', profile.id_image_front);
    }
    if (profile.id_image_back) {
      console.log('ID Back:', profile.id_image_back);
    }
    if (profile.driving_licence_image) {
      console.log('Driving License:', profile.driving_licence_image);
    }
  } catch (error) {
    console.error('Error fetching profile:', error);
  }
}
```

### React Component Example

```typescript
import React, { useState, useEffect } from 'react';

interface DriverProfile {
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

interface DriverProfileProps {
  driverId: string;
  language?: 'en' | 'ar';
}

function DriverProfileCard({ driverId, language = 'en' }: DriverProfileProps) {
  const [profile, setProfile] = useState<DriverProfile | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchProfile = async () => {
      setLoading(true);
      setError(null);

      try {
        const token = localStorage.getItem('access_token');
        const response = await fetch(
          `/api/v1/admin/drivers/${driverId}/profile`,
          {
            method: 'GET',
            headers: {
              'Authorization': `Bearer ${token}`,
              'Accept-Language': language
            }
          }
        );

        const result = await response.json();

        if (!response.ok) {
          throw new Error(result.error?.message || 'Failed to fetch profile');
        }

        setProfile(result.data);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Unknown error');
      } finally {
        setLoading(false);
      }
    };

    fetchProfile();
  }, [driverId, language]);

  if (loading) {
    return <div>Loading driver profile...</div>;
  }

  if (error) {
    return <div className="error">Error: {error}</div>;
  }

  if (!profile) {
    return <div>No profile found</div>;
  }

  return (
    <div className="driver-profile-card">
      <h2>Driver Profile</h2>
      
      <div className="profile-section">
        <h3>Basic Information</h3>
        <p><strong>ID:</strong> {profile.id}</p>
        <p><strong>User ID:</strong> {profile.user_id}</p>
        <p><strong>City:</strong> {profile.assigned_city_name || 'Not assigned'}</p>
        <p><strong>Status:</strong> 
          <span className={`status-badge ${profile.availability_status}`}>
            {profile.availability_status}
          </span>
        </p>
      </div>

      <div className="profile-section">
        <h3>Vehicle Information</h3>
        <p><strong>Vehicle Type:</strong> {profile.vehicle_type || 'N/A'}</p>
        <p><strong>License Plate:</strong> {profile.license_plate || 'N/A'}</p>
        <p><strong>Max Concurrent Orders:</strong> {profile.max_concurrent_orders}</p>
        <p><strong>Platform Commission:</strong> {profile.platform_commission ?? 'N/A'}%</p>
      </div>

      <div className="profile-section">
        <h3>Verification Documents</h3>
        <div className="documents">
          {profile.id_image_front && (
            <div className="document">
              <p>ID Front</p>
              <img src={profile.id_image_front} alt="ID Front" />
              <a href={profile.id_image_front} target="_blank" rel="noopener noreferrer">
                View Full Size
              </a>
            </div>
          )}
          {profile.id_image_back && (
            <div className="document">
              <p>ID Back</p>
              <img src={profile.id_image_back} alt="ID Back" />
              <a href={profile.id_image_back} target="_blank" rel="noopener noreferrer">
                View Full Size
              </a>
            </div>
          )}
          {profile.driving_licence_image && (
            <div className="document">
              <p>Driving License</p>
              <img src={profile.driving_licence_image} alt="Driving License" />
              <a href={profile.driving_licence_image} target="_blank" rel="noopener noreferrer">
                View Full Size
              </a>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

export default DriverProfileCard;
```

### React Query Example

```typescript
import { useQuery } from '@tanstack/react-query';

interface DriverProfile {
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

async function fetchDriverProfile(
  driverId: string,
  accessToken: string,
  language: string = 'en'
): Promise<DriverProfile> {
  const response = await fetch(
    `/api/v1/admin/drivers/${driverId}/profile`,
    {
      headers: {
        'Authorization': `Bearer ${accessToken}`,
        'Accept-Language': language
      }
    }
  );

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error?.message || 'Failed to fetch profile');
  }

  const result = await response.json();
  return result.data;
}

// Hook usage
function useDriverProfile(driverId: string, language: 'en' | 'ar' = 'en') {
  const accessToken = localStorage.getItem('access_token');

  return useQuery<DriverProfile, Error>({
    queryKey: ['driverProfile', driverId, language],
    queryFn: () => fetchDriverProfile(driverId, accessToken || '', language),
    enabled: !!driverId && !!accessToken,
    staleTime: 5 * 60 * 1000, // 5 minutes
    retry: (failureCount, error) => {
      // Don't retry on 404
      if (error.message.includes('not found')) return false;
      return failureCount < 3;
    }
  });
}

// Component usage
function DriverProfileView({ driverId }: { driverId: string }) {
  const { data, isLoading, error, refetch } = useDriverProfile(driverId);

  if (isLoading) return <div>Loading...</div>;
  if (error) return <div>Error: {error.message}</div>;
  if (!data) return <div>No data</div>;

  return (
    <div>
      <h2>Driver: {data.user_id}</h2>
      <p>City: {data.assigned_city_name}</p>
      <p>Status: {data.availability_status}</p>
      <button onClick={() => refetch()}>Refresh</button>
    </div>
  );
}
```

### Vue 3 Example with Composition API

```typescript
<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';

interface DriverProfile {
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

const props = defineProps<{
  driverId: string;
  language?: 'en' | 'ar';
}>();

const profile = ref<DriverProfile | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);

const isOnline = computed(() => profile.value?.availability_status === 'online');
const hasDocuments = computed(() => 
  !!(profile.value?.id_image_front || 
     profile.value?.id_image_back || 
     profile.value?.driving_licence_image)
);

async function fetchProfile() {
  loading.value = true;
  error.value = null;

  try {
    const token = localStorage.getItem('access_token');
    const response = await fetch(
      `/api/v1/admin/drivers/${props.driverId}/profile`,
      {
        headers: {
          'Authorization': `Bearer ${token}`,
          'Accept-Language': props.language || 'en'
        }
      }
    );

    const result = await response.json();

    if (!response.ok) {
      throw new Error(result.error?.message || 'Failed to fetch profile');
    }

    profile.value = result.data;
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Unknown error';
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  fetchProfile();
});
</script>

<template>
  <div class="driver-profile">
    <div v-if="loading" class="loading">Loading...</div>
    <div v-else-if="error" class="error">{{ error }}</div>
    <div v-else-if="profile" class="profile-content">
      <div class="status-badge" :class="{ online: isOnline }">
        {{ profile.availability_status }}
      </div>
      
      <div class="info-grid">
        <div class="info-item">
          <label>City</label>
          <span>{{ profile.assigned_city_name || 'Not assigned' }}</span>
        </div>
        <div class="info-item">
          <label>Vehicle</label>
          <span>{{ profile.vehicle_type || 'N/A' }}</span>
        </div>
        <div class="info-item">
          <label>License Plate</label>
          <span>{{ profile.license_plate || 'N/A' }}</span>
        </div>
        <div class="info-item">
          <label>Max Orders</label>
          <span>{{ profile.max_concurrent_orders }}</span>
        </div>
      </div>

      <div v-if="hasDocuments" class="documents-section">
        <h3>Documents</h3>
        <img v-if="profile.id_image_front" :src="profile.id_image_front" alt="ID Front" />
        <img v-if="profile.id_image_back" :src="profile.id_image_back" alt="ID Back" />
        <img v-if="profile.driving_licence_image" :src="profile.driving_licence_image" alt="License" />
      </div>
    </div>
  </div>
</template>
```

---

## Important Notes

1. **Admin Authentication Required**: Only users with the `admin` role can access this endpoint.

2. **Profile May Not Exist**: A driver profile might not exist if:
   - The user ID doesn't exist
   - The user exists but doesn't have the `driver` role
   - The driver hasn't been configured by an admin yet
   
   In all these cases, the endpoint returns `404 Not Found`.

3. **City Name Localization**: The `assigned_city_name` field is localized based on the `Accept-Language` header:
   - `en` → English name (e.g., "Cairo")
   - `ar` → Arabic name (e.g., "القاهرة")

4. **Nullable Fields**: The following fields may be `null`:
   - `assigned_city_id` - Driver may not have an assigned city
   - `assigned_city_name` - Null if no city is assigned
   - `platform_commission` - Commission may not be set
   - `vehicle_type` - Vehicle info may not be provided
   - `license_plate` - License plate may not be provided
   - All image fields - Documents may not be uploaded

5. **Image URLs**: Image URLs point to S3 storage. They may be:
   - Public URLs (if bucket is configured for public access)
   - Pre-signed URLs (if bucket requires authentication)
   
   Check your S3 configuration for access requirements.

6. **Availability Status**: The `availability_status` field reflects the driver's current status:
   - Drivers can toggle this via the `PATCH /api/v1/driver/status` endpoint
   - This is used for order assignment logic

7. **UUID Format**: The `driverId` path parameter must be a valid UUID. Invalid formats return `400 Bad Request`.

8. **Caching Considerations**: Driver profiles don't change frequently. Consider caching responses:
   - Use HTTP caching headers if available
   - Implement client-side caching (React Query, SWR, etc.)
   - Set appropriate `staleTime` in your query library

---

## Related Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/admin/drivers/{driverId}/profile` | PUT | Create or update a driver's profile (admin only) |
| `/api/v1/driver/status` | PATCH | Update driver's own availability status |
| `/api/v1/auth/profile` | GET | Retrieve current user's profile |
| `/api/v1/admin/drivers` | GET | List all drivers (if available) |

---

## API Base URL

- **Development:** `http://localhost:8080`
- **Production:** Configure via environment variable

## Rate Limiting

Admin endpoints may have rate limiting enabled. Excessive requests will return `429 Too Many Requests`.
