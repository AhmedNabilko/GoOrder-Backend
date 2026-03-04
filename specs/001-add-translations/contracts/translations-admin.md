# API Contract: Translation Management (Admin)

**Feature**: `001-add-translations`  
**Base path**: `/api/v1/translations`  
**Auth**: All endpoints require `Authorization: Bearer <token>` with role `admin`  
**Response envelope**: Standard `responses.Response` (`success`, `message`, `data`, `error`)

---

## Shared Types

### `TranslationResponse`
```json
{
  "id": "uuid",
  "key": "auth.invalid_credentials",
  "en": "Invalid credentials",
  "ar": "بيانات الاعتماد غير صالحة",
  "category": "auth",
  "created_at": "2026-03-04T12:00:00Z",
  "updated_at": "2026-03-04T12:00:00Z"
}
```

### `CreateTranslationRequest`
```json
{
  "key": "auth.invalid_credentials",
  "en": "Invalid credentials",
  "ar": "بيانات الاعتماد غير صالحة",
  "category": "auth"
}
```
Validation: `key` required, unique, max 255; `en` required; `ar` required; `category` optional, oneof: `auth validation error notification general`.

### `UpdateTranslationRequest`
```json
{
  "en": "Invalid credentials",
  "ar": "بيانات الاعتماد غير صالحة",
  "category": "auth"
}
```
Validation: at least one field required; same constraints as create.

---

## Endpoints

### `GET /api/v1/translations`

List all translation entries. Supports optional `?category=` filter and `?page=`/`?limit=` pagination.

**Request**
```
GET /api/v1/translations?category=auth&page=1&limit=20
Authorization: Bearer <admin-token>
```

**Response 200**
```json
{
  "success": true,
  "message": "Translations retrieved",
  "data": [
    {
      "id": "...",
      "key": "auth.invalid_credentials",
      "en": "Invalid credentials",
      "ar": "بيانات الاعتماد غير صالحة",
      "category": "auth",
      "created_at": "...",
      "updated_at": "..."
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 42,
    "total_pages": 3
  }
}
```

**Response 403** — non-admin caller
```json
{
  "success": false,
  "error": { "code": "FORBIDDEN", "message": "Insufficient permissions" }
}
```

---

### `POST /api/v1/translations`

Create a new translation entry.

**Request**
```
POST /api/v1/translations
Authorization: Bearer <admin-token>
Content-Type: application/json

{
  "key": "order.confirmed",
  "en": "Order confirmed",
  "ar": "تم تأكيد الطلب",
  "category": "general"
}
```

**Response 201**
```json
{
  "success": true,
  "message": "Translation created",
  "data": { "id": "...", "key": "order.confirmed", "en": "Order confirmed", "ar": "تم تأكيد الطلب", "category": "general", "created_at": "...", "updated_at": "..." }
}
```

**Response 409** — key already exists
```json
{
  "success": false,
  "error": { "code": "CONFLICT", "message": "Translation key already exists" }
}
```

**Response 422** — validation failure
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": { "key": "This field is required", "ar": "This field is required" }
  }
}
```

---

### `PUT /api/v1/translations/:key`

Update an existing translation entry by its key (dot-notation key, URL-encoded if needed).

**Request**
```
PUT /api/v1/translations/order.confirmed
Authorization: Bearer <admin-token>
Content-Type: application/json

{
  "en": "Order has been confirmed",
  "ar": "تم تأكيد طلبك"
}
```

**Response 200**
```json
{
  "success": true,
  "message": "Translation updated",
  "data": { "id": "...", "key": "order.confirmed", "en": "Order has been confirmed", "ar": "تم تأكيد طلبك", "category": "general", "created_at": "...", "updated_at": "..." }
}
```

**Response 404** — key not found
```json
{
  "success": false,
  "error": { "code": "NOT_FOUND", "message": "Translation not found" }
}
```

---

### `DELETE /api/v1/translations/:key`

Soft-delete a translation entry. Consuming code returns the key string as fallback after deletion (FR-008).

**Request**
```
DELETE /api/v1/translations/order.confirmed
Authorization: Bearer <admin-token>
```

**Response 204** — no body

**Response 404** — key not found
```json
{
  "success": false,
  "error": { "code": "NOT_FOUND", "message": "Translation not found" }
}
```

---

## Language Resolution Behavior (informational)

All endpoints in the system (not just this module) resolve the response language using:

```
Priority 1: ?lang=en|ar         (query param)
Priority 2: Accept-Language: ar  (header, primary tag extracted)
Priority 3: user_preferences.language  (authenticated user's saved preference)
Priority 4: "en"                 (default)
```

The resolved language is stored in `c.Locals("lang")` by `I18nMiddleware` and used by response helpers.
