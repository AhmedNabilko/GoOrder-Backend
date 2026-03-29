# Quickstart: Category Slugs

**Feature**: 004-category-slugs
**Date**: 2026-03-29

## Prerequisites

- PostgreSQL 15+ running (via `make docker-up`)
- Go 1.21+ installed
- Environment configured (`.env` file)

## Setup Steps

### 1. Run Migration

```bash
goose -dir migrations postgres "$DATABASE_URL" up
```

This adds the `slug` column to the `categories` table and populates existing records.

### 2. Verify Schema

```sql
-- Check slug column exists
SELECT column_name, data_type, is_nullable
FROM information_schema.columns
WHERE table_name = 'categories' AND column_name = 'slug';

-- Check unique index
SELECT indexname, indexdef
FROM pg_indexes
WHERE tablename = 'categories' AND indexname = 'idx_categories_slug';
```

### 3. Start Application

```bash
make dev
```

## Verification Tests

### Test 1: Get Category by Slug

```bash
curl -H "Accept-Language: en" \
  http://localhost:8080/api/v1/categories/electronics
```

Expected: 200 OK with category details

### Test 2: Get Category by UUID

```bash
curl -H "Accept-Language: en" \
  http://localhost:8080/api/v1/categories/{existing-uuid}
```

Expected: 200 OK with category details

### Test 3: Create Category with Auto-Generated Slug

```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Authorization: Bearer {admin-token}" \
  -F 'translations=[{"lang":"en","name":"Smart Phones"},{"lang":"ar","name":"هواتف ذكية"}]'
```

Expected: 201 Created with slug "smart-phones"

### Test 4: Create Category with Custom Slug

```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Authorization: Bearer {admin-token}" \
  -F 'slug=phones' \
  -F 'translations=[{"lang":"en","name":"Phones"},{"lang":"ar","name":"هواتف"}]'
```

Expected: 201 Created with slug "phones"

### Test 5: Slug Immutability on Update

```bash
curl -X PUT http://localhost:8080/api/v1/categories/{id} \
  -H "Authorization: Bearer {admin-token}" \
  -F 'slug=new-slug' \
  -F 'translations=[{"lang":"en","name":"Updated Name"}]'
```

Expected: 200 OK, slug unchanged (not "new-slug")

### Test 6: Duplicate Slug Rejection

```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Authorization: Bearer {admin-token}" \
  -F 'slug=phones' \
  -F 'translations=[{"lang":"en","name":"Duplicate"}]'
```

Expected: 409 Conflict (slug already exists)
