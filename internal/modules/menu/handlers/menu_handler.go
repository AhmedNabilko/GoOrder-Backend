package handlers

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
	"github.com/robaa12/goorder-backend/internal/modules/menu/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
)

type MenuHandler struct {
	adminSvc  service.AdminMenuService
	ownerSvc  service.OwnerMenuService
	publicSvc service.PublicMenuService

	storage storage.StorageBackend
}

func NewMenuHandler(adminSvc service.AdminMenuService, ownerSvc service.OwnerMenuService, publicSvc service.PublicMenuService, storageBackend storage.StorageBackend) *MenuHandler {
	return &MenuHandler{
		adminSvc:  adminSvc,
		ownerSvc:  ownerSvc,
		publicSvc: publicSvc,
		storage:   storageBackend,
	}
}

// UploadImage godoc
// @Summary      Upload a menu item image
// @Description  Upload a single image (JPEG, PNG, or WebP, max 5 MB) to storage. Returns the public URL to use in create/update requests.
// @ID           upload-menu-item-image
// @Tags         menu-items
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header    string  false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        image            formData  file    true   "Image file (JPEG, PNG, or WebP, max 5 MB)"
// @Success      200  {object}  responses.Response{data=dto.ImageUploadResponse}  "Image uploaded successfully"
// @Failure      400  {object}  responses.Response  "Invalid file type or file too large"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Router       /api/v1/menu-items/upload-image [post]
func (h *MenuHandler) UploadImage(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	fileHeader, err := c.FormFile("image")
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Image file is required", fiber.StatusBadRequest, err))
	}

	if fileHeader.Size > 5*1024*1024 {
		return responses.Error(c, errors.NewAppError("menu_item.image_too_large", "Image file too large (max 5 MB)", fiber.StatusBadRequest, nil))
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	var contentType string
	switch ext {
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".png":
		contentType = "image/png"
	case ".webp":
		contentType = "image/webp"
	default:
		return responses.Error(c, errors.NewAppError("menu_item.unsupported_image_format", "Unsupported image format. Use JPEG, PNG, or WebP", fiber.StatusBadRequest, nil))
	}

	file, err := fileHeader.Open()
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to open file", fiber.StatusInternalServerError, err))
	}
	defer file.Close()

	key := fmt.Sprintf("menu-items/%s%s", uuid.New().String(), ext)
	url, err := h.storage.UploadFile(c.Context(), key, file, contentType)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to upload image", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_item.image_uploaded"), dto.ImageUploadResponse{URL: url})
}

// Create godoc
// @Summary      Create a menu item
// @Description  Creates a menu item with all nested data in a single request. Translations in both English (en) and Arabic (ar) are required for the item, each variant group, each option group, and each option value. Images must be pre-uploaded via POST /api/v1/menu-items/upload-image. The entire operation is wrapped in a database transaction.
// @ID           create-menu-item
// @Tags         menu-items
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string                       false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string                       true   "Store UUID"  example(550e8400-e29b-41d4-a716-446655440000)
// @Param        request          body    dto.CreateMenuItemRequest    true   "Menu item creation payload"
// @Success      201  {object}  responses.Response{data=dto.MenuItemResponse}  "Menu item created successfully"
// @Failure      400  {object}  responses.Response  "Validation error (missing translations, invalid price, etc.)"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden — not the store owner"
// @Failure      404  {object}  responses.Response  "Store or category not found"
// @Router       /api/v1/stores/{store_id}/menu-items [post]
func (h *MenuHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	var req dto.CreateMenuItemRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, errors.NewAppError("menu_item.invalid_json", "Invalid JSON format", fiber.StatusBadRequest, err))
	}

	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.ownerSvc.Create(c.Context(), storeID, &req, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to create menu item", fiber.StatusInternalServerError, err))
	}

	return responses.Created(c, i18n.T(lang, "menu_item.created"), result)
}

// GetByID godoc
// @Summary      Get a menu item with full details
// @Description  Returns a single menu item including all images, variants (required option groups), and options (optional option groups) with their values. Content is resolved in the requested language with English fallback. Public endpoint.
// @ID           get-menu-item-by-id
// @Tags         menu-items
// @Produce      json
// @Param        Accept-Language  header  string  false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string  true   "Store UUID"        example(550e8400-e29b-41d4-a716-446655440000)
// @Param        id               path    string  true   "Menu item UUID"    example(7f3d9c2e-8b4a-4f1e-9d6c-123456789abc)
// @Success      200  {object}  responses.Response{data=dto.MenuItemResponse}  "Menu item fetched successfully"
// @Failure      404  {object}  responses.Response  "Menu item not found"
// @Router       /api/v1/stores/{store_id}/menu-items/{id} [get]
func (h *MenuHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")
	idStr := c.Params("id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid item ID format", fiber.StatusBadRequest, err))
	}

	result, err := h.publicSvc.GetByID(c.Context(), id, storeID, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to get menu item", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_item.fetched"), result)
}

// List godoc
// @Summary      List menu items for a store
// @Description  Returns a paginated list of menu items for a specific store. Customers only see available and active items. Store owners and admins see all items. Response is localized to the requested language.
// @ID           list-menu-items
// @Tags         menu-items
// @Produce      json
// @Param        Accept-Language  header  string   false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string   true   "Store UUID"
// @Param        category_id      query   string   false  "Filter by category UUID"
// @Param        is_available     query   bool     false  "Filter by availability"
// @Param        is_active        query   bool     false  "Filter by active status"
// @Param        search           query   string   false  "Search by name or description (case-insensitive)"
// @Param        min_price        query   number   false  "Minimum base price (inclusive)"
// @Param        max_price        query   number   false  "Maximum base price (inclusive)"
// @Param        sort_by          query   string   false  "Sort field: price | sort_order | created_at"  Enums(price,sort_order,created_at)  default(sort_order)
// @Param        sort_dir         query   string   false  "Sort direction"  Enums(asc,desc)  default(asc)
// @Param        page             query   int      false  "Page number (default: 1)"  default(1)
// @Param        limit            query   int      false  "Items per page (default: 20, max: 100)"  default(20)
// @Success      200  {object}  responses.Response{data=[]dto.MenuItemListResponse}  "Menu items fetched successfully"
// @Failure      400  {object}  responses.Response  "Invalid store ID format"
// @Failure      500  {object}  responses.Response  "Internal Server Error"
// @Router       /api/v1/stores/{store_id}/menu-items [get]
func (h *MenuHandler) List(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	var filter dto.ListMenuItemsFilter
	if err := c.QueryParser(&filter); err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid query parameters", fiber.StatusBadRequest, err))
	}

	if err := validators.ValidateStructI18n(c, &filter, lang); err != nil {
		return err
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	} else if filter.Limit > 100 {
		filter.Limit = 100
	}

	role := contextutil.GetUserRole(c)
	isOwnerOrAdmin := role == "admin" || role == "store_owner"

	items, total, err := h.publicSvc.List(c.Context(), storeID, filter, isOwnerOrAdmin, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to list menu items", fiber.StatusInternalServerError, err))
	}

	meta := responses.NewMeta(filter.Page, filter.Limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "menu_items.fetched"), items, meta)
}

// Delete godoc
// @Summary      Delete a menu item
// @Description  Soft-deletes a menu item by setting deleted_at. The item is hidden from all public and owner-facing views but its data is retained for cart and order history. Items already in customer carts will block checkout until the customer removes them.
// @ID           delete-menu-item
// @Tags         menu-items
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string  false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string  true   "Store UUID"       example(550e8400-e29b-41d4-a716-446655440000)
// @Param        id               path    string  true   "Menu item UUID"   example(7f3d9c2e-8b4a-4f1e-9d6c-123456789abc)
// @Success      200  {object}  responses.Response  "Menu item deleted successfully"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden"
// @Failure      404  {object}  responses.Response  "Menu item not found"
// @Router       /api/v1/stores/{store_id}/menu-items/{id} [delete]
func (h *MenuHandler) Delete(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")
	idStr := c.Params("id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid item ID format", fiber.StatusBadRequest, err))
	}

	err = h.ownerSvc.Delete(c.Context(), storeID, id, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to delete menu item", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_item.deleted"), nil)
}

// BulkToggle godoc
// @Summary      Bulk toggle menu item availability
// @Description  Updates is_available and/or is_active status for multiple menu items at once.
// @ID           bulk-toggle-menu-items
// @Tags         menu-items
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string                 false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string                 true   "Store UUID"
// @Param        request          body    dto.BulkToggleRequest  true   "Bulk toggle payload"
// @Success      200  {object}  responses.Response{data=dto.BulkToggleResponse}  "Menu items toggled successfully"
// @Failure      400  {object}  responses.Response  "Validation error (no fields provided, invalid UUIDs)"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden — not the store owner"
// @Router       /api/v1/stores/{store_id}/menu-items/bulk-toggle [patch]
func (h *MenuHandler) BulkToggle(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	var req dto.BulkToggleRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, errors.NewAppError("menu_item.invalid_json", "Invalid JSON format", fiber.StatusBadRequest, err))
	}

	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.ownerSvc.BulkToggle(c.Context(), storeID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to bulk toggle items", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_item.toggled"), result)
}

// Update godoc
// @Summary      Update a menu item
// @Description  Update any field of an existing menu item. Missing fields are ignored. Nested arrays (translations, images, variants, options) are full-replaced if provided.
// @ID           update-menu-item
// @Tags         menu-items
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string                       false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string                       true   "Store UUID"
// @Param        id               path    string                       true   "Menu item UUID"
// @Param        request          body    dto.UpdateMenuItemRequest    true   "Update payload"
// @Success      200  {object}  responses.Response{data=dto.MenuItemResponse}  "Menu item updated successfully"
// @Failure      400  {object}  responses.Response  "Validation error"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden"
// @Failure      404  {object}  responses.Response  "Store or menu item not found"
// @Router       /api/v1/stores/{store_id}/menu-items/{id} [put]
func (h *MenuHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")
	idStr := c.Params("id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid item ID format", fiber.StatusBadRequest, err))
	}

	var req dto.UpdateMenuItemRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, errors.NewAppError("menu_item.invalid_json", "Invalid JSON format", fiber.StatusBadRequest, err))
	}

	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.ownerSvc.Update(c.Context(), id, storeID, &req, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to update menu item", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_item.updated"), result)
}

// AdminList godoc
// @Summary      List menu items across stores (Admin)
// @Description  Admin endpoint to list all menu items for a store, with full filtering and search support.
// @ID           admin-list-menu-items
// @Tags         menu-items
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string   false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string   true   "Store UUID"
// @Param        category_id      query   string   false  "Filter by category UUID"
// @Param        is_available     query   bool     false  "Filter by availability"
// @Param        is_active        query   bool     false  "Filter by active status"
// @Param        search           query   string   false  "Search by name or description (case-insensitive)"
// @Param        min_price        query   number   false  "Minimum base price (inclusive)"
// @Param        max_price        query   number   false  "Maximum base price (inclusive)"
// @Param        sort_by          query   string   false  "Sort field: price | sort_order | created_at"  Enums(price,sort_order,created_at)  default(sort_order)
// @Param        sort_dir         query   string   false  "Sort direction"  Enums(asc,desc)  default(asc)
// @Param        page             query   int      false  "Page number (default: 1)"  default(1)
// @Param        limit            query   int      false  "Items per page (default: 20, max: 100)"  default(20)
// @Param        include_deleted  query   bool     false  "Include soft-deleted items"  default(false)
// @Success      200  {object}  responses.Response{data=[]dto.MenuItemListResponse}  "Menu items fetched successfully"
// @Router       /api/v1/admin/stores/{store_id}/menu-items [get]
func (h *MenuHandler) AdminList(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	var filter dto.AdminListMenuItemsFilter
	if err := c.QueryParser(&filter); err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid query parameters", fiber.StatusBadRequest, err))
	}

	if err := validators.ValidateStructI18n(c, &filter, lang); err != nil {
		return err
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 20
	} else if filter.Limit > 100 {
		filter.Limit = 100
	}

	items, total, err := h.adminSvc.ListAdmin(c.Context(), storeID, filter, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to list menu items for admin", fiber.StatusInternalServerError, err))
	}

	meta := responses.NewMeta(filter.Page, filter.Limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "menu_items.fetched"), items, meta)
}

// GetStoreSectionedMenu godoc
// @Summary      Get store menu grouped by category sections
// @Description  Returns the complete menu for a store grouped into category sections (Uber Eats / Talabat style). Only available and active items are returned. Each item uses the full menu item response, including images, variants, and options. Items without a category appear in an "Other" section at the end. Localized to the requested language with English fallback.
// @ID           get-store-sectioned-menu
// @Tags         menu-items
// @Produce      json
// @Param        Accept-Language  header  string  false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string  true   "Store UUID"  example(550e8400-e29b-41d4-a716-446655440000)
// @Success      200  {object}  responses.Response{data=dto.StoreSectionedMenuResponse}  "Store menu fetched successfully"
// @Failure      400  {object}  responses.Response  "Invalid store ID format"
// @Failure      500  {object}  responses.Response  "Internal Server Error"
// @Router       /api/v1/stores/{store_id}/menu [get]
func (h *MenuHandler) GetStoreSectionedMenu(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	result, err := h.publicSvc.GetStoreSectionedMenu(c.Context(), storeID, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to fetch store menu", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_items.fetched"), result)
}

// GetByIDForEdit godoc
// @Summary      Get a menu item with all translations (Store Owner)
// @Description  Returns a single menu item with ALL language translations for name and description, and nested option groups/values. Intended for the store owner edit form.
// @ID           get-menu-item-for-edit
// @Tags         menu-items
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string  false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string  true   "Store UUID"       example(550e8400-e29b-41d4-a716-446655440000)
// @Param        id               path    string  true   "Menu item UUID"   example(7f3d9c2e-8b4a-4f1e-9d6c-123456789abc)
// @Success      200  {object}  responses.Response{data=dto.MenuItemEditResponse}  "Menu item fetched successfully"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden"
// @Failure      404  {object}  responses.Response  "Menu item not found"
// @Router       /api/v1/stores/{store_id}/menu-items/{id}/edit [get]
func (h *MenuHandler) GetByIDForEdit(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")
	idStr := c.Params("id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid item ID format", fiber.StatusBadRequest, err))
	}

	result, err := h.ownerSvc.GetByIDForEdit(c.Context(), id, storeID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to get menu item", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_item.fetched"), result)
}

// Reorder godoc
// @Summary      Reorder menu items
// @Description  Bulk-updates the sort_order of menu items belonging to the store. Useful for drag-and-drop ordering in the owner dashboard.
// @ID           reorder-menu-items
// @Tags         menu-items
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string               false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string               true   "Store UUID"
// @Param        request          body    dto.ReorderRequest   true   "Reorder payload"
// @Success      200  {object}  responses.Response{data=dto.ReorderResponse}  "Menu items reordered successfully"
// @Failure      400  {object}  responses.Response  "Validation error"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden"
// @Router       /api/v1/stores/{store_id}/menu-items/reorder [patch]
func (h *MenuHandler) Reorder(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	var req dto.ReorderRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, errors.NewAppError("menu_item.invalid_json", "Invalid JSON format", fiber.StatusBadRequest, err))
	}

	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.ownerSvc.Reorder(c.Context(), storeID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to reorder menu items", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_items.reordered"), result)
}

// Toggle godoc
// @Summary      Toggle a single menu item availability
// @Description  Updates is_available and/or is_active for a single menu item.
// @ID           toggle-menu-item
// @Tags         menu-items
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string                      false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        store_id         path    string                      true   "Store UUID"
// @Param        id               path    string                      true   "Menu item UUID"
// @Param        request          body    dto.ToggleMenuItemRequest   true   "Toggle payload"
// @Success      200  {object}  responses.Response{data=dto.BulkToggleResponse}  "Menu item toggled successfully"
// @Failure      400  {object}  responses.Response  "Validation error"
// @Failure      401  {object}  responses.Response  "Unauthorized"
// @Failure      403  {object}  responses.Response  "Forbidden"
// @Failure      404  {object}  responses.Response  "Menu item not found"
// @Router       /api/v1/stores/{store_id}/menu-items/{id}/toggle [patch]
func (h *MenuHandler) Toggle(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeIDStr := c.Params("store_id")
	idStr := c.Params("id")

	storeID, err := uuid.Parse(storeIDStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid store ID format", fiber.StatusBadRequest, err))
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid item ID format", fiber.StatusBadRequest, err))
	}

	var req dto.ToggleMenuItemRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.Error(c, errors.NewAppError("menu_item.invalid_json", "Invalid JSON format", fiber.StatusBadRequest, err))
	}

	result, err := h.ownerSvc.ToggleItem(c.Context(), storeID, id, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to toggle menu item", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_item.toggled"), result)
}

// AdminDelete godoc
// @Summary      Hard delete a menu item (Admin)
// @Description  Permanently deletes a menu item and all related records from the database.
// @ID           admin-hard-delete-menu-item
// @Tags         menu-items
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language  header  string  false  "Preferred response language (en or ar). Default: en"  default(en)
// @Param        id               path    string  true   "Menu item UUID"
// @Success      200  {object}  responses.Response  "Menu item deleted successfully"
// @Router       /api/v1/admin/menu-items/{id} [delete]
func (h *MenuHandler) AdminDelete(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	idStr := c.Params("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return responses.Error(c, errors.NewAppError("error.bad_request", "Invalid item ID format", fiber.StatusBadRequest, err))
	}

	err = h.adminSvc.HardDelete(c.Context(), id)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.NewAppError("error.internal", "Failed to hard delete menu item", fiber.StatusInternalServerError, err))
	}

	return responses.OK(c, i18n.T(lang, "menu_item.deleted"), nil)
}
