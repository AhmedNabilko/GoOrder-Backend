# Implementation Plan: Menu Module with Multi-Language Support

**Branch**: `001-menu-module` | **Date**: 2026-03-24 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-menu-module/spec.md`

---

## Summary

Implement a menu module under `internal/modules/menu/` that allows store owners to manage menu items with full EN/AR multi-language support (EAV pattern identical to the categories module), multiple images per item (pre-uploaded via S3), price with base + compare_at fields, required option groups (variants) and optional option groups (options), and a bulk-toggle endpoint for availability/active status. All CRUD is handled through single create and update endpoints that accept the full item payload including nested translations, images, variants, and options.

---

## Technical Context

**Language/Version**: Go 1.21+
**Primary Dependencies**: Fiber v2, GORM, go-playground/validator v10, google/uuid, swaggo/swag, aws-sdk-go (S3)
**Storage**: PostgreSQL 15+ — 7 new tables (menu_items, menu_item_translations, menu_item_images, menu_item_option_groups, menu_item_option_group_translations, menu_item_option_values, menu_item_option_value_translations)
**Testing**: Go test (colocated, table-driven), mock interfaces for DB
**Target Platform**: Linux server (Docker/Kubernetes)
**Project Type**: Web service (REST API module)
**Performance Goals**: Sub-second list response for 1,000 concurrent menu browses (SC-004); update completes in <2s (SC-006)
**Constraints**: All routes under `/api/v1`; BaseModel UUID PKs; goose migrations; soft deletes
**Scale/Scope**: No hard limits on items per store or options per group (deferred to post-MVP)

---

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked post-design.*

| Principle | Status | Notes |
|---|---|---|
| I. Modular Monolith | ✅ PASS | Module at `internal/modules/menu/` with dto/, models/, repository/, service/, handlers/ sub-layers |
| II. Layered Design Boundary | ✅ PASS | handlers → service → repository → DB model. DTOs not in repository layer. Cross-module category validation goes through category service interface |
| III. Security-First | ✅ PASS | Public GET routes unauthenticated; all write routes JWT-protected; RBAC via middleware; AppError used throughout |
| IV. Testing Standards | ✅ PASS | Tests colocated with source; table-driven for ≥3 input scenarios; DB mocked in unit tests |
| V. API & Code Standards | ✅ PASS | All routes `/api/v1/...`; responses.OK/Created used; snake_case files; PascalCase exports |

No violations — Complexity Tracking table not required.

---

## Project Structure

### Documentation (this feature)

```text
specs/001-menu-module/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── menu-api.yaml    # OpenAPI 3.0 contract
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code

```text
internal/modules/menu/
├── dto/
│   └── menu_dto.go          # Request/response structs + validation tags
├── models/
│   ├── menu_item.go
│   ├── menu_item_image.go
│   ├── menu_item_translation.go
│   ├── option_group.go
│   ├── option_group_translation.go
│   ├── option_value.go
│   └── option_value_translation.go
├── repository/
│   └── menu_repository.go   # Interface + GORM implementation
├── service/
│   └── menu_service.go      # Business logic + transaction orchestration
└── handlers/
    └── menu_handler.go      # Fiber handlers + Swagger annotations

migrations/
└── 20260324000001_create_menu_tables.sql

cmd/api/main.go              # Route registration (add menu module)
```

---

## Phase 0: Research Summary

→ See [research.md](./research.md) for full findings.

**All unknowns resolved:**

| Unknown | Decision |
|---|---|
| Translation pattern | EAV identical to categories module |
| Image upload | Separate upload endpoint → pre-uploaded S3 URLs in create/update |
| Variants vs options architecture | Unified `menu_item_option_groups` table with `is_required`; API separates into `variants[]` and `options[]` |
| Price model | `base_price` + nullable `compare_at_price` DECIMAL(10,2); no currency field |
| Category FK | `categories(id) ON DELETE SET NULL`; validation via category service interface (not repo) |
| Bulk toggle | `PATCH /stores/:store_id/menu-items/bulk-toggle` accepting `ids[]`, `is_available?`, `is_active?` |
| Soft delete cascade | Hard FK cascade on delete; soft delete only on menu_items itself |
| Create/update strategy | Single endpoint each; full-replace for nested collections; DB transaction wraps entire operation |

---

## Phase 1: Design

### Data Model

→ See [data-model.md](./data-model.md) for full schema, Go models, validation rules, and indexes.

**Entity summary:**

| Table | Rows | Key fields |
|---|---|---|
| `menu_items` | 1 per item | store_id, category_id, base_price, compare_at_price, is_available, is_active, sort_order |
| `menu_item_translations` | 2–4 per item (name+desc × EN+AR) | menu_item_id, field, lang, value |
| `menu_item_images` | 0–N per item | menu_item_id, url, is_primary, sort_order |
| `menu_item_option_groups` | 0–N per item | menu_item_id, is_required, min_selections, max_selections, sort_order |
| `menu_item_option_group_translations` | 2 per group (name × EN+AR) | option_group_id, field, lang, value |
| `menu_item_option_values` | 1–N per group | option_group_id, price_adjustment, is_available, sort_order |
| `menu_item_option_value_translations` | 2 per value (name × EN+AR) | option_value_id, field, lang, value |

### API Contracts

→ See [contracts/menu-api.yaml](./contracts/menu-api.yaml) for full OpenAPI 3.0 specification.

**Endpoint summary:**

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/api/v1/menu-items/upload-image` | store_owner | Upload image → returns S3 URL |
| GET | `/api/v1/stores/:store_id/menu-items` | public | List items (paginated, filterable) |
| POST | `/api/v1/stores/:store_id/menu-items` | store_owner | Create item (full nested payload) |
| PATCH | `/api/v1/stores/:store_id/menu-items/bulk-toggle` | store_owner | Bulk toggle is_available / is_active |
| GET | `/api/v1/stores/:store_id/menu-items/:id` | public | Get item detail with groups/values |
| PUT | `/api/v1/stores/:store_id/menu-items/:id` | store_owner | Update item (full nested payload) |
| DELETE | `/api/v1/stores/:store_id/menu-items/:id` | store_owner | Soft delete |
| GET | `/api/v1/admin/stores/:store_id/menu-items` | admin | Admin list (includes inactive) |
| DELETE | `/api/v1/admin/menu-items/:id` | admin | Admin hard delete |

### Key Implementation Details

#### Create / Update Transaction Flow

```
BeginTx
  1. Validate category_id exists (via category service, if provided)
  2. Upsert menu_item row
  3. Upsert translations (ON CONFLICT menu_item_id+field+lang → update value)
  4. Reconcile images:
       - Insert new image rows
       - Delete removed image rows from DB + queue S3 deletion (background goroutine)
       - Enforce exactly-one is_primary constraint
  5. Reconcile option groups:
     For each submitted group:
       a. If ID provided → update existing group
       b. If no ID → insert new group
     Soft-delete groups not present in submission
     For each group → upsert translations
     For each group → reconcile option values (same insert/update/soft-delete logic)
       For each value → upsert translations
CommitTx
```

#### Bulk Toggle Flow

```sql
UPDATE menu_items
SET
  is_available = COALESCE($1, is_available),
  is_active    = COALESCE($2, is_active),
  updated_at   = NOW()
WHERE id = ANY($3)
  AND store_id = $4
  AND deleted_at IS NULL
RETURNING id
```

At least one of `$1`, `$2` must be non-NULL (validated at service layer).

#### Public List Query (customer-facing)

```go
db.Where("store_id = ? AND is_available = true AND is_active = true AND deleted_at IS NULL", storeID).
   Preload("Translations").
   Preload("Images").
   Order("sort_order ASC").
   Offset(offset).Limit(limit).
   Find(&items)
```

Language resolution in service: iterate translations, pick matching `lang`, fall back to `en`.

#### Detail Query (full nested preload)

```go
db.Where("id = ? AND store_id = ? AND deleted_at IS NULL", id, storeID).
   Preload("Translations").
   Preload("Images").
   Preload("OptionGroups", "deleted_at IS NULL").
   Preload("OptionGroups.Translations").
   Preload("OptionGroups.Values", "deleted_at IS NULL").
   Preload("OptionGroups.Values.Translations").
   First(&item)
```

#### Response Shape (MenuItemResponse)

```json
{
  "id": "uuid",
  "store_id": "uuid",
  "category_id": "uuid | null",
  "name": "Margherita Pizza",
  "description": "Classic Italian pizza",
  "price": { "base": 12.99, "compare_at": 15.99 },
  "is_available": true,
  "is_active": true,
  "sort_order": 1,
  "images": [{ "id": "uuid", "url": "https://...", "is_primary": true, "sort_order": 0 }],
  "variants": [
    {
      "id": "uuid",
      "name": "Size",
      "is_required": true,
      "min_selections": 1,
      "max_selections": 1,
      "sort_order": 0,
      "values": [
        { "id": "uuid", "name": "Small", "price_adjustment": 0.00, "is_available": true, "sort_order": 0 },
        { "id": "uuid", "name": "Large", "price_adjustment": 4.00, "is_available": true, "sort_order": 1 }
      ]
    }
  ],
  "options": [
    {
      "id": "uuid",
      "name": "Extra Toppings",
      "is_required": false,
      "min_selections": 0,
      "max_selections": 3,
      "sort_order": 1,
      "values": [
        { "id": "uuid", "name": "Extra Cheese", "price_adjustment": 1.50, "is_available": true, "sort_order": 0 }
      ]
    }
  ],
  "created_at": "2026-03-24T10:00:00Z",
  "updated_at": "2026-03-24T10:00:00Z"
}
```

---

## Cross-Module Dependencies

| Dependency | Direction | Interface Used |
|---|---|---|
| Categories module | menu → categories | Category service interface (validate category_id exists) |
| Store module | menu → store | Store service interface (validate store_id, check ownership) |
| S3 pkg | menu → pkg/s3 | `S3Service.UploadFile`, `S3Service.DeleteFile` |
| Auth middleware | middleware → menu handlers | JWT validation + RBAC (no import back) |
| common/models | menu → common | `BaseModel` struct |
| common/errors | menu → common | `AppError`, error constructors |
| common/responses | menu → common | `responses.OK`, `responses.Created`, `responses.I18nError` |
| pkg/contextutil | menu → pkg | `contextutil.GetLang(c)` |
| pkg/validators | menu → pkg | `validators.ValidateStructI18n` |

---

## i18n Keys

All handler success messages and error codes use `i18n.T(lang, key)` / `apperrors.NewAppError(code, ...)` — identical pattern to the categories module.

**Files to update:**
- `internal/modules/i18n/locales/en.json` — add all keys below
- `internal/modules/i18n/locales/ar.json` — add Arabic translations below

### Success Message Keys

| Key | English | Arabic |
|---|---|---|
| `menu_item.created` | Menu item created successfully | تم إنشاء عنصر القائمة بنجاح |
| `menu_item.updated` | Menu item updated successfully | تم تحديث عنصر القائمة بنجاح |
| `menu_item.deleted` | Menu item deleted successfully | تم حذف عنصر القائمة بنجاح |
| `menu_item.fetched` | Menu item fetched successfully | تم جلب عنصر القائمة بنجاح |
| `menu_items.fetched` | Menu items fetched successfully | تم جلب عناصر القائمة بنجاح |
| `menu_item.image_uploaded` | Image uploaded successfully | تم رفع الصورة بنجاح |
| `menu_item.toggled` | Menu items updated successfully | تم تحديث عناصر القائمة بنجاح |

### Error Code Keys

| Key | HTTP | English | Arabic | Trigger |
|---|---|---|---|---|
| `menu_item.not_found` | 404 | Menu item not found | عنصر القائمة غير موجود | Item doesn't exist or belongs to different store |
| `menu_item.invalid_category` | 400 | Category not found or invalid | الفئة غير موجودة أو غير صالحة | category_id not found in categories module |
| `menu_item.invalid_store` | 404 | Store not found | المتجر غير موجود | store_id not found |
| `menu_item.forbidden` | 403 | You do not have permission to manage this store's menu | ليس لديك صلاحية لإدارة قائمة هذا المتجر | Authenticated owner doesn't own the store |
| `menu_item.image_too_large` | 400 | Image file too large (max 5 MB) | حجم الصورة كبير جداً (الحد الأقصى 5 ميجابايت) | Uploaded image > 5 MB |
| `menu_item.unsupported_image_format` | 400 | Unsupported image format. Use JPEG, PNG, or WebP | صيغة الصورة غير مدعومة. استخدم JPEG أو PNG أو WebP | Not JPEG/PNG/WebP |
| `menu_item.missing_primary_image` | 400 | Exactly one image must be marked as primary | يجب تحديد صورة رئيسية واحدة بالضبط | Images provided but none marked is_primary |
| `menu_item.multiple_primary_images` | 400 | Only one image can be marked as primary | لا يمكن تحديد أكثر من صورة رئيسية واحدة | More than one image marked is_primary |
| `menu_item.translations_required` | 400 | Translations for all supported languages (en, ar) are required | مطلوب ترجمات لجميع اللغات المدعومة (en, ar) | EN or AR translation missing |
| `menu_item.invalid_price` | 400 | Price must be a non-negative value | يجب أن يكون السعر قيمة غير سالبة | base_price < 0 |
| `menu_item.invalid_selections` | 400 | Invalid selection limits: min must be ≤ max, and required groups must have min ≥ 1 | حدود الاختيار غير صالحة | min_selections > max_selections or required group min < 1 |
| `menu_item.empty_option_group` | 400 | Option group must have at least one value | يجب أن تحتوي مجموعة الخيارات على قيمة واحدة على الأقل | Option group submitted with zero values |
| `menu_item.bulk_toggle_no_field` | 400 | At least one of is_available or is_active must be provided | يجب تقديم حقل واحد على الأقل: is_available أو is_active | Bulk toggle body has neither field |
| `menu_item.invalid_json` | 400 | Invalid JSON format | صيغة JSON غير صالحة | Malformed JSON body |

### Handler Usage Pattern

Identical to categories module — every handler method follows this shape:

```go
func (h *MenuHandler) Create(c *fiber.Ctx) error {
    lang := contextutil.GetLang(c)
    // ... parse, validate, call service ...
    return responses.Created(c, i18n.T(lang, "menu_item.created"), result)
}
```

Errors are wrapped in `AppError` with the i18n key as the `code` field:

```go
apperrors.NewAppError("menu_item.not_found", "Menu item not found", fiber.StatusNotFound, err)
// → responses.I18nError(c, appErr, lang)  — auto-translates code via i18n engine
```

---

## Swagger Documentation

All handler methods MUST have complete `swaggo` annotations. The pattern below mirrors the categories module exactly. Run `swag init -g cmd/api/main.go` after implementation to regenerate `docs/`.

### Annotation Pattern per Endpoint

#### `UploadImage` — `POST /api/v1/menu-items/upload-image`

```go
// @Summary      Upload a menu item image
// @Description  Upload a single image (JPEG, PNG, or WebP, max 5 MB) to S3. Returns the public URL to use in create/update requests.
// @Tags         menu-items
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header    string  false  "Preferred response language (en or ar). Default: en"
// @Param        image            formData  file    true   "Image file (JPEG, PNG, or WebP, max 5 MB)"
// @Success      200  {object}  responses.Response{data=dto.ImageUploadResponse}  "Image uploaded successfully"
// @Failure      400  {object}  responses.Response  "Invalid file type or file too large"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Router       /api/v1/menu-items/upload-image [post]
```

#### `List` — `GET /api/v1/stores/:store_id/menu-items`

```go
// @Summary      List menu items for a store
// @Description  Returns a paginated list of menu items for the given store. Public endpoint — unauthenticated customers receive only is_available=true AND is_active=true items. Store owners and admins may filter by availability/active status.
// @Tags         menu-items
// @Produce      json
// @Param        Accept-Language  header  string   false  "Preferred response language (en or ar). Default: en"
// @Param        store_id         path    string   true   "Store UUID"                         example(550e8400-e29b-41d4-a716-446655440000)
// @Param        page             query   int      false  "Page number (default: 1)"           example(1)
// @Param        limit            query   int      false  "Items per page (default: 20, max: 100)"  example(20)
// @Param        category_id      query   string   false  "Filter by category UUID"
// @Param        is_available     query   bool     false  "Filter by availability (owner/admin only)"
// @Param        is_active        query   bool     false  "Filter by active status (owner/admin only)"
// @Success      200  {object}  responses.Response{data=[]dto.MenuItemListResponse}  "Menu items fetched successfully"
// @Failure      404  {object}  responses.Response  "Store not found"
// @Router       /api/v1/stores/{store_id}/menu-items [get]
```

#### `Create` — `POST /api/v1/stores/:store_id/menu-items`

```go
// @Summary      Create a menu item
// @Description  Creates a menu item with all nested data in a single request. Translations in both English (en) and Arabic (ar) are required for the item, each variant group, each option group, and each option value. Images must be pre-uploaded via POST /api/v1/menu-items/upload-image. The entire operation is wrapped in a database transaction.
// @Tags         menu-items
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string                       false  "Preferred response language (en or ar). Default: en"
// @Param        store_id         path    string                       true   "Store UUID"  example(550e8400-e29b-41d4-a716-446655440000)
// @Param        request          body    dto.CreateMenuItemRequest    true   "Menu item creation payload"
// @Success      201  {object}  responses.Response{data=dto.MenuItemResponse}  "Menu item created successfully"
// @Failure      400  {object}  responses.Response  "Validation error (missing translations, invalid price, etc.)"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden — not the store owner"
// @Failure      404  {object}  responses.Response  "Store or category not found"
// @Router       /api/v1/stores/{store_id}/menu-items [post]
```

#### `BulkToggle` — `PATCH /api/v1/stores/:store_id/menu-items/bulk-toggle`

```go
// @Summary      Bulk toggle availability and/or active status
// @Description  Sets is_available and/or is_active for multiple menu items in a single request. At least one of the two toggle fields must be provided. Only items owned by the authenticated store owner's store are affected; IDs belonging to other stores are silently ignored.
// @Tags         menu-items
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string                      false  "Preferred response language (en or ar). Default: en"
// @Param        store_id         path    string                      true   "Store UUID"  example(550e8400-e29b-41d4-a716-446655440000)
// @Param        request          body    dto.BulkToggleRequest       true   "IDs and toggle values"
// @Success      200  {object}  responses.Response{data=dto.BulkToggleResponse}  "Menu items updated successfully"
// @Failure      400  {object}  responses.Response  "No toggle field provided or invalid IDs"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden"
// @Router       /api/v1/stores/{store_id}/menu-items/bulk-toggle [patch]
```

#### `GetByID` — `GET /api/v1/stores/:store_id/menu-items/:id`

```go
// @Summary      Get a menu item with full details
// @Description  Returns a single menu item including all images, variants (required option groups), and options (optional option groups) with their values. Content is resolved in the requested language with English fallback. Public endpoint.
// @Tags         menu-items
// @Produce      json
// @Param        Accept-Language  header  string  false  "Preferred response language (en or ar). Default: en"
// @Param        store_id         path    string  true   "Store UUID"        example(550e8400-e29b-41d4-a716-446655440000)
// @Param        id               path    string  true   "Menu item UUID"    example(7f3d9c2e-8b4a-4f1e-9d6c-123456789abc)
// @Success      200  {object}  responses.Response{data=dto.MenuItemResponse}  "Menu item fetched successfully"
// @Failure      404  {object}  responses.Response  "Menu item not found"
// @Router       /api/v1/stores/{store_id}/menu-items/{id} [get]
```

#### `Update` — `PUT /api/v1/stores/:store_id/menu-items/:id`

```go
// @Summary      Update a menu item
// @Description  Updates a menu item using a full-replace strategy for nested collections. Images: old S3 images are deleted and replaced by the submitted list. Variants/Options: groups with an ID are updated; groups without an ID are inserted as new; groups absent from the request are soft-deleted. Translations are upserted. The entire operation is wrapped in a database transaction.
// @Tags         menu-items
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string                       false  "Preferred response language (en or ar). Default: en"
// @Param        store_id         path    string                       true   "Store UUID"       example(550e8400-e29b-41d4-a716-446655440000)
// @Param        id               path    string                       true   "Menu item UUID"   example(7f3d9c2e-8b4a-4f1e-9d6c-123456789abc)
// @Param        request          body    dto.UpdateMenuItemRequest    true   "Menu item update payload"
// @Success      200  {object}  responses.Response{data=dto.MenuItemResponse}  "Menu item updated successfully"
// @Failure      400  {object}  responses.Response  "Validation error"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden"
// @Failure      404  {object}  responses.Response  "Menu item not found"
// @Router       /api/v1/stores/{store_id}/menu-items/{id} [put]
```

#### `Delete` — `DELETE /api/v1/stores/:store_id/menu-items/:id`

```go
// @Summary      Delete a menu item
// @Description  Soft-deletes a menu item by setting deleted_at. The item is hidden from all public and owner-facing views but its data is retained for cart and order history. Items already in customer carts will block checkout until the customer removes them.
// @Tags         menu-items
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string  false  "Preferred response language (en or ar). Default: en"
// @Param        store_id         path    string  true   "Store UUID"       example(550e8400-e29b-41d4-a716-446655440000)
// @Param        id               path    string  true   "Menu item UUID"   example(7f3d9c2e-8b4a-4f1e-9d6c-123456789abc)
// @Success      200  {object}  responses.Response  "Menu item deleted successfully"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden"
// @Failure      404  {object}  responses.Response  "Menu item not found"
// @Router       /api/v1/stores/{store_id}/menu-items/{id} [delete]
```

#### `AdminList` — `GET /api/v1/admin/stores/:store_id/menu-items`

```go
// @Summary      Admin — list all menu items for a store
// @Description  Returns all menu items for a store including inactive and soft-deleted records (when include_deleted=true). Admin access only.
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language   header  string  false  "Preferred response language (en or ar). Default: en"
// @Param        store_id          path    string  true   "Store UUID"  example(550e8400-e29b-41d4-a716-446655440000)
// @Param        page              query   int     false  "Page number (default: 1)"
// @Param        limit             query   int     false  "Items per page (default: 20, max: 100)"
// @Param        include_deleted   query   bool    false  "Include soft-deleted items (default: false)"
// @Success      200  {object}  responses.Response{data=[]dto.MenuItemListResponse}  "Menu items fetched successfully"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden — admin only"
// @Router       /api/v1/admin/stores/{store_id}/menu-items [get]
```

#### `AdminDelete` — `DELETE /api/v1/admin/menu-items/:id`

```go
// @Summary      Admin — hard delete a menu item
// @Description  Permanently removes a menu item and all its related data (translations, images, option groups, option values) from the database. This action is irreversible. Admin access only.
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string  false  "Preferred response language (en or ar). Default: en"
// @Param        id               path    string  true   "Menu item UUID"  example(7f3d9c2e-8b4a-4f1e-9d6c-123456789abc)
// @Success      200  {object}  responses.Response  "Menu item permanently deleted"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden — admin only"
// @Failure      404  {object}  responses.Response  "Menu item not found"
// @Router       /api/v1/admin/menu-items/{id} [delete]
```

### Regenerating Swagger Docs

After implementation, regenerate the docs:

```bash
swag init -g cmd/api/main.go --output docs
```

The Swagger UI is served at `http://localhost:8080/swagger/index.html`.

---

## Error Codes (i18n keys)

See the **i18n Keys** section above for the complete list of error codes with HTTP status and trigger conditions.

---

## Quickstart (Developer)

See [quickstart.md](./quickstart.md) for local dev setup.
