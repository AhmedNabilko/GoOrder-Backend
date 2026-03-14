# Profile Endpoints

## Overview
The profile endpoints allow authenticated users to retrieve and update their profile information. Both endpoints require a valid JWT access token.

---

## Get Profile

Retrieve the authenticated user's complete profile information.

### Endpoint Details

**URL:** `GET /api/v1/auth/profile`

**Authentication:** Required (Bearer token)

### Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | `Bearer <access_token>` |
| `Accept-Language` | No | Preferred language for error messages (`en` or `ar`). Default: `en` |

### Response

#### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Profile retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "ahmed.hassan@example.com",
    "phone": "+201001234567",
    "first_name": "Ahmed",
    "last_name": "Hassan",
    "role": "customer",
    "status": "active",
    "avatar": "https://s3.amazonaws.com/avatars/user123.jpg",
    "email_verified": true,
    "language": "en",
    "created_at": "2026-03-13T10:30:00Z"
  }
}
```

#### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID (string) | Unique user identifier |
| `email` | string | User's email address |
| `phone` | string\|null | User's phone number (E.164 format) or null |
| `first_name` | string | User's first name |
| `last_name` | string | User's last name |
| `role` | string | User role: `"customer"`, `"store_owner"`, `"driver"`, or `"admin"` |
| `status` | string | Account status: `"active"`, `"inactive"`, `"suspended"`, or `"pending"` |
| `avatar` | string\|null | Avatar URL or null |
| `email_verified` | boolean | Whether email is verified |
| `language` | string | Preferred language: `"en"` or `"ar"` |
| `created_at` | ISO 8601 datetime | Account creation timestamp |

### Error Responses

#### 401 Unauthorized - Missing or Invalid Token
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid token"
  }
}
```

#### 404 Not Found - User Not Found
```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "User not found"
  }
}
```

#### 500 Internal Server Error
```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Failed to get profile"
  }
}
```

---

## Update Profile

Update the authenticated user's profile information. All fields are optional - only provided fields will be updated.

### Endpoint Details

**URL:** `PUT /api/v1/auth/profile`

**Authentication:** Required (Bearer token)

**Content-Type:** `application/json`

### Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | **Yes** | `Bearer <access_token>` |
| `Content-Type` | **Yes** | Must be `application/json` |
| `Accept-Language` | No | Preferred language for error messages (`en` or `ar`). Default: `en` |

### Request Body

```json
{
  "first_name": "Ahmed",
  "last_name": "Mohamed",
  "phone": "+201001234567",
  "avatar": "https://s3.amazonaws.com/avatars/user123.jpg",
  "date_of_birth": "1990-05-15",
  "gender": "male",
  "language": "ar"
}
```

### Field Specifications

| Field | Type | Required | Validation | Description |
|-------|------|----------|------------|-------------|
| `first_name` | string | No | 2-100 characters | User's first name |
| `last_name` | string | No | 2-100 characters | User's last name |
| `phone` | string | No | E.164 format | Phone number (must be unique) |
| `avatar` | string | No | Valid URL | Avatar image URL |
| `date_of_birth` | string | No | ISO 8601 date (YYYY-MM-DD) | Date of birth |
| `gender` | string | No | `male`, `female`, or `other` | Gender |
| `language` | string | No | `en` or `ar` | Preferred language |

**Note:** All fields are optional. Send only the fields you want to update.

### Response

#### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Profile updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "ahmed.hassan@example.com",
    "phone": "+201001234567",
    "first_name": "Ahmed",
    "last_name": "Mohamed",
    "role": "customer",
    "status": "active",
    "avatar": "https://s3.amazonaws.com/avatars/user123.jpg",
    "email_verified": true,
    "language": "ar",
    "created_at": "2026-03-13T10:30:00Z"
  }
}
```

### Error Responses

#### 400 Bad Request - Invalid Input
```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid phone number format"
  }
}
```

#### 401 Unauthorized - Missing or Invalid Token
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid token"
  }
}
```

#### 409 Conflict - Phone Already Exists
```json
{
  "success": false,
  "error": {
    "code": "CONFLICT",
    "message": "Phone number already exists"
  }
}
```

#### 422 Unprocessable Entity - Validation Error
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": [
      {
        "field": "first_name",
        "message": "First name must be at least 2 characters"
      }
    ]
  }
}
```

#### 500 Internal Server Error
```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Profile update failed"
  }
}
```

---

## Usage Examples

### JavaScript/TypeScript (Axios)

#### Get Profile
```typescript
interface PublicUser {
  id: string;
  email: string;
  phone: string | null;
  first_name: string;
  last_name: string;
  role: 'customer' | 'store_owner' | 'driver' | 'admin';
  status: 'active' | 'inactive' | 'suspended' | 'pending';
  avatar: string | null;
  email_verified: boolean;
  language: 'en' | 'ar';
  created_at: string;
}

interface ProfileResponse {
  success: boolean;
  message: string;
  data: PublicUser;
}

async function getProfile(accessToken: string): Promise<ProfileResponse> {
  const response = await axios.get('/api/v1/auth/profile', {
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'Accept-Language': 'en'
    }
  });
  return response.data;
}
```

#### Update Profile
```typescript
interface UpdateProfileRequest {
  first_name?: string;
  last_name?: string;
  phone?: string;
  avatar?: string;
  date_of_birth?: string;
  gender?: 'male' | 'female' | 'other';
  language?: 'en' | 'ar';
}

async function updateProfile(
  accessToken: string,
  data: UpdateProfileRequest
): Promise<ProfileResponse> {
  const response = await axios.put('/api/v1/auth/profile', data, {
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'Content-Type': 'application/json',
      'Accept-Language': data.language || 'en'
    }
  });
  return response.data;
}
```

### React Hook Example

```typescript
function useProfile() {
  const [profile, setProfile] = useState<PublicUser | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchProfile = async () => {
    setLoading(true);
    setError(null);
    try {
      const token = localStorage.getItem('access_token');
      const response = await getProfile(token);
      setProfile(response.data);
    } catch (err) {
      setError(err.response?.data?.error?.message || 'Failed to load profile');
    } finally {
      setLoading(false);
    }
  };

  const updateProfile = async (data: UpdateProfileRequest) => {
    setLoading(true);
    setError(null);
    try {
      const token = localStorage.getItem('access_token');
      const response = await updateProfileApi(token, data);
      setProfile(response.data);
      return response.data;
    } catch (err) {
      setError(err.response?.data?.error?.message || 'Failed to update profile');
      throw err;
    } finally {
      setLoading(false);
    }
  };

  return { profile, loading, error, fetchProfile, updateProfile };
}
```

### React Query Example

```typescript
// Query
const { data, isLoading, error } = useQuery({
  queryKey: ['profile'],
  queryFn: () => getProfile(localStorage.getItem('access_token')),
});

// Mutation
const updateMutation = useMutation({
  mutationFn: (data: UpdateProfileRequest) => 
    updateProfile(localStorage.getItem('access_token'), data),
  onSuccess: (response) => {
    queryClient.setQueryData(['profile'], response.data);
  },
});
```

### Form Validation with Zod

```typescript
const updateProfileSchema = z.object({
  first_name: z.string().min(2).max(100).optional(),
  last_name: z.string().min(2).max(100).optional(),
  phone: z.string().regex(/^\+[1-9]\d{1,14}$/).optional().or(z.literal('')),
  avatar: z.string().url().optional().or(z.literal('')),
  date_of_birth: z.string().regex(/^\d{4}-\d{2}-\d{2}$/).optional().or(z.literal('')),
  gender: z.enum(['male', 'female', 'other']).optional(),
  language: z.enum(['en', 'ar']).optional(),
});

type UpdateProfileFormData = z.infer<typeof updateProfileSchema>;
```

---

## Important Notes

1. **Authentication Required**: Both endpoints require a valid JWT access token in the `Authorization` header.

2. **Partial Updates**: When updating profile, only send fields you want to change. Omitted fields remain unchanged.

3. **Phone Uniqueness**: If updating phone number, it must be unique across all users.

4. **Token Expiry**: Access tokens expire after 15 minutes. Use the refresh token endpoint to obtain new tokens.

5. **Language Support**: Error messages and validation messages respect the `Accept-Language` header.

6. **Avatar URL**: The avatar field expects a full URL. Consider using a file upload endpoint to store images and get URLs.

7. **Date Format**: `date_of_birth` must be in `YYYY-MM-DD` format.

---

## API Base URL
- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting
Profile endpoints have rate limiting enabled. Excessive requests will return `429 Too Many Requests`.
