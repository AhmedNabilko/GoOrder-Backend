# Store Module - Developer Quickstart

**Feature**: Store Module (Sprint 6)  
**Branch**: `001-store-module`  
**Date**: 2026-03-18

This guide helps developers set up and test the Store Module locally.

---

## Prerequisites

- Go 1.21+ installed
- Docker running (for PostgreSQL and Redis)
- goose migration tool installed
- AWS S3 bucket configured (or localstack for local S3)
- Postman or similar API testing tool

---

## 1. Environment Setup

### Start Infrastructure

```bash
# Start PostgreSQL and Redis containers
docker start goorder_postgres goorder_redis

# Or start all services
make docker-up
```

### Configure Environment Variables

Add to your `.env` file:

```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=goorder
DB_PASSWORD=goorder123
DB_NAME=goorder_db

# AWS S3 (for image storage)
AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=your_access_key
AWS_SECRET_ACCESS_KEY=your_secret_key
AWS_S3_BUCKET=goorder-stores

# Or use localstack for local development
# AWS_ENDPOINT=http://localhost:4566
# AWS_S3_BUCKET=test-bucket
```

---

## 2. Run Database Migrations

### Apply Store Module Migrations

```bash
# Navigate to project root
cd /home/kira/Work/Side\ Projects/GoOrder\ Backend

# Run migrations
goose -dir migrations postgres \
  "host=localhost port=5432 user=goorder password=goorder123 dbname=goorder_db sslmode=disable" \
  up

# You should see:
# OK    20260318000001_create_store_categories_table.up.sql
# OK    20260318000002_create_stores_table.up.sql
# OK    20260318000003_seed_store_categories.up.sql
```

### Verify Migrations

```bash
# Connect to PostgreSQL
psql -h localhost -p 5432 -U goorder -d goorder_db

# Check tables exist
\dt

# Expected tables:
# - stores
# - store_categories
# - store_translations (already exists from Sprint 3)

# Check store_status ENUM type
\dT+ store_status

# Check store categories seeded
SELECT slug, name_en, name_ar FROM store_categories ORDER BY sort_order;

# Exit psql
\q
```

---

## 3. Create Test Data

### Create Store Owner User

```bash
# Using psql or your preferred database client
psql -h localhost -p 5432 -U goorder -d goorder_db

# Insert a test user with store_owner role
INSERT INTO users (email, password, role, first_name, last_name, phone, email_verified, status)
VALUES (
  'storeowner@test.com',
  '$2a$10$examplehashedpassword',  -- Use proper bcrypt hash
  'store_owner',
  'John',
  'Doe',
  '+201234567890',
  true,
  'active'
);

# Get the user ID for next steps
SELECT id, email, role FROM users WHERE email = 'storeowner@test.com';
```

### Get JWT Token for Store Owner

```bash
# Option 1: Login via API
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "storeowner@test.com",
    "password": "your_password"
  }'

# Save the access_token from response
export TOKEN="<access_token>"
```

---

## 4. Test Store Module Endpoints

### 4.1. Create a Store

```bash
curl -X POST http://localhost:8080/api/v1/stores \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "category_id": "<category-uuid-from-db>",
    "name_en": "Pizza Palace",
    "name_ar": "قصر البيتزا",
    "description_en": "Authentic Italian pizza with fresh ingredients delivered to your door",
    "description_ar": "بيتزا إيطالية أصيلة مع مكونات طازجة توصل لباب بيتك",
    "phone": "+201234567890",
    "email": "contact@pizzapalace.com",
    "address": "123 Main Street, Nasr City",
    "city": "Cairo",
    "state": "Cairo Governorate",
    "country": "Egypt",
    "postal_code": "11371",
    "latitude": 30.0444,
    "longitude": 31.2357,
    "delivery_radius_km": 5.0,
    "delivery_fee": 15.0,
    "minimum_order": 50.0,
    "estimated_delivery_time_minutes": 30,
    "operating_hours": {
      "monday": {"open": "09:00", "close": "22:00", "closed": false},
      "tuesday": {"open": "09:00", "close": "22:00", "closed": false},
      "wednesday": {"open": "09:00", "close": "22:00", "closed": false},
      "thursday": {"open": "09:00", "close": "22:00", "closed": false},
      "friday": {"open": "11:00", "close": "23:00", "closed": false},
      "saturday": {"open": "11:00", "close": "23:00", "closed": false},
      "sunday": {"open": "", "close": "", "closed": true}
    }
  }'

# Expected response: 201 Created
# Store created with status: "pending"
# Save the store ID for next steps
export STORE_ID="<store-id-from-response>"
```

### 4.2. Get Category UUID

```bash
# Query database for category UUID
psql -h localhost -p 5432 -U goorder -d goorder_db -c \
  "SELECT id, slug, name_en FROM store_categories WHERE slug = 'restaurant';"

# Or use the API endpoint
curl http://localhost:8080/api/v1/stores/categories?lang=en
```

### 4.3. Get My Store (Store Owner)

```bash
curl http://localhost:8080/api/v1/stores/me \
  -H "Authorization: Bearer $TOKEN" \
  -H "Accept-Language: en"

# Should return the newly created store with status: "pending"
```

### 4.4. Approve Store (Admin Action)

```bash
# First, login as admin user (or create one)
export ADMIN_TOKEN="<admin_access_token>"

# Approve the store
curl -X PATCH http://localhost:8080/api/v1/admin/stores/$STORE_ID/approve \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json"

# Expected response: 200 OK
# Store status changed to "approved"
```

### 4.5. Toggle Store Open

```bash
# Now that store is approved, owner can toggle it open
curl -X PATCH http://localhost:8080/api/v1/stores/$STORE_ID/toggle-open \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"is_open": true}'

# Expected response: 200 OK
# Store is now visible in "open now" searches
```

### 4.6. Search Stores (Public Endpoint)

```bash
# Search all stores in Cairo
curl "http://localhost:8080/api/v1/stores?city=Cairo&lang=en"

# Search stores near a location
curl "http://localhost:8080/api/v1/stores?lat=30.0444&lng=31.2357&radius=10&lang=en"

# Search by text query
curl "http://localhost:8080/api/v1/stores?query=pizza&lang=ar"

# Search open stores only
curl "http://localhost:8080/api/v1/stores?open_only=true&lang=en"

# Search with sorting
curl "http://localhost:8080/api/v1/stores?lat=30.0444&lng=31.2357&radius=10&sort=distance&lang=en"
```

### 4.7. Update Store

```bash
curl -X PUT http://localhost:8080/api/v1/stores/$STORE_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "+201234567899",
    "delivery_fee": 20.0,
    "minimum_order": 75.0
  }'
```

### 4.8. Upload Logo Image

```bash
# Prepare a test image (JPEG or PNG, < 5 MB)
curl -X POST http://localhost:8080/api/v1/stores/$STORE_ID/logo \
  -H "Authorization: Bearer $TOKEN" \
  -F "logo=@/path/to/logo.jpg"

# Expected response: 200 OK with logo_url
```

---

## 5. Verify Data in Database

### Check Store Record

```sql
-- Connect to database
psql -h localhost -p 5432 -U goorder -d goorder_db

-- View store
SELECT id, status, is_open, city, rating, created_at 
FROM stores 
WHERE deleted_at IS NULL;

-- View store translations
SELECT store_id, field, lang, value 
FROM store_translations 
WHERE store_id = '<your-store-id>';

-- View store categories
SELECT slug, name_en, name_ar, sort_order 
FROM store_categories 
WHERE is_active = true 
ORDER BY sort_order;
```

---

## 6. Test Admin Workflows

### List Pending Stores

```bash
curl "http://localhost:8080/api/v1/admin/stores?status=pending" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

### Reject a Store

```bash
curl -X PATCH http://localhost:8080/api/v1/admin/stores/$STORE_ID/reject \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "rejection_reason": "Incomplete business documentation. Please provide valid business license."
  }'
```

### Suspend a Store

```bash
curl -X PATCH http://localhost:8080/api/v1/admin/stores/$STORE_ID/suspend \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "suspension_reason": "Multiple customer complaints. Account suspended pending investigation."
  }'
```

### Restore Suspended Store

```bash
curl -X PATCH http://localhost:8080/api/v1/admin/stores/$STORE_ID/restore \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json"
```

---

## 7. Test Distance Calculations

### Create Multiple Stores at Different Locations

```bash
# Store 1: Downtown Cairo (30.0444, 31.2357)
# Store 2: Giza (30.0131, 31.2089)
# Store 3: Heliopolis (30.0808, 31.3230)

# Search from a customer location
curl "http://localhost:8080/api/v1/stores?lat=30.0500&lng=31.2400&radius=10&sort=distance&lang=en"

# Verify distances in response:
# - Stores within 10km radius returned
# - Sorted by distance_km ascending
# - Distance accuracy within 1% (compare with online calculators)
```

---

## 8. Test Error Scenarios

### Duplicate Store Creation

```bash
# Try creating another store with same owner
curl -X POST http://localhost:8080/api/v1/stores \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ ... }'

# Expected: 409 Conflict - "You already have a registered store"
```

### Invalid Coordinates

```bash
curl -X POST http://localhost:8080/api/v1/stores \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "latitude": 95.0,  # Invalid: exceeds 90
    "longitude": 31.0,
    ...
  }'

# Expected: 400 Bad Request - validation error
```

### Toggle Open (Pending Store)

```bash
# Try toggling a pending store open
curl -X PATCH http://localhost:8080/api/v1/stores/$PENDING_STORE_ID/toggle-open \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"is_open": true}'

# Expected: 400 Bad Request - "Only approved stores can be opened"
```

### Unauthorized Access

```bash
# Try updating another owner's store
curl -X PUT http://localhost:8080/api/v1/stores/$OTHER_STORE_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ ... }'

# Expected: 403 Forbidden - "You can only update your own store"
```

---

## 9. Run Automated Tests

### Unit Tests

```bash
# Run all store module tests
go test -v ./internal/modules/store/...

# Run specific test file
go test -v ./internal/modules/store/service/store_service_test.go

# Run tests with coverage
go test -coverprofile=coverage.out ./internal/modules/store/...
go tool cover -html=coverage.out
```

### Test Distance Calculator

```bash
# Test Haversine formula accuracy
go test -v ./internal/modules/store/service/distance_calculator_test.go

# Should verify:
# - Known distances (e.g., Cairo to Alexandria ≈ 179 km)
# - Edge cases (same location = 0 km, antipodes)
# - Accuracy within 1% margin
```

---

## 10. Clean Up

### Delete Test Data

```bash
# Soft delete store (store owner)
curl -X DELETE http://localhost:8080/api/v1/stores/$STORE_ID \
  -H "Authorization: Bearer $TOKEN"

# Hard delete (admin, use with caution)
curl -X DELETE "http://localhost:8080/api/v1/admin/stores/$STORE_ID?confirm=true" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

### Reset Database

```bash
# Roll back migrations (CAUTION: destroys data)
goose -dir migrations postgres \
  "host=localhost port=5432 user=goorder password=goorder123 dbname=goorder_db sslmode=disable" \
  down-to 20260317999999

# Re-apply migrations
goose -dir migrations postgres \
  "host=localhost port=5432 user=goorder password=goorder123 dbname=goorder_db sslmode=disable" \
  up
```

---

## 11. Swagger Documentation

### Generate Swagger Docs

```bash
# After implementing handlers with Swagger annotations
~/go/bin/swag init -g cmd/api/main.go --output docs

# View Swagger UI
# Open browser: http://localhost:8080/swagger/index.html
```

---

## 12. Common Issues & Troubleshooting

### Issue: "Store not found" after creation

**Cause**: Store is in "pending" status  
**Solution**: Public endpoints only return approved stores. Use admin endpoint or `GET /api/v1/stores/me` to view pending stores.

### Issue: "Cannot toggle store open"

**Cause**: Store status is not "approved"  
**Solution**: Have an admin approve the store first using `PATCH /api/v1/admin/stores/:id/approve`.

### Issue: Image upload fails with S3 error

**Cause**: AWS credentials not configured or invalid  
**Solution**: 
- Check `.env` file has correct AWS credentials
- Verify S3 bucket exists and has proper permissions
- For local dev, use localstack: `AWS_ENDPOINT=http://localhost:4566`

### Issue: Distance calculations seem inaccurate

**Cause**: Coordinate precision or formula implementation  
**Solution**: 
- Verify coordinates are in decimal degrees (not DMS format)
- Check Haversine implementation matches research.md
- Compare with online distance calculator for validation

### Issue: Translation search not working

**Cause**: Missing language parameter or translation data  
**Solution**: 
- Ensure `Accept-Language` header or `lang` query parameter is set
- Verify store_translations table has rows for both languages
- Check case-insensitive LIKE query is used

---

## 13. Next Steps

After verifying the Store Module works correctly:

1. **Integration with Product Module** (Sprint 7): Stores will have products
2. **Integration with Order Module** (Sprint 8): Customers can place orders from stores
3. **Integration with Review Module** (Sprint 11): Customers can rate stores
4. **Integration with Analytics** (Sprint 12): Track store performance metrics

---

## Reference Files

- **Spec**: `specs/001-store-module/spec.md`
- **Data Model**: `specs/001-store-module/data-model.md`
- **Research**: `specs/001-store-module/research.md`
- **API Contracts**: `specs/001-store-module/contracts/`
- **Migrations**: `migrations/20260318000001_*.sql`
- **Models**: `internal/modules/store/models/`
- **Service**: `internal/modules/store/service/`
- **Handlers**: `internal/modules/store/handlers/`

---

## Support

For questions or issues:
- Check existing code patterns in `internal/modules/categories/` (similar EAV translation pattern)
- Review constitution: `.specify/memory/constitution.md`
- Check agent guidelines: `AGENTS.md`
