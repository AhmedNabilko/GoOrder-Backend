# Implementation Plan: List Users (Paginated & Searchable)

**Branch**: `user-list-paginated` | **Date**: 2026-03-26 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `cmd/api/user-module.md`

---

## Summary

Implement a paginated, searchable user list endpoint at `/api/v1/users` accessible only by Admin users. The endpoint supports filtering by page, limit, search (name/email/phone), email, phone, name, role, and status. Uses existing User model and repository infrastructure with dynamic query building in GORM.

---

## Technical Context

**Language/Version**: Go 1.21+
**Primary Dependencies**: Fiber v2, GORM, go-playground/validator v10, google/uuid
**Storage**: PostgreSQL 15+ (existing `users` table)
**Testing**: Go test (colocated, table-driven), mock interfaces for DB
**Target Platform**: Linux server (Docker/Kubernetes)
**Project Type**: Web service (REST API module)
**Performance Goals**: Sub-second response for 10,000 users; limit cap prevents OOM
**Constraints**: All routes under `/api/v1`; BaseModel UUID PKs; soft deletes
**Scale/Scope**: 100 limit cap per request; pagination metadata included

---

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked post-design.*

| Principle | Status | Notes |
|---|---|---|
| I. Modular Monolith | ✅ PASS | Endpoint added to existing `internal/modules/user/` |
| II. Layered Design Boundary | ✅ PASS | handlers → service → repository → DB model. DTOs not in repository layer |
| III. Security-First | ✅ PASS | JWT-protected; Admin role check via middleware; DTO mapping strips sensitive fields |
| IV. Testing Standards | ✅ PASS | Tests colocated with source; table-driven for query scenarios |
| V. API & Code Standards | ✅ PASS | All routes `/api/v1/...`; responses.OK used; snake_case files |

No violations — Complexity Tracking table not required.

---

## Project Structure

### Documentation (this feature)

```text
specs/user-list-paginated/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md       # Phase 1 output
├── quickstart.md       # Phase 1 output
├── contracts/
│   └── user-list-api.md
└── tasks.md            # Phase 2 output (/speckit.tasks)
```

### Source Code (existing)

```text
internal/modules/user/
├── dto/
│   └── user_dto.go     # Add: UserListQueryRequest, PaginatedUserResponse, PaginationMeta
├── models/
│   └── user.go         # Existing: User, PublicUser, UserRole, UserStatus
├── repository/
│   └── user_repository.go  # Add: FindAll method
├── service/
│   └── user_service.go    # Add: ListUsers method
├── handlers/
│   └── user_handler.go   # Add: ListUsers handler
└── routes.go           # Add: GET /api/v1/users route with Admin middleware
```

---

## Phase 0: Research Summary

→ See [research.md](./research.md) for full findings.

All unknowns resolved:

| Unknown | Decision |
|---|---|
| Pagination logic | Page defaults to 1, limit defaults to 20; calculate offset = (page-1)*limit |
| Search query | ILIKE for case-insensitive on first_name, last_name, email; LIKE for phone |
| Individual filters | Apply AND logic; Email/Phone use ILIKE/LIKE partial match; Name uses first_name OR last_name ILIKE |
| Role/Status filter | Exact match on role, status enums |
| Soft deletes | GORM automatically excludes DeletedAt via `Where("deleted_at IS NULL")` |
| DTO mapping | Map `models.User` → `dto.UserResponse` to strip PasswordHash, FCMToken, TokenVersion |
| TotalPages calc | (totalItems + limit - 1) / limit |
| HasNext/HasPrevious | page < totalPages / page > 1 |

---

## Phase 1: Design

### Data Model

The feature reuses the existing `users` table with no schema changes required.

**User model** (existing at `internal/modules/user/models/user.go`):
- Fields: `id` (UUID), `email`, `phone`, `first_name`, `last_name`, `role`, `status`, `email_verified`, `phone_verified`, `avatar`, `language`, `created_at`, `updated_at`, `deleted_at`
- Sensitive fields to exclude from response: `password_hash`, `fcm_token`, `token_version`, `provider_id`, `last_login_at`, `date_of_birth`, `gender`, `street`, `city`, `state`, `postal_code`, `country`, `latitude`, `longitude`

### New DTOs

```go
// UserListQueryRequest handles incoming query parameters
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

// PaginatedUserResponse wraps the user list with pagination metadata
type PaginatedUserResponse struct {
    Metadata PaginationMeta `json:"metadata"`
    Users    []UserResponse `json:"users"`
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

### API Contracts

→ See [contracts/user-list-api.md](./contracts/user-list-api.md) for full specification.

**Endpoint:**

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/api/v1/users` | Admin only | List users with pagination and filtering |

**Query Parameters:**

| Parameter | Type | Required | Default | Validation |
|---|---|---|---|---|
| page | int | No | 1 | min=1 |
| limit | int | No | 20 | min=1, max=100 |
| search | string | No | - | max=100 |
| email | string | No | - | max=100 |
| phone | string | No | - | max=20 |
| name | string | No | - | max=100 |
| role | string | No | - | oneof=customer store_owner driver admin |
| status | string | No | - | oneof=active inactive suspended pending |

### Key Implementation Details

#### Repository Query (FindAll)

```go
func (r *UserRepository) FindAll(ctx context.Context, req dto.UserListQueryRequest) ([]*usermodels.User, int64, error) {
    query := r.db.Model(&usermodels.User{})

    // Apply filters
    if req.Search != "" {
        search := "%" + req.Search + "%"
        query = query.Where(
            "(first_name ILIKE ? OR last_name ILIKE ? OR email ILIKE ? OR phone LIKE ?)",
            search, search, search, search,
        )
    }
    if req.Email != "" {
        query = query.Where("email ILIKE ?", "%"+req.Email+"%")
    }
    if req.Phone != "" {
        query = query.Where("phone LIKE ?", "%"+req.Phone+"%")
    }
    if req.Name != "" {
        name := "%" + req.Name + "%"
        query = query.Where("first_name ILIKE ? OR last_name ILIKE ?", name, name)
    }
    if req.Role != "" {
        query = query.Where("role = ?", req.Role)
    }
    if req.Status != "" {
        query = query.Where("status = ?", req.Status)
    }

    // Count total
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    // Apply pagination
    offset := (req.Page - 1) * req.Limit
    if err := query.Offset(offset).Limit(req.Limit).Order("created_at DESC").Find(&users).Error; err != nil {
        return nil, 0, err
    }

    return users, total, nil
}
```

#### Service Logic (ListUsers)

```go
func (s *UserService) ListUsers(ctx context.Context, req dto.UserListQueryRequest) (*dto.PaginatedUserResponse, error) {
    // Set defaults
    if req.Page < 1 {
        req.Page = 1
    }
    if req.Limit < 1 {
        req.Limit = 20
    }
    if req.Limit > 100 {
        req.Limit = 100
    }

    users, total, err := s.userRepo.FindAll(ctx, req)
    if err != nil {
        return nil, err
    }

    // Map to response
    userResponses := make([]dto.UserResponse, 0, len(users))
    for _, u := range users {
        userResponses = append(userResponses, dto.UserResponse{
            ID:              u.ID,
            Email:           u.Email,
            FirstName:       u.FirstName,
            LastName:        u.LastName,
            Phone:           u.Phone,
            Role:            string(u.Role),
            Status:          string(u.Status),
            EmailVerified:   u.EmailVerified,
            Avatar:          u.Avatar,
            Language:        u.Language,
            CreatedAt:       u.CreatedAt,
        })
    }

    // Calculate pagination metadata
    totalPages := int(total) / req.Limit
    if int(total)%req.Limit > 0 {
        totalPages++
    }

    return &dto.PaginatedUserResponse{
        Metadata: dto.PaginationMeta{
            CurrentPage: req.Page,
            PageSize:    req.Limit,
            TotalItems:  total,
            TotalPages:  totalPages,
            HasNext:     req.Page < totalPages,
            HasPrevious: req.Page > 1,
        },
        Users: userResponses,
    }, nil
}
```

#### Handler (ListUsers)

```go
// ListUsers godoc
// @Summary      List users (admin only)
// @Description  Returns a paginated list of all users in the system. Admin role required.
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Response language (en or ar)" default(en)
// @Param        page    query int    false "Page number (default: 1)"
// @Param        limit   query int    false "Items per page (default: 20, max: 100)"
// @Param        search  query string false "Search by name, email, or phone"
// @Param        email   query string false "Filter by email (partial match)"
// @Param        phone   query string false "Filter by phone (partial match)"
// @Param        name    query string false "Filter by name (partial match)"
// @Param        role    query string false "Filter by role (customer, store_owner, driver, admin)"
// @Param        status  query string false "Filter by status (active, inactive, suspended, pending)"
// @Success      200 {object} responses.Response{data=dto.PaginatedUserResponse}
// @Failure      401 {object} responses.ErrorResponse
// @Failure      403 {object} responses.ErrorResponse
// @Failure      400 {object} responses.ErrorResponse
// @Router       /api/v1/users [get]
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
    lang := getLang(c)

    var req dto.UserListQueryRequest
    if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
        return err
    }

    result, err := h.userService.ListUsers(c.Context(), req)
    if err != nil {
        if appErr, ok := err.(*errors.AppError); ok {
            return responses.I18nError(c, appErr, lang)
        }
        return responses.I18nError(c, errors.InternalServerError("Failed to list users", err), lang)
    }

    return responses.OK(c, i18n.T(lang, "users.fetched"), result)
}
```

#### Route Registration

```go
// In routes.go
users.Get("", middleware.RequireAdmin(), handler.ListUsers)
```

---

## Cross-Module Dependencies

| Dependency | Direction | Interface Used |
|---|---|---|
| common/errors | user → common | `AppError`, error constructors |
| common/responses | user → common | `responses.OK`, `responses.I18nError` |
| common/validators | user → common | `validators.ValidateRequestI18n` |
| common/contextutil | user → common | `contextutil.GetLang(c)` |
| middleware | user → middleware | `middleware.RequireAdmin()` |
| pkg/i18n | user → pkg | `i18n.T(lang, key)` |

No new modules or database tables required.

---

## i18n Keys

**Success Message Keys:**

| Key | English | Arabic |
|---|---|---|
| `users.fetched` | Users retrieved successfully | تم استرجاع المستخدمين بنجاح |

**Handler Usage Pattern:**

```go
return responses.OK(c, i18n.T(lang, "users.fetched"), result)
```

---

## Swagger Documentation

Run after implementation:

```bash
swag init -g cmd/api/main.go --output docs
```

The Swagger UI is served at `http://localhost:8080/swagger/index.html`.

---

## Quickstart

See [quickstart.md](./quickstart.md) for local dev setup.
