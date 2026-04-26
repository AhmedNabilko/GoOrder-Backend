# Register Endpoint

## Overview

The register endpoint creates a new user account with email/password authentication. Upon successful registration, it automatically logs the user in by returning JWT tokens and the user profile.

## Endpoint Details

**URL:** `POST /api/v1/auth/register`

**Content-Type:** `application/json`

## Request Headers

| Header            | Required | Description                                                         |
| ----------------- | -------- | ------------------------------------------------------------------- |
| `Accept-Language` | No       | Preferred language for error messages (`en` or `ar`). Default: `en` |
| `Content-Type`    | Yes      | Must be `application/json`                                          |

## Request Body

```json
{
  "email": "demo-admin@goorder.local",
  "password": "Demo@123",
  "first_name": "Ahmed",
  "last_name": "Hassan",
  "phone": "+201001234567",
  "language": "ar"
}
```

### Field Specifications

| Field        | Type   | Required | Validation                   | Example                    |
| ------------ | ------ | -------- | ---------------------------- | -------------------------- |
| `email`      | string | **Yes**  | Valid email format           | `demo-admin@goorder.local` |
| `password`   | string | **Yes**  | Minimum 8 characters         | `Demo@123`                 |
| `first_name` | string | **Yes**  | 2-100 characters             | `Ahmed`                    |
| `last_name`  | string | **Yes**  | 2-100 characters             | `Hassan`                   |
| `phone`      | string | No       | E.164 format (international) | `+201001234567`            |
| `language`   | string | No       | Must be `en` or `ar`         | `ar`                       |

### Validation Rules

- **Email**: Must be unique across all users
- **Phone**: Must be unique if provided; format must be E.164 (e.g., `+201001234567` for Egypt)
- **Language**: Defaults to `en` if not provided

## Response

### Success Response (201 Created)

```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "demo-admin@goorder.local",
      "phone": "+201001234567",
      "first_name": "Ahmed",
      "last_name": "Hassan",
      "role": "customer",
      "status": "active",
      "avatar": null,
      "email_verified": false,
      "language": "ar",
      "created_at": "2026-03-13T10:30:00Z"
    }
  }
}
```

### Response Fields

**AuthResponse:**
| Field | Type | Description |
|-------|------|-------------|
| `access_token` | string | JWT token for authenticated requests (expires in 15 minutes) |
| `refresh_token` | string | Token to obtain new access tokens (expires in 7 days) |
| `token_type` | string | Always `"Bearer"` |
| `expires_in` | integer | Access token expiry in seconds (always `900` = 15 minutes) |
| `user` | object | User profile object |

**PublicUser:**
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
| `email_verified` | boolean | Whether email is verified (always `false` on registration) |
| `language` | string | Preferred language: `"en"` or `"ar"` |
| `created_at` | ISO 8601 datetime | Account creation timestamp |

## Error Responses

The error response format uses an `error` object (not `errors` array):

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message"
  }
}
```

### 400 Bad Request - Invalid Input

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "Invalid email format"
  }
}
```

### 409 Conflict - Email Already Exists

```json
{
  "success": false,
  "error": {
    "code": "CONFLICT",
    "message": "Email already exists"
  }
}
```

### 409 Conflict - Phone Already Exists

```json
{
  "success": false,
  "error": {
    "code": "CONFLICT",
    "message": "Phone number already exists"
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
        "field": "password",
        "message": "Password must be at least 8 characters"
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
    "message": "Failed to create user"
  }
}
```

## Important Notes for Frontend Implementation

1. **Automatic Login**: Registration automatically logs the user in. Store both tokens immediately after successful registration.

2. **Token Storage**:
   - `access_token`: Use for API requests (15 min expiry)
   - `refresh_token`: Use to get new access tokens (7 days expiry)

3. **Default Role**: All registrations create a `"customer"` role account. Role cannot be changed during registration.

4. **Phone Number Format**: Must be E.164 international format:
   - Egypt: `+201001234567`
   - US: `+14155552671`
   - UK: `+447911123456`

5. **Language Preference**: Sets the user's default language for future API responses.

6. **Email Verification**: New accounts have `email_verified: false`. Implement email verification flow if required.

7. **Password Requirements**: Minimum 8 characters. Consider adding strength validation on frontend.

8. **CORS**: Backend is configured for CORS. Ensure your frontend origin is whitelisted via `FRONTEND_URL` environment variable.

## Usage Examples

### JavaScript/TypeScript (Axios)

```typescript
interface RegisterRequest {
  email: string;
  password: string;
  first_name: string;
  last_name: string;
  phone?: string;
  language?: "en" | "ar";
}

interface RegisterResponse {
  access_token: string;
  refresh_token: string;
  token_type: "Bearer";
  expires_in: number;
  user: {
    id: string;
    email: string;
    phone: string | null;
    first_name: string;
    last_name: string;
    role: "customer" | "store_owner" | "driver" | "admin";
    status: "active" | "inactive" | "suspended" | "pending";
    avatar: string | null;
    email_verified: boolean;
    language: "en" | "ar";
    created_at: string;
  };
}

async function register(data: RegisterRequest): Promise<RegisterResponse> {
  const response = await axios.post("/api/v1/auth/register", data, {
    headers: {
      "Accept-Language": data.language || "en",
    },
  });
  return response.data.data;
}
```

### React Hook Example

```typescript
function useRegister() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const register = async (data: RegisterRequest) => {
    setLoading(true);
    setError(null);
    try {
      const result = await registerApi(data);
      // Store tokens
      localStorage.setItem("access_token", result.access_token);
      localStorage.setItem("refresh_token", result.refresh_token);
      return result;
    } catch (err) {
      setError(err.response?.data?.message || "Registration failed");
      throw err;
    } finally {
      setLoading(false);
    }
  };

  return { register, loading, error };
}
```

## API Base URL

- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting

The `/api/v1/auth/register` endpoint has rate limiting enabled. Excessive requests will return `429 Too Many Requests`.
