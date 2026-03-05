# Quickstart: Backend Translations (i18n)

**Feature**: `001-add-translations`  
**Branch**: `001-add-translations`

This guide covers how to run, test, and verify the i18n feature locally from scratch.

---

## Prerequisites

- Docker running (`goorder_postgres`, `goorder_redis` containers)
- Go 1.21+ installed
- `goose` available via `go run github.com/pressly/goose/v3/cmd/goose@latest`
- `.env` file configured (copy from `.env.example`)

---

## 1. Start Infrastructure

```bash
docker start goorder_postgres goorder_redis
```

Verify both are running:
```bash
docker ps --filter "name=goorder_postgres" --filter "name=goorder_redis"
```

---

## 2. Run Migrations

Apply all pending migrations (including the new i18n tables):

```bash
go run github.com/pressly/goose/v3/cmd/goose@latest \
  -dir migrations postgres \
  "host=localhost port=5432 user=goorder password=goorder123 dbname=goorder_db sslmode=disable" \
  up
```

Expected new tables after migration:
- `user_preferences`
- `translations`
- `entity_translations`

Verify:
```bash
psql "host=localhost port=5432 user=goorder password=goorder123 dbname=goorder_db sslmode=disable" \
  -c "\dt user_preferences translations entity_translations"
```

---

## 3. Build and Start the Server

```bash
pkill -f goorder-main 2>/dev/null; \
go build -o /tmp/goorder-main ./cmd/api && \
DB_HOST=localhost nohup /tmp/goorder-main > /tmp/goorder-native.log 2>&1 &
```

Verify startup (translation baseline loaded):
```bash
tail -f /tmp/goorder-native.log
# Expect: "Translation cache loaded", "Background reload started"
```

Health check:
```bash
curl -s http://localhost:8080/api/v1/health | jq .
```

---

## 4. Verify Language Resolution

### 4a. Default (English fallback)
```bash
# Trigger a validation error — should return English message
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{}' | jq .error.message
# Expected: "Validation failed" (English)
```

### 4b. Arabic via query param
```bash
curl -s -X POST "http://localhost:8080/api/v1/auth/register?lang=ar" \
  -H "Content-Type: application/json" \
  -d '{}' | jq .error.message
# Expected: Arabic equivalent
```

### 4c. Arabic via Accept-Language header
```bash
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -H "Accept-Language: ar" \
  -d '{}' | jq .error.message
# Expected: Arabic equivalent
```

---

## 5. User Preference Endpoints

### Save language preference (requires auth token)
```bash
# First, get a token
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}' | jq -r .data.access_token)

# Save Arabic preference
curl -s -X PUT http://localhost:8080/api/v1/users/preferences \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"language":"ar"}' | jq .

# Get preference
curl -s http://localhost:8080/api/v1/users/preferences \
  -H "Authorization: Bearer $TOKEN" | jq .data.language
# Expected: "ar"
```

### Verify preference is used automatically (no lang param)
```bash
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{}' | jq .error.message
# Expected: Arabic message (preference applied automatically)
```

---

## 6. Admin Translation Management

### Get an admin token
```bash
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"adminpassword"}' | jq -r .data.access_token)
```

### List all translations
```bash
curl -s "http://localhost:8080/api/v1/translations?page=1&limit=10" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq .
```

### Create a new translation
```bash
curl -s -X POST http://localhost:8080/api/v1/translations \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "key": "order.confirmed",
    "en": "Order confirmed",
    "ar": "تم تأكيد الطلب",
    "category": "general"
  }' | jq .
```

### Update a translation
```bash
curl -s -X PUT http://localhost:8080/api/v1/translations/order.confirmed \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"en": "Your order has been confirmed"}' | jq .
```

### Wait for cache reload (up to 60 seconds), then verify the updated value is live
```bash
sleep 60
curl -s "http://localhost:8080/api/v1/health" | jq .
# Use any endpoint that returns the order.confirmed key to verify new text
```

### Delete a translation
```bash
curl -s -X DELETE http://localhost:8080/api/v1/translations/order.confirmed \
  -H "Authorization: Bearer $ADMIN_TOKEN"
# Expected: 204 No Content
```

---

## 7. Run Tests

```bash
make test
# or verbose:
go test -v -race ./internal/modules/i18n/...
go test -v -race ./internal/pkg/i18n/...
go test -v -race ./internal/middleware/...
```

---

## 8. Regenerate Swagger Docs

After any handler changes:
```bash
~/go/bin/swag init -g cmd/api/main.go --output docs
```

Verify at: `http://localhost:8080/swagger/index.html`

---

## Troubleshooting

| Symptom | Likely Cause | Fix |
|---------|-------------|-----|
| Messages still in English after setting `?lang=ar` | i18n middleware not registered before route group | Ensure `I18nMiddleware` is applied globally in `setupRoutes()` |
| Translation cache not refreshing | Background goroutine panicked silently | Check `/tmp/goorder-native.log` for reload errors |
| `user_preferences` table not found | Migration not applied | Re-run `goose up` |
| 403 on translation admin endpoints | Token is not admin role | Use an account with `role: admin` |
