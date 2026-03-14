# Refresh Token Endpoint

## Overview
The refresh token endpoint obtains a new access token using a valid refresh token. This allows users to maintain their session without re-authenticating when their access token expires (after 15 minutes).

The endpoint supports two client types:
- **Web clients**: Refresh token is stored in an HttpOnly cookie
- **Mobile clients**: Refresh token is sent in the request body

## Endpoint Details

**URL:** `POST /api/v1/auth/refresh`

**Content-Type:** `application/json` (mobile only)

## Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `X-Client-Type` | No | Client type: `web` or `mobile` (default: `mobile`) |
| `Content-Type` | No (web) / **Yes** (mobile) | Must be `application/json` for mobile clients |

### Client Type Behavior

#### Web Clients (`X-Client-Type: web`)
- Refresh token is read from the `refresh_token` HttpOnly cookie
- New refresh token is automatically set as an HttpOnly cookie
- Response does **not** include `refresh_token` in the body
- Cookie settings:
  - **Name**: `refresh_token`
  - **Path**: `/api/v1/auth`
  - **MaxAge**: 604800 seconds (7 days)
  - **HTTPOnly**: true
  - **Secure**: true (only on HTTPS)
  - **SameSite**: Strict

#### Mobile Clients (default or `X-Client-Type: mobile`)
- Refresh token must be sent in the request body
- New refresh token is returned in the response body
- No cookies are used

## Request Body (Mobile Only)

```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Field Specifications

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `refresh_token` | string | **Yes** (mobile only) | Valid refresh token from login or previous refresh |

## Response

### Success Response (200 OK)

#### Mobile Client Response
```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```

#### Web Client Response
```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```
**Note**: For web clients, the `refresh_token` is empty in the response because it's set as an HttpOnly cookie.

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `access_token` | string | New JWT access token (expires in 15 minutes) |
| `refresh_token` | string | New refresh token (7 days expiry) - empty for web clients |
| `token_type` | string | Always `"Bearer"` |
| `expires_in` | integer | Access token expiry in seconds (always `900` = 15 minutes) |

## Error Responses

### 400 Bad Request - Missing Refresh Token (Web)
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Missing refresh token cookie"
  }
}
```

### 401 Unauthorized - Invalid or Expired Token
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid token"
  }
}
```

### 401 Unauthorized - Token Mismatch
When the refresh token doesn't match the one stored in the database:
```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid token"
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

### 422 Unprocessable Entity - Validation Error (Mobile)
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": [
      {
        "field": "refresh_token",
        "message": "Refresh token is required"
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
    "message": "Token refresh failed"
  }
}
```

## Important Notes for Frontend Implementation

### Token Rotation
- **Refresh tokens are rotated** on each use for security
- Always store the new refresh token returned in the response
- Old refresh tokens become invalid immediately after use

### Web Client Implementation
1. **Login Response**: Store the `refresh_token` from login response as an HttpOnly cookie
2. **Subsequent Requests**: The browser automatically sends the cookie
3. **Token Refresh**: Call `/api/v1/auth/refresh` with `X-Client-Type: web` header
4. **New Token**: The new refresh token is automatically set as a cookie

### Mobile Client Implementation
1. **Login Response**: Store both `access_token` and `refresh_token` in secure storage
2. **Token Refresh**: Send `refresh_token` in the request body
3. **Update Storage**: Replace both tokens with the new ones from response

### Token Expiry
- **Access Token**: 15 minutes (900 seconds)
- **Refresh Token**: 7 days (168 hours)

### Automatic Token Refresh
Implement automatic token refresh before the access token expires:
- Check token expiry time
- Refresh when less than 5 minutes remaining
- Queue pending requests during refresh

### Account Status Check
If the user's account becomes inactive/suspended, the refresh will fail with `403 Forbidden`. Handle this by logging out the user.

## Usage Examples

### JavaScript/TypeScript (Axios) - Mobile Client

```typescript
interface RefreshTokenRequest {
  refresh_token: string;
}

interface TokenResponse {
  access_token: string;
  refresh_token: string;
  token_type: 'Bearer';
  expires_in: number;
}

interface RefreshResponse {
  success: boolean;
  message: string;
  data: TokenResponse;
}

async function refreshTokenMobile(refreshToken: string): Promise<RefreshResponse> {
  const response = await axios.post('/api/v1/auth/refresh', {
    refresh_token: refreshToken
  });
  return response.data;
}

// Usage
const newTokens = await refreshTokenMobile(storedRefreshToken);
localStorage.setItem('access_token', newTokens.data.access_token);
localStorage.setItem('refresh_token', newTokens.data.refresh_token);
```

### JavaScript/TypeScript (Axios) - Web Client

```typescript
async function refreshTokenWeb(): Promise<RefreshResponse> {
  const response = await axios.post('/api/v1/auth/refresh', {}, {
    headers: {
      'X-Client-Type': 'web'
    }
  });
  return response.data;
}

// Usage - access token is returned, refresh token is in cookie
const result = await refreshTokenWeb();
localStorage.setItem('access_token', result.data.access_token);
// refresh_token cookie is automatically managed by the browser
```

### React Hook - Automatic Token Refresh

```typescript
function useAuth() {
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [isRefreshing, setIsRefreshing] = useState(false);

  const refreshAccessToken = useCallback(async () => {
    if (isRefreshing) return;
    
    setIsRefreshing(true);
    try {
      const refreshToken = localStorage.getItem('refresh_token');
      if (!refreshToken) throw new Error('No refresh token');

      const response = await axios.post('/api/v1/auth/refresh', {
        refresh_token: refreshToken
      });

      const { access_token, refresh_token } = response.data.data;
      setAccessToken(access_token);
      localStorage.setItem('access_token', access_token);
      localStorage.setItem('refresh_token', refresh_token);
      
      return access_token;
    } catch (error) {
      // Token refresh failed - force logout
      localStorage.removeItem('access_token');
      localStorage.removeItem('refresh_token');
      setAccessToken(null);
      throw error;
    } finally {
      setIsRefreshing(false);
    }
  }, [isRefreshing]);

  // Axios interceptor for automatic token refresh
  useEffect(() => {
    const interceptor = axios.interceptors.response.use(
      (response) => response,
      async (error) => {
        const originalRequest = error.config;
        
        if (error.response?.status === 401 && !originalRequest._retry) {
          originalRequest._retry = true;
          
          try {
            const newToken = await refreshAccessToken();
            originalRequest.headers.Authorization = `Bearer ${newToken}`;
            return axios(originalRequest);
          } catch (refreshError) {
            return Promise.reject(refreshError);
          }
        }
        
        return Promise.reject(error);
      }
    );

    return () => axios.interceptors.response.eject(interceptor);
  }, [refreshAccessToken]);

  return { accessToken, setAccessToken, refreshAccessToken };
}
```

### React Query - Token Refresh

```typescript
const queryClient = useQueryClient();

const refreshMutation = useMutation({
  mutationFn: (refreshToken: string) => refreshTokenMobile(refreshToken),
  onSuccess: (data) => {
    localStorage.setItem('access_token', data.data.access_token);
    localStorage.setItem('refresh_token', data.data.refresh_token);
    // Retry failed queries with new token
    queryClient.refetchQueries();
  },
  onError: () => {
    // Clear storage and redirect to login
    localStorage.clear();
    window.location.href = '/login';
  },
});
```

### Token Utility Functions

```typescript
// Decode JWT to get expiry time
function decodeToken(token: string): { exp: number; iat: number } | null {
  try {
    const base64Url = token.split('.')[1];
    const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/');
    return JSON.parse(atob(base64));
  } catch {
    return null;
  }
}

// Check if token is expired
function isTokenExpired(token: string, bufferSeconds = 300): boolean {
  const decoded = decodeToken(token);
  if (!decoded) return true;
  
  const now = Math.floor(Date.now() / 1000);
  return decoded.exp - now < bufferSeconds;
}

// Get time until token expires
function getTokenExpirySeconds(token: string): number {
  const decoded = decodeToken(token);
  if (!decoded) return 0;
  
  const now = Math.floor(Date.now() / 1000);
  return decoded.exp - now;
}
```

## Security Considerations

1. **Token Rotation**: Refresh tokens are rotated on each use to prevent token reuse attacks.

2. **HttpOnly Cookies (Web)**: For web clients, refresh tokens are stored in HttpOnly cookies to prevent XSS attacks.

3. **Secure Cookies**: Cookies are marked as Secure (HTTPS only) and SameSite=Strict.

4. **Token Invalidation**: Refresh tokens are invalidated when:
   - User logs out
   - Password is changed
   - Account status changes
   - Token version is incremented (role change)

5. **Short Access Token Lifespan**: Access tokens expire after 15 minutes to limit exposure if compromised.

---

## API Base URL
- **Development**: `http://localhost:8080`
- **Production**: Configure via environment variable

## Rate Limiting
The `/api/v1/auth/refresh` endpoint has rate limiting enabled. Excessive requests will return `429 Too Many Requests`.
