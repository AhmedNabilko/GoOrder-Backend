# GoOrder Backend Project Report

## 1. Project Overview

**GoOrder** is a multi-role food delivery platform backend API built with Go (Golang). It serves as the backend for a food delivery application similar to Uber Eats or Talabat, supporting multiple user roles (customers, store owners, drivers, admins) with full bilingual support (English and Arabic).

### Core Features
- Multi-role authentication (Customer, Store Owner, Driver, Admin)
- Store management with menu items, categories, and images
- Geospatial queries for delivery zone checking
- Multi-language support (English/Arabic) with fallback
- OAuth2 integration (Google, Facebook)
- Session-based authentication with JWT tokens
- Image upload to AWS S3/Cloudflare R2

---

## 2. Tech Stack

| Component | Technology |
|-----------|------------|
| **Language** | Go 1.21+ |
| **HTTP Framework** | Fiber v2 |
| **ORM** | GORM |
| **Database** | PostgreSQL 15+ |
| **Cache/Sessions** | Redis |
| **Validation** | go-playground/validator v10 |
| **Logging** | zerolog |
| **Configuration** | Viper |
| **JWT** | Custom implementation |
| **OAuth** | Custom Google/Facebook implementations |
| **File Storage** | AWS S3 / Cloudflare R2 |
| **API Documentation** | Swagger (swaggo) |
| **Migration Tool** | goose |

---

## 3. Architecture

The project follows a **Modular Monolith** architecture with clear separation of concerns:

```
cmd/api/main.go           # Entry point
internal/
├── common/              # Shared utilities
│   ├── models/          # Base models
│   ├── errors/          # Error handling
│   ├── responses/       # HTTP response helpers
│   ├── validators/     # Validation helpers
│   ├── contextutil/    # Context utilities
│   └── geo/            # Geospatial utilities
├── config/             # Configuration management
├── database/           # Database connection
├── middleware/         # HTTP middleware
│   ├── auth.go         # JWT authentication
│   ├── rbac.go         # Role-based access control
│   ├── ratelimit.go    # Rate limiting
│   ├── i18n.go         # Internationalization
│   └── request_logger.go
├── modules/            # Feature modules
│   ├── auth/           # Authentication & OAuth
│   ├── user/           # User management
│   ├── store/          # Store management
│   ├── menu/           # Menu items
│   ├── categories/     # Store categories
│   ├── cities/         # Cities & delivery zones
│   ├── driver/         # Driver management
│   └── i18n/          # Translations & preferences
└── pkg/                # Internal packages
    ├── jwt/            # JWT token management
    ├── hash/           # Password hashing
    ├── logger/         # Logging wrapper
    ├── cache/          # Redis client
    ├── s3/             # S3/R2 file storage
    ├── oauth/          # OAuth providers
    └── i18n/           # Localization
```

---

## 4. Core Modules

### 4.1 Authentication Module (`auth`)

Handles user registration, login, logout, token refresh, and OAuth2 flows.

**Key Features:**
- JWT-based authentication (access + refresh tokens)
- Session management with Redis
- OAuth2 (Google, Facebook)
- Password hashing with bcrypt
- Token versioning for logout/revocation

**Models:**
- `OAuth` - Links OAuth providers to users

**Service:**
- `AuthService` - Registration, login, logout, token refresh
- `OAuthService` - Google/Facebook OAuth flows

### 4.2 User Module (`user`)

Manages user profiles, addresses, and preferences.

**Models:**
- `User` - Core user entity with role
- `Address` - User delivery addresses
- `Session` - Active login sessions

**Features:**
- Profile management
- Address CRUD
- Session management
- Profile image upload

### 4.3 Store Module (`store`)

Handles store creation, management, and public discovery.

**Models:**
- `Store` - Store entity with location, hours, status
- `StoreTranslation` - Bilingual store details

**Features:**
- Store CRUD (owner + admin)
- Geospatial delivery zone checking
- Distance calculation
- Store approval workflow (pending → approved/rejected/suspended)
- Image upload

**Key Endpoints:**
- `GET /api/v1/stores` - Public store listing
- `GET /api/v1/stores/:id` - Store details
- `POST /api/v1/stores` - Create store (store_owner)
- `PUT /api/v1/stores/:id/approve` - Admin approval

### 4.4 Menu Module (`menu`)

Complete menu management with options, variants, and images.

**Key Features:**
- Multi-language translations (en/ar required)
- Multiple images per item
- Variants (required options) vs Options (optional add-ons)
- Price adjustments per option
- Sectioned menu (Uber Eats style)
- Bulk toggle availability

**Database Tables:**
- `menu_items` - Core menu items
- `menu_item_translations` - Name/description translations
- `menu_item_images` - Item images
- `menu_item_option_groups` - Variants/options
- `menu_item_option_values` - Individual options

### 4.5 Categories Module (`categories`)

Store category management for menu organization.

**Features:**
- Category CRUD (admin only)
- Category translations (EAV pattern)
- Href color for frontend display
- Store categories vs menu categories

### 4.6 Cities Module (`cities`)

City and delivery zone management with geospatial support.

**Features:**
- City CRUD (admin only)
- Geospatial polygon for delivery zones
- Delivery check endpoint
- City translations

### 4.7 Driver Module (`driver`)

Driver profile and status management.

**Features:**
- Driver profile (admin-managed)
- Status updates (available/unavailable)
- Vehicle information
- Driver images (license, vehicle)

### 4.8 i18n Module (`internationalization`)

Manages translations and user language preferences.

**Features:**
- Translation keys storage (database + JSON seed)
- User language preferences
- In-memory translation cache with background reload
- Preference-based response localization

---

## 5. Middleware

| Middleware | Purpose |
|------------|---------|
| `AuthMiddleware` | JWT validation + session check |
| `OptionalAuthMiddleware` | Optional authentication |
| `RequireAdmin` | Admin-only access |
| `RequireStoreOwner` | Store owner access |
| `RequireDriver` | Driver access |
| `RateLimiter` | Request rate limiting |
| `I18nMiddleware` | Language resolution |
| `PreferenceLanguageMiddleware` | User preference resolution |
| `RequestLogger` | HTTP request logging |
| `CORS` | Cross-origin resource sharing |

---

## 6. Common Components

### 6.1 BaseModel

All database models embed `BaseModel`:

```go
type BaseModel struct {
    ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
    CreatedAt time.Time      `gorm:"not null;default:now()"`
    UpdatedAt time.Time      `gorm:"not null;default:now()"`
    DeletedAt gorm.DeletedAt `gorm:"index"` // Soft delete
}
```

### 6.2 Error Handling

Custom `AppError` type with:
- Error code
- Localized message
- HTTP status code
- Internal error

### 6.3 Responses

Standardized HTTP responses:

```go
responses.OK(c, "message", data)
responses.Created(c, "message", data)
responses.Error(c, appError)
responses.SuccessWithMeta(c, status, message, data, meta)
```

### 6.4 Validation

Uses `go-playground/validator` with i18n support:

```go
validators.ValidateRequestI18n(c, &req, lang)
```

---

## 7. Configuration

All configuration via environment variables (`.env` file):

```env
# Server
PORT=8080
ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=secret
DB_NAME=goorder

# JWT
JWT_SECRET=your-secret-key-min-32-chars
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379

# AWS S3 / R2
AWS_REGION=auto
S3_BUCKET_NAME=goorder
R2_ACCOUNT_ID=your-account-id

# OAuth
GOOGLE_CLIENT_ID=xxx
GOOGLE_CLIENT_SECRET=xxx
GOOGLE_REDIRECT_URL=http://localhost:8080/api/v1/auth/oauth/google/callback

FACEBOOK_APP_ID=xxx
FACEBOOK_APP_SECRET=xxx
FACEBOOK_REDIRECT_URL=http://localhost:8080/api/v1/auth/oauth/facebook/callback

# PayMob (Payment)
PAYMOB_API_KEY=xxx
PAYMOB_INTEGRATION_ID=xxx
PAYMOB_IFRAME_ID=xxx
PAYMOB_HMAC=xxx

# App
FRONTEND_URL=http://localhost:3000
```

---

## 8. Database Schema Summary

### Tables Created

1. `users` - User accounts with roles
2. `addresses` - User delivery addresses
3. `sessions` - Active login sessions
4. `oauth_providers` - OAuth links
5. `cities` - City/delivery zones with polygons
6. `city_translations` - City name translations
7. `categories` - Store categories
8. `category_translations` - Category translations
9. `stores` - Store profiles
10. `store_translations` - Store translations
11. `menu_items` - Menu items
12. `menu_item_translations` - Item translations
13. `menu_item_images` - Item images
14. `menu_item_option_groups` - Variants/options
15. `menu_item_option_values` - Option values
16. `translations` - i18n keys
17. `user_preferences` - Language preferences
18. `driver_profiles` - Driver info

---

## 9. API Structure

### Versioning

All APIs prefixed with `/api/v1`

### Public Endpoints

- `GET /api/v1/health` - Health check
- `GET /swagger/*` - API documentation
- `POST /api/v1/auth/register` - Registration
- `POST /api/v1/auth/login` - Login
- `GET /api/v1/auth/oauth/*` - OAuth flows
- `GET /api/v1/stores` - Store listing
- `GET /api/v1/stores/:id` - Store details
- `GET /api/v1/stores/:id/menu` - Sectioned menu
- `GET /api/v1/stores/:id/menu-items` - Menu items
- `GET /api/v1/cities/delivery-check` - Delivery check

### Protected Endpoints (Auth Required)

- `POST /api/v1/auth/logout` - Logout
- `POST /api/v1/auth/change-password` - Change password
- `GET /api/v1/auth/sessions` - List sessions
- `GET /api/v1/users/profile` - User profile
- `PUT /api/v1/users/profile` - Update profile

### Store Owner Endpoints

- `POST /api/v1/stores` - Create store
- `PUT /api/v1/stores/:id` - Update store
- `POST /api/v1/stores/:id/menu-items` - Create menu item
- `PUT /api/v1/stores/:id/menu-items/:id` - Update menu item

### Admin Endpoints

- `PUT /api/v1/admin/stores/:id/approve` - Approve store
- `PUT /api/v1/admin/stores/:id/suspend` - Suspend store
- `DELETE /api/v1/admin/menu-items/:id` - Hard delete
- `POST /api/v1/categories` - Create category
- `POST /api/v1/translations` - Add translation

---

## 10. Security Features

1. **JWT Authentication** - Access tokens with 15min expiry
2. **Session Management** - Refresh tokens with 7-day expiry
3. **Token Versioning** - Invalidates all tokens on password change
4. **Role-Based Access Control (RBAC)**
5. **Rate Limiting** - 20 req/min auth, 10 req/min OAuth
6. **CORS** - Frontend-only origins
7. **Soft Delete** - Preserves data integrity
8. **Input Validation** - All inputs validated
9. **SQL Injection Prevention** - Parameterized queries (GORM)

---

## 11. Key Design Patterns

### Repository Pattern

All data access through repository interfaces:

```go
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
    // ...
}
```

### Service Layer

Business logic in service layer:

```go
type UserService interface {
    Create(ctx context.Context, req *CreateUserRequest) (*UserResponse, error)
    // ...
}
```

### Dependency Injection

Services initialized in `main.go` and injected into handlers.

### EAV Pattern

Translations stored as Entity-Attribute-Value:

```
menu_item_translations: (menu_item_id, field, lang, value)
```

### Soft Deletes

All models use GORM's `DeletedAt` for soft delete.

---

## 12. User Roles

| Role | Description |
|------|-------------|
| `customer` | Regular users who order food |
| `store_owner` | Manages their own store |
| `driver` | Delivers orders |
| `admin` | Platform administrator |

---

## 13. Localization

### Language Resolution Priority

1. Query parameter `?lang=ar`
2. Header `Accept-Language: ar`
3. User preference (database)
4. Default: `en`

### Translation Coverage

- Required for: Menu items, categories, stores, cities, option groups, option values
- Admin-managed: UI messages, error messages

---

## 14. Build & Run Commands

```bash
make build              # Build binary
make run                # Run locally
make dev                # Hot reload (air)
make test               # Run tests
make lint               # Golangci-lint
make docker-up          # Start containers
goose up                # Run migrations
```

---

## 15. Summary

GoOrder Backend is a well-structured, production-ready Go application following best practices:

- **Clean Architecture**: Clear separation between handlers, services, repositories
- **Comprehensive i18n**: Full bilingual support with fallback
- **Security**: JWT + Sessions + RBAC + Rate Limiting
- **Scalability**: Redis caching, background tasks
- **Developer Experience**: Swagger docs, structured logging, validation
- **Production-Ready**: Graceful shutdown, error handling, migration support

This report provides AI models with context to understand the project structure, modules, and design decisions when working on feature development or bug fixes.
