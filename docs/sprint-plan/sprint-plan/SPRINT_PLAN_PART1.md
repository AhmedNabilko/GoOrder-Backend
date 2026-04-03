# GoOrder Backend - Sprint Plan

## Executive Summary

**Project:** GoOrder - Multi-role Delivery Application Backend  
**Architecture:** Modular Monolith  
**Duration:** 21 weeks (21 one-week sprints)  
**Team Size:** Flexible (designed for small team or solo developer)

---

## Tech Stack

| Category             | Technology           | Purpose                             |
| -------------------- | -------------------- | ----------------------------------- |
| **Language**         | Go 1.21+             | Backend programming language        |
| **Framework**        | Fiber v2             | High-performance HTTP framework     |
| **Database**         | PostgreSQL 15+       | Primary data store                  |
| **ORM**              | GORM                 | Database abstraction and migrations |
| **Authentication**   | JWT + OAuth2         | Email/password + social login       |
| **Payment Gateway**  | PayMob               | Payment processing for MENA region  |
| **Storage**          | AWS S3               | File storage (images, documents)    |
| **Notifications**    | FCM                  | Push notifications                  |
| **Caching**          | Redis                | Session management and caching      |
| **Containerization** | Docker               | Application packaging               |
| **Orchestration**    | Kubernetes           | Production deployment               |
| **API Version**      | URL Path (`/api/v1`) | API versioning strategy             |
| **Languages**        | English, Arabic      | Multi-language support (i18n)       |

---

## Project Structure (Modular Monolith)

```
goorder-backend/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
│
├── internal/
│   ├── config/                     # Configuration management
│   │   ├── config.go
│   │   └── database.go
│   │
│   ├── database/                   # DB connection & migrations
│   │   ├── connection.go
│   │   └── migrations.go
│   │
│   ├── middleware/                 # HTTP middleware
│   │   ├── auth.go                 # JWT authentication
│   │   ├── rbac.go                 # Role-based access control
│   │   ├── logger.go               # Request logging
│   │   ├── ratelimit.go            # Rate limiting
│   │   ├── cors.go                 # CORS configuration
│   │   └── i18n.go                 # Language detection
│   │
│   ├── common/                     # Shared utilities
│   │   ├── errors/                 # Custom error types
│   │   ├── responses/              # Standard API responses
│   │   ├── validators/             # Input validation
│   │   └── helpers/                # Utility functions
│   │
│   ├── modules/                    # Business modules
│   │   │
│   │   ├── auth/                   # Authentication module
│   │   │   ├── handlers/           # HTTP handlers
│   │   │   ├── services/           # Business logic
│   │   │   ├── repository/         # Data access layer
│   │   │   ├── models/             # Database models
│   │   │   ├── dto/                # Data transfer objects
│   │   │   └── routes.go           # Route definitions
│   │   │
│   │   ├── user/                   # User/Customer module
│   │   │   ├── handlers/
│   │   │   ├── services/
│   │   │   ├── repository/
│   │   │   ├── models/
│   │   │   ├── dto/
│   │   │   └── routes.go
│   │   │
│   │   ├── store/                  # Store/Restaurant module
│   │   │   ├── handlers/
│   │   │   ├── services/
│   │   │   ├── repository/
│   │   │   ├── models/
│   │   │   ├── dto/
│   │   │   └── routes.go
│   │   │
│   │   ├── product/                # Products/Menu module
│   │   │   ├── handlers/
│   │   │   ├── services/
│   │   │   ├── repository/
│   │   │   ├── models/
│   │   │   ├── dto/
│   │   │   └── routes.go
│   │   │
│   │   ├── cart/                   # Shopping cart module
│   │   │   ├── handlers/
│   │   │   ├── services/
│   │   │   ├── repository/
│   │   │   ├── models/
│   │   │   ├── dto/
│   │   │   └── routes.go
│   │   │
│   │   ├── order/                  # Order management module
│   │   │   ├── handlers/
│   │   │   ├── services/
│   │   │   ├── repository/
│   │   │   ├── models/
│   │   │   ├── dto/
│   │   │   └── routes.go
│   │   │
│   │   ├── delivery/               # Delivery/Driver module
│   │   │   ├── handlers/
│   │   │   ├── services/
│   │   │   ├── repository/
│   │   │   ├── models/
│   │   │   ├── dto/
│   │   │   └── routes.go
│   │   │
│   │   ├── payment/                # Payment module
│   │   │   ├── handlers/
│   │   │   ├── services/
│   │   │   │   ├── paymob.go       # PayMob integration
│   │   │   │   └── payment.go
│   │   │   ├── repository/
│   │   │   ├── models/
│   │   │   ├── dto/
│   │   │   └── routes.go
│   │   │
│   │   ├── notification/           # Notifications module
│   │   │   ├── handlers/
│   │   │   ├── services/
│   │   │   │   ├── fcm.go          # Firebase Cloud Messaging
│   │   │   │   └── notification.go
│   │   │   ├── repository/
│   │   │   ├── models/
│   │   │   ├── dto/
│   │   │   └── routes.go
│   │   │
│   │   ├── admin/                  # Admin module
│   │   │   ├── handlers/
│   │   │   ├── services/
│   │   │   ├── repository/
│   │   │   ├── models/
│   │   │   ├── dto/
│   │   │   └── routes.go
│   │   │
│   │   └── i18n/                   # Internationalization module
│   │       ├── handlers/
│   │       ├── services/
│   │       ├── repository/
│   │       ├── models/
│   │       ├── locales/
│   │       │   ├── en.json
│   │       │   └── ar.json
│   │       └── routes.go
│   │
│   └── pkg/                        # Internal packages
│       ├── validator/              # Custom validators
│       ├── jwt/                    # JWT utilities
│       ├── oauth/                  # OAuth2 providers
│       ├── s3/                     # AWS S3 client
│       ├── logger/                 # Logging utilities
│       └── cache/                  # Redis cache client
│
├── migrations/                     # SQL migration files
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   └── ...
│
├── docker/
│   ├── Dockerfile
│   └── Dockerfile.dev
│
├── k8s/                           # Kubernetes manifests
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── configmap.yaml
│   ├── secrets.yaml
│   └── ingress.yaml
│
├── .github/
│   └── workflows/
│       └── ci-cd.yaml
│
├── tests/
│   ├── integration/
│   └── unit/
│
├── docs/
│   ├── swagger.yaml
│   └── postman_collection.json
│
├── scripts/
│   ├── migrate.sh
│   └── seed.sh
│
├── docker-compose.yml
├── docker-compose.dev.yml
├── go.mod
├── go.sum
├── Makefile
├── .env.example
├── .gitignore
└── README.md
```

---

## Database Schema Overview

### Core Tables

#### Users Table

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(20),
    password_hash VARCHAR(255),
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'customer', -- customer, store_owner, driver, admin
    status VARCHAR(50) NOT NULL DEFAULT 'active', -- active, suspended, deleted
    email_verified BOOLEAN DEFAULT FALSE,
    phone_verified BOOLEAN DEFAULT FALSE,
    avatar_url TEXT,
    language VARCHAR(10) DEFAULT 'en', -- en, ar
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

#### OAuth Providers Table

```sql
CREATE TABLE oauth_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider VARCHAR(50) NOT NULL, -- google, facebook, apple
    provider_user_id VARCHAR(255) NOT NULL,
    access_token TEXT,
    refresh_token TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(provider, provider_user_id)
);
```

#### Addresses Table

```sql
CREATE TABLE addresses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label VARCHAR(100), -- home, work, other
    address_line1 TEXT NOT NULL,
    address_line2 TEXT,
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100),
    postal_code VARCHAR(20),
    country VARCHAR(100) NOT NULL,
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    is_default BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

#### Stores Table

```sql
CREATE TABLE stores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users(id),
    name_en VARCHAR(255) NOT NULL,
    name_ar VARCHAR(255) NOT NULL,
    description_en TEXT,
    description_ar TEXT,
    logo_url TEXT,
    cover_image_url TEXT,
    phone VARCHAR(20) NOT NULL,
    email VARCHAR(255),
    address TEXT NOT NULL,
    city VARCHAR(100) NOT NULL,
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    category VARCHAR(100), -- restaurant, grocery, pharmacy, etc.
    status VARCHAR(50) DEFAULT 'pending', -- pending, approved, rejected, suspended
    is_open BOOLEAN DEFAULT TRUE,
    opening_hours JSONB, -- {"monday": {"open": "09:00", "close": "22:00"}, ...}
    rating DECIMAL(2, 1) DEFAULT 0.0,
    total_reviews INT DEFAULT 0,
    total_orders INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

#### Products Table

```sql
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id UUID NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    category_id UUID REFERENCES product_categories(id),
    name_en VARCHAR(255) NOT NULL,
    name_ar VARCHAR(255) NOT NULL,
    description_en TEXT,
    description_ar TEXT,
    price DECIMAL(10, 2) NOT NULL,
    discount_price DECIMAL(10, 2),
    image_url TEXT,
    is_available BOOLEAN DEFAULT TRUE,
    preparation_time INT DEFAULT 15, -- minutes
    options JSONB, -- {"sizes": ["small", "medium", "large"], "extras": [...]}
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

#### Orders Table

```sql
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number VARCHAR(50) UNIQUE NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id),
    store_id UUID NOT NULL REFERENCES stores(id),
    driver_id UUID REFERENCES users(id),
    items JSONB NOT NULL, -- [{product_id, name, quantity, price, options}]
    subtotal DECIMAL(10, 2) NOT NULL,
    delivery_fee DECIMAL(10, 2) DEFAULT 0.00,
    discount DECIMAL(10, 2) DEFAULT 0.00,
    total DECIMAL(10, 2) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending', -- pending, accepted, preparing, ready, picked_up, on_the_way, delivered, cancelled
    payment_status VARCHAR(50) DEFAULT 'pending', -- pending, paid, failed, refunded
    payment_method VARCHAR(50), -- card, wallet, cod
    delivery_address JSONB NOT NULL,
    special_instructions TEXT,
    placed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    accepted_at TIMESTAMP,
    ready_at TIMESTAMP,
    picked_up_at TIMESTAMP,
    delivered_at TIMESTAMP,
    cancelled_at TIMESTAMP,
    cancellation_reason TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### Drivers Table

```sql
CREATE TABLE drivers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    vehicle_type VARCHAR(50) NOT NULL, -- bike, motorcycle, car
    vehicle_number VARCHAR(50) NOT NULL,
    license_number VARCHAR(100) NOT NULL,
    license_image_url TEXT,
    id_proof_url TEXT,
    status VARCHAR(50) DEFAULT 'pending', -- pending, approved, rejected, suspended
    is_online BOOLEAN DEFAULT FALSE,
    current_latitude DECIMAL(10, 8),
    current_longitude DECIMAL(11, 8),
    rating DECIMAL(2, 1) DEFAULT 0.0,
    total_reviews INT DEFAULT 0,
    total_deliveries INT DEFAULT 0,
    completed_deliveries INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### Payments Table

```sql
CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id),
    amount DECIMAL(10, 2) NOT NULL,
    currency VARCHAR(10) DEFAULT 'EGP',
    method VARCHAR(50) NOT NULL, -- card, wallet, cod
    status VARCHAR(50) DEFAULT 'pending', -- pending, processing, completed, failed, refunded
    transaction_id VARCHAR(255),
    paymob_order_id VARCHAR(255),
    paymob_transaction_id VARCHAR(255),
    paid_at TIMESTAMP,
    refunded_at TIMESTAMP,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### Notifications Table

```sql
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    type VARCHAR(50) NOT NULL, -- order_placed, order_accepted, order_ready, etc.
    data JSONB, -- Additional data for the notification
    is_read BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### Reviews Table

```sql
CREATE TABLE reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    order_id UUID UNIQUE NOT NULL REFERENCES orders(id),
    store_id UUID REFERENCES stores(id),
    driver_id UUID REFERENCES users(id),
    store_rating INT CHECK (store_rating >= 1 AND store_rating <= 5),
    driver_rating INT CHECK (driver_rating >= 1 AND driver_rating <= 5),
    store_comment TEXT,
    driver_comment TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

---

## Sprint Breakdown

### Sprint 1: Project Foundation & Setup (Week 1)

#### Goals

- Set up complete project structure
- Establish development environment
- Configure database connection
- Create Docker development environment

#### Tasks

1. **Initialize Go Project**

   ```bash
   go mod init github.com/yourusername/goorder-backend
   ```

2. **Install Core Dependencies**

   ```bash
   go get github.com/gofiber/fiber/v2
   go get gorm.io/gorm
   go get gorm.io/driver/postgres
   go get github.com/spf13/viper
   go get github.com/go-playground/validator/v10
   go get github.com/golang-jwt/jwt/v5
   go get golang.org/x/crypto/bcrypt
   go get github.com/google/uuid
   go get github.com/rs/zerolog
   ```

3. **Create Project Structure**
   - Set up all folders as per structure above
   - Create basic files in each module

4. **Configuration Management**
   - Create `internal/config/config.go` with Viper
   - Support for environment variables
   - Create `.env.example` file

   ```env
   # Server
   PORT=8080
   ENV=development

   # Database
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=goorder
   DB_PASSWORD=secret
   DB_NAME=goorder_db

   # JWT
   JWT_SECRET=your-secret-key
   JWT_ACCESS_EXPIRY=15m
   JWT_REFRESH_EXPIRY=168h

   # AWS S3
   AWS_REGION=us-east-1
   AWS_ACCESS_KEY_ID=
   AWS_SECRET_ACCESS_KEY=
   S3_BUCKET_NAME=goorder-files

   # PayMob
   PAYMOB_API_KEY=
   PAYMOB_INTEGRATION_ID=

   # OAuth
   GOOGLE_CLIENT_ID=
   GOOGLE_CLIENT_SECRET=
   FACEBOOK_APP_ID=
   FACEBOOK_APP_SECRET=

   # FCM
   FCM_SERVER_KEY=
   ```

5. **Database Connection**
   - Create `internal/database/connection.go`
   - Implement connection pooling
   - Add connection retry logic
   - Create health check function

6. **Base Models**
   - Create `BaseModel` with common fields:
     ```go
     type BaseModel struct {
         ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
         CreatedAt time.Time      `json:"created_at"`
         UpdatedAt time.Time      `json:"updated_at"`
         DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
     }
     ```

7. **Common Utilities**
   - Create error types (`internal/common/errors/`)
   - Create response helpers (`internal/common/responses/`)

     ```go
     type SuccessResponse struct {
         Success bool        `json:"success"`
         Message string      `json:"message"`
         Data    interface{} `json:"data,omitempty"`
     }

     type ErrorResponse struct {
         Success bool        `json:"success"`
         Message string      `json:"message"`
         Errors  interface{} `json:"errors,omitempty"`
     }
     ```

   - Create validation helpers

8. **Logging Setup**
   - Configure zerolog
   - Create request logger middleware
   - Set up different log levels for environments

9. **Docker Setup**
   - Create `Dockerfile`

     ```dockerfile
     FROM golang:1.21-alpine AS builder
     WORKDIR /app
     COPY go.mod go.sum ./
     RUN go mod download
     COPY . .
     RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api

     FROM alpine:latest
     RUN apk --no-cache add ca-certificates
     WORKDIR /root/
     COPY --from=builder /app/main .
     EXPOSE 8080
     CMD ["./main"]
     ```

   - Create `docker-compose.yml`

     ```yaml
     version: "3.8"
     services:
       app:
         build: .
         ports:
           - "8080:8080"
         environment:
           - DB_HOST=postgres
         depends_on:
           - postgres
           - redis

       postgres:
         image: postgres:15-alpine
         environment:
           POSTGRES_USER: goorder
           POSTGRES_PASSWORD: secret
           POSTGRES_DB: goorder_db
         ports:
           - "5432:5432"
         volumes:
           - postgres_data:/var/lib/postgresql/data

       redis:
         image: redis:7-alpine
         ports:
           - "6379:6379"

     volumes:
       postgres_data:
     ```

10. **Makefile**

    ```makefile
    .PHONY: run build test migrate-up migrate-down docker-up docker-down

    run:
    	go run cmd/api/main.go

    build:
    	go build -o bin/goorder cmd/api/main.go

    test:
    	go test -v ./...

    migrate-up:
    	migrate -path migrations -database "postgresql://goorder:secret@localhost:5432/goorder_db?sslmode=disable" up

    migrate-down:
    	migrate -path migrations -database "postgresql://goorder:secret@localhost:5432/goorder_db?sslmode=disable" down

    docker-up:
    	docker-compose up -d

    docker-down:
    	docker-compose down
    ```

11. **Main Application Entry Point**
    - Create `cmd/api/main.go`
    - Initialize Fiber app
    - Set up graceful shutdown
    - Add health check endpoint

#### Deliverables

- ✅ Runnable Fiber server on `localhost:8080`
- ✅ PostgreSQL connected via GORM
- ✅ Docker Compose environment working
- ✅ Health check endpoint: `GET /api/v1/health`
- ✅ Complete project structure
- ✅ Configuration management working
- ✅ Logging configured

#### Testing Criteria

- Server starts without errors
- Database connection successful
- Health endpoint returns 200 OK
- Docker containers run successfully

---

### Sprint 2: Authentication Module - Email/Password (Week 2)

#### Goals

- Implement user registration with email/password
- Implement login with JWT tokens
- Create token refresh mechanism
- Add email verification flow
- Implement password reset flow

#### Database Schema

```sql
-- Migration: 000002_create_auth_tables.up.sql

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(20),
    password_hash VARCHAR(255),
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'customer',
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    email_verified BOOLEAN DEFAULT FALSE,
    phone_verified BOOLEAN DEFAULT FALSE,
    avatar_url TEXT,
    language VARCHAR(10) DEFAULT 'en',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(500) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE verification_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(100) UNIQUE NOT NULL,
    type VARCHAR(50) NOT NULL, -- email_verification, password_reset
    expires_at TIMESTAMP NOT NULL,
    used BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_verification_tokens_token ON verification_tokens(token);
```

#### Tasks

1. **Create User Model**

   ```go
   // internal/modules/auth/models/user.go
   type User struct {
       BaseModel
       Email         string    `gorm:"uniqueIndex;not null" json:"email"`
       Phone         *string   `json:"phone,omitempty"`
       PasswordHash  string    `gorm:"not null" json:"-"`
       Name          string    `gorm:"not null" json:"name"`
       Role          string    `gorm:"default:customer" json:"role"`
       Status        string    `gorm:"default:active" json:"status"`
       EmailVerified bool      `gorm:"default:false" json:"email_verified"`
       PhoneVerified bool      `gorm:"default:false" json:"phone_verified"`
       AvatarURL     *string   `json:"avatar_url,omitempty"`
       Language      string    `gorm:"default:en" json:"language"`
   }
   ```

2. **Create DTOs**

   ```go
   // internal/modules/auth/dto/register.go
   type RegisterRequest struct {
       Email    string `json:"email" validate:"required,email"`
       Password string `json:"password" validate:"required,min=8"`
       Name     string `json:"name" validate:"required,min=2"`
       Phone    string `json:"phone" validate:"omitempty,e164"`
       Language string `json:"language" validate:"omitempty,oneof=en ar"`
   }

   type LoginRequest struct {
       Email    string `json:"email" validate:"required,email"`
       Password string `json:"password" validate:"required"`
   }

   type AuthResponse struct {
       User         UserDTO `json:"user"`
       AccessToken  string  `json:"access_token"`
       RefreshToken string  `json:"refresh_token"`
       ExpiresIn    int     `json:"expires_in"`
   }

   type RefreshTokenRequest struct {
       RefreshToken string `json:"refresh_token" validate:"required"`
   }
   ```

3. **JWT Service**

   ```go
   // internal/pkg/jwt/jwt.go
   type Claims struct {
       UserID string `json:"user_id"`
       Email  string `json:"email"`
       Role   string `json:"role"`
       jwt.RegisteredClaims
   }

   func GenerateAccessToken(userID, email, role string) (string, error)
   func GenerateRefreshToken(userID string) (string, error)
   func ValidateToken(tokenString string) (*Claims, error)
   ```

4. **Password Hashing**

   ```go
   // internal/pkg/crypto/password.go
   func HashPassword(password string) (string, error)
   func ComparePassword(hashedPassword, password string) error
   ```

5. **Auth Repository**

   ```go
   // internal/modules/auth/repository/auth_repository.go
   type AuthRepository interface {
       CreateUser(user *models.User) error
       FindUserByEmail(email string) (*models.User, error)
       FindUserByID(id uuid.UUID) (*models.User, error)
       UpdateUser(user *models.User) error
       SaveRefreshToken(userID uuid.UUID, token string, expiresAt time.Time) error
       FindRefreshToken(token string) (*models.RefreshToken, error)
       DeleteRefreshToken(token string) error
       CreateVerificationToken(userID uuid.UUID, tokenType string) (*models.VerificationToken, error)
       FindVerificationToken(token string) (*models.VerificationToken, error)
       MarkTokenAsUsed(tokenID uuid.UUID) error
   }
   ```

6. **Auth Service**

   ```go
   // internal/modules/auth/services/auth_service.go
   type AuthService interface {
       Register(req *dto.RegisterRequest) (*dto.AuthResponse, error)
       Login(req *dto.LoginRequest) (*dto.AuthResponse, error)
       RefreshToken(req *dto.RefreshTokenRequest) (*dto.AuthResponse, error)
       Logout(refreshToken string) error
       VerifyEmail(token string) error
       ResendVerificationEmail(email string) error
       RequestPasswordReset(email string) error
       ResetPassword(token, newPassword string) error
   }
   ```

7. **Auth Handlers**

   ```go
   // internal/modules/auth/handlers/auth_handler.go
   func (h *AuthHandler) Register(c *fiber.Ctx) error
   func (h *AuthHandler) Login(c *fiber.Ctx) error
   func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error
   func (h *AuthHandler) Logout(c *fiber.Ctx) error
   func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error
   func (h *AuthHandler) ResendVerification(c *fiber.Ctx) error
   func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error
   func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error
   ```

8. **Auth Middleware**

   ```go
   // internal/middleware/auth.go
   func AuthRequired() fiber.Handler
   func OptionalAuth() fiber.Handler
   ```

9. **Routes Setup**

   ```go
   // internal/modules/auth/routes.go
   func SetupAuthRoutes(app *fiber.App, handler *handlers.AuthHandler) {
       auth := app.Group("/api/v1/auth")

       auth.Post("/register", handler.Register)
       auth.Post("/login", handler.Login)
       auth.Post("/refresh", handler.RefreshToken)
       auth.Post("/logout", handler.Logout)
       auth.Post("/verify-email", handler.VerifyEmail)
       auth.Post("/resend-verification", handler.ResendVerification)
       auth.Post("/forgot-password", handler.ForgotPassword)
       auth.Post("/reset-password", handler.ResetPassword)
   }
   ```

10. **Email Service (Mock/Simple)**
    ```go
    // internal/pkg/email/email.go
    type EmailService interface {
        SendVerificationEmail(to, name, token string) error
        SendPasswordResetEmail(to, name, token string) error
    }
    ```

#### API Endpoints

| Method | Endpoint                           | Description               | Auth Required |
| ------ | ---------------------------------- | ------------------------- | ------------- |
| POST   | `/api/v1/auth/register`            | Register new user         | No            |
| POST   | `/api/v1/auth/login`               | Login user                | No            |
| POST   | `/api/v1/auth/refresh`             | Refresh access token      | No            |
| POST   | `/api/v1/auth/logout`              | Logout user               | Yes           |
| POST   | `/api/v1/auth/verify-email`        | Verify email address      | No            |
| POST   | `/api/v1/auth/resend-verification` | Resend verification email | No            |
| POST   | `/api/v1/auth/forgot-password`     | Request password reset    | No            |
| POST   | `/api/v1/auth/reset-password`      | Reset password            | No            |

#### Deliverables

- ✅ User registration working
- ✅ User login with JWT tokens
- ✅ Token refresh mechanism
- ✅ Email verification flow
- ✅ Password reset flow
- ✅ Auth middleware for protected routes
- ✅ All endpoints tested

#### Testing Criteria

- Can register new user successfully
- Email validation works
- Password is hashed in database
- Can login with correct credentials
- Login fails with wrong credentials
- Access token expires after 15 minutes
- Refresh token works correctly
- Email verification updates user status
- Password reset flow works end-to-end

---

### Sprint 3: Authentication Module - OAuth2 Integration (Week 3)

#### Goals

- Implement Google OAuth2
- Implement Facebook OAuth2
- Link social accounts to existing users
- Handle OAuth edge cases
- Add rate limiting to auth endpoints

#### Database Schema

```sql
-- Migration: 000003_create_oauth_tables.up.sql

CREATE TABLE oauth_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider VARCHAR(50) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,
    access_token TEXT,
    refresh_token TEXT,
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(provider, provider_user_id)
);

CREATE INDEX idx_oauth_providers_user_id ON oauth_providers(user_id);
CREATE INDEX idx_oauth_providers_provider ON oauth_providers(provider, provider_user_id);
```

#### Tasks

1. **OAuth Models**

   ```go
   // internal/modules/auth/models/oauth.go
   type OAuthProvider struct {
       BaseModel
       UserID         uuid.UUID  `gorm:"not null" json:"user_id"`
       Provider       string     `gorm:"not null" json:"provider"` // google, facebook, apple
       ProviderUserID string     `gorm:"not null" json:"provider_user_id"`
       AccessToken    string     `json:"-"`
       RefreshToken   *string    `json:"-"`
       ExpiresAt      *time.Time `json:"expires_at,omitempty"`
   }
   ```

2. **OAuth DTOs**

   ```go
   // internal/modules/auth/dto/oauth.go
   type OAuthCallbackRequest struct {
       Code  string `query:"code" validate:"required"`
       State string `query:"state" validate:"required"`
   }

   type OAuthUserInfo struct {
       ID            string
       Email         string
       Name          string
       Picture       string
       EmailVerified bool
   }
   ```

3. **OAuth Service Interface**

   ```go
   // internal/pkg/oauth/oauth.go
   type OAuthProvider interface {
       GetAuthURL(state string) string
       ExchangeCode(code string) (*OAuthToken, error)
       GetUserInfo(accessToken string) (*OAuthUserInfo, error)
   }

   type OAuthToken struct {
       AccessToken  string
       RefreshToken string
       ExpiresIn    int
   }
   ```

4. **Google OAuth Implementation**

   ```go
   // internal/pkg/oauth/google.go
   type GoogleOAuth struct {
       clientID     string
       clientSecret string
       redirectURL  string
   }

   func NewGoogleOAuth(clientID, clientSecret, redirectURL string) *GoogleOAuth
   func (g *GoogleOAuth) GetAuthURL(state string) string
   func (g *GoogleOAuth) ExchangeCode(code string) (*OAuthToken, error)
   func (g *GoogleOAuth) GetUserInfo(accessToken string) (*OAuthUserInfo, error)
   ```

5. **Facebook OAuth Implementation**

   ```go
   // internal/pkg/oauth/facebook.go
   type FacebookOAuth struct {
       appID       string
       appSecret   string
       redirectURL string
   }

   func NewFacebookOAuth(appID, appSecret, redirectURL string) *FacebookOAuth
   func (f *FacebookOAuth) GetAuthURL(state string) string
   func (f *FacebookOAuth) ExchangeCode(code string) (*OAuthToken, error)
   func (f *FacebookOAuth) GetUserInfo(accessToken string) (*OAuthUserInfo, error)
   ```

6. **OAuth Repository Extensions**

   ```go
   // Add to internal/modules/auth/repository/auth_repository.go
   FindOrCreateOAuthUser(provider, providerUserID, email, name, avatarURL string) (*models.User, bool, error)
   LinkOAuthProvider(userID uuid.UUID, provider, providerUserID, accessToken string) error
   FindOAuthProvider(provider, providerUserID string) (*models.OAuthProvider, error)
   ```

7. **OAuth Service**

   ```go
   // internal/modules/auth/services/oauth_service.go
   type OAuthService interface {
       GetAuthorizationURL(provider, redirectURL string) (string, string, error) // Returns URL and state
       HandleCallback(provider, code, state string) (*dto.AuthResponse, error)
       LinkProvider(userID uuid.UUID, provider, code string) error
   }
   ```

8. **State Management for OAuth**
   - Generate and store state tokens
   - Validate state on callback
   - Prevent CSRF attacks

9. **OAuth Handlers**

   ```go
   // internal/modules/auth/handlers/oauth_handler.go
   func (h *OAuthHandler) GoogleAuth(c *fiber.Ctx) error        // Redirect to Google
   func (h *OAuthHandler) GoogleCallback(c *fiber.Ctx) error    // Handle Google callback
   func (h *OAuthHandler) FacebookAuth(c *fiber.Ctx) error      // Redirect to Facebook
   func (h *OAuthHandler) FacebookCallback(c *fiber.Ctx) error  // Handle Facebook callback
   func (h *OAuthHandler) LinkProvider(c *fiber.Ctx) error      // Link OAuth to existing account
   ```

10. **Rate Limiting**

    ```go
    // internal/middleware/ratelimit.go
    func RateLimiter(max int, window time.Duration) fiber.Handler
    ```

11. **Update Routes**
    ```go
    // internal/modules/auth/routes.go
    auth.Get("/oauth/google", oauthHandler.GoogleAuth)
    auth.Get("/oauth/google/callback", oauthHandler.GoogleCallback)
    auth.Get("/oauth/facebook", oauthHandler.FacebookAuth)
    auth.Get("/oauth/facebook/callback", oauthHandler.FacebookCallback)
    auth.Post("/oauth/link", middleware.AuthRequired(), oauthHandler.LinkProvider)
    ```

#### OAuth Flow

**Google/Facebook Login Flow:**

1. Client requests: `GET /api/v1/auth/oauth/google`
2. Server generates state token and stores in Redis (5 min expiry)
3. Server redirects to Google with state
4. User authenticates with Google
5. Google redirects to: `GET /api/v1/auth/oauth/google/callback?code=xxx&state=yyy`
6. Server validates state token
7. Server exchanges code for access token
8. Server fetches user info from Google
9. Server creates/finds user in database
10. Server generates JWT tokens
11. Server returns `AuthResponse` with JWT tokens

**Account Linking:**

1. User already logged in (has JWT)
2. Client requests: `POST /api/v1/auth/oauth/link` with provider and code
3. Server validates JWT
4. Server exchanges OAuth code for tokens
5. Server links OAuth provider to existing user
6. Success response

#### API Endpoints

| Method | Endpoint                               | Description                    | Auth Required |
| ------ | -------------------------------------- | ------------------------------ | ------------- |
| GET    | `/api/v1/auth/oauth/google`            | Redirect to Google login       | No            |
| GET    | `/api/v1/auth/oauth/google/callback`   | Google OAuth callback          | No            |
| GET    | `/api/v1/auth/oauth/facebook`          | Redirect to Facebook login     | No            |
| GET    | `/api/v1/auth/oauth/facebook/callback` | Facebook OAuth callback        | No            |
| POST   | `/api/v1/auth/oauth/link`              | Link OAuth to existing account | Yes           |

#### Deliverables

- ✅ Google OAuth login working
- ✅ Facebook OAuth login working
- ✅ OAuth account linking
- ✅ State validation for CSRF protection
- ✅ Handle existing email conflicts
- ✅ Rate limiting on auth endpoints
- ✅ All OAuth flows tested

#### Testing Criteria

- Can login with Google successfully
- Can login with Facebook successfully
- User created with correct OAuth provider
- Same email from different providers handled
- Can link OAuth to existing account
- State validation prevents CSRF
- Rate limiting blocks excessive requests

---

### Sprint 4: Internationalization (i18n) Module (Week 4)

#### Goals

- Implement multi-language support (English & Arabic)
- Support bilingual database fields
- Create language detection middleware
- Set up translation files
- Support RTL for Arabic

#### Database Schema Updates

```sql
-- Migration: 000004_add_i18n_support.up.sql

-- No new tables, but update existing tables to support bilingual content
-- This will be applied in future sprints when creating store/product tables

-- Add language preference tracking
CREATE TABLE user_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    language VARCHAR(10) DEFAULT 'en',
    timezone VARCHAR(50) DEFAULT 'UTC',
    currency VARCHAR(10) DEFAULT 'USD',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create translations table for dynamic content
CREATE TABLE translations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key VARCHAR(255) UNIQUE NOT NULL,
    en TEXT NOT NULL,
    ar TEXT NOT NULL,
    category VARCHAR(100), -- validation, error, notification, general
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_translations_key ON translations(key);
CREATE INDEX idx_translations_category ON translations(category);
```

#### Tasks

1. **Create i18n Configuration**

   ```go
   // internal/pkg/i18n/i18n.go
   type I18n struct {
       translations map[string]map[string]string // language -> key -> translation
       fallback     string
   }

   func NewI18n(fallback string) *I18n
   func (i *I18n) LoadTranslations(lang string, data map[string]string) error
   func (i *I18n) Translate(lang, key string, args ...interface{}) string
   func (i *I18n) T(lang, key string) string
   ```

2. **Create Translation Files**

   ```json
   // internal/modules/i18n/locales/en.json
   {
     "errors": {
       "invalid_credentials": "Invalid email or password",
       "email_exists": "Email already registered",
       "user_not_found": "User not found",
       "invalid_token": "Invalid or expired token",
       "unauthorized": "Unauthorized access",
       "forbidden": "You don't have permission to perform this action",
       "validation_failed": "Validation failed",
       "internal_error": "Internal server error"
     },
     "validation": {
       "required": "{{field}} is required",
       "email": "Invalid email format",
       "min_length": "{{field}} must be at least {{min}} characters",
       "max_length": "{{field}} must not exceed {{max}} characters",
       "invalid_format": "Invalid {{field}} format"
     },
     "auth": {
       "register_success": "Registration successful. Please verify your email.",
       "login_success": "Login successful",
       "logout_success": "Logout successful",
       "email_verified": "Email verified successfully",
       "password_reset_sent": "Password reset email sent",
       "password_reset_success": "Password reset successful"
     },
     "notifications": {
       "order_placed": "Your order has been placed",
       "order_accepted": "Your order has been accepted by the store",
       "order_ready": "Your order is ready for pickup",
       "order_on_the_way": "Your order is on the way",
       "order_delivered": "Your order has been delivered"
     }
   }
   ```

   ```json
   // internal/modules/i18n/locales/ar.json
   {
     "errors": {
       "invalid_credentials": "البريد الإلكتروني أو كلمة المرور غير صحيحة",
       "email_exists": "البريد الإلكتروني مسجل بالفعل",
       "user_not_found": "المستخدم غير موجود",
       "invalid_token": "الرمز غير صالح أو منتهي الصلاحية",
       "unauthorized": "غير مصرح بالوصول",
       "forbidden": "ليس لديك صلاحية لتنفيذ هذا الإجراء",
       "validation_failed": "فشل التحقق من البيانات",
       "internal_error": "خطأ داخلي في الخادم"
     },
     "validation": {
       "required": "{{field}} مطلوب",
       "email": "صيغة البريد الإلكتروني غير صالحة",
       "min_length": "{{field}} يجب أن يكون {{min}} أحرف على الأقل",
       "max_length": "{{field}} يجب ألا يتجاوز {{max}} حرف",
       "invalid_format": "صيغة {{field}} غير صالحة"
     },
     "auth": {
       "register_success": "تم التسجيل بنجاح. يرجى تأكيد بريدك الإلكتروني.",
       "login_success": "تم تسجيل الدخول بنجاح",
       "logout_success": "تم تسجيل الخروج بنجاح",
       "email_verified": "تم التحقق من البريد الإلكتروني بنجاح",
       "password_reset_sent": "تم إرسال رابط إعادة تعيين كلمة المرور",
       "password_reset_success": "تم إعادة تعيين كلمة المرور بنجاح"
     },
     "notifications": {
       "order_placed": "تم تقديم طلبك",
       "order_accepted": "تم قبول طلبك من قبل المتجر",
       "order_ready": "طلبك جاهز للاستلام",
       "order_on_the_way": "طلبك في الطريق",
       "order_delivered": "تم توصيل طلبك"
     }
   }
   ```

3. **Language Detection Middleware**

   ```go
   // internal/middleware/i18n.go
   func I18nMiddleware(i18nService *i18n.I18n) fiber.Handler {
       return func(c *fiber.Ctx) error {
           // Priority: Query param > Header > User preference > Default
           lang := c.Query("lang")
           if lang == "" {
               lang = c.Get("Accept-Language")
           }

           // Parse and validate language
           lang = parseLanguage(lang) // Extract "en" from "en-US"
           if lang != "en" && lang != "ar" {
               lang = "en" // Default fallback
           }

           // Store in context
           c.Locals("lang", lang)
           return c.Next()
       }
   }

   func GetLanguage(c *fiber.Ctx) string {
       if lang, ok := c.Locals("lang").(string); ok {
           return lang
       }
       return "en"
   }
   ```

4. **Helper Functions**

   ```go
   // internal/pkg/i18n/helpers.go
   func GetLocalizedField(lang, enValue, arValue string) string {
       if lang == "ar" && arValue != "" {
           return arValue
       }
       return enValue
   }

   func BuildLocalizedResponse(lang string, obj interface{}) interface{} {
       // Use reflection to build response with correct language
   }
   ```

5. **Update Response Helpers**

   ```go
   // internal/common/responses/response.go
   func SuccessWithMessage(c *fiber.Ctx, messageKey string, data interface{}) error {
       lang := GetLanguage(c)
       message := i18n.T(lang, messageKey)
       return c.JSON(SuccessResponse{
           Success: true,
           Message: message,
           Data:    data,
       })
   }

   func ErrorWithMessage(c *fiber.Ctx, statusCode int, messageKey string) error {
       lang := GetLanguage(c)
       message := i18n.T(lang, messageKey)
       return c.Status(statusCode).JSON(ErrorResponse{
           Success: false,
           Message: message,
       })
   }
   ```

6. **Update User Model**

   ```go
   // Add to user preferences
   type User struct {
       // ... existing fields
       PreferredLanguage string `gorm:"default:en" json:"preferred_language"`
   }
   ```

7. **Translation Management Service**

   ```go
   // internal/modules/i18n/services/translation_service.go
   type TranslationService interface {
       GetTranslation(key, lang string) (string, error)
       SetTranslation(key, en, ar string) error
       GetAllTranslations(lang string) (map[string]string, error)
       LoadTranslationsFromFile(lang, filePath string) error
   }
   ```

8. **Admin Translation Management**

   ```go
   // internal/modules/i18n/handlers/translation_handler.go
   func (h *TranslationHandler) ListTranslations(c *fiber.Ctx) error
   func (h *TranslationHandler) CreateTranslation(c *fiber.Ctx) error
   func (h *TranslationHandler) UpdateTranslation(c *fiber.Ctx) error
   func (h *TranslationHandler) DeleteTranslation(c *fiber.Ctx) error
   ```

9. **Database Model Pattern for Bilingual Content**

   ```go
   // Pattern to be used in future modules (Store, Product, etc.)
   type BilingualField struct {
       EN string `json:"en"`
       AR string `json:"ar"`
   }

   // Example usage in Store
   type Store struct {
       BaseModel
       Name        BilingualField `gorm:"type:jsonb" json:"name"`
       Description BilingualField `gorm:"type:jsonb" json:"description"`
       // OR separate columns (better for querying)
       NameEN         string `json:"name_en"`
       NameAR         string `json:"name_ar"`
       DescriptionEN  string `json:"description_en"`
       DescriptionAR  string `json:"description_ar"`
   }

   // Response building
   func (s *Store) ToResponse(lang string) StoreResponse {
       return StoreResponse{
           ID:          s.ID,
           Name:        GetLocalizedField(lang, s.NameEN, s.NameAR),
           Description: GetLocalizedField(lang, s.DescriptionEN, s.DescriptionAR),
       }
   }
   ```

10. **Update Validation Error Messages**
    ```go
    // internal/common/validators/validator.go
    func TranslateValidationErrors(lang string, errors validator.ValidationErrors) []string {
        var messages []string
        for _, err := range errors {
            message := i18n.T(lang, "validation."+err.Tag())
            // Replace placeholders
            message = strings.Replace(message, "{{field}}", err.Field(), -1)
            messages = append(messages, message)
        }
        return messages
    }
    ```

#### API Endpoints

| Method | Endpoint                    | Description                   | Auth Required |
| ------ | --------------------------- | ----------------------------- | ------------- |
| GET    | `/api/v1/translations`      | List all translations (admin) | Yes (Admin)   |
| POST   | `/api/v1/translations`      | Create translation (admin)    | Yes (Admin)   |
| PUT    | `/api/v1/translations/:key` | Update translation (admin)    | Yes (Admin)   |
| DELETE | `/api/v1/translations/:key` | Delete translation (admin)    | Yes (Admin)   |

#### Language Detection Flow

1. Check `?lang=en` query parameter
2. Check `Accept-Language` header
3. Check user's saved preference (if authenticated)
4. Default to English

**Request Examples:**

```bash
# Using query parameter
GET /api/v1/stores?lang=ar

# Using header
GET /api/v1/stores
Accept-Language: ar

# Response will be in Arabic
{
  "success": true,
  "message": "تم جلب المتاجر بنجاح",
  "data": [
    {
      "id": "...",
      "name": "مطعم البيك",
      "description": "أفضل مطعم للوجبات السريعة"
    }
  ]
}
```

#### Deliverables

- ✅ i18n infrastructure set up
- ✅ Translation files for English and Arabic
- ✅ Language detection middleware
- ✅ All API responses support both languages
- ✅ Error messages translated
- ✅ Validation messages translated
- ✅ Database pattern for bilingual content
- ✅ Admin translation management

#### Testing Criteria

- API responses change based on Accept-Language header
- Query parameter `?lang=ar` overrides header
- All error messages available in both languages
- Validation errors translated correctly
- User can set preferred language
- Missing translations fall back to English

---

### Sprint 5: User/Customer Module (Week 5)

#### Goals

- Complete user profile management
- Implement address management (CRUD)
- Add file upload for profile pictures (AWS S3)
- Implement profile picture upload and management
- Password change functionality

#### Database Schema

```sql
-- Migration: 000005_create_user_tables.up.sql

CREATE TABLE addresses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label VARCHAR(100), -- home, work, other
    address_line1 TEXT NOT NULL,
    address_line2 TEXT,
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100),
    postal_code VARCHAR(20),
    country VARCHAR(100) NOT NULL,
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    is_default BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

CREATE INDEX idx_addresses_user_id ON addresses(user_id);
CREATE INDEX idx_addresses_is_default ON addresses(user_id, is_default);
```

#### Tasks

1. **AWS S3 Service**

   ```go
   // internal/pkg/s3/s3.go
   type S3Service struct {
       client     *s3.Client
       bucketName string
       region     string
   }

   func NewS3Service(region, bucketName, accessKey, secretKey string) (*S3Service, error)
   func (s *S3Service) UploadFile(key string, file io.Reader, contentType string) (string, error)
   func (s *S3Service) DeleteFile(key string) error
   func (s *S3Service) GetPresignedURL(key string, expiry time.Duration) (string, error)
   func (s *S3Service) GenerateUploadURL(key string, expiry time.Duration) (string, error)
   ```

2. **Address Model**

   ```go
   // internal/modules/user/models/address.go
   type Address struct {
       BaseModel
       UserID       uuid.UUID `gorm:"not null;index" json:"user_id"`
       Label        string    `json:"label"` // home, work, other
       AddressLine1 string    `gorm:"not null" json:"address_line1"`
       AddressLine2 *string   `json:"address_line2,omitempty"`
       City         string    `gorm:"not null" json:"city"`
       State        *string   `json:"state,omitempty"`
       PostalCode   *string   `json:"postal_code,omitempty"`
       Country      string    `gorm:"not null" json:"country"`
       Latitude     *float64  `json:"latitude,omitempty"`
       Longitude    *float64  `json:"longitude,omitempty"`
       IsDefault    bool      `gorm:"default:false" json:"is_default"`

       User User `gorm:"foreignKey:UserID" json:"-"`
   }
   ```

3. **User DTOs**

   ```go
   // internal/modules/user/dto/user.go
   type UpdateProfileRequest struct {
       Name     string `json:"name" validate:"omitempty,min=2"`
       Phone    string `json:"phone" validate:"omitempty,e164"`
       Language string `json:"language" validate:"omitempty,oneof=en ar"`
   }

   type ChangePasswordRequest struct {
       CurrentPassword string `json:"current_password" validate:"required"`
       NewPassword     string `json:"new_password" validate:"required,min=8"`
   }

   type UserResponse struct {
       ID            uuid.UUID `json:"id"`
       Email         string    `json:"email"`
       Name          string    `json:"name"`
       Phone         *string   `json:"phone,omitempty"`
       Role          string    `json:"role"`
       EmailVerified bool      `json:"email_verified"`
       AvatarURL     *string   `json:"avatar_url,omitempty"`
       Language      string    `json:"language"`
       CreatedAt     time.Time `json:"created_at"`
   }
   ```

4. **Address DTOs**

   ```go
   // internal/modules/user/dto/address.go
   type CreateAddressRequest struct {
       Label        string   `json:"label" validate:"omitempty,oneof=home work other"`
       AddressLine1 string   `json:"address_line1" validate:"required"`
       AddressLine2 string   `json:"address_line2"`
       City         string   `json:"city" validate:"required"`
       State        string   `json:"state"`
       PostalCode   string   `json:"postal_code"`
       Country      string   `json:"country" validate:"required"`
       Latitude     *float64 `json:"latitude" validate:"omitempty,latitude"`
       Longitude    *float64 `json:"longitude" validate:"omitempty,longitude"`
       IsDefault    bool     `json:"is_default"`
   }

   type UpdateAddressRequest struct {
       Label        string   `json:"label" validate:"omitempty,oneof=home work other"`
       AddressLine1 string   `json:"address_line1"`
       AddressLine2 string   `json:"address_line2"`
       City         string   `json:"city"`
       State        string   `json:"state"`
       PostalCode   string   `json:"postal_code"`
       Country      string   `json:"country"`
       Latitude     *float64 `json:"latitude" validate:"omitempty,latitude"`
       Longitude    *float64 `json:"longitude" validate:"omitempty,longitude"`
       IsDefault    bool     `json:"is_default"`
   }

   type AddressResponse struct {
       ID           uuid.UUID `json:"id"`
       Label        string    `json:"label"`
       AddressLine1 string    `json:"address_line1"`
       AddressLine2 *string   `json:"address_line2,omitempty"`
       City         string    `json:"city"`
       State        *string   `json:"state,omitempty"`
       PostalCode   *string   `json:"postal_code,omitempty"`
       Country      string    `json:"country"`
       Latitude     *float64  `json:"latitude,omitempty"`
       Longitude    *float64  `json:"longitude,omitempty"`
       IsDefault    bool      `json:"is_default"`
       CreatedAt    time.Time `json:"created_at"`
   }
   ```

5. **User Repository**

   ```go
   // internal/modules/user/repository/user_repository.go
   type UserRepository interface {
       GetUserByID(id uuid.UUID) (*models.User, error)
       UpdateUser(user *models.User) error
       UploadAvatar(userID uuid.UUID, avatarURL string) error

       // Address methods
       CreateAddress(address *models.Address) error
       GetAddressByID(id uuid.UUID) (*models.Address, error)
       GetUserAddresses(userID uuid.UUID) ([]*models.Address, error)
       UpdateAddress(address *models.Address) error
       DeleteAddress(id uuid.UUID) error
       SetDefaultAddress(userID, addressID uuid.UUID) error
       UnsetAllDefaultAddresses(userID uuid.UUID) error
   }
   ```

6. **User Service**

   ```go
   // internal/modules/user/services/user_service.go
   type UserService interface {
       GetProfile(userID uuid.UUID) (*dto.UserResponse, error)
       UpdateProfile(userID uuid.UUID, req *dto.UpdateProfileRequest) (*dto.UserResponse, error)
       ChangePassword(userID uuid.UUID, req *dto.ChangePasswordRequest) error
       UploadAvatar(userID uuid.UUID, file multipart.File, filename string) (*dto.UserResponse, error)
       DeleteAvatar(userID uuid.UUID) error

       // Address methods
       CreateAddress(userID uuid.UUID, req *dto.CreateAddressRequest) (*dto.AddressResponse, error)
       GetAddresses(userID uuid.UUID) ([]*dto.AddressResponse, error)
       GetAddress(userID, addressID uuid.UUID) (*dto.AddressResponse, error)
       UpdateAddress(userID, addressID uuid.UUID, req *dto.UpdateAddressRequest) (*dto.AddressResponse, error)
       DeleteAddress(userID, addressID uuid.UUID) error
       SetDefaultAddress(userID, addressID uuid.UUID) error
   }
   ```

7. **File Upload Helpers**

   ```go
   // internal/pkg/upload/upload.go
   func ValidateImage(file multipart.File) error {
       // Check file type (JPEG, PNG)
       // Check file size (max 5MB)
       // Validate image dimensions
   }

   func GenerateUniqueFilename(originalFilename string) string {
       ext := filepath.Ext(originalFilename)
       return fmt.Sprintf("%s%s", uuid.New().String(), ext)
   }

   func ResizeImage(file multipart.File, maxWidth, maxHeight int) (io.Reader, error) {
       // Optional: Use imaging library to resize
   }
   ```

8. **User Handlers**

   ```go
   // internal/modules/user/handlers/user_handler.go
   func (h *UserHandler) GetProfile(c *fiber.Ctx) error
   func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error
   func (h *UserHandler) ChangePassword(c *fiber.Ctx) error
   func (h *UserHandler) UploadAvatar(c *fiber.Ctx) error
   func (h *UserHandler) DeleteAvatar(c *fiber.Ctx) error

   func (h *UserHandler) CreateAddress(c *fiber.Ctx) error
   func (h *UserHandler) GetAddresses(c *fiber.Ctx) error
   func (h *UserHandler) GetAddress(c *fiber.Ctx) error
   func (h *UserHandler) UpdateAddress(c *fiber.Ctx) error
   func (h *UserHandler) DeleteAddress(c *fiber.Ctx) error
   func (h *UserHandler) SetDefaultAddress(c *fiber.Ctx) error
   ```

9. **Routes Setup**

   ```go
   // internal/modules/user/routes.go
   func SetupUserRoutes(app *fiber.App, handler *handlers.UserHandler, authMiddleware fiber.Handler) {
       users := app.Group("/api/v1/users", authMiddleware)

       // Profile
       users.Get("/profile", handler.GetProfile)
       users.Put("/profile", handler.UpdateProfile)
       users.Put("/change-password", handler.ChangePassword)
       users.Post("/avatar", handler.UploadAvatar)
       users.Delete("/avatar", handler.DeleteAvatar)

       // Addresses
       users.Post("/addresses", handler.CreateAddress)
       users.Get("/addresses", handler.GetAddresses)
       users.Get("/addresses/:id", handler.GetAddress)
       users.Put("/addresses/:id", handler.UpdateAddress)
       users.Delete("/addresses/:id", handler.DeleteAddress)
       users.Patch("/addresses/:id/default", handler.SetDefaultAddress)
   }
   ```

10. **Address Business Logic**
    - When setting an address as default, unset all other default addresses for that user
    - Validate lat/long coordinates if provided
    - Prevent deleting default address (or auto-set another as default)

#### API Endpoints

| Method | Endpoint                              | Description         | Auth Required |
| ------ | ------------------------------------- | ------------------- | ------------- |
| GET    | `/api/v1/users/profile`               | Get user profile    | Yes           |
| PUT    | `/api/v1/users/profile`               | Update profile      | Yes           |
| PUT    | `/api/v1/users/change-password`       | Change password     | Yes           |
| POST   | `/api/v1/users/avatar`                | Upload avatar       | Yes           |
| DELETE | `/api/v1/users/avatar`                | Delete avatar       | Yes           |
| POST   | `/api/v1/users/addresses`             | Create address      | Yes           |
| GET    | `/api/v1/users/addresses`             | List addresses      | Yes           |
| GET    | `/api/v1/users/addresses/:id`         | Get address         | Yes           |
| PUT    | `/api/v1/users/addresses/:id`         | Update address      | Yes           |
| DELETE | `/api/v1/users/addresses/:id`         | Delete address      | Yes           |
| PATCH  | `/api/v1/users/addresses/:id/default` | Set default address | Yes           |

#### S3 Bucket Structure

```
goorder-bucket/
└── users/
    └── {user_id}/
        └── avatar.jpg
```

#### Deliverables

- ✅ User profile CRUD
- ✅ Address CRUD with validation
- ✅ Default address logic
- ✅ AWS S3 integration
- ✅ Avatar upload/delete
- ✅ Password change with validation
- ✅ All endpoints tested

#### Testing Criteria

- Can get user profile
- Can update profile fields
- Can change password (validates old password)
- Can upload avatar to S3
- Avatar URL returned in profile
- Can create/update/delete addresses
- Only one default address per user
- Geolocation coordinates validated
- File upload validates image type and size

---

### Sprint 6: Store Module (Week 6)

#### Goals

- Implement store registration
- Store profile management
- Store categories
- Store search and filtering
- Operating hours management
- Image uploads (logo, cover)

#### Database Schema

```sql
-- Migration: 000006_create_store_tables.up.sql

CREATE TABLE store_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name_en VARCHAR(100) NOT NULL,
    name_ar VARCHAR(100) NOT NULL,
    icon_url TEXT,
    display_order INT DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE stores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users(id),
    category_id UUID REFERENCES store_categories(id),
    name_en VARCHAR(255) NOT NULL,
    name_ar VARCHAR(255) NOT NULL,
    description_en TEXT,
    description_ar TEXT,
    logo_url TEXT,
    cover_image_url TEXT,
    phone VARCHAR(20) NOT NULL,
    email VARCHAR(255),
    address TEXT NOT NULL,
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100),
    country VARCHAR(100) NOT NULL,
    postal_code VARCHAR(20),
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending', -- pending, approved, rejected, suspended, active
    is_open BOOLEAN DEFAULT FALSE,
    opening_hours JSONB, -- {"monday": {"open": "09:00", "close": "22:00", "closed": false}, ...}
    delivery_radius DECIMAL(5, 2) DEFAULT 10.0, -- in kilometers
    minimum_order DECIMAL(10, 2) DEFAULT 0.00,
    delivery_fee DECIMAL(10, 2) DEFAULT 0.00,
    estimated_delivery_time INT DEFAULT 30, -- in minutes
    rating DECIMAL(2, 1) DEFAULT 0.0,
    total_reviews INT DEFAULT 0,
    total_orders INT DEFAULT 0,
    is_featured BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

CREATE INDEX idx_stores_owner_id ON stores(owner_id);
CREATE INDEX idx_stores_category_id ON stores(category_id);
CREATE INDEX idx_stores_status ON stores(status);
CREATE INDEX idx_stores_location ON stores(latitude, longitude);
CREATE INDEX idx_stores_city ON stores(city);
CREATE INDEX idx_stores_rating ON stores(rating);
```

#### Tasks

1. **Store Models**

   ```go
   // internal/modules/store/models/store.go
   type Store struct {
       BaseModel
       OwnerID              uuid.UUID      `gorm:"not null;index" json:"owner_id"`
       CategoryID           *uuid.UUID     `gorm:"index" json:"category_id,omitempty"`
       NameEN               string         `gorm:"not null" json:"name_en"`
       NameAR               string         `gorm:"not null" json:"name_ar"`
       DescriptionEN        *string        `json:"description_en,omitempty"`
       DescriptionAR        *string        `json:"description_ar,omitempty"`
       LogoURL              *string        `json:"logo_url,omitempty"`
       CoverImageURL        *string        `json:"cover_image_url,omitempty"`
       Phone                string         `gorm:"not null" json:"phone"`
       Email                *string        `json:"email,omitempty"`
       Address              string         `gorm:"not null" json:"address"`
       City                 string         `gorm:"not null;index" json:"city"`
       State                *string        `json:"state,omitempty"`
       Country              string         `gorm:"not null" json:"country"`
       PostalCode           *string        `json:"postal_code,omitempty"`
       Latitude             float64        `gorm:"not null;index:idx_stores_location" json:"latitude"`
       Longitude            float64        `gorm:"not null;index:idx_stores_location" json:"longitude"`
       Status               string         `gorm:"default:pending;index" json:"status"`
       IsOpen               bool           `gorm:"default:false" json:"is_open"`
       OpeningHours         datatypes.JSON `gorm:"type:jsonb" json:"opening_hours,omitempty"`
       DeliveryRadius       float64        `gorm:"default:10.0" json:"delivery_radius"`
       MinimumOrder         float64        `gorm:"default:0.00" json:"minimum_order"`
       DeliveryFee          float64        `gorm:"default:0.00" json:"delivery_fee"`
       EstimatedDeliveryTime int           `gorm:"default:30" json:"estimated_delivery_time"`
       Rating               float64        `gorm:"default:0.0;index" json:"rating"`
       TotalReviews         int            `gorm:"default:0" json:"total_reviews"`
       TotalOrders          int            `gorm:"default:0" json:"total_orders"`
       IsFeatured           bool           `gorm:"default:false" json:"is_featured"`

       Owner    User           `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
       Category *StoreCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
   }

   type StoreCategory struct {
       BaseModel
       NameEN       string  `gorm:"not null" json:"name_en"`
       NameAR       string  `gorm:"not null" json:"name_ar"`
       IconURL      *string `json:"icon_url,omitempty"`
       DisplayOrder int     `gorm:"default:0" json:"display_order"`
       IsActive     bool    `gorm:"default:true" json:"is_active"`
   }

   type OpeningHours struct {
       Monday    DaySchedule `json:"monday"`
       Tuesday   DaySchedule `json:"tuesday"`
       Wednesday DaySchedule `json:"wednesday"`
       Thursday  DaySchedule `json:"thursday"`
       Friday    DaySchedule `json:"friday"`
       Saturday  DaySchedule `json:"saturday"`
       Sunday    DaySchedule `json:"sunday"`
   }

   type DaySchedule struct {
       Open   string `json:"open"`   // "09:00"
       Close  string `json:"close"`  // "22:00"
       Closed bool   `json:"closed"` // true if closed on this day
   }
   ```

2. **Store DTOs**

   ```go
   // internal/modules/store/dto/store.go
   type CreateStoreRequest struct {
       NameEN                string            `json:"name_en" validate:"required,min=2"`
       NameAR                string            `json:"name_ar" validate:"required,min=2"`
       DescriptionEN         string            `json:"description_en"`
       DescriptionAR         string            `json:"description_ar"`
       CategoryID            string            `json:"category_id" validate:"required,uuid"`
       Phone                 string            `json:"phone" validate:"required,e164"`
       Email                 string            `json:"email" validate:"omitempty,email"`
       Address               string            `json:"address" validate:"required"`
       City                  string            `json:"city" validate:"required"`
       State                 string            `json:"state"`
       Country               string            `json:"country" validate:"required"`
       PostalCode            string            `json:"postal_code"`
       Latitude              float64           `json:"latitude" validate:"required,latitude"`
       Longitude             float64           `json:"longitude" validate:"required,longitude"`
       DeliveryRadius        float64           `json:"delivery_radius" validate:"omitempty,min=0"`
       MinimumOrder          float64           `json:"minimum_order" validate:"omitempty,min=0"`
       DeliveryFee           float64           `json:"delivery_fee" validate:"omitempty,min=0"`
       EstimatedDeliveryTime int               `json:"estimated_delivery_time" validate:"omitempty,min=0"`
       OpeningHours          *OpeningHours     `json:"opening_hours"`
   }

   type UpdateStoreRequest struct {
       NameEN                string        `json:"name_en" validate:"omitempty,min=2"`
       NameAR                string        `json:"name_ar" validate:"omitempty,min=2"`
       DescriptionEN         string        `json:"description_en"`
       DescriptionAR         string        `json:"description_ar"`
       Phone                 string        `json:"phone" validate:"omitempty,e164"`
       Email                 string        `json:"email" validate:"omitempty,email"`
       DeliveryRadius        float64       `json:"delivery_radius" validate:"omitempty,min=0"`
       MinimumOrder          float64       `json:"minimum_order" validate:"omitempty,min=0"`
       DeliveryFee           float64       `json:"delivery_fee" validate:"omitempty,min=0"`
       EstimatedDeliveryTime int           `json:"estimated_delivery_time" validate:"omitempty,min=0"`
       OpeningHours          *OpeningHours `json:"opening_hours"`
   }

   type StoreResponse struct {
       ID                    uuid.UUID  `json:"id"`
       Name                  string     `json:"name"`
       Description           string     `json:"description"`
       LogoURL               *string    `json:"logo_url,omitempty"`
       CoverImageURL         *string    `json:"cover_image_url,omitempty"`
       Phone                 string     `json:"phone"`
       Email                 *string    `json:"email,omitempty"`
       Address               string     `json:"address"`
       City                  string     `json:"city"`
       Latitude              float64    `json:"latitude"`
       Longitude             float64    `json:"longitude"`
       Status                string     `json:"status"`
       IsOpen                bool       `json:"is_open"`
       Category              *CategoryResponse `json:"category,omitempty"`
       DeliveryRadius        float64    `json:"delivery_radius"`
       MinimumOrder          float64    `json:"minimum_order"`
       DeliveryFee           float64    `json:"delivery_fee"`
       EstimatedDeliveryTime int        `json:"estimated_delivery_time"`
       Rating                float64    `json:"rating"`
       TotalReviews          int        `json:"total_reviews"`
       TotalOrders           int        `json:"total_orders"`
       IsFeatured            bool       `json:"is_featured"`
       CreatedAt             time.Time  `json:"created_at"`
   }

   type ListStoresQuery struct {
       Page       int     `query:"page" validate:"omitempty,min=1"`
       Limit      int     `query:"limit" validate:"omitempty,min=1,max=100"`
       Search     string  `query:"search"`
       CategoryID string  `query:"category_id" validate:"omitempty,uuid"`
       City       string  `query:"city"`
       Latitude   float64 `query:"latitude" validate:"omitempty,latitude"`
       Longitude  float64 `query:"longitude" validate:"omitempty,longitude"`
       Radius     float64 `query:"radius" validate:"omitempty,min=0"` // in km
       MinRating  float64 `query:"min_rating" validate:"omitempty,min=0,max=5"`
       SortBy     string  `query:"sort_by" validate:"omitempty,oneof=rating distance name"`
       IsOpen     *bool   `query:"is_open"`
   }
   ```

3. **Store Repository**

   ```go
   // internal/modules/store/repository/store_repository.go
   type StoreRepository interface {
       CreateStore(store *models.Store) error
       GetStoreByID(id uuid.UUID) (*models.Store, error)
       GetStoreByOwnerID(ownerID uuid.UUID) (*models.Store, error)
       UpdateStore(store *models.Store) error
       DeleteStore(id uuid.UUID) error
       ListStores(filters *dto.ListStoresQuery) ([]*models.Store, int64, error)
       SearchStores(query string, limit int) ([]*models.Store, error)
       GetNearbyStores(lat, lng, radiusKM float64, limit int) ([]*models.Store, error)
       UpdateStoreStatus(id uuid.UUID, status string) error
       ToggleStoreOpen(id uuid.UUID, isOpen bool) error

       // Category methods
       CreateCategory(category *models.StoreCategory) error
       GetCategories() ([]*models.StoreCategory, error)
       GetCategoryByID(id uuid.UUID) (*models.StoreCategory, error)
   }
   ```

4. **Store Service**

   ```go
   // internal/modules/store/services/store_service.go
   type StoreService interface {
       CreateStore(ownerID uuid.UUID, req *dto.CreateStoreRequest) (*dto.StoreResponse, error)
       GetStore(id uuid.UUID, lang string) (*dto.StoreResponse, error)
       GetMyStore(ownerID uuid.UUID, lang string) (*dto.StoreResponse, error)
       UpdateStore(ownerID, storeID uuid.UUID, req *dto.UpdateStoreRequest) (*dto.StoreResponse, error)
       DeleteStore(ownerID, storeID uuid.UUID) error
       ListStores(query *dto.ListStoresQuery, lang string) ([]*dto.StoreResponse, int64, error)
       ToggleStoreOpen(ownerID, storeID uuid.UUID, isOpen bool) error
       UploadLogo(ownerID, storeID uuid.UUID, file multipart.File, filename string) (*dto.StoreResponse, error)
       UploadCoverImage(ownerID, storeID uuid.UUID, file multipart.File, filename string) (*dto.StoreResponse, error)

       // Category methods
       GetCategories(lang string) ([]*dto.CategoryResponse, error)
   }
   ```

5. **Geolocation Helpers**

   ```go
   // internal/pkg/geo/distance.go
   func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
       // Haversine formula
       // Returns distance in kilometers
   }

   func IsWithinRadius(lat1, lon1, lat2, lon2, radiusKM float64) bool {
       distance := CalculateDistance(lat1, lon1, lat2, lon2)
       return distance <= radiusKM
   }
   ```

6. **Store Handlers**

   ```go
   // internal/modules/store/handlers/store_handler.go
   func (h *StoreHandler) CreateStore(c *fiber.Ctx) error
   func (h *StoreHandler) GetStore(c *fiber.Ctx) error
   func (h *StoreHandler) GetMyStore(c *fiber.Ctx) error
   func (h *StoreHandler) UpdateStore(c *fiber.Ctx) error
   func (h *StoreHandler) DeleteStore(c *fiber.Ctx) error
   func (h *StoreHandler) ListStores(c *fiber.Ctx) error
   func (h *StoreHandler) ToggleOpen(c *fiber.Ctx) error
   func (h *StoreHandler) UploadLogo(c *fiber.Ctx) error
   func (h *StoreHandler) UploadCoverImage(c *fiber.Ctx) error

   func (h *StoreHandler) GetCategories(c *fiber.Ctx) error
   ```

7. **RBAC Middleware**

   ```go
   // internal/middleware/rbac.go
   func RequireRole(roles ...string) fiber.Handler {
       return func(c *fiber.Ctx) error {
           userRole := c.Locals("user_role").(string)
           for _, role := range roles {
               if userRole == role {
                   return c.Next()
               }
           }
           return fiber.ErrForbidden
       }
   }

   func IsStoreOwner() fiber.Handler {
       return func(c *fiber.Ctx) error {
           userID := c.Locals("user_id").(uuid.UUID)
           storeID := c.Params("id")
           // Check if user owns the store
       }
   }
   ```

8. **Routes Setup**

   ```go
   // internal/modules/store/routes.go
   func SetupStoreRoutes(app *fiber.App, handler *handlers.StoreHandler, authMiddleware fiber.Handler) {
       stores := app.Group("/api/v1/stores")

       // Public routes
       stores.Get("/", handler.ListStores)
       stores.Get("/categories", handler.GetCategories)
       stores.Get("/:id", handler.GetStore)

       // Protected routes (store owner)
       stores.Post("/", authMiddleware, handler.CreateStore)
       stores.Get("/my/store", authMiddleware, handler.GetMyStore)
       stores.Put("/:id", authMiddleware, handler.UpdateStore)
       stores.Delete("/:id", authMiddleware, handler.DeleteStore)
       stores.Patch("/:id/toggle-open", authMiddleware, handler.ToggleOpen)
       stores.Post("/:id/logo", authMiddleware, handler.UploadLogo)
       stores.Post("/:id/cover", authMiddleware, handler.UploadCoverImage)
   }
   ```

9. **Store Status Workflow**
   - When store is created → status = "pending"
   - Admin approves → status = "approved"
   - Admin rejects → status = "rejected"
   - Admin can suspend → status = "suspended"
   - Only "approved" stores can be opened

10. **Seed Categories**
    ```go
    // migrations/seeds/store_categories.go
    var DefaultCategories = []models.StoreCategory{
        {NameEN: "Restaurants", NameAR: "مطاعم"},
        {NameEN: "Fast Food", NameAR: "وجبات سريعة"},
        {NameEN: "Groceries", NameAR: "بقالة"},
        {NameEN: "Pharmacy", NameAR: "صيدلية"},
        {NameEN: "Bakery", NameAR: "مخبز"},
        {NameEN: "Desserts", NameAR: "حلويات"},
        {NameEN: "Coffee", NameAR: "مقاهي"},
    }
    ```

#### API Endpoints

| Method | Endpoint                         | Description        | Auth Required |
| ------ | -------------------------------- | ------------------ | ------------- |
| GET    | `/api/v1/stores`                 | List/search stores | No            |
| GET    | `/api/v1/stores/categories`      | List categories    | No            |
| GET    | `/api/v1/stores/:id`             | Get store details  | No            |
| POST   | `/api/v1/stores`                 | Create store       | Yes (User)    |
| GET    | `/api/v1/stores/my/store`        | Get my store       | Yes (Owner)   |
| PUT    | `/api/v1/stores/:id`             | Update store       | Yes (Owner)   |
| DELETE | `/api/v1/stores/:id`             | Delete store       | Yes (Owner)   |
| PATCH  | `/api/v1/stores/:id/toggle-open` | Open/close store   | Yes (Owner)   |
| POST   | `/api/v1/stores/:id/logo`        | Upload logo        | Yes (Owner)   |
| POST   | `/api/v1/stores/:id/cover`       | Upload cover       | Yes (Owner)   |

#### S3 Bucket Structure

```
goorder-bucket/
└── stores/
    └── {store_id}/
        ├── logo.jpg
        └── cover.jpg
```

#### Deliverables

- ✅ Store CRUD operations
- ✅ Store categories
- ✅ Store search and filtering
- ✅ Nearby stores (geolocation)
- ✅ Operating hours management
- ✅ Store status workflow
- ✅ Image uploads (logo, cover)
- ✅ Bilingual support for store data
- ✅ RBAC for store owners

#### Testing Criteria

- Can create store (pending approval)
- Can update own store
- Can toggle open/closed
- Search returns relevant stores
- Nearby stores sorted by distance
- Categories returned in correct language
- Only approved stores shown to customers
- Owner can only modify their own store
- Images uploaded to S3 successfully

---

_Due to length constraints, I'll continue with the remaining sprints. Would you like me to continue with Sprint 7 onwards?_
