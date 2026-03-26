# API Contract: List Users (Paginated & Searchable)

---

## 1. Overview

**Endpoint**: `GET /api/v1/users`
**Authentication**: Bearer Token (required)
**Authorization**: Admin role only
**Module**: User
**Description**: Returns a paginated, filterable list of all users in the system.

---

## 2. Request

### 2.1. Query Parameters

| Parameter | Type | Required | Default | Validation | Description |
|---|---|---|---|---|---|
| `page` | integer | No | `1` | `min=1` | Page number |
| `limit` | integer | No | `20` | `min=1, max=100` | Records per page |
| `search` | string | No | `null` | `max=100` | Search by first_name, last_name, email, phone |
| `email` | string | No | `null` | `max=100` | Filter by email (partial match) |
| `phone` | string | No | `null` | `max=20` | Filter by phone (partial match) |
| `name` | string | No | `null` | `max=100` | Filter by name (first or last) |
| `role` | string | No | `null` | `oneof=customer store_owner driver admin` | Filter by role |
| `status` | string | No | `null` | `oneof=active inactive suspended pending` | Filter by status |

### 2.2. Headers

| Header | Required | Default | Description |
|---|---|---|---|
| `Authorization` | Yes | - | Bearer token |
| `Accept-Language` | No | `en` | Response language (`en` or `ar`) |

### 2.3. Example Request

```http
GET /api/v1/users?page=1&limit=20&role=driver&status=active HTTP/1.1
Host: api.goorder.com
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Accept-Language: en
```

---

## 3. Response

### 3.1. Success (200 OK)

```json
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": {
    "metadata": {
      "current_page": 1,
      "page_size": 20,
      "total_items": 145,
      "total_pages": 8,
      "has_next": true,
      "has_previous": false
    },
    "users": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "first_name": "John",
        "last_name": "Doe",
        "email": "john.doe@example.com",
        "phone": "+1234567890",
        "role": "customer",
        "status": "active",
        "email_verified": true,
        "avatar": "https://storage.provider.com/avatars/john.jpg",
        "language": "en",
        "created_at": "2026-03-20T14:30:00Z"
      }
    ]
  }
}
```

**Schema**:

- `success` (boolean): Always `true` for success
- `message` (string): Localized success message
- `data.metadata` (object): Pagination metadata
  - `current_page` (integer): Current page number
  - `page_size` (integer): Items per page
  - `total_items` (integer): Total matching records
  - `total_pages` (integer): Total pages available
  - `has_next` (boolean): True if more pages exist
  - `has_previous` (boolean): True if not on first page
- `data.users` (array): Array of user objects
  - `id` (string, UUID): User ID
  - `first_name` (string): First name
  - `last_name` (string): Last name
  - `email` (string): Email address
  - `phone` (string, nullable): Phone number
  - `role` (string): User role
  - `status` (string): Account status
  - `email_verified` (boolean): Email verified flag
  - `avatar` (string, nullable): Avatar URL
  - `language` (string): Preferred language
  - `created_at` (string, ISO8601): Creation timestamp

### 3.2. Error Responses

#### 401 Unauthorized

Missing or invalid authentication token.

```json
{
  "success": false,
  "message": "Unauthorized",
  "error": {
    "code": "unauthorized",
    "message": "Missing or invalid authentication token"
  }
}
```

#### 403 Forbidden

Authenticated user is not an admin.

```json
{
  "success": false,
  "message": "Forbidden",
  "error": {
    "code": "forbidden",
    "message": "Admin access required"
  }
}
```

#### 400 Bad Request

Invalid query parameters.

```json
{
  "success": false,
  "message": "Bad Request",
  "error": {
    "code": "validation_error",
    "message": "Invalid parameters",
    "details": [
      { "field": "page", "error": "must be >= 1" },
      { "field": "limit", "error": "must be <= 100" }
    ]
  }
}
```

---

## 4. Query Behavior

### 4.1. Search Parameter

The `search` parameter performs a case-insensitive search across:
- `first_name`
- `last_name`
- `email`
- `phone`

Example: `search=john` matches "John", "Johnny", "john@example.com"

### 4.2. Filter Combination

Filters are combined with AND logic:
- `role=driver AND status=active` returns active drivers
- `search=john AND status=active` returns active users named John

### 4.3. Pagination

- Offset calculated as: `(page - 1) * limit`
- If page > total_pages, returns empty array
- Default limit is 20, maximum is 100

---

## 5. Security Considerations

1. **Admin-only access**: Requires Admin role
2. **Hard limit cap**: Prevents OOM attacks via limit=100000
3. **No sensitive data exposure**: Password, FCM token, token version never returned
4. **Soft delete respect**: Deleted users excluded from results

---

## 6. Rate Limiting

Standard rate limiting applies (configurable per deployment).

---

## 7. Version History

| Version | Date | Changes |
|---|---|---|
| 1.0.0 | 2026-03-26 | Initial specification |
