# Login Endpoint

## Overview

The login endpoint authenticates users with email or phone and password credentials. Upon successful authentication, it returns JWT access and refresh tokens along with the user's profile information.

## Endpoint Details

**URL:** `POST /api/v1/auth/login`

**Content-Type:** `application/json`

## Request Headers

| Header            | Required | Description                                                         |
| ----------------- | -------- | ------------------------------------------------------------------- |
| `Accept-Language` | No       | Preferred language for error messages (`en` or `ar`). Default: `en` |
| `Content-Type`    | Yes      | Must be `application/json`                                          |

## Request Body

```json
{
  "phone": "+201001234567",
  "password": "Demo@123"
}
```

### Field Specifications

| Field      | Type   | Required                   | Validation                                          | Example                    |
| ---------- | ------ | -------------------------- | --------------------------------------------------- | -------------------------- |
| `email`    | string | **Conditionally** required | Valid email format; required when `phone` is absent | `demo-admin@goorder.local` |
| `phone`    | string | **Conditionally** required | E.164 phone format; required when `email` is absent | `+201001234567`            |
| `password` | string | **Yes**                    | Required (no minimum length on login)               | `Demo@123`                 |

## Response

### Success Response (200 OK)

```json
{
  "success": true,
  "message": "Login successful",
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
| `email_verified` | boolean | Whether email is verified |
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

### 401 Unauthorized - Invalid Credentials

```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid credentials"
  }
}
```

### 401 Unauthorized - OAuth Account

When a user tries to log in with email/password but registered via OAuth (Google/Facebook):

```json
{
  "success": false,
  "error": {
    "code": "BAD_REQUEST",
    "message": "This account uses google sign-in. Please use OAuth to log in."
  }
}
```

### 403 Forbidden - Account Not Active

When the user account is inactive, suspended, or pending:

```json
{
  "success": false,
  "error": {
    "code": "FORBIDDEN",
    "message": "Account is not active"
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
        "field": "email",
        "message": "Invalid email format"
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
    "message": "Failed to find user"
  }
}
```

## Important Notes for Frontend Implementation

1. **Token Storage**:
   - `access_token`: Use for API requests (15 min expiry)
   - `refresh_token`: Use to get new access tokens (7 days expiry)
   - Store both tokens securely (localStorage or httpOnly cookies)

2. **Account Status**: Users can have different statuses:
   - `active`: Can log in normally
   - `inactive`: Cannot log in (needs activation)
   - `suspended`: Cannot log in (admin action)
   - `pending`: Cannot log in (awaiting verification)

3. **OAuth Users**: Users who registered with Google/Facebook cannot use email/password login. They must use the OAuth flow.

4. **Last Login**: The backend updates `last_login_at` timestamp on successful login.

5. **Language Support**: Error messages respect the `Accept-Language` header (English or Arabic).

6. **Rate Limiting**: The login endpoint has rate limiting to prevent brute force attacks.

7. **Token Refresh**: Use the `/api/v1/auth/refresh` endpoint to obtain new access tokens when they expire.

## Usage Examples

### JavaScript/TypeScript (Axios)

```typescript
interface LoginRequest {
  email?: string;
  phone?: string;
  password: string;
}

interface LoginResponse {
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

async function login(data: LoginRequest): Promise<LoginResponse> {
  const response = await axios.post("/api/v1/auth/login", data, {
    headers: {
      "Accept-Language": "en", // or 'ar'
    },
  });
  return response.data.data;
}
```

### React Hook Example

```typescript
function useLogin() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const login = async (data: LoginRequest) => {
    setLoading(true);
    setError(null);
    try {
      const result = await loginApi(data);
      // Store tokens
      localStorage.setItem("access_token", result.access_token);
      localStorage.setItem("refresh_token", result.refresh_token);
      return result;
    } catch (err) {
      const message = err.response?.data?.message || "Login failed";
      setError(message);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  return { login, loading, error };
}
```

### Form Validation Example

```typescript
const loginSchema = z.object({
  email: z.string().email("Invalid email address"),
  password: z.string().min(1, "Password is required"),
});

type LoginFormData = z.infer<typeof loginSchema>;
```

## API Base URL

- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting

The `/api/v1/auth/login` endpoint has rate limiting enabled to prevent brute force attacks. Excessive requests will return `429 Too Many Requests`.

## Security Considerations

1. **HTTPS**: Always use HTTPS in production to protect credentials in transit.

2. **Password Handling**: Passwords are hashed with bcrypt before storage. The backend never returns password data.

3. **Token Security**:
   - Access tokens expire after 15 minutes
   - Refresh tokens expire after 7 days (168 hours)
   - Refresh tokens are rotated on each use

4. **Account Lockout**: Consider implementing client-side lockout after multiple failed attempts to improve UX and reduce server load.

5. **Session Management**: Call `/api/v1/auth/logout` when users log out to invalidate refresh tokens.
