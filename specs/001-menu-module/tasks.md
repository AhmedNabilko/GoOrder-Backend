# Tasks: Menu Module with Multi-Language Support

**Branch**: `001-menu-module`
**Input**: `specs/001-menu-module/plan.md`, `spec.md`, `data-model.md`, `contracts/menu-api.yaml`, `research.md`

> **Implementation reference**: Read `plan.md` for architecture decisions, `data-model.md` for exact Go model fields and SQL schema, `contracts/menu-api.yaml` for request/response shapes, `plan.md → i18n Keys` for all message strings.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Safe to implement in parallel with other [P] tasks in the same phase (different files, no shared state)
- **[Story]**: Maps to user story in spec.md (US1–US6)

---

## Phase 1: Setup

**Purpose**: Create the module skeleton and add i18n message strings. No logic yet.

- [x] T001 Create directory tree `internal/modules/menu/dto/`, `internal/modules/menu/models/`, `internal/modules/menu/repository/`, `internal/modules/menu/service/`, `internal/modules/menu/handlers/` (create empty `.gitkeep` or a placeholder file in each if needed)

- [x] T002 [P] Add all **English** i18n keys from `plan.md → i18n Keys → Success Message Keys` and `Error Code Keys` to `internal/modules/i18n/locales/en.json` (7 success keys + 13 error keys, exact strings in plan.md)

- [x] T003 [P] Add all **Arabic** i18n keys from `plan.md → i18n Keys → Success Message Keys` and `Error Code Keys` to `internal/modules/i18n/locales/ar.json` (same keys, Arabic values from plan.md)

**Checkpoint**: Directory structure exists; locale files have all message keys.

---

## Phase 2: Foundation — Models & Migration

**Purpose**: Database schema and Go structs that every subsequent phase depends on. All model files are independent of each other (`[P]`).

> Reference: `data-model.md → Go Models` for exact field names, GORM tags, and relationships. All models embed `commonModels.BaseModel` (UUID PK + CreatedAt + UpdatedAt + DeletedAt).

- [x] T004 Create goose migration `migrations/20260324000001_create_menu_tables.sql` — copy the full SQL from `data-model.md → Database Schema`. The file must include `-- +goose Up` / `-- +goose Down` blocks and create all 7 tables in order: `menu_items`, `menu_item_translations`, `menu_item_images`, `menu_item_option_groups`, `menu_item_option_group_translations`, `menu_item_option_values`, `menu_item_option_value_translations`.

- [x] T005 [P] Create `internal/modules/menu/models/menu_item.go`:
  ```go
  type MenuItem struct {
      commonModels.BaseModel
      StoreID        uuid.UUID  `gorm:"type:uuid;not null;index"`
      CategoryID     *uuid.UUID `gorm:"type:uuid;index"`
      BasePrice      float64    `gorm:"type:decimal(10,2);not null;default:0.00"`
      CompareAtPrice *float64   `gorm:"type:decimal(10,2)"`
      IsAvailable    bool       `gorm:"not null;default:true;index"`
      IsActive       bool       `gorm:"not null;default:true;index"`
      SortOrder      int        `gorm:"not null;default:0"`
      Translations   []MenuItemTranslation  `gorm:"foreignKey:MenuItemID" json:"-"`
      Images         []MenuItemImage        `gorm:"foreignKey:MenuItemID" json:"-"`
      OptionGroups   []MenuItemOptionGroup  `gorm:"foreignKey:MenuItemID" json:"-"`
  }
  ```

- [x] T006 [P] Create `internal/modules/menu/models/menu_item_translation.go`:
  ```go
  type MenuItemTranslation struct {
      commonModels.BaseModel
      MenuItemID uuid.UUID `gorm:"type:uuid;not null;index"`
      Field      string    `gorm:"type:varchar(100);not null"` // "name" | "description"
      Lang       string    `gorm:"type:varchar(10);not null"`  // "en" | "ar"
      Value      string    `gorm:"type:text;not null"`
  }
  ```

- [x] T007 [P] Create `internal/modules/menu/models/menu_item_image.go`:
  ```go
  type MenuItemImage struct {
      commonModels.BaseModel
      MenuItemID uuid.UUID `gorm:"type:uuid;not null;index"`
      URL        string    `gorm:"type:text;not null"`
      IsPrimary  bool      `gorm:"not null;default:false"`
      SortOrder  int       `gorm:"not null;default:0"`
  }
  ```

- [x] T008 [P] Create `internal/modules/menu/models/option_group.go`:
  ```go
  type MenuItemOptionGroup struct {
      commonModels.BaseModel
      MenuItemID    uuid.UUID `gorm:"type:uuid;not null;index"`
      IsRequired    bool      `gorm:"not null;default:false"`
      MinSelections int       `gorm:"not null;default:0"`
      MaxSelections *int      `gorm:"type:integer"`
      SortOrder     int       `gorm:"not null;default:0"`
      Translations  []MenuItemOptionGroupTranslation `gorm:"foreignKey:OptionGroupID" json:"-"`
      Values        []MenuItemOptionValue            `gorm:"foreignKey:OptionGroupID" json:"-"`
  }
  ```

- [x] T009 [P] Create `internal/modules/menu/models/option_group_translation.go`:
  ```go
  type MenuItemOptionGroupTranslation struct {
      commonModels.BaseModel
      OptionGroupID uuid.UUID `gorm:"type:uuid;not null;index"`
      Field         string    `gorm:"type:varchar(100);not null"` // "name"
      Lang          string    `gorm:"type:varchar(10);not null"`
      Value         string    `gorm:"type:text;not null"`
  }
  ```

- [x] T010 [P] Create `internal/modules/menu/models/option_value.go`:
  ```go
  type MenuItemOptionValue struct {
      commonModels.BaseModel
      OptionGroupID   uuid.UUID `gorm:"type:uuid;not null;index"`
      PriceAdjustment float64   `gorm:"type:decimal(10,2);not null;default:0.00"`
      IsAvailable     bool      `gorm:"not null;default:true"`
      SortOrder       int       `gorm:"not null;default:0"`
      Translations    []MenuItemOptionValueTranslation `gorm:"foreignKey:OptionValueID" json:"-"`
  }
  ```

- [x] T011 [P] Create `internal/modules/menu/models/option_value_translation.go`:
  ```go
  type MenuItemOptionValueTranslation struct {
      commonModels.BaseModel
      OptionValueID uuid.UUID `gorm:"type:uuid;not null;index"`
      Field         string    `gorm:"type:varchar(100);not null"` // "name"
      Lang          string    `gorm:"type:varchar(10);not null"`
      Value         string    `gorm:"type:text;not null"`
  }
  ```

**Checkpoint**: Run `go build ./internal/modules/menu/models/...` — must compile with no errors.

---

## Phase 3: User Story 1 — Store Owner Creates Menu Item (Priority: P1) 🎯 MVP

**Goal**: A store owner can upload an image and create a complete menu item (with translations, images, variants, and options) via a single JSON endpoint.

**Independent Test**:
1. `POST /api/v1/menu-items/upload-image` with a JPEG file → returns `{ "data": { "url": "https://..." } }`
2. `POST /api/v1/stores/:store_id/menu-items` with valid EN+AR translations, price, one variant group (required, 2 values), one option group (optional, 2 values), and the uploaded image URL → returns 201 with the full `MenuItemResponse`
3. Same create request but with only `lang: "en"` translation (missing AR) → returns 400 with code `menu_item.translations_required`
4. `GET /api/v1/stores/:store_id/menu-items/:id` → returns the created item with all nested data

---

- [x] T012 [US1] Create `internal/modules/menu/dto/menu_dto.go` with all request and response structs. Use `contracts/menu-api.yaml` for field names and validation tags. Required structs:
  - `TranslationInput` — `Lang string, Name string, Description *string` with validate tags `required,oneof=en ar` / `required,min=1,max=200` / `omitempty,max=1000`
  - `OptionValueTranslationInput` — `Lang string, Name string`
  - `OptionGroupTranslationInput` — `Lang string, Name string`
  - `OptionValueInput` — `ID *string (omitempty,uuid4), PriceAdjustment float64, IsAvailable bool, SortOrder int, Translations []OptionValueTranslationInput (required,min=1,dive)`
  - `OptionGroupInput` — `ID *string (omitempty,uuid4), MinSelections int, MaxSelections *int, SortOrder int, Translations []OptionGroupTranslationInput (required,min=1,dive), Values []OptionValueInput (required,min=1,dive)`
  - `PriceInput` — `Base float64 (required,min=0), CompareAt *float64 (omitempty,min=0)`
  - `PriceResponse` — `Base float64, CompareAt *float64`
  - `ImageInput` — `URL string (required,url), IsPrimary bool`
  - `ImageResponse` — `ID, URL string, IsPrimary bool, SortOrder int`
  - `ImageUploadResponse` — `URL string`
  - `CreateMenuItemRequest` — `CategoryID *string (omitempty,uuid4), Price PriceInput (required), IsAvailable bool, IsActive bool, SortOrder int, Translations []TranslationInput (required,min=1,dive), Images []ImageInput (omitempty,dive), Variants []OptionGroupInput (omitempty,dive), Options []OptionGroupInput (omitempty,dive)`
  - `MenuItemListResponse` — `ID, StoreID string, CategoryID *string, Name string, Description *string, Price PriceResponse, IsAvailable bool, IsActive bool, SortOrder int, PrimaryImage *ImageResponse, CreatedAt, UpdatedAt time.Time`
  - `MenuItemResponse` — same as List but add `Images []ImageResponse, Variants []OptionGroupResponse, Options []OptionGroupResponse`
  - `OptionGroupResponse` — `ID, Name string, IsRequired bool, MinSelections int, MaxSelections *int, SortOrder int, Values []OptionValueResponse`
  - `OptionValueResponse` — `ID, Name string, PriceAdjustment float64, IsAvailable bool, SortOrder int`

- [x] T013 [US1] Create `internal/modules/menu/repository/menu_repository.go`. Define the interface and a `gormMenuRepository` struct holding `*gorm.DB`. Implement these methods:
  - `Create(ctx, item *models.MenuItem, translations []models.MenuItemTranslation, images []models.MenuItemImage, groups []models.MenuItemOptionGroup) error` — wrap entire insert in a `db.Transaction`: insert item → insert translations via `UpsertItemTranslations` → insert images → for each group insert group row → insert group translations → insert group values → insert value translations. Use `clause.OnConflict` upsert for all translation tables (same pattern as categories: conflict on `(entity_id, field, lang)`, update `value, updated_at, deleted_at`).
  - `GetByID(ctx, id, storeID uuid.UUID) (*models.MenuItem, error)` — query with `WHERE id = ? AND store_id = ? AND deleted_at IS NULL` and preload: `Translations`, `Images`, `OptionGroups` (where `deleted_at IS NULL`), `OptionGroups.Translations`, `OptionGroups.Values` (where `deleted_at IS NULL`), `OptionGroups.Values.Translations`.
  - `UpsertItemTranslations(ctx, rows []models.MenuItemTranslation) error` — `clause.OnConflict{Columns: [{menu_item_id},{field},{lang}], DoUpdates: AssignmentColumns(["value","updated_at","deleted_at"])}`

- [x] T014 [US1] Create `internal/modules/menu/service/menu_service.go`. Define the `MenuService` interface and `menuService` struct holding the repository, category service interface, and S3 service. Implement:
  - `resolveTranslation(translations []models.MenuItemTranslation, field, lang string) string` — iterate, find matching field+lang, fall back to `en` if not found
  - `validateTranslationCoverage(inputs []dto.TranslationInput) error` — ensure both `"en"` and `"ar"` are present; return `apperrors.NewAppError("menu_item.translations_required", ..., 400, nil)` if not
  - `validateOptionGroups(groups []dto.OptionGroupInput, isRequired bool) error` — for each group: call `validateTranslationCoverage` on group translations; for each value call `validateTranslationCoverage` on value translations; if `isRequired` ensure `MinSelections >= 1`; if `MaxSelections != nil` ensure `*MaxSelections >= MinSelections`; ensure `len(Values) >= 1`
  - `buildGroupModels(itemID uuid.UUID, inputs []dto.OptionGroupInput, isRequired bool) ([]models.MenuItemOptionGroup, ...)` — convert DTO to model structs, setting `IsRequired` from the `isRequired` param
  - `Create(ctx, storeID uuid.UUID, req *dto.CreateMenuItemRequest, lang string) (*dto.MenuItemResponse, error)`:
    1. Parse and validate `CategoryID` if provided — call category service `GetByID`; return `menu_item.invalid_category` on failure
    2. Validate image list: if len > 0, exactly one must have `IsPrimary=true` (error: `menu_item.missing_primary_image` / `menu_item.multiple_primary_images`)
    3. Call `validateTranslationCoverage` on item translations
    4. Call `validateOptionGroups` on variants (isRequired=true) and options (isRequired=false)
    5. Build model structs from request
    6. Call `repo.Create`
    7. Call `repo.GetByID` to fetch fresh record; call `buildMenuItemResponse(item, lang)`
  - `buildMenuItemResponse(item *models.MenuItem, lang string) *dto.MenuItemResponse` — maps model to DTO, resolves translations via `resolveTranslation`, splits `OptionGroups` into `Variants` (IsRequired=true) and `Options` (IsRequired=false)

- [x] T015 [US1] Create `internal/modules/menu/handlers/menu_handler.go`. Define `MenuHandler` struct holding `menuService` and `s3Service`. Implement:
  - `UploadImage(c *fiber.Ctx) error` — validate file ≤ 5 MB and content type ∈ {image/jpeg, image/png, image/webp}; generate key `menu-items/{uuid}.{ext}`; call `s3.UploadFile`; return `responses.OK(c, i18n.T(lang, "menu_item.image_uploaded"), dto.ImageUploadResponse{URL: url})`. Add swagger annotation from `plan.md → Swagger Documentation → UploadImage`.
  - `Create(c *fiber.Ctx) error` — parse `store_id` from path (UUID); bind JSON body to `dto.CreateMenuItemRequest`; call `validators.ValidateStructI18n`; call `svc.Create`; return `responses.Created(c, i18n.T(lang, "menu_item.created"), result)`. Add swagger annotation from `plan.md → Swagger Documentation → Create`.
  - `GetByID(c *fiber.Ctx) error` — parse `store_id` + `id` from path; call `svc.GetByID`; return `responses.OK`. Add swagger annotation from `plan.md → Swagger Documentation → GetByID`.

- [x] T016 [US1] Add soft-delete to the repository and service, and wire the Delete handler:
  - Repository: add `Delete(ctx, id, storeID uuid.UUID) error` — `db.Where("id = ? AND store_id = ? AND deleted_at IS NULL", id, storeID).First(&item)` then `db.Delete(&item)`
  - Service: add `Delete(ctx, storeID, id uuid.UUID, lang string) error` — verify exists, call `repo.Delete`
  - Handler: add `Delete(c *fiber.Ctx) error` — parse path params, call `svc.Delete`, return `responses.OK(c, i18n.T(lang, "menu_item.deleted"), nil)`. Add swagger annotation from `plan.md → Swagger Documentation → Delete`.

- [x] T017 [US1] Register Phase 3 routes in `cmd/api/main.go` following the existing categories pattern:
  - Initialize: `menuRepo := menuRepository.NewGORMMenuRepository(db)`, `menuSvc := menuService.NewMenuService(menuRepo, categorySvc, s3Svc)`, `menuHandler := menuHandlers.NewMenuHandler(menuSvc, s3Svc)`
  - Public: `GET /api/v1/stores/:store_id/menu-items/:id → menuHandler.GetByID`
  - Store owner (JWT + role:store_owner): `POST /api/v1/menu-items/upload-image`, `POST /api/v1/stores/:store_id/menu-items`, `DELETE /api/v1/stores/:store_id/menu-items/:id`

**Checkpoint**: Run the four smoke tests from the Independent Test above.

---

## Phase 4: User Story 4 — Customer Views Menu in Preferred Language (Priority: P1)

**Goal**: Customers can list all available menu items for a store in their preferred language (EN or AR) with pagination and category filtering.

**Independent Test**:
1. `GET /api/v1/stores/:store_id/menu-items?lang=ar` → all `name` and `description` fields are in Arabic
2. `GET /api/v1/stores/:store_id/menu-items?lang=en` → all fields are in English
3. `GET /api/v1/stores/:store_id/menu-items?category_id=<uuid>` → only items with that category returned
4. Public call with no auth: does NOT return items where `is_available=false` or `is_active=false`

---

- [x] T018 [US4] Add `List` to `internal/modules/menu/repository/menu_repository.go`:
  - Add `ListFilter` struct: `StoreID uuid.UUID, CategoryID *uuid.UUID, IsAvailable *bool, IsActive *bool, Page int, Limit int`
  - Implement `List(ctx, filter ListFilter) ([]models.MenuItem, int64, error)`:
    - Base query: `WHERE store_id = ? AND deleted_at IS NULL`
    - Apply `CategoryID`, `IsAvailable`, `IsActive` filters if non-nil
    - Preload `Translations` and `Images` only (no option groups for list view — keeps queries fast)
    - `ORDER BY sort_order ASC`
    - Count total with `db.Count(&total)`, then apply `Offset((page-1)*limit).Limit(limit)`

- [x] T019 [US4] Add `List` to `internal/modules/menu/service/menu_service.go`:
  - Signature: `List(ctx, storeID uuid.UUID, filter dto.ListMenuItemsFilter, isOwnerOrAdmin bool, lang string) ([]dto.MenuItemListResponse, int64, error)`
  - If `!isOwnerOrAdmin`: force `filter.IsAvailable = &trueVal` and `filter.IsActive = &trueVal` (customers always see only available+active items)
  - Call `repo.List`, build `[]dto.MenuItemListResponse` using `resolveTranslation` for name/description; set `PrimaryImage` from images where `IsPrimary=true`

- [x] T020 [US4] Add `List` handler to `internal/modules/menu/handlers/menu_handler.go`:
  - Parse `store_id` from path; parse query params `page` (default 1), `limit` (default 20, max 100), `category_id`, `is_available`, `is_active`; determine `isOwnerOrAdmin` from JWT role claim
  - Call `svc.List`; return `responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "menu_items.fetched"), result, responses.NewMeta(page, limit, total))`
  - Add swagger annotation from `plan.md → Swagger Documentation → List`

- [x] T021 [US4] Register `GET /api/v1/stores/:store_id/menu-items → menuHandler.List` (public) in `cmd/api/main.go`

**Checkpoint**: Run the four independent tests above.

---

## Phase 5: User Story 2 — Store Owner Toggles Item Availability (Priority: P1)

**Goal**: Store owner can mark multiple items as available/unavailable and active/inactive in one request.

**Independent Test**:
1. Create 3 menu items; call `PATCH /api/v1/stores/:store_id/menu-items/bulk-toggle` with all 3 IDs and `is_available: false` → all 3 items no longer appear in public list
2. Same endpoint with `is_active: true, is_available: true` → items reappear
3. Request body with neither `is_available` nor `is_active` → 400 with code `menu_item.bulk_toggle_no_field`
4. Include an ID belonging to a different store → that ID is silently ignored; only the matching store's items are updated

---

- [x] T022 [P] [US2] Add `BulkToggleRequest` and `BulkToggleResponse` to `internal/modules/menu/dto/menu_dto.go`:
  - `BulkToggleRequest` — `IDs []string (required,min=1,dive,uuid4), IsAvailable *bool (omitempty), IsActive *bool (omitempty)`
  - `BulkToggleResponse` — `UpdatedCount int`

- [x] T023 [US2] Add `BulkToggle` to `internal/modules/menu/repository/menu_repository.go`:
  - Signature: `BulkToggle(ctx, storeID uuid.UUID, ids []uuid.UUID, isAvailable *bool, isActive *bool) (int64, error)`
  - Use raw GORM exec: `UPDATE menu_items SET is_available = COALESCE(?, is_available), is_active = COALESCE(?, is_active), updated_at = NOW() WHERE id = ANY(?) AND store_id = ? AND deleted_at IS NULL`
  - Return rows affected

- [x] T024 [US2] Add `BulkToggle` to `internal/modules/menu/service/menu_service.go`:
  - Validate `IsAvailable == nil && IsActive == nil` → return `apperrors.NewAppError("menu_item.bulk_toggle_no_field", ..., 400, nil)`
  - Parse string IDs to `[]uuid.UUID`
  - Call `repo.BulkToggle`; return `dto.BulkToggleResponse{UpdatedCount: int(rowsAffected)}`

- [x] T025 [US2] Add `BulkToggle` handler to `internal/modules/menu/handlers/menu_handler.go`:
  - Parse `store_id` from path; bind JSON to `dto.BulkToggleRequest`; call `validators.ValidateStructI18n`; call `svc.BulkToggle`; return `responses.OK(c, i18n.T(lang, "menu_item.toggled"), result)`
  - Add swagger annotation from `plan.md → Swagger Documentation → BulkToggle`

- [x] T026 [US2] Register `PATCH /api/v1/stores/:store_id/menu-items/bulk-toggle → menuHandler.BulkToggle` (store_owner JWT) in `cmd/api/main.go`. **Note**: register this route BEFORE `/:id` routes to avoid path conflicts.

**Checkpoint**: Run all four independent tests above.

---

## Phase 6: User Story 5 — Store Owner Updates Menu Item Details (Priority: P2)

**Goal**: Store owner can update any field of an existing menu item — price, translations, images, variants, options — via a single endpoint using full-replace semantics for nested collections.

**Independent Test**:
1. Create an item with 1 image, 1 variant (2 values), 1 option (2 values). Update: change `price.base`, update only the Arabic translation, swap the image URL, add a second variant value, remove the option group entirely. Verify the response reflects all changes exactly.
2. Update with `category_id` set to a non-existent UUID → 400 `menu_item.invalid_category`
3. Update with an item ID belonging to another store → 404 `menu_item.not_found`

---

- [x] T027 [P] [US5] Add `UpdateMenuItemRequest` to `internal/modules/menu/dto/menu_dto.go` (all fields optional pointers except nested arrays which use `omitempty,dive`):
  - `CategoryID *string (omitempty,uuid4)`, `Price *PriceInput (omitempty)`, `IsAvailable *bool`, `IsActive *bool`, `SortOrder *int (omitempty,min=0)`
  - `Translations []TranslationInput (omitempty,dive)`, `Images []ImageInput (omitempty,dive)`, `Variants []OptionGroupInput (omitempty,dive)`, `Options []OptionGroupInput (omitempty,dive)`

- [x] T028 [US5] Add `Update` to `internal/modules/menu/repository/menu_repository.go`:
  - Signature: `Update(ctx, id, storeID uuid.UUID, item *models.MenuItem, translations []models.MenuItemTranslation, images []models.MenuItemImage, groups []models.MenuItemOptionGroup) error`
  - Wrap in `db.Transaction`:
    1. Verify item exists (`WHERE id = ? AND store_id = ? AND deleted_at IS NULL`); return `menu_item.not_found` if missing
    2. Update scalar fields on item with `db.Save(&item)`
    3. Upsert translations via `clause.OnConflict` (same as Create)
    4. **Reconcile images**: soft-delete all existing image rows for this item (`UPDATE menu_item_images SET deleted_at = NOW() WHERE menu_item_id = ?`), then insert new image rows
    5. **Reconcile option groups**: fetch existing group IDs for this item; for each submitted group with an ID → update; for each without ID → insert; soft-delete groups whose IDs are not in the submitted list; for each group upsert translations; reconcile values with same insert/update/soft-delete logic; for each value upsert translations

- [x] T029 [US5] Add `Update` to `internal/modules/menu/service/menu_service.go`:
  - Validate item exists and belongs to `storeID` via `repo.GetByID`
  - Apply optional field updates (only patch provided fields)
  - Validate `CategoryID` if provided (category service)
  - Validate images (exactly one primary if images provided)
  - Call `validateOptionGroups` on variants and options
  - Build model structs; call `repo.Update`
  - Fetch fresh record; return `buildMenuItemResponse`

- [x] T030 [US5] Add `Update` handler to `internal/modules/menu/handlers/menu_handler.go`:
  - Parse `store_id` + `id` from path; bind JSON to `dto.UpdateMenuItemRequest`; call `validators.ValidateStructI18n`; call `svc.Update`; return `responses.OK(c, i18n.T(lang, "menu_item.updated"), result)`
  - Add swagger annotation from `plan.md → Swagger Documentation → Update`

- [x] T031 [US5] Register `PUT /api/v1/stores/:store_id/menu-items/:id → menuHandler.Update` (store_owner JWT) in `cmd/api/main.go`

**Checkpoint**: Run all three independent tests above.

---

## Phase 7: User Story 3 — Option Group Selection Validation (Priority: P2)

**Goal**: Ensure option group constraints (min/max selections, required vs optional) are enforced at item creation and update, so the data is correct for order validation in a future module.

**Independent Test**:
1. Create item with a variant group (is_required=true) where `min_selections = 0` → 400 `menu_item.invalid_selections`
2. Create item with `min_selections = 3, max_selections = 1` → 400 `menu_item.invalid_selections`
3. Create item with a variant group that has zero values → 400 `menu_item.empty_option_group`
4. Create item with a variant group value that has only `lang: "en"` translation → 400 `menu_item.translations_required`
5. Valid item with variant (min=1, max=1, 3 values) and option (min=0, max=3, 2 values) → 201

---

- [x] T032 [US3] Extend `validateOptionGroups` in `internal/modules/menu/service/menu_service.go` to enforce all constraints:
  - For each group: `len(Values) == 0` → `menu_item.empty_option_group`
  - For each group: call `validateTranslationCoverage(group.Translations)` → `menu_item.translations_required`
  - If `isRequired`: `MinSelections < 1` → `menu_item.invalid_selections`
  - If `MaxSelections != nil && *MaxSelections < MinSelections` → `menu_item.invalid_selections`
  - For each value: call `validateTranslationCoverage(value.Translations)` → `menu_item.translations_required`
  - This method is already called from `Create` (T014) and `Update` (T029) — no route changes needed

**Checkpoint**: Run all five independent tests above. (Tests 1–4 should have been failing before this task; all five should pass after.)

---

## Phase 8: User Story 6 — Store Owner Organizes Menu Items (Priority: P3)

**Goal**: Store owners can assign menu items to categories and control sort order; customers see items grouped by category and in the correct order.

**Independent Test**:
1. Create 3 items: item A `sort_order=2`, item B `sort_order=0`, item C `sort_order=1`. `GET /api/v1/stores/:store_id/menu-items` → items returned in order B, C, A.
2. Create item with `category_id = <valid uuid>` → item appears in `GET` filtered by that category_id
3. Create item with `category_id = <non-existent uuid>` → 400 `menu_item.invalid_category`

---

- [x] T033 [US6] Add `validateCategoryID` to `internal/modules/menu/service/menu_service.go`:
  - Signature: `validateCategoryID(ctx context.Context, categoryID string) error`
  - Call the injected category service interface: `categorySvc.GetByID(ctx, uuid)`; if error → return `apperrors.NewAppError("menu_item.invalid_category", ..., 400, err)`
  - This helper is already called in `Create` (T014) and `Update` (T029) — no additional wiring needed

- [x] T034 [US6] Verify `List` repository query (T018) orders by `sort_order ASC` and that the `category_id` filter is applied correctly. If the `ListFilter.CategoryID` filter is not yet wired in `repo.List`, add: `if filter.CategoryID != nil { query = query.Where("category_id = ?", filter.CategoryID) }`. No new files — edit `internal/modules/menu/repository/menu_repository.go`.

**Checkpoint**: Run all three independent tests above.

---

## Phase 9: Admin Endpoints

**Purpose**: Admin-only routes for cross-store management. Depends on all prior phases being complete.

- [x] T035 Add `ListAdmin` and `HardDelete` to `internal/modules/menu/repository/menu_repository.go`:
  - `ListAdmin(ctx, storeID uuid.UUID, filter AdminListFilter) ([]models.MenuItem, int64, error)` — same as `List` but `include_deleted` flag controls whether to skip the `deleted_at IS NULL` filter; no forced availability filter
  - `HardDelete(ctx, id uuid.UUID) error` — `db.Unscoped().Delete(&models.MenuItem{}, id)` (cascades to all child tables via FK ON DELETE CASCADE)

- [x] T036 Add `ListAdmin` and `HardDelete` to `internal/modules/menu/service/menu_service.go`:
  - `ListAdmin`: call `repo.ListAdmin`; resolve language; return `[]dto.MenuItemListResponse`
  - `HardDelete`: fetch item (any store), call `repo.HardDelete`

- [x] T037 Add `AdminList` and `AdminDelete` handlers to `internal/modules/menu/handlers/menu_handler.go`:
  - `AdminList`: parse `store_id`, `page`, `limit`, `include_deleted`; call `svc.ListAdmin`; return paginated response. Add swagger annotation from `plan.md → Swagger Documentation → AdminList`.
  - `AdminDelete`: parse `id`; call `svc.HardDelete`; return `responses.OK`. Add swagger annotation from `plan.md → Swagger Documentation → AdminDelete`.

- [x] T038 Register admin routes in `cmd/api/main.go` under the existing admin middleware group (JWT + role:admin):
  - `GET /api/v1/admin/stores/:store_id/menu-items → menuHandler.AdminList`
  - `DELETE /api/v1/admin/menu-items/:id → menuHandler.AdminDelete`

---

## Phase 10: Polish & Cross-Cutting Concerns

**Purpose**: Finalize documentation, verify all swagger annotations are complete, confirm i18n wiring.

- [x] T039 [P] Regenerate Swagger docs: run `swag init -g cmd/api/main.go --output docs` from repo root. Fix any annotation parse errors. Verify all 9 menu endpoints appear in `docs/swagger.json`.

- [x] T040 [P] Verify i18n wiring: confirm all keys added in T002/T003 resolve correctly at runtime. Start the server, hit one endpoint with `Accept-Language: ar` header, verify Arabic message in the response `message` field.

- [x] T041 [P] Run `make lint` and fix any linting errors in all new files under `internal/modules/menu/`.

- [x] T042 Run `make test` (or `go test ./internal/modules/menu/...`) to confirm the package compiles and no existing tests are broken.

---

## Dependencies

```
Phase 1 (T001–T003)
  └─▶ Phase 2 (T004–T011)  ← ALL phases depend on models
        └─▶ Phase 3 (T012–T017)  ← Core create/read; MVP deliverable
              ├─▶ Phase 4 (T018–T021)  ← List endpoint (depends on repo from Phase 3)
              ├─▶ Phase 5 (T022–T026)  ← Bulk toggle (independent of Phase 4)
              ├─▶ Phase 6 (T027–T031)  ← Update (depends on repo from Phase 3)
              └─▶ Phase 7 (T032)       ← Validation hardening (depends on service from Phase 3)
                    └─▶ Phase 8 (T033–T034)  ← Organization (depends on Phase 3+4)
                          └─▶ Phase 9 (T035–T038)  ← Admin (depends on all prior)
                                └─▶ Phase 10 (T039–T042)  ← Polish
```

**Phases 4, 5, 6, 7 can be worked in parallel after Phase 3 completes.**

---

## Parallel Execution Examples

After Phase 3 is complete, four developers can work simultaneously:

| Developer | Phases | Tasks |
|---|---|---|
| Dev A | Phase 4 (US4) | T018–T021 |
| Dev B | Phase 5 (US2) | T022–T026 |
| Dev C | Phase 6 (US5) | T027–T031 |
| Dev D | Phase 7 (US3) + Phase 8 (US6) | T032–T034 |

Within Phase 2, all model files (T005–T011) are independently parallelizable.

---

## Implementation Strategy (MVP First)

| Milestone | Phases | Delivers |
|---|---|---|
| MVP | 1–3 | Image upload + create item + get item (fully functional for simple stores) |
| MVP+ | + Phase 4 | Public menu browsing with language support |
| MVP++ | + Phase 5 | Bulk availability toggle (day-to-day ops) |
| Full P1 | + Phase 6, 7 | Update item + option validation |
| Full P2 | + Phase 8, 9 | Category organization + admin management |
| Done | + Phase 10 | Polish, swagger, lint |

---

## Task Count Summary

| Phase | Tasks | User Story |
|---|---|---|
| Phase 1 — Setup | 3 | — |
| Phase 2 — Foundation | 8 | — |
| Phase 3 — Create + Delete | 6 | US1 (P1) |
| Phase 4 — List | 4 | US4 (P1) |
| Phase 5 — Bulk Toggle | 5 | US2 (P1) |
| Phase 6 — Update | 5 | US5 (P2) |
| Phase 7 — Option Validation | 1 | US3 (P2) |
| Phase 8 — Organization | 2 | US6 (P3) |
| Phase 9 — Admin | 4 | — |
| Phase 10 — Polish | 4 | — |
| **Total** | **42** | |
