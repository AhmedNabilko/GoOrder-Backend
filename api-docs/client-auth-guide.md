# Authentication Guide for Client Developers

## Overview

The API supports two client types with different token storage strategies:

| | Web | Mobile |
|---|---|---|
| Header required | `X-Client-Type: web` | `X-Client-Type: mobile` (or omit) |
| Refresh token delivery | HttpOnly cookie (automatic) | JSON response body |
| Access token delivery | JSON response body | JSON response body |

---

## Web Clients

### 1. Login / Register

Send the header `X-Client-Type: web` on every auth request.

```http
POST /api/v1/auth/login
X-Client-Type: web
Content-Type: application/json

{ "email": "user@example.com", "password": "password123" }

> You can also log in with `phone` instead of `email`, for example: `{ "phone": "+201001234567", "password": "password123" }`
```

**Response:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJ...",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": { ... }
  }
}
```

> The `refresh_token` is **not** in the JSON. It is set automatically as an HttpOnly cookie by the server. You cannot and should not read it from JavaScript.

### 2. Store the access token in memory only

```js
let accessToken = null;

async function login(credentials) {
  const res = await fetch('/api/v1/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-Client-Type': 'web' },
    body: JSON.stringify(credentials),
    credentials: 'include', // required so the cookie is saved
  });
  const { data } = await res.json();
  accessToken = data.access_token;
}
```

> **Never** store the access token in `localStorage` or `sessionStorage`.

### 3. Call protected endpoints

```js
const res = await fetch('/api/v1/users/profile', {
  headers: { Authorization: `Bearer ${accessToken}` },
});
```

### 4. Refresh the access token (on page load or when you get 401)

```js
async function refreshAccessToken() {
  const res = await fetch('/api/v1/auth/refresh', {
    method: 'POST',
    headers: { 'X-Client-Type': 'web' },
    credentials: 'include', // sends the HttpOnly cookie automatically
  });
  if (!res.ok) {
    // Refresh token expired — redirect to login
    return null;
  }
  const { data } = await res.json();
  accessToken = data.access_token;
  return accessToken;
}
```

> No body needed. The server reads the refresh token from the cookie automatically.

### 5. Logout

```js
await fetch('/api/v1/auth/logout', {
  method: 'POST',
  headers: { Authorization: `Bearer ${accessToken}`, 'X-Client-Type': 'web' },
  credentials: 'include',
});
accessToken = null;
```

The server clears the cookie. The user is fully logged out.

---

## Mobile Clients (iOS / Android)

### 1. Login / Register

```http
POST /api/v1/auth/login
Content-Type: application/json

{ "phone": "+201001234567", "password": "password123" }

> You can also send `email` instead of `phone`, for example: `{ "email": "user@example.com", "password": "password123" }`
```

**Response:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJ...",
    "refresh_token": "eyJ...",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": { ... }
  }
}
```

> Store both tokens in the device's **secure storage** (iOS Keychain / Android Keystore). Never store them in plain files or shared preferences.

### 2. Call protected endpoints

```
Authorization: Bearer <access_token>
```

### 3. Refresh the access token

```http
POST /api/v1/auth/refresh
Content-Type: application/json

{ "refresh_token": "eyJ..." }
```

Save the new `access_token` and `refresh_token` from the response (tokens are rotated on every refresh).

### 4. Logout

```http
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
```

Delete both tokens from secure storage after a successful response.

---

## Token Lifetimes

| Token | Lifetime |
|---|---|
| Access token | 15 minutes |
| Refresh token | 7 days |

When the access token expires you will receive `401 Unauthorized`. Call the refresh endpoint to get a new one. If the refresh token is also expired, the user must log in again.
