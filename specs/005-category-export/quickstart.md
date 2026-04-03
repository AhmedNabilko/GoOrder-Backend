# Quickstart: Category CSV Export

## Prerequisites

- Go 1.21+
- PostgreSQL 15+ with categories and category_translations tables populated
- Admin JWT token

## Steps

### 1. Start the application

```bash
make docker-up   # Start PostgreSQL
make run         # Or: make dev (hot reload)
```

### 2. Get an admin token

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"your_password"}'
```

Copy the `access_token` from the response.

### 3. Export all categories

```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/categories/export \
  -o categories.csv
```

### 4. Export only published categories

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/categories/export?published=true" \
  -o categories_published.csv
```

### 5. Verify output

```bash
cat categories.csv
# Expected output:
# id,name,slug
# <uuid>,<english-name>,<slug>
```

## Testing

```bash
# Run unit tests for the categories module
go test -v ./internal/modules/categories/...

# Run the specific export handler test
go test -v ./internal/modules/categories/handlers/ -run TestExportCSV
```
