# Research: Menu Module with Multi-Language Support

**Branch**: `001-menu-module` | **Date**: 2026-03-24 | **Phase**: 0 — Research

---

## 1. Translation Pattern (EAV)

**Decision**: Reuse the Entity-Attribute-Value pattern established in the categories module.

**Pattern**:
- One translation table per entity (e.g., `menu_item_translations`, `option_group_translations`, `option_translations`)
- Columns: `entity_id`, `field` (VARCHAR 100), `lang` (VARCHAR 10), `value` (TEXT)
- Composite unique constraint: `(entity_id, field, lang)`
- Upsert via `gorm clause.OnConflict` updating only `value`, `updated_at`, `deleted_at`
- Preloaded via `Preload("Translations")` in GORM queries
- Language resolution: query param `?lang=ar` → `Accept-Language` header → default `en`

**Rationale**: Identical to categories module — no new pattern needed. Ensures consistent behavior and shared mental model for developers.

**Alternatives considered**: JSONB column per entity (simpler queries, harder partial updates, breaks the existing EAV pattern).

---

## 2. Image Upload Strategy

**Decision**: Separate upload endpoint returns S3 URL; create/update endpoints accept URL arrays.

**Pattern**:
- `POST /api/v1/menu-items/upload-image` — uploads file to S3, returns `{ url }`
- S3 key format: `menu-items/{uuid}.{ext}` (mirrors `categories/{uuid}.{ext}`)
- Reuses the same `pkg/s3` S3Service (`UploadFile`, `DeleteFile`) already in the codebase
- Validation: max 5 MB, JPEG/PNG/WebP only (same rules as categories and store modules)
- Create/update requests accept `images: [{url, is_primary}]` as JSON

**Rationale**: Multiple images per item make multipart unwieldy. Decoupling upload from creation mirrors the store module's `POST /stores/:id/upload-image` pattern. The client can retry failed uploads independently.

**Alternatives considered**: Multipart with multiple file fields (complex for nested JSON + files in one request), Base64 in JSON (bandwidth-heavy).

---

## 3. Variants vs Options Architecture

**Decision**: Single `menu_item_option_groups` table with `is_required` boolean; API surface separates them into `variants` (required) and `options` (optional) arrays.

**Rationale**: Storing both in one table avoids schema duplication, simplifies repository queries, and allows changing a group's required status without data migration (per the clarification: changes allowed freely). The API layer enforces the semantic distinction through separate DTO fields.

**Alternatives considered**: Two separate tables (`menu_item_variants`, `menu_item_options`) — unnecessary schema complexity since the only structural difference is `is_required`.

---

## 4. Price Model

**Decision**: Two price columns on `menu_items`: `base_price DECIMAL(10,2)` and `compare_at_price DECIMAL(10,2)` (nullable).

- `base_price`: the actual selling price (validated ≥ 0)
- `compare_at_price`: the original/crossed-out price for showing discounts (optional, nullable)
- No currency field — single global currency, symbol is a frontend concern (per clarification)
- Option price adjustments: `price_adjustment DECIMAL(10,2)` on `menu_item_option_values` (can be negative)

**Rationale**: Matches e-commerce conventions (Shopify, WooCommerce). `compare_at_price` enables discount display without a separate pricing module.

---

## 5. Category Cross-Module FK

**Decision**: `category_id UUID REFERENCES categories(id) ON DELETE SET NULL` on `menu_items`.

- Nullable FK — category assignment is optional
- ON DELETE SET NULL — if a category is deleted, menu items are not deleted (they become uncategorized)
- Cross-module access: the menu service calls the **category service interface** to validate `category_id` existence (not the category repository directly) — per Constitution Principle I

**Rationale**: Correct cross-module dependency direction per the constitution. The menu module does not import category repository or DB models.

---

## 6. Bulk Toggle Endpoint

**Decision**: `PATCH /api/v1/stores/:store_id/menu-items/bulk-toggle`

Request body:
```json
{
  "ids": ["uuid1", "uuid2"],
  "is_available": true,      // optional
  "is_active": false          // optional
}
```

- At least one of `is_available` or `is_active` must be provided
- Single SQL UPDATE with WHERE id IN (...) AND store_id = :store_id (ownership enforced)
- Returns count of updated records + updated items list

**Rationale**: Single endpoint covers both flags in one network round-trip. Store-scoped to prevent cross-store modification.

---

## 7. Soft Delete Cascade Behavior

**Decision**:
- Soft-deleting a `menu_item` does NOT cascade soft-delete to option groups/values (they remain queryable for cart/order history)
- Hard deletes cascade via FK ON DELETE CASCADE on all child tables
- `deleted_at IS NULL` filter on all public-facing queries
- GORM's `DeletedAt` field (from BaseModel) handles soft delete automatically

**Rationale**: Per the clarification — deleted items in carts prevent checkout but data is retained. Option groups/values need to remain readable for existing cart records.

---

## 8. Compound Create/Update Endpoints

**Decision**: Single `POST` for create, single `PUT` for update — both accept the full item payload including translations, images, variants, and options inline.

**Create behavior**:
- Inserts item, translation rows, images, option groups, and option values in a single DB transaction
- All translations required (EN + AR) for item, each variant group, each option group, each option value

**Update behavior**:
- Full replace strategy for nested collections (images, variants, options): client sends the desired final state
- Images: existing images replaced by the submitted list (old URLs deleted from S3 in background)
- Option groups/values: submitted groups upserted by ID (if ID provided, update; if no ID, insert); groups absent from request are soft-deleted
- Translations: upserted via ON CONFLICT

**Rationale**: Simpler API surface (no separate sub-resource endpoints), consistent with user specification. Full-replace avoids complex partial-patch logic for nested arrays.

---

## 9. Module Structure

Following Constitution Principle I — module at `internal/modules/menu/`:

```
internal/modules/menu/
├── dto/
│   └── menu_dto.go
├── models/
│   ├── menu_item.go
│   ├── menu_item_image.go
│   ├── menu_item_translation.go
│   ├── option_group.go
│   ├── option_group_translation.go
│   ├── option_value.go
│   └── option_value_translation.go
├── repository/
│   └── menu_repository.go
├── service/
│   └── menu_service.go
└── handlers/
    └── menu_handler.go
```

---

## 10. Router Integration

Following the pattern in `cmd/api/main.go`:

```
Public routes (no auth):
  GET  /api/v1/stores/:store_id/menu-items
  GET  /api/v1/stores/:store_id/menu-items/:id

Store owner routes (JWT + role:store_owner):
  POST   /api/v1/stores/:store_id/menu-items
  PUT    /api/v1/stores/:store_id/menu-items/:id
  DELETE /api/v1/stores/:store_id/menu-items/:id
  PATCH  /api/v1/stores/:store_id/menu-items/bulk-toggle

Image upload (JWT + role:store_owner):
  POST   /api/v1/menu-items/upload-image

Admin routes (JWT + role:admin):
  GET    /api/v1/admin/menu-items
  GET    /api/v1/admin/stores/:store_id/menu-items
  DELETE /api/v1/admin/menu-items/:id
```
