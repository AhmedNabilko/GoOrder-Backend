# Menu Module Deep Dive Report

## Overview

The **menu module** is a core component of the GoOrder backend that manages menu items for stores. It provides a complete CRUD system with support for multi-language translations (English and Arabic), images, variants, and options - enabling complex menu configurations similar to food delivery platforms like Uber Eats or Talabat.

---

## Architecture

The module follows the standard layered architecture:

```
internal/modules/menu/
├── dto/           # Data Transfer Objects (requests/responses)
├── handlers/      # HTTP handlers (Fiber routes)
├── models/        # Database models
├── repository/    # Data access layer (GORM)
└── service/      # Business logic
```

---

## Database Schema

The module uses **6 related tables** with proper foreign key constraints and soft delete support:

### 1. `menu_items` (Core Table)

| Column           | Type          | Constraints                   |
| ---------------- | ------------- | ----------------------------- |
| id               | UUID          | PK, auto-generated            |
| store_id         | UUID          | FK → stores(id), NOT NULL     |
| category_id      | UUID          | FK → categories(id), nullable |
| base_price       | DECIMAL(10,2) | NOT NULL, default 0.00        |
| compare_at_price | DECIMAL(10,2) | Nullable (for discounts)      |
| is_available     | BOOLEAN       | NOT NULL, default true        |
| is_active        | BOOLEAN       | NOT NULL, default true        |
| sort_order       | INTEGER       | NOT NULL, default 0           |

**Indexes:** store_id, category_id, is_available, is_active

### 2. `menu_item_translations` (EAV Pattern)

Stores localized name and description for each menu item.

| Column       | Type         | Constraints             |
| ------------ | ------------ | ----------------------- |
| menu_item_id | UUID         | FK → menu_items(id)     |
| field        | VARCHAR(100) | "name" or "description" |
| lang         | VARCHAR(10)  | "en" or "ar"            |
| value        | TEXT         | Translated content      |

**Unique constraint:** (menu_item_id, field, lang)

### 3. `menu_item_images`

Supports multiple images per menu item with one designated as primary.

| Column       | Type    | Constraints         |
| ------------ | ------- | ------------------- |
| menu_item_id | UUID    | FK → menu_items(id) |
| url          | TEXT    | S3 URL              |
| is_primary   | BOOLEAN | default false       |
| sort_order   | INTEGER | default 0           |

### 4. `menu_item_option_groups`

Represents **variants** (required selections) or **options** (optional add-ons).

| Column         | Type    | Constraints                    |
| -------------- | ------- | ------------------------------ |
| menu_item_id   | UUID    | FK → menu_items(id)            |
| is_required    | BOOLEAN | true = variant, false = option |
| min_selections | INTEGER | default 0                      |
| max_selections | INTEGER | NULL = unlimited               |
| sort_order     | INTEGER | default 0                      |

### 5. `menu_item_option_group_translations`

Localized names for option groups (e.g., "Size", "Toppings").

### 6. `menu_item_option_values`

Individual values within an option group with price adjustments.

| Column           | Type          | Constraints        |
| ---------------- | ------------- | ------------------ |
| option_group_id  | UUID          | FK → option_groups |
| price_adjustment | DECIMAL(10,2) | Can be negative    |
| is_available     | BOOLEAN       | default true       |
| sort_order       | INTEGER       | default 0          |

---

## Key Features

### 1. Multi-Language Support (i18n)

- **Required translations**: Both English ("en") and Arabic ("ar") are mandatory for:
  - Menu item name and description
  - Option group names
  - Option value names
- **Fallback logic**: If a translation is missing for the requested language, English is used as fallback

### 2. Image Management

- Multiple images per menu item
- Exactly one image must be marked as primary
- Upload via S3 (max 5MB, JPEG/PNG/WebP)
- Images pre-uploaded, then referenced in create/update requests

### 3. Variants vs Options

- **Variants** (`is_required = true`): Required selections (e.g., "Size: Small/Medium/Large")
- **Options** (`is_required = false`): Optional add-ons (e.g., "Extra toppings")
- Validation ensures min/max selections are valid

### 4. Soft Delete

- `Delete()` performs soft delete (sets `deleted_at`)
- Preserves cart/order history integrity
- Admin can perform hard delete when needed

### 5. Sectioned Menu (Uber Eats Style)

- `GetStoreSectionedMenu()` groups items by category
- Returns only available and active items
- Uncategorized items grouped under "Other"
- Localized category names

---

## API Endpoints

| Method | Endpoint                                           | Description                   | Auth     |
| ------ | -------------------------------------------------- | ----------------------------- | -------- |
| POST   | `/api/v1/stores/{store_id}/menu-items`             | Create menu item              | Required |
| GET    | `/api/v1/stores/{store_id}/menu-items/{id}`        | Get single item               | Public   |
| GET    | `/api/v1/stores/{store_id}/menu-items`             | List items (paginated)        | Public   |
| PUT    | `/api/v1/stores/{store_id}/menu-items/{id}`        | Update item                   | Required |
| DELETE | `/api/v1/stores/{store_id}/menu-items/{id}`        | Soft delete                   | Required |
| PATCH  | `/api/v1/stores/{store_id}/menu-items/bulk-toggle` | Bulk status update            | Required |
| POST   | `/api/v1/menu-items/upload-image`                  | Upload image to S3            | Required |
| GET    | `/api/v1/stores/{store_id}/menu`                   | Sectioned menu                | Public   |
| GET    | `/api/v1/admin/stores/{store_id}/menu-items`       | Admin list (includes deleted) | Admin    |
| DELETE | `/api/v1/admin/menu-items/{id}`                    | Hard delete                   | Admin    |

---

## Service Layer Details

### Key Methods

#### 1. `Create()` - Validates and creates menu item with all nested data

- Validates price ≥ 0
- Validates category exists
- Validates exactly one primary image
- Validates translation coverage (en + ar)
- Validates option groups and values
- Runs in database transaction

#### 2. `List()` - Returns paginated items

- Non-owners/admins: Only available + active items
- Owners/Admins: All items

#### 3. `BulkToggle()` - Efficiently update multiple items

- Uses raw SQL for performance
- COALESCE for partial updates

#### 4. `GetStoreSectionedMenu()` - Groups by category

- Caches category names to avoid N+1 queries
- Uncategorized items at the end

---

## Repository Patterns

### Transaction Management

- `Create()`: Full transaction for item + translations + images + option groups
- `Update()`: Full transaction with upsert logic for nested entities
- Uses GORM's `Clauses(OnConflict{...})` for upserts

### Soft Delete

- All queries include `deleted_at IS NULL`
- Admin endpoint supports `Unscoped()` for including deleted items

---

## Validation Rules

| Rule                 | Description                                         |
| -------------------- | --------------------------------------------------- |
| Translation required | Both "en" and "ar" must be present                  |
| Primary image        | Exactly one per item (if images provided)           |
| Option group         | Must have at least one value                        |
| Min/Max selections   | max ≥ min                                           |
| Required variants    | min_selections ≥ 1                                  |
| No duplicate groups  | Same name cannot exist in both variants and options |

---

## Error Handling

Uses custom `AppError` with codes:

- `menu_item.translations_required`
- `menu_item.invalid_price`
- `menu_item.missing_primary_image`
- `menu_item.multiple_primary_images`
- `menu_item.empty_option_group`
- `menu_item.invalid_selections`
- `menu_item.duplicate_option_group`
- `menu_item.not_found`
- `menu_item.invalid_category`
- `menu_item.image_too_large`
- `menu_item.unsupported_image_format`
- And more...

---

## Response DTOs

### MenuItemResponse (Full Details)

```json
{
  "id": "uuid",
  "store_id": "uuid",
  "category_id": "uuid or null",
  "name": "Classic Burger",
  "description": "A delicious classic burger",
  "price": {
    "base": 15.0,
    "compare_at": 18.0
  },
  "is_available": true,
  "is_active": true,
  "sort_order": 1,
  "images": [
    {
      "id": "uuid",
      "url": "https://...",
      "is_primary": true,
      "sort_order": 0
    }
  ],
  "variants": [
    {
      "id": "uuid",
      "name": "Size",
      "is_required": true,
      "min_selections": 1,
      "max_selections": 1,
      "sort_order": 1,
      "values": [
        {
          "id": "uuid",
          "name": "Large",
          "price_adjustment": 2.5,
          "is_available": true,
          "sort_order": 1
        }
      ]
    }
  ],
  "options": [
    {
      "id": "uuid",
      "name": "Toppings",
      "is_required": false,
      "min_selections": 0,
      "max_selections": 5,
      "sort_order": 2,
      "values": [
        {
          "id": "uuid",
          "name": "Extra Cheese",
          "price_adjustment": 1.5,
          "is_available": true,
          "sort_order": 1
        }
      ]
    }
  ],
  "created_at": "2026-03-24T00:00:00Z",
  "updated_at": "2026-03-24T00:00:00Z"
}
```

### StoreSectionedMenuResponse

```json
{
  "sections": [
    {
      "category_id": "uuid",
      "category_name": "Burgers",
      "items": [
        {
          "id": "uuid",
          "store_id": "uuid",
          "category_id": "uuid",
          "name": "Classic Burger",
          "description": "A delicious classic burger",
          "price": {
            "base": 15.0,
            "compare_at": 18.0
          },
          "is_available": true,
          "is_active": true,
          "sort_order": 1,
          "primary_image": {
            "id": "uuid",
            "url": "https://...",
            "is_primary": true,
            "sort_order": 0
          },
          "created_at": "2026-03-24T00:00:00Z",
          "updated_at": "2026-03-24T00:00:00Z"
        }
      ]
    },
    {
      "category_id": null,
      "category_name": "Other",
      "items": []
    }
  ]
}
```

---

## Dependencies

- **categoryService**: Validates category existence
- **s3Service**: Handles image uploads to AWS S3
- **i18n**: Localization for response messages

---

## Security Considerations

1. **Authorization**: Store owner or admin required for mutations
2. **Public read**: Customers can only see available/active items
3. **Image validation**: File type and size checks before upload
4. **UUID validation**: All path parameters validated
5. **Ownership check**: Users can only modify their own store's items

---

## File Structure

```
internal/modules/menu/
├── dto/
│   └── menu_dto.go              # All request/response DTOs
├── handlers/
│   └── menu_handler.go          # HTTP handlers with Fiber routes
├── models/
│   ├── menu_item.go             # Core menu item model
│   ├── menu_item_translation.go # Translation model (EAV)
│   ├── menu_item_image.go       # Image model
│   ├── option_group.go          # Option group model
│   ├── option_group_translation.go
│   ├── option_value.go          # Option value model
│   └── option_value_translation.go
├── repository/
│   └── menu_repository.go       # GORM data access layer
└── service/
    └── menu_service.go          # Business logic layer

migrations/
└── 20260324000001_create_menu_tables.sql
```

---

## Strengths

1. **Comprehensive i18n**: Full bilingual support with English fallback
2. **Flexible pricing**: Base price + price adjustments per option value
3. **Proper transactions**: All nested writes are atomic
4. **Admin features**: Hard delete, soft delete, include deleted option
5. **Performance**: Bulk toggle endpoint, efficient queries
6. **Clean separation**: Clear layers between handler, service, repository
7. **Validation**: Comprehensive input validation with i18n support

---

## Potential Improvements

1. **N+1 query risk**: `GetStoreSectionedMenu()` makes individual category calls - could batch into single query
2. **Missing tests**: No test files in the module currently
3. **Image cleanup**: No mechanism to delete orphaned S3 images when items are deleted
4. **Search**: No full-text search capability for menu items
5. **Caching**: Consider caching sectioned menu responses with Redis
6. **Pagination metadata**: Add total pages to list responses

---

## Conclusion

The menu module is a well-designed, production-ready component that handles the complexity of managing restaurant menus with multi-language support, flexible pricing options, and proper data integrity through transactions. It follows Go best practices and integrates seamlessly with the broader application architecture.
