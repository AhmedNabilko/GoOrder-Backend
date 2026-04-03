# Quickstart Guide: Using Demo Data

**Feature**: 001-db-seeding  
**Audience**: Frontend Developers  
**Last Updated**: 2026-04-01

## Overview

This guide helps frontend developers quickly populate the GoOrder Backend database with demo data for testing and development.

---

## Prerequisites

- Go 1.21+ installed
- PostgreSQL 15+ running
- Database migrations applied (`make migrate-docker-up` or `goose up`)
- `.env` file configured with database credentials

---

## Quick Start (3 Steps)

### 1. Start Infrastructure

```bash
# Start PostgreSQL + Redis in Docker
make dev-infra

# Run migrations
make migrate-docker-up
```

### 2. Seed Demo Data

```bash
# Run seeding script
make seed

# Or manually
go run cmd/seed/main.go
```

**Expected Output**:
```
INFO: Starting GoOrder database seeding...
INFO: Created 8 users
INFO: Created 3 cities
INFO: Created 5 stores
...
INFO: ✓ Seeding completed successfully in 8.3s
INFO: Total entities created: 653
```

### 3. Start API Server

```bash
make dev
# API will be available at http://localhost:8080
```

---

## Demo Accounts

All demo accounts use the password: **`Demo@123`**

### Customers

| Email | Name | Language | Use Case |
|-------|------|----------|----------|
| `demo-customer@goorder.local` | Ahmed Hassan | English | Test customer flows in English |
| `demo-customer-ar@goorder.local` | فاطمة علي | Arabic | Test customer flows in Arabic |

### Store Owners

| Email | Name | Store | Language |
|-------|------|-------|----------|
| `demo-owner@goorder.local` | Mohamed Ibrahim | Pizza Paradise | English |
| `demo-owner2@goorder.local` | سارة محمود | Quick Bites Cafe | Arabic |
| `demo-owner3@goorder.local` | Omar Khalil | Fresh Market | English |

### Drivers

| Email | Name | City | Vehicle | Language |
|-------|------|------|---------|----------|
| `demo-driver@goorder.local` | Khaled Samir | Cairo | Motorcycle | English |
| `demo-driver2@goorder.local` | ليلى عبدالله | Alexandria | Car | Arabic |
| `demo-driver3@goorder.local` | Youssef Nabil | Giza | Bicycle | English |

### Admin

| Email | Name | Language |
|-------|------|----------|
| `demo-admin@goorder.local` | System Admin | English |

---

## Demo Data Summary

| Entity Type | Count | Details |
|-------------|-------|---------|
| **Users** | 9 | 2 customers, 3 store owners, 3 drivers, 1 admin |
| **Cities** | 3 | Cairo, Alexandria, Giza (with Arabic names) |
| **Stores** | 5 | All approved and open for orders |
| **Menu Items** | 25 | 5 items per store with images |
| **Option Groups** | 50 | Size variants + add-ons with price adjustments |
| **System Translations** | 20 | Validation, auth, error messages (en/ar) |

**All entities have complete English and Arabic translations.**

---

## Testing Workflows

### Workflow 1: Customer Login & Browse Stores

```bash
# Login as customer
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "email": "demo-customer@goorder.local",
    "password": "Demo@123"
  }'

# Response includes access_token
# Use token to browse stores in Cairo
curl -X GET http://localhost:8080/api/v1/stores?city_id=<cairo-uuid> \
  -H "Authorization: Bearer <access_token>" \
  -H "Accept-Language: en"
```

### Workflow 2: Test Arabic Language

```bash
# Login with Arabic-preferring customer
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Accept-Language: ar" \
  -d '{
    "email": "demo-customer-ar@goorder.local",
    "password": "Demo@123"
  }'

# Browse stores - names will be in Arabic
curl -X GET http://localhost:8080/api/v1/stores \
  -H "Authorization: Bearer <token>" \
  -H "Accept-Language: ar"
```

### Workflow 3: View Menu with Customization

```bash
# Get menu items for Pizza Paradise
curl -X GET http://localhost:8080/api/v1/stores/<store-id>/menu \
  -H "Authorization: Bearer <token>" \
  -H "Accept-Language: en"

# Each item will have:
# - Base price (e.g., 89 EGP for Margherita)
# - Option groups (Size: Small -10, Medium 0, Large +15)
# - Add-ons (Extra Cheese +8, Olives +5, Mushrooms +6)
```

---

## Demo Stores Overview

### 1. Pizza Paradise (Cairo)
- **Category**: Restaurant
- **Menu**: 5 pizza varieties (Margherita, Pepperoni, Vegetarian, BBQ Chicken, Four Cheese)
- **Delivery Fee**: 15 EGP
- **Min Order**: 50 EGP
- **Features**: All items have size variants and topping add-ons

### 2. Quick Bites Cafe (Alexandria)
- **Category**: Cafe
- **Menu**: Sandwiches, coffee, salads
- **Delivery Fee**: 20 EGP
- **Min Order**: 30 EGP
- **Features**: Quick order UI type

### 3. Fresh Market (Giza)
- **Category**: Grocery
- **Menu**: Fresh produce, dairy, bread, eggs
- **Delivery Fee**: 10 EGP
- **Min Order**: 100 EGP
- **Features**: Featured store, high ratings

### 4. HealthPlus Pharmacy (Cairo)
- **Category**: Pharmacy
- **Menu**: Medicines, vitamins, first aid
- **Delivery Fee**: 5 EGP
- **Min Order**: 20 EGP
- **Features**: Fast delivery (20 min)

### 5. Sweet Delights Bakery (Giza)
- **Category**: Bakery
- **Menu**: Croissants, baklava, kunafa, pastries
- **Delivery Fee**: 8 EGP
- **Min Order**: 40 EGP
- **Features**: Featured store, early opening hours

---

## Resetting Demo Data

### Full Reset (Drop Everything)

```bash
# Reset database and reseed
make seed-reset
```

### Re-run Seeding (Idempotent)

```bash
# Safe to run multiple times - won't create duplicates
make seed
```

**Note**: The script detects existing demo data by checking for `demo-customer@goorder.local`. If found, it runs idempotent reconciliation and creates only missing records.

---

## Troubleshooting

### Issue: "No new entities created"

**Cause**: Seeding script was already run successfully and all expected demo records already exist.

**Solution**: This is normal behavior (idempotency). To reseed from scratch:
```bash
# Option 1: Delete demo users manually
psql goorder_db -c "DELETE FROM users WHERE email LIKE 'demo-%@goorder.local';"
make seed

# Option 2: Full database reset
make seed-reset
```

### Issue: "Failed to connect to database"

**Cause**: PostgreSQL not running or wrong credentials.

**Solution**:
```bash
# Check PostgreSQL is running
docker ps | grep postgres

# Start infrastructure
make dev-infra

# Verify .env has correct DB_* variables
cat .env | grep DB_
```

### Issue: "Relation 'users' does not exist"

**Cause**: Database migrations not applied.

**Solution**:
```bash
# Run migrations
make migrate-docker-up

# Or manually with goose
goose -dir migrations postgres "connection_string" up
```

### Issue: Seeding takes too long (>30 seconds)

**Cause**: Database performance issues or network latency.

**Solution**:
```bash
# Use local PostgreSQL instead of remote
# Check .env: DB_HOST=localhost

# Ensure PostgreSQL has sufficient resources
docker stats postgres
```

---

## API Endpoints to Test

After seeding, test these endpoints:

### Authentication
- `POST /api/v1/auth/login` - Login with demo accounts
- `POST /api/v1/auth/register` - Create new accounts
- `GET /api/v1/auth/profile` - View user profile

### Cities
- `GET /api/v1/cities` - List all cities (Cairo, Alexandria, Giza)

### Stores
- `GET /api/v1/stores` - List all stores
- `GET /api/v1/stores?city_id=<uuid>` - Filter by city
- `GET /api/v1/stores/<id>` - Get store details

### Menu
- `GET /api/v1/stores/<id>/menu` - View menu items
- `GET /api/v1/menu-items/<id>` - Get item with option groups

### Categories
- `GET /api/v1/categories` - List product categories (hierarchical)

---

## Language Switching

All demo data supports **English** and **Arabic**.

### Set Language Preference

```bash
# Option 1: Via Accept-Language header
curl -H "Accept-Language: ar" ...

# Option 2: Via user preference (stored in database)
# Login as demo-customer-ar@goorder.local (has lang='ar')
```

### Expected Behavior

**English (`Accept-Language: en`)**:
```json
{
  "name": "Pizza Paradise",
  "description": "Authentic Italian pizzas with fresh ingredients"
}
```

**Arabic (`Accept-Language: ar`)**:
```json
{
  "name": "جنة البيتزا",
  "description": "بيتزا إيطالية أصلية بمكونات طازجة"
}
```

---

## Demo Data Characteristics

### Realistic Features
- ✅ Hierarchical categories (parent → child relationships)
- ✅ Price variations (compare_at_price for discounts)
- ✅ Option groups with price adjustments (positive and negative)
- ✅ Store ratings and review counts
- ✅ Operating hours (varies by day)
- ✅ Geographic coordinates for cities and stores
- ✅ Driver availability statuses
- ✅ Featured stores

### Intentionally Simple
- Images are placeholder URLs (via.placeholder.com)
- No real order history
- No payment transactions
- No real-time driver locations

---

## Next Steps

1. **Build Frontend**: Use demo accounts to test authentication UI
2. **Test Multilingual**: Switch language preference and verify translations
3. **Test Cart Logic**: Calculate prices with option group adjustments
4. **Test Filters**: Filter stores by city, category, ratings
5. **Test Admin Panel**: Login as `demo-admin@goorder.local` for admin features

---

## Support

For issues or questions:
- Check [CLI Contract](./contracts/cli.md) for detailed behavior
- Review [Data Model](./data-model.md) for entity schemas
- See [Research](./research.md) for design decisions

---

**Happy Testing! 🚀**
