# Data Model: List Users (Paginated & Searchable)

This document describes the data structures used by the feature. No new database tables are required — the feature reuses the existing `users` table.

---

## 1. Request DTOs

### UserListQueryRequest

Handles incoming query parameters for the list endpoint.

```go
type UserListQueryRequest struct {
    Page   int    `query:"page" validate:"omitempty,min=1"`
    Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
    Search string `query:"search" validate:"omitempty,max=100"`
    Email  string `query:"email" validate:"omitempty,max=100"`
    Phone  string `query:"phone" validate:"omitempty,max=20"`
    Name   string `query:"name" validate:"omitempty,max=100"`
    Role   string `query:"role" validate:"omitempty,oneof=customer store_owner driver admin"`
    Status string `query:"status" validate:"omitempty,oneof=active inactive suspended pending"`
}
```

**Validation Rules:**
- `page`: Optional, defaults to 1, minimum 1
- `limit`: Optional, defaults to 20, minimum 1, maximum 100
- `search`: Optional, max 100 characters, matches first_name, last_name, email, phone
- `email`: Optional, max 100 characters, partial match
- `phone`: Optional, max 20 characters, partial match
- `name`: Optional, max 100 characters, matches first_name OR last_name
- `role`: Optional, exact match from enum
- `status`: Optional, exact match from enum

---

## 2. Response DTOs

### UserResponse

Sanitized user object for API responses (excludes sensitive fields).

```go
type UserResponse struct {
    ID              uuid.UUID `json:"id"`
    Email           string    `json:"email"`
    FirstName       string    `json:"first_name"`
    LastName        string    `json:"last_name"`
    Phone           *string   `json:"phone,omitempty"`
    Role            string    `json:"role"`
    Status          string    `json:"status"`
    EmailVerified   bool      `json:"email_verified"`
    Avatar          *string   `json:"avatar,omitempty"`
    Language        string    `json:"language"`
    CreatedAt       time.Time `json:"created_at"`
}
```

### PaginatedUserResponse

Paginated wrapper containing metadata and user list.

```go
type PaginatedUserResponse struct {
    Metadata PaginationMeta `json:"metadata"`
    Users    []UserResponse `json:"users"`
}
```

### PaginationMeta

Pagination metadata for client-side navigation.

```go
type PaginationMeta struct {
    CurrentPage int   `json:"current_page"`
    PageSize    int   `json:"page_size"`
    TotalItems  int64 `json:"total_items"`
    TotalPages  int   `json:"total_pages"`
    HasNext     bool  `json:"has_next"`
    HasPrevious bool  `json:"has_previous"`
}
```

---

## 3. Database Schema (Existing)

The feature reuses the existing `users` table.

### users

| Column | Type | Constraints | Description |
|---|---|---|---|
| id | UUID | PRIMARY KEY, DEFAULT gen_random_uuid() | User ID |
| email | VARCHAR(255) | UNIQUE, NOT NULL | Email address |
| phone | VARCHAR(20) | UNIQUE | Phone number (E.164 format) |
| password_hash | VARCHAR(255) | NOT NULL | Bcrypt hash (never exposed) |
| first_name | VARCHAR(100) | NOT NULL | First name |
| last_name | VARCHAR(100) | NOT NULL | Last name |
| role | VARCHAR(20) | NOT NULL, INDEX | Role (customer, store_owner, driver, admin) |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'pending' | Account status |
| provider | VARCHAR(20) | NOT NULL, DEFAULT 'local' | Auth provider |
| provider_id | VARCHAR(255) | NULL | OAuth provider ID |
| email_verified | BOOLEAN | NOT NULL, DEFAULT false | Email verified |
| phone_verified | BOOLEAN | NOT NULL, DEFAULT false | Phone verified |
| avatar | VARCHAR(500) | NULL | S3 avatar URL |
| date_of_birth | TIMESTAMP | NULL | Date of birth |
| gender | VARCHAR(10) | NULL | Gender |
| street | VARCHAR(255) | NULL | Street address |
| city | VARCHAR(100) | NULL | City |
| state | VARCHAR(100) | NULL | State/Province |
| postal_code | VARCHAR(20) | NULL | Postal code |
| country | VARCHAR(100) | NULL | Country |
| latitude | DOUBLE PRECISION | NULL | Latitude |
| longitude | DOUBLE PRECISION | NULL | Longitude |
| language | VARCHAR(10) | NOT NULL, DEFAULT 'en' | Preferred language |
| fcm_token | VARCHAR(500) | NULL | Firebase Cloud Messaging token (never exposed) |
| last_login_at | TIMESTAMP | NULL | Last login timestamp |
| token_version | INTEGER | NOT NULL, DEFAULT 1 | Token version for invalidation |
| created_at | TIMESTAMP | NOT NULL, DEFAULT now() | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT now() | Update timestamp |
| deleted_at | TIMESTAMP | INDEX | Soft delete timestamp |

### Indexes (Existing/Required)

| Index | Columns | Purpose |
|---|---|---|
| users_email_idx | email | Fast email lookup |
| users_phone_idx | phone | Fast phone lookup |
| users_role_idx | role | Fast role filtering |
| users_first_name_idx | first_name | Fast name search |
| users_last_name_idx | last_name | Fast name search |

---

## 4. State Transitions

Not applicable — this is a read-only endpoint.

---

## 5. Enums

### UserRole

| Value | Description |
|---|---|
| customer | Regular customer |
| store_owner | Store owner |
| driver | Delivery driver |
| admin | System administrator |

### UserStatus

| Value | Description |
|---|---|
| active | Account active |
| inactive | Account inactive |
| suspended | Account suspended |
| pending | Account pending approval |

---

## 6. API Response Format

### Success (200 OK)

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

### Error Responses

| Status | Condition |
|---|---|
| 401 | Missing or invalid Bearer token |
| 403 | Authenticated user is not Admin |
| 400 | Invalid query parameters |

---

## 7. Implementation Checklist

- [ ] Add `UserListQueryRequest` struct to `internal/modules/user/dto/user_dto.go`
- [ ] Add `PaginatedUserResponse` and `PaginationMeta` structs to `internal/modules/user/dto/user_dto.go`
- [ ] Add `FindAll` method to `internal/modules/user/repository/user_repository.go`
- [ ] Add `ListUsers` method to `internal/modules/user/service/user_service.go`
- [ ] Add `ListUsers` handler to `internal/modules/user/handlers/user_handler.go`
- [ ] Add route `GET /api/v1/users` with `middleware.RequireAdmin()` in `internal/modules/user/routes.go`
- [ ] Add i18n keys for success message
- [ ] Verify/add database indexes on first_name, last_name
- [ ] Write unit tests for repository FindAll
- [ ] Write unit tests for service ListUsers
- [ ] Write integration test for endpoint
