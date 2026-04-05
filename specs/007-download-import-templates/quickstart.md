# Quick Start: Download Import Templates API

## Prerequisites

- Go 1.25.0 installed
- PostgreSQL 15+ running
- Environment variables configured (`.env` file)
- Admin user account exists

## Setup Steps

### 1. Start Dependencies

```bash
make docker-up
```

### 2. Run Database Migrations

```bash
goose -dir migrations postgres "$DATABASE_URL" up
```

### 3. Start Development Server

```bash
make dev
# or
make run
```

## Testing the Endpoint

### 1. Login as Admin

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"your_password"}'
```

Save the `access_token` from the response.

### 2. Download Templates

```bash
curl -X GET http://localhost:8080/api/v1/admin/catalog/import/templates \
  -H "Authorization: Bearer <access_token>" \
  -o catalog_import_templates.zip
```

### 3. Verify ZIP Contents

```bash
unzip -l catalog_import_templates.zip
```

Expected output:
```
  Length      Date    Time    Name
---------  ---------- -----   ----
      xxx  2026-04-01 00:00   items_template.csv
      xxx  2026-04-01 00:00   modifier_groups_template.csv
      xxx  2026-04-01 00:00   modifier_values_template.csv
      xxx  2026-04-01 00:00   translations_template.csv
```

### 4. Test Rate Limiting

Make 11 rapid requests:
```bash
for i in {1..11}; do
  curl -s -o /dev/null -w "%{http_code}" \
    -X GET http://localhost:8080/api/v1/admin/catalog/import/templates \
    -H "Authorization: Bearer <access_token>"
  echo ""
done
```

Expected: 10 responses with `200`, 1 response with `429`

### 5. Test Authorization

As a non-admin user:
```bash
curl -X GET http://localhost:8080/api/v1/admin/catalog/import/templates \
  -H "Authorization: Bearer <non_admin_token>"
```

Expected: `403 Forbidden`

## Run Tests

```bash
# Run all tests
make test

# Run tests for this feature specifically
go test -v ./internal/modules/catalogimport/...

# Run with coverage
go test -v -cover ./internal/modules/catalogimport/...
```

## Verification Checklist

- [ ] Admin user can download ZIP file
- [ ] ZIP contains 4 CSV files with correct names
- [ ] Content-Type header is `application/zip`
- [ ] Content-Disposition header includes filename
- [ ] Non-admin user receives 403
- [ ] Unauthenticated user receives 401
- [ ] Rate limiting kicks in after 10 requests/hour
- [ ] Download attempts are logged
- [ ] Response time < 2 seconds
