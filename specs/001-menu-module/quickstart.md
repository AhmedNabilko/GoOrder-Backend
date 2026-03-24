# Quickstart: Menu Module

**Branch**: `001-menu-module`

## Prerequisites

- Docker running (`make docker-up`)
- `.env` file configured with `DATABASE_URL`, `AWS_*` vars
- `goose` CLI installed

## Apply Migration

```bash
goose -dir migrations postgres "$DATABASE_URL" up
# Applies: 20260324000001_create_menu_tables.sql
```

## Run Dev Server

```bash
make dev      # hot-reload
# or
make run
```

## Quick Smoke Test

```bash
# 1. Get a store_owner JWT (login first)
TOKEN="your-jwt-token"
STORE_ID="your-store-uuid"

# 2. Upload an image
curl -X POST http://localhost:3000/api/v1/menu-items/upload-image \
  -H "Authorization: Bearer $TOKEN" \
  -F "image=@/path/to/pizza.jpg"
# → { "data": { "url": "https://..." } }

# 3. Create a menu item
curl -X POST http://localhost:3000/api/v1/stores/$STORE_ID/menu-items \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "price": { "base": 12.99, "compare_at": 15.99 },
    "is_available": true,
    "is_active": true,
    "translations": [
      { "lang": "en", "name": "Margherita Pizza", "description": "Classic Italian pizza" },
      { "lang": "ar", "name": "بيتزا مارغريتا", "description": "بيتزا إيطالية كلاسيكية" }
    ],
    "images": [{ "url": "https://...", "is_primary": true }],
    "variants": [
      {
        "min_selections": 1, "max_selections": 1, "sort_order": 0,
        "translations": [
          { "lang": "en", "name": "Size" },
          { "lang": "ar", "name": "الحجم" }
        ],
        "values": [
          {
            "price_adjustment": 0.00, "is_available": true, "sort_order": 0,
            "translations": [
              { "lang": "en", "name": "Small" },
              { "lang": "ar", "name": "صغير" }
            ]
          }
        ]
      }
    ],
    "options": []
  }'

# 4. List menu items (public)
curl http://localhost:3000/api/v1/stores/$STORE_ID/menu-items \
  -H "Accept-Language: ar"

# 5. Bulk toggle availability
curl -X PATCH http://localhost:3000/api/v1/stores/$STORE_ID/menu-items/bulk-toggle \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "ids": ["item-uuid-1", "item-uuid-2"], "is_available": false }'
```

## Run Tests

```bash
make test
# or for this module only:
go test ./internal/modules/menu/...
```
