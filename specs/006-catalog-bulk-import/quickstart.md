# Quickstart: Catalog Bulk Import

**Date**: 2026-04-01

## Prerequisites

- Go 1.25+ installed
- PostgreSQL 15+ running with existing GoOrder schema
- Cloudflare R2 (S3) bucket configured
- Admin user account with valid JWT token
- Store exists in database with slug-based categories populated

## Setup

1. **Ensure categories exist** — the import references `category_slug` values that must already be in the `categories` table

2. **Prepare CSV files** — create four CSV files following the schemas in `contracts/import-api.md`

3. **Start the server**:
   ```bash
   make run
   # or
   make dev
   ```

## Test Flow

### 1. Successful Import

```bash
curl -X POST http://localhost:8080/api/v1/admin/stores/{store_id}/catalog/import \
  -H "Authorization: Bearer {admin_token}" \
  -F "file_items=@items.csv" \
  -F "file_groups=@modifier_groups.csv" \
  -F "file_values=@modifier_values.csv" \
  -F "file_translations=@translations.csv"
```

Expected: `201 Created` with summary of created entities, skipped handles, and failed images.

### 2. Validation Error

Upload a CSV with a `category_slug` that doesn't exist:

```bash
# items.csv contains: bad-item,nonexistent-slug,10.00,,true,0,
curl -X POST http://localhost:8080/api/v1/admin/stores/{store_id}/catalog/import \
  -H "Authorization: Bearer {admin_token}" \
  -F "file_items=@bad_items.csv" \
  -F "file_groups=@modifier_groups.csv" \
  -F "file_values=@modifier_values.csv" \
  -F "file_translations=@translations.csv"
```

Expected: `400 Bad Request` with error detailing the bad category slug, file, row, and handle.

### 3. Duplicate Handle (Append-Only)

Import the same CSV twice:

```bash
# First import
curl -X POST ... -F "file_items=@items.csv" ...
# Expected: 201 Created

# Second import (same handles)
curl -X POST ... -F "file_items=@items.csv" ...
# Expected: 201 Created with all handles in skipped_handles array
```

### 4. Concurrent Import Conflict

Run two imports simultaneously for the same store:

```bash
# Terminal 1
curl -X POST http://localhost:8080/api/v1/admin/stores/{store_id}/catalog/import ...

# Terminal 2 (while Terminal 1 is processing)
curl -X POST http://localhost:8080/api/v1/admin/stores/{store_id}/catalog/import ...
```

Expected: Second request returns `409 Conflict`.

### 5. Non-Admin Forbidden

```bash
curl -X POST http://localhost:8080/api/v1/admin/stores/{store_id}/catalog/import \
  -H "Authorization: Bearer {store_owner_token}" \
  -F "file_items=@items.csv" ...
```

Expected: `403 Forbidden`.

### 6. File Size Limit

Create a CSV larger than 15MB combined:

```bash
# Generate large CSV
python3 -c "print('handle,category_slug,price_base,price_compare_at,is_active,sort_order,image_url\n' + '\n'.join([f'item-{i},fast-food,10.00,,true,0,' for i in range(1000000)]))" > huge_items.csv

curl -X POST http://localhost:8080/api/v1/admin/stores/{store_id}/catalog/import \
  -H "Authorization: Bearer {admin_token}" \
  -F "file_items=@huge_items.csv" ...
```

Expected: `413 Payload Too Large`.

## Verification

After a successful import, verify via existing endpoints:

```bash
# List menu items for the store
curl http://localhost:8080/api/v1/stores/{store_id}/menu-items

# Get specific item with modifiers and translations
curl http://localhost:8080/api/v1/stores/{store_id}/menu-items/{item_id}

# Admin list
curl -H "Authorization: Bearer {admin_token}" \
  http://localhost:8080/api/v1/admin/stores/{store_id}/menu-items
```
