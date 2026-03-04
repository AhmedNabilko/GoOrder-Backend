# API Contract: User Preferences

**Feature**: `001-add-translations`  
**Base path**: `/api/v1/users/preferences`  
**Auth**: All endpoints require `Authorization: Bearer <token>` (any authenticated role)  
**Response envelope**: Standard `responses.Response` (`success`, `message`, `data`, `error`)

---

## Shared Types

### `UserPreferenceResponse`
```json
{
  "id": "uuid",
  "user_id": "uuid",
  "language": "ar",
  "timezone": "Africa/Cairo",
  "currency": "EGP",
  "created_at": "2026-03-04T12:00:00Z",
  "updated_at": "2026-03-04T12:00:00Z"
}
```

### `UpdatePreferenceRequest`
```json
{
  "language": "ar",
  "timezone": "Africa/Cairo",
  "currency": "EGP"
}
```
Validation: all fields optional on update; `language` oneof `en ar`; `timezone` max 50 chars; `currency` max 10 chars.

---

## Endpoints

### `GET /api/v1/users/preferences`

Retrieve the authenticated user's preferences. Returns defaults if no preference record exists yet.

**Request**
```
GET /api/v1/users/preferences
Authorization: Bearer <token>
```

**Response 200**
```json
{
  "success": true,
  "message": "Preferences retrieved",
  "data": {
    "id": "...",
    "user_id": "...",
    "language": "en",
    "timezone": "UTC",
    "currency": "USD",
    "created_at": "...",
    "updated_at": "..."
  }
}
```

**Note**: If no `user_preferences` record exists for the user yet, a default record is returned (not persisted) with `language: "en"`, `timezone: "UTC"`, `currency: "USD"`.

**Response 401** — missing/invalid token
```json
{
  "success": false,
  "error": { "code": "UNAUTHORIZED", "message": "Missing authorization header" }
}
```

---

### `PUT /api/v1/users/preferences`

Create or update the authenticated user's preferences (upsert). Partial updates are supported — only provided fields are changed.

**Request**
```
PUT /api/v1/users/preferences
Authorization: Bearer <token>
Content-Type: application/json

{
  "language": "ar"
}
```

**Response 200**
```json
{
  "success": true,
  "message": "Preferences updated",
  "data": {
    "id": "...",
    "user_id": "...",
    "language": "ar",
    "timezone": "UTC",
    "currency": "USD",
    "created_at": "...",
    "updated_at": "..."
  }
}
```

**Response 422** — invalid language value
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": { "Language": "Invalid value" }
  }
}
```

**Response 401** — missing/invalid token
```json
{
  "success": false,
  "error": { "code": "UNAUTHORIZED", "message": "Missing authorization header" }
}
```

---

## Behavior Notes

- **Upsert**: `PUT` creates the preference record if it doesn't exist, or updates it if it does. There is no separate `POST` endpoint.
- **Partial update**: Only fields present in the request body are updated. Omitted fields retain their current values.
- **Effect on language resolution**: Once saved, the language preference is automatically applied to all subsequent requests made by the user without a `?lang=` query parameter or `Accept-Language` header override.
- **Guest users**: No preference endpoint is available for unauthenticated users. Guests must use `?lang=` or `Accept-Language` per-request.
