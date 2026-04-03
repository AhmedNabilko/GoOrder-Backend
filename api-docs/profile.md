# User Profile — Get & Update

## Overview

Two endpoints for managing the authenticated user's profile:

- **GET** `/api/v1/users/profile` — Retrieve the full profile
- **PUT** `/api/v1/users/profile` — Update profile fields and/or avatar

Both endpoints require a valid Bearer token. All fields are returned/accepted in a single flat object (no nesting for basic user data). Driver users receive an additional `driver_profile` block on GET.

---

## GET /api/v1/users/profile

Retrieve the authenticated user's complete profile.

### Request

**URL:** `GET /api/v1/users/profile`

**Authentication:** Required (any role)

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | `Bearer <access_token>` |
| `Accept-Language` | No | `en` or `ar`. Default: `en`. Affects `driver_profile.assigned_city_name` translation and error messages. |

No request body.

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Profile fetched successfully",
  "data": {
    "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "email": "ahmed@example.com",
    "phone": "+201001234567",
    "first_name": "Ahmed",
    "last_name": "Hassan",
    "role": "customer",
    "status": "active",
    "provider": "local",
    "avatar": "https://s3.amazonaws.com/bucket/profiles/abc123.jpg",
    "email_verified": true,
    "phone_verified": false,
    "date_of_birth": "1990-05-15T00:00:00Z",
    "gender": "male",
    "street": "123 Tahrir Square",
    "city": "Cairo",
    "state": "Cairo Governorate",
    "postal_code": "11511",
    "country": "Egypt",
    "latitude": 30.0444,
    "longitude": 31.2357,
    "language": "en",
    "last_login_at": "2026-03-29T08:00:00Z",
    "created_at": "2026-01-10T10:30:00Z",
    "updated_at": "2026-03-29T10:30:00Z",
    "driver_profile": null
  }
}
```

> `driver_profile` is `null` (or omitted) for non-driver users. See [Driver Profile Block](#driver-profile-block) below.

### Response Fields

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | UUID string | No | Unique user identifier |
| `email` | string | No | Email address |
| `phone` | string | Yes | Phone in E.164 format (`+201001234567`) |
| `first_name` | string | No | First name |
| `last_name` | string | No | Last name |
| `role` | string | No | `customer`, `store_owner`, `driver`, or `admin` |
| `status` | string | No | `active`, `inactive`, `suspended`, or `pending` |
| `provider` | string | No | Auth provider: `local`, `google`, or `facebook` |
| `avatar` | string | Yes | Full URL to avatar image |
| `email_verified` | boolean | No | Whether email has been verified |
| `phone_verified` | boolean | No | Whether phone has been verified |
| `date_of_birth` | ISO 8601 datetime | Yes | e.g. `"1990-05-15T00:00:00Z"` |
| `gender` | string | Yes | `male` or `female` |
| `street` | string | Yes | Street address |
| `city` | string | Yes | City name |
| `state` | string | Yes | State or governorate |
| `postal_code` | string | Yes | Postal/ZIP code |
| `country` | string | Yes | Country name |
| `latitude` | number | Yes | Geographic latitude (-90 to 90) |
| `longitude` | number | Yes | Geographic longitude (-180 to 180) |
| `language` | string | No | Preferred language: `en` or `ar` |
| `last_login_at` | ISO 8601 datetime | Yes | Timestamp of last successful login |
| `created_at` | ISO 8601 datetime | No | Account creation timestamp |
| `updated_at` | ISO 8601 datetime | No | Last profile update timestamp |
| `driver_profile` | object | Yes | Present only when `role` is `driver`. See below. |

### Driver Profile Block

When the authenticated user has the `driver` role and their driver profile has been configured by an admin, the `driver_profile` object is populated:

```json
{
  "driver_profile": {
    "assigned_city_id": "550e8400-e29b-41d4-a716-446655440000",
    "assigned_city_name": "Cairo",
    "max_concurrent_orders": 3,
    "availability_status": "online",
    "platform_commission": 15.5,
    "vehicle_type": "motorcycle",
    "license_plate": "ABC-1234",
    "id_image_front": "https://s3.amazonaws.com/bucket/driver-docs/front.jpg",
    "id_image_back": "https://s3.amazonaws.com/bucket/driver-docs/back.jpg",
    "driving_licence_image": "https://s3.amazonaws.com/bucket/driver-docs/licence.jpg",
    "profile_completed": true
  }
}
```

`assigned_city_name` is translated according to the `Accept-Language` header (falls back to `en`).

`driver_profile` is `null` if the driver profile has not yet been created by an admin.

### Error Responses

| Status | Code | When |
|--------|------|------|
| 401 | `UNAUTHORIZED` | Missing or invalid token |
| 404 | `NOT_FOUND` | User not found |
| 500 | `INTERNAL_SERVER_ERROR` | Server error |

---

## PUT /api/v1/users/profile

Update the authenticated user's profile. **All fields are optional** — only provided fields are updated; omitted fields keep their current values.

Supports both `multipart/form-data` (required when uploading an avatar file) and `application/json`.

### Request

**URL:** `PUT /api/v1/users/profile`

**Authentication:** Required (any role)

**Content-Type:** `multipart/form-data` (when uploading avatar) or `application/json`

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | `Bearer <access_token>` |
| `Content-Type` | **Yes** | `multipart/form-data` or `application/json` |
| `Accept-Language` | No | `en` or `ar`. Default: `en` |

### Request Fields

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `first_name` | string | 2–100 chars | First name |
| `last_name` | string | 2–100 chars | Last name |
| `phone` | string | E.164 format | Phone number (e.g. `+201001234567`). Send `""` to clear. |
| `date_of_birth` | string | `YYYY-MM-DD` format | Date of birth. Send `""` to clear. |
| `gender` | string | `male` or `female` **only** | Gender. Send `""` to clear. |
| `language` | string | `en` or `ar` | Preferred language |
| `street` | string | max 255 chars | Street address. Send `""` to clear. |
| `city` | string | max 100 chars | City name. Send `""` to clear. |
| `state` | string | max 100 chars | State or governorate. Send `""` to clear. |
| `postal_code` | string | max 20 chars | Postal/ZIP code. Send `""` to clear. |
| `country` | string | max 100 chars | Country name. Send `""` to clear. |
| `latitude` | number | -90 to 90 | Geographic latitude |
| `longitude` | number | -180 to 180 | Geographic longitude |
| `remove_avatar` | boolean | — | Set `true` to delete the current avatar |
| `avatar` | file | JPEG or PNG, max 5 MB | New avatar image (form-data only) |

> **Gender:** Only `"male"` and `"female"` are accepted. Any other value (including `"other"`) will return a 422 validation error.

### JSON Example (no avatar)

```json
{
  "first_name": "Ahmed",
  "last_name": "Hassan",
  "phone": "+201001234567",
  "date_of_birth": "1990-05-15",
  "gender": "male",
  "language": "ar",
  "street": "123 Tahrir Square",
  "city": "Cairo",
  "state": "Cairo Governorate",
  "postal_code": "11511",
  "country": "Egypt",
  "latitude": 30.0444,
  "longitude": 31.2357
}
```

### Success Response (200 OK)

Returns the full updated user object (same shape as the GET response `data`, without `driver_profile`):

```json
{
  "success": true,
  "message": "Profile updated successfully",
  "data": {
    "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
    "email": "ahmed@example.com",
    "phone": "+201001234567",
    "first_name": "Ahmed",
    "last_name": "Hassan",
    "role": "customer",
    "status": "active",
    "provider": "local",
    "avatar": "https://s3.amazonaws.com/bucket/profiles/new-uuid.jpg",
    "email_verified": true,
    "phone_verified": false,
    "date_of_birth": "1990-05-15T00:00:00Z",
    "gender": "male",
    "street": "123 Tahrir Square",
    "city": "Cairo",
    "state": "Cairo Governorate",
    "postal_code": "11511",
    "country": "Egypt",
    "latitude": 30.0444,
    "longitude": 31.2357,
    "language": "ar",
    "last_login_at": "2026-03-29T08:00:00Z",
    "created_at": "2026-01-10T10:30:00Z",
    "updated_at": "2026-03-30T12:00:00Z"
  }
}
```

### Error Responses

| Status | Code | When |
|--------|------|------|
| 400 | `BAD_REQUEST` | Malformed request body or unreadable file |
| 401 | `UNAUTHORIZED` | Missing or invalid token |
| 409 | `CONFLICT` | Phone number already in use by another account |
| 422 | `VALIDATION_ERROR` | Field validation failed (see details array) |
| 500 | `INTERNAL_SERVER_ERROR` | Server error or S3 upload failure |

#### 422 Validation Error Example

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": [
      {
        "field": "gender",
        "message": "gender must be one of: male, female"
      },
      {
        "field": "phone",
        "message": "phone must be a valid E.164 phone number"
      }
    ]
  }
}
```

---

## Usage Examples

### cURL — Update name and location (JSON)

```bash
curl -X PUT "http://localhost:8080/api/v1/users/profile" \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Ahmed",
    "city": "Alexandria",
    "latitude": 31.2001,
    "longitude": 29.9187
  }'
```

### cURL — Upload avatar (multipart)

```bash
curl -X PUT "http://localhost:8080/api/v1/users/profile" \
  -H "Authorization: Bearer <access_token>" \
  -F "first_name=Ahmed" \
  -F "avatar=@/path/to/photo.jpg;type=image/jpeg"
```

### cURL — Remove avatar

```bash
curl -X PUT "http://localhost:8080/api/v1/users/profile" \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{ "remove_avatar": true }'
```

### cURL — Clear a nullable field (e.g. phone)

```bash
curl -X PUT "http://localhost:8080/api/v1/users/profile" \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{ "phone": "" }'
```

### TypeScript — Interface Definitions

```typescript
type UserRole     = 'customer' | 'store_owner' | 'driver' | 'admin';
type UserStatus   = 'active' | 'inactive' | 'suspended' | 'pending';
type AuthProvider = 'local' | 'google' | 'facebook';
type Gender       = 'male' | 'female';

interface PublicUser {
  id: string;
  email: string;
  phone: string | null;
  first_name: string;
  last_name: string;
  role: UserRole;
  status: UserStatus;
  provider: AuthProvider;
  avatar: string | null;
  email_verified: boolean;
  phone_verified: boolean;
  date_of_birth: string | null;   // ISO 8601, e.g. "1990-05-15T00:00:00Z"
  gender: Gender | null;
  street: string | null;
  city: string | null;
  state: string | null;
  postal_code: string | null;
  country: string | null;
  latitude: number | null;
  longitude: number | null;
  language: 'en' | 'ar';
  last_login_at: string | null;   // ISO 8601
  created_at: string;             // ISO 8601
  updated_at: string;             // ISO 8601
}

interface DriverProfileInfo {
  assigned_city_id: string | null;
  assigned_city_name: string | null;
  max_concurrent_orders: number;
  availability_status: string;
  platform_commission: number | null;
  vehicle_type: string | null;
  license_plate: string | null;
  id_image_front: string | null;
  id_image_back: string | null;
  driving_licence_image: string | null;
  profile_completed: boolean;
}

interface ProfileResponse extends PublicUser {
  driver_profile: DriverProfileInfo | null;
}

interface UpdateProfileRequest {
  first_name?: string;
  last_name?: string;
  phone?: string;          // "" to clear
  date_of_birth?: string;  // "YYYY-MM-DD" or "" to clear
  gender?: Gender;
  language?: 'en' | 'ar';
  street?: string;         // "" to clear
  city?: string;           // "" to clear
  state?: string;          // "" to clear
  postal_code?: string;    // "" to clear
  country?: string;        // "" to clear
  latitude?: number;
  longitude?: number;
  remove_avatar?: boolean;
  avatar?: File;           // multipart only
}
```

### TypeScript — Get Profile

```typescript
async function getProfile(accessToken: string): Promise<ProfileResponse> {
  const response = await fetch('/api/v1/users/profile', {
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'Accept-Language': 'en',
    },
  });
  const body = await response.json();
  if (!body.success) throw new Error(body.error.message);
  return body.data;
}
```

### TypeScript — Update Profile (JSON, no avatar)

```typescript
async function updateProfile(
  accessToken: string,
  updates: Omit<UpdateProfileRequest, 'avatar'>
): Promise<PublicUser> {
  const response = await fetch('/api/v1/users/profile', {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(updates),
  });
  const body = await response.json();
  if (!body.success) throw new Error(body.error.message);
  return body.data;
}
```

### TypeScript — Update Profile with Avatar (multipart)

```typescript
async function updateProfileWithAvatar(
  accessToken: string,
  updates: UpdateProfileRequest
): Promise<PublicUser> {
  const form = new FormData();

  if (updates.first_name !== undefined) form.append('first_name', updates.first_name);
  if (updates.last_name  !== undefined) form.append('last_name',  updates.last_name);
  if (updates.phone      !== undefined) form.append('phone',      updates.phone);
  if (updates.gender     !== undefined) form.append('gender',     updates.gender);
  if (updates.language   !== undefined) form.append('language',   updates.language);
  if (updates.street     !== undefined) form.append('street',     updates.street);
  if (updates.city       !== undefined) form.append('city',       updates.city);
  if (updates.state      !== undefined) form.append('state',      updates.state);
  if (updates.postal_code !== undefined) form.append('postal_code', updates.postal_code);
  if (updates.country    !== undefined) form.append('country',    updates.country);
  if (updates.latitude   !== undefined) form.append('latitude',   String(updates.latitude));
  if (updates.longitude  !== undefined) form.append('longitude',  String(updates.longitude));
  if (updates.remove_avatar)            form.append('remove_avatar', 'true');
  if (updates.avatar)                   form.append('avatar', updates.avatar);

  const response = await fetch('/api/v1/users/profile', {
    method: 'PUT',
    headers: { 'Authorization': `Bearer ${accessToken}` },
    body: form,
  });
  const body = await response.json();
  if (!body.success) throw new Error(body.error.message);
  return body.data;
}
```

### Zod Validation Schema

```typescript
import { z } from 'zod';

const updateProfileSchema = z.object({
  first_name:    z.string().min(2).max(100).optional(),
  last_name:     z.string().min(2).max(100).optional(),
  phone:         z.string().regex(/^\+[1-9]\d{1,14}$/).or(z.literal('')).optional(),
  date_of_birth: z.string().regex(/^\d{4}-\d{2}-\d{2}$/).or(z.literal('')).optional(),
  gender:        z.enum(['male', 'female']).optional(),
  language:      z.enum(['en', 'ar']).optional(),
  street:        z.string().max(255).optional(),
  city:          z.string().max(100).optional(),
  state:         z.string().max(100).optional(),
  postal_code:   z.string().max(20).optional(),
  country:       z.string().max(100).optional(),
  latitude:      z.number().min(-90).max(90).optional(),
  longitude:     z.number().min(-180).max(180).optional(),
  remove_avatar: z.boolean().optional(),
});

type UpdateProfileFormData = z.infer<typeof updateProfileSchema>;
```

---

## Important Notes

1. **Partial updates only** — omitting a field never clears it. To clear a nullable field (phone, gender, street, etc.) send an explicit empty string `""`.

2. **Gender is strictly `male` or `female`** — `"other"` and any other value will be rejected with a 422 error.

3. **Avatar upload requires multipart/form-data** — you cannot upload a file via JSON. Use `multipart/form-data` whenever the `avatar` file field is present.

4. **Avatar constraints** — JPEG or PNG only, maximum 5 MB. The old avatar is automatically deleted from S3 when a new one is uploaded or `remove_avatar: true` is sent.

5. **Phone uniqueness** — the phone number must not already be registered to another account. A 409 is returned on conflict.

6. **Location fields are independent** — you can update `city` (the free-text user city) without setting `latitude`/`longitude`, and vice versa.

7. **`updated_at` reflects the last change** — use this field to detect stale cached profiles on the frontend.

---

## API Base URL

- **Development:** `http://localhost:8080`
- **Production:** Configure via environment variable

## Related Endpoints

- [Register](./register.md) — User registration
- [Login](./login.md) — User authentication
- [Refresh Token](./refresh-token.md) — Token refresh
- [Upgrade User Role](./upgrade-user-role.md) — Promote a user (admin only)
- [List Users](./list-users.md) — List all users (admin only)
