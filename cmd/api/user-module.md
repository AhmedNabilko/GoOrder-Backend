---

# Feature Specification: List Users (Paginated & Searchable)

## 1. Overview
This specification details the addition of a new endpoint to the User module that allows authorized personnel to retrieve a paginated list of all users within the GoOrder system. The endpoint includes robust filtering and search capabilities to query users by Name, Email, or Phone number.

## 2. API Endpoint Definition

| Attribute | Details |
| :--- | :--- |
| **Method** | `GET` |
| **Endpoint** | `/api/v1/users` |
| **Module** | `User` |
| **Authentication** | Required (`Bearer` Token) |
| **Authorization** | `Admin` role only |

## 3. Request Contract

### 3.1. Query Parameters (`dto/user_dto.go`)
The endpoint will accept the following query parameters to handle pagination and searching. 

| Parameter | Type | Required | Default | Description | Validation Rules |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `page` | Integer | No | `1` | The page number to retrieve. | `min=1` |
| `limit` | Integer | No | `20` | Number of records per page. | `min=1`, `max=100` |
| `search` | String | No | `null` | General search term matching `FirstName`, `LastName`, `Email`, or `Phone`. | `omitempty,max=100` |
| `email` | String | No | `null` | Exact or partial match for email. | `omitempty,email\|max=100` |
| `phone` | String | No | `null` | Exact or partial match for phone. | `omitempty,max=20` |
| `name` | String | No | `null` | Partial match for first or last name. | `omitempty,max=100` |
| `role` | String | No | `null` | Filter by user role. | `omitempty,oneof=Customer StoreOwner Driver Admin` |
| `status`| String | No | `null` | Filter by account status. | `omitempty,oneof=Active Inactive Suspended Pending` |

## 4. Response Contract

### 4.1. Success Response (`200 OK`)
The response will utilize a standard paginated wrapper containing metadata and an array of sanitized user data (`UserResponse` DTO).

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
        "role": "Customer",
        "status": "Active",
        "is_email_verified": true,
        "is_phone_verified": true,
        "avatar": "https://storage.provider.com/avatars/john.jpg",
        "language": "en",
        "created_at": "2026-03-20T14:30:00Z"
      }
    ]
  }
}
```

### 4.2. Error Responses
* **`401 Unauthorized`**: Missing or invalid Bearer token.
* **`403 Forbidden`**: The authenticated user does not have the `Admin` role.
* **`400 Bad Request`**: Invalid query parameters (e.g., `page=-1` or `limit=500`).

## 5. Architectural Implementation Updates

### 5.1. Data Transfer Objects (`internal/modules/user/dto/user_dto.go`)
Create the following structs to handle the request and response cleanly:
```go
// UserListQueryRequest handles incoming query parameters
type UserListQueryRequest struct {
    Page   int    `query:"page" validate:"omitempty,min=1"`
    Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
    Search string `query:"search" validate:"omitempty,max=100"`
    Email  string `query:"email" validate:"omitempty,max=100"`
    Phone  string `query:"phone" validate:"omitempty,max=20"`
    Name   string `query:"name" validate:"omitempty,max=100"`
    Role   string `query:"role" validate:"omitempty,oneof=Customer StoreOwner Driver Admin"`
    Status string `query:"status" validate:"omitempty,oneof=Active Inactive Suspended Pending"`
}

// PaginatedUserResponse wraps the user list with pagination metadata
type PaginatedUserResponse struct {
    Metadata PaginationMeta  `json:"metadata"`
    Users    []UserResponse  `json:"users"`
}

type PaginationMeta struct {
    CurrentPage int   `json:"current_page"`
    PageSize    int   `json:"page_size"`
    TotalItems  int64 `json:"total_items"`
    TotalPages  int   `json:"total_pages"`
    HasNext     bool  `json:"has_next"`
    HasPrevious bool  `json:"has_previous"`
}
```

### 5.2. Repository Layer (`internal/modules/user/repository/user_repository.go`)
Add a new method to handle the database querying with dynamic filtering and offset/limit logic.
* **Method Signature:** `FindAll(ctx context.Context, req dto.UserListQueryRequest) ([]models.User, int64, error)`
* **Query Logic:** * Apply `LIMIT` and `OFFSET` based on `Page` and `Limit`.
    * If `Search` is provided, use a grouping condition: `(first_name ILIKE %search% OR last_name ILIKE %search% OR email ILIKE %search% OR phone LIKE %search%)`.
    * Apply individual filters (`Email`, `Phone`, `Name`, `Role`, `Status`) if provided.
    * Ensure the query respects soft deletes (exclude `DeletedAt IS NOT NULL`).

### 5.3. Service Layer (`internal/modules/user/service/user_service.go`)
Add the business logic wrapper:
* **Method Signature:** `ListUsers(ctx context.Context, req dto.UserListQueryRequest) (*dto.PaginatedUserResponse, error)`
* **Responsibilities:**
    * Set default values for `Page` (1) and `Limit` (20) if they are 0.
    * Call `user_repository.FindAll`.
    * Calculate `TotalPages`, `HasNext`, and `HasPrevious`.
    * Map the returned `[]models.User` to `[]dto.UserResponse` to ensure sensitive fields (like `PasswordHash` and `FCMToken`) are stripped out.

### 5.4. Handler Layer (`internal/modules/user/handlers/user_handler.go`)
Create the HTTP handler function:
* **Method Signature:** `ListUsers(w http.ResponseWriter, r *http.Request)`
* **Responsibilities:**
    * Extract and authorize the user from the context (verify `Admin` role).
    * Parse query parameters into `UserListQueryRequest`.
    * Validate the request using the validation framework.
    * Call `user_service.ListUsers`.
    * Return the JSON response.

## 6. Security & Performance Considerations
1.  **Index Utilization:** Ensure database indexes exist on `email`, `phone`, `first_name`, and `last_name` to prevent slow full-table scans during wildcard searches.
2.  **Max Limit Cap:** The hard cap of `max=100` on the `limit` query parameter strictly prevents malicious actors (even compromised admins) from requesting the entire database into memory, avoiding Out-Of-Memory (OOM) crashes.
3.  **Data Privacy:** Strict enforcement of DTO mapping ensures `PasswordHash`, `FCMToken`, and `TokenVersion` never leak in the paginated response.

---
