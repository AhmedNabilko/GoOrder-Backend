# Quickstart: City Module

**Branch**: `001-city-module` | **Date**: 2026-03-10

---

## Prerequisites

- Go 1.21+
- Docker (for PostgreSQL)
- `goose` CLI installed (`go install github.com/pressly/goose/v3/cmd/goose@latest`)

---

## Setup

```bash
# 1. Start dependencies
make docker-up

# 2. Apply migrations (creates cities + city_translations tables)
goose -dir migrations postgres "$DATABASE_URL" up

# 3. Start the dev server
make dev
```

---

## Running Tests

```bash
# All tests with race detector
make test

# City module only
go test ./internal/modules/cities/... -v -race

# Geo utility
go test ./internal/common/geo/... -v
```

---

## Environment Variables

No new environment variables are introduced by this module. It uses the existing `DATABASE_URL`, `JWT_SECRET`, and Redis configuration.

---

## Example API Calls

### List cities (English)
```bash
curl -s http://localhost:3000/api/v1/cities \
  -H "Accept-Language: en" | jq .
```

### List cities (Arabic)
```bash
curl -s http://localhost:3000/api/v1/cities \
  -H "Accept-Language: ar" | jq .
```

### Search cities across languages
```bash
# Search by Arabic name
curl -s "http://localhost:3000/api/v1/cities?q=القاهرة" \
  -H "Accept-Language: en" | jq .

# Search by English name, get Arabic response
curl -s "http://localhost:3000/api/v1/cities?q=Cairo" \
  -H "Accept-Language: ar" | jq .
```

### Get city by ID
```bash
curl -s http://localhost:3000/api/v1/cities/a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
  -H "Accept-Language: en" | jq .
```

### Check delivery availability
```bash
# Coordinates inside Cairo boundary → is_available: true
curl -s "http://localhost:3000/api/v1/cities/delivery-check?lat=30.052&lng=31.248" \
  -H "Accept-Language: en" | jq .

# Coordinates outside any city boundary → is_available: false
curl -s "http://localhost:3000/api/v1/cities/delivery-check?lat=0&lng=0" \
  -H "Accept-Language: en" | jq .
```

### Create a city (admin)
```bash
curl -s -X POST http://localhost:3000/api/v1/cities \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "country_code": "EG",
    "country_name": "Egypt",
    "currency_code": "EGP",
    "latitude": 30.0444,
    "longitude": 31.2357,
    "boundary_polygon": [
      {"lat": 30.15, "lng": 31.10},
      {"lat": 30.15, "lng": 31.40},
      {"lat": 29.90, "lng": 31.40},
      {"lat": 29.90, "lng": 31.10}
    ],
    "status": true,
    "is_delivery_enabled": true,
    "base_delivery_fee": 15.00,
    "service_fee_rate": 0.05,
    "support_phone": "+20222345678",
    "translations": [
      {"lang": "en", "name": "Cairo", "description": "The capital of Egypt"},
      {"lang": "ar", "name": "القاهرة", "description": "عاصمة مصر"}
    ]
  }' | jq .
```

### Update a city (admin)
```bash
curl -s -X PUT http://localhost:3000/api/v1/cities/a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "base_delivery_fee": 18.00,
    "translations": [
      {"lang": "en", "name": "Greater Cairo"}
    ]
  }' | jq .
```

### Delete a city (admin)
```bash
curl -s -X DELETE http://localhost:3000/api/v1/cities/a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq .
```

---

## Key Conventions

| Concern | Pattern |
|---------|---------|
| Language resolution | `Accept-Language` header or `?lang=` query param, via `contextutil.GetLang(c)` |
| Language fallback | Missing translation → falls back to `en` |
| Auth (admin routes) | `AuthMiddleware` + `RequireAdmin()` — same as categories |
| Error responses | `responses.I18nError(c, appErr, lang)` |
| Validation | `validators.ValidateRequestI18n(c, &req, lang)` |
| Soft deletes | `gorm.DeletedAt` — all queries implicitly filter `deleted_at IS NULL` |
| Uniqueness check | `repo.NameExists(ctx, "en", name, excludeID)` before create/update |

---

## Swagger UI

After starting the server, visit: `http://localhost:3000/swagger/index.html`

The city endpoints are grouped under the **cities** tag. Run `swag init` to regenerate docs after modifying handler annotations.
