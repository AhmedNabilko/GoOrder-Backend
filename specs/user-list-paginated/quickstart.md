# Quickstart: List Users (Paginated & Searchable)

This guide helps developers get started with implementing and testing the List Users endpoint.

---

## 1. Prerequisites

- Go 1.21+
- PostgreSQL 15+
- Redis (optional)
- Docker & Docker Compose (for local dev)

---

## 2. Local Development Setup

### 2.1. Start Dependencies

```bash
make docker-up
```

### 2.2. Run Migrations

```bash
make migrate-up
```

### 2.3. Start Application

```bash
make dev
```

The API runs at `http://localhost:8080`

---

## 3. Testing the Endpoint

### 3.1. Get Admin Token

First, obtain a valid JWT token for an admin user:

```bash
# Login as admin (adjust credentials)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com", "password": "password123"}'
```

Response:
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "...",
    "token_type": "Bearer",
    "expires_in": 900
  }
}
```

### 3.2. List Users

```bash
curl -X GET "http://localhost:8080/api/v1/users?page=1&limit=20" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -H "Accept-Language: en"
```

### 3.3. List Users with Filters

```bash
# Filter by role
curl -X GET "http://localhost:8080/api/v1/users?role=driver&status=active" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Search by name
curl -X GET "http://localhost:8080/api/v1/users?search=john" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"

# Combined filters
curl -X GET "http://localhost:8080/api/v1/users?page=1&limit=10&role=admin&status=active" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### 3.4. Expected Response

```json
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": {
    "metadata": {
      "current_page": 1,
      "page_size": 20,
      "total_items": 5,
      "total_pages": 1,
      "has_next": false,
      "has_previous": false
    },
    "users": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "first_name": "Admin",
        "last_name": "User",
        "email": "admin@example.com",
        "phone": null,
        "role": "admin",
        "status": "active",
        "email_verified": true,
        "avatar": null,
        "language": "en",
        "created_at": "2026-03-20T14:30:00Z"
      }
    ]
  }
}
```

---

## 4. Error Scenarios

### 4.1. Unauthorized (401)

```bash
curl -X GET "http://localhost:8080/api/v1/users"
```

Response:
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

### 4.2. Forbidden (403)

```bash
# Use a non-admin token
curl -X GET "http://localhost:8080/api/v1/users" \
  -H "Authorization: Bearer CUSTOMER_TOKEN"
```

Response:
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

### 4.3. Invalid Parameters (400)

```bash
curl -X GET "http://localhost:8080/api/v1/users?page=-1&limit=500" \
  -H "Authorization: Bearer ADMIN_TOKEN"
```

Response:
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

## 5. Running Tests

### 5.1. Unit Tests

```bash
go test -v ./internal/modules/user/...
```

### 5.2. Specific Test

```bash
go test -v -run TestUserService_ListUsers ./internal/modules/user/service/
```

### 5.3. With Coverage

```bash
go test -v -cover ./internal/modules/user/...
```

---

## 6. Code Implementation Order

If implementing from scratch:

1. **DTOs** — Add to `internal/modules/user/dto/user_dto.go`
2. **Repository** — Add `FindAll` to `internal/modules/user/repository/user_repository.go`
3. **Service** — Add `ListUsers` to `internal/modules/user/service/user_service.go`
4. **Handler** — Add `ListUsers` to `internal/modules/user/handlers/user_handler.go`
5. **Route** — Add route in `internal/modules/user/routes.go`
6. **i18n** — Add keys to locale files

---

## 7. Swagger Docs

After implementation, regenerate Swagger docs:

```bash
swag init -g cmd/api/main.go --output docs
```

Access Swagger UI at: `http://localhost:8080/swagger/index.html`

---

## 8. Troubleshooting

### Issue: "Missing index on first_name/last_name"

**Solution**: Add indexes via migration:
```sql
CREATE INDEX IF NOT EXISTS idx_users_first_name ON users(first_name);
CREATE INDEX IF NOT EXISTS idx_users_last_name ON users(last_name);
```

### Issue: "Soft-deleted users appearing"

**Solution**: GORM automatically filters `deleted_at IS NULL` when using the model. Ensure `FindAll` uses `r.db.Model(&usermodels.User{})` without `Unscoped()`.

### Issue: "Search slow with large dataset"

**Solution**: 
- Verify indexes exist
- Consider adding full-text search with GIN index for post-MVP
- Limit result set with max=100

---

## 9. Related Documentation

- [Feature Spec](../spec.md)
- [Data Model](./data-model.md)
- [API Contract](./contracts/user-list-api.md)
- [Research](./research.md)
