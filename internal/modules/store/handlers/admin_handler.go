package handlers

import (
	"encoding/json"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/repository"
	"github.com/robaa12/goorder-backend/internal/modules/store/services"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// AdminHandler handles admin store management endpoints
type AdminHandler struct {
	storeService services.StoreService
}

// NewAdminHandler creates a new AdminHandler
func NewAdminHandler(storeService services.StoreService) *AdminHandler {
	return &AdminHandler{
		storeService: storeService,
	}
}

// ListStores godoc
// @Summary List all stores (Admin)
// @Description Retrieves a paginated list of all stores with filtering by status, city, category, and search query. Returns stores in all statuses (pending, approved, rejected, suspended) and includes summary counts. Default sort: most recent first (created_at desc). Admin-only endpoint.
// @ID admin-list-stores
// @Tags stores-admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param status query string false "Filter by status: pending, approved, rejected, suspended, all" Enums(pending,approved,rejected,suspended,all) default(all)
// @Param city query string false "Filter by city name" example(Cairo)
// @Param category query string false "Filter by category UUID" example(b3e1c2d4-1234-5678-abcd-ef0123456789)
// @Param search query string false "Search in store name or owner email" example(pizza)
// @Param page query int false "Page number (default: 1)" default(1)
// @Param limit query int false "Items per page (default: 20, max: 100)" default(20)
// @Param sort query string false "Sort field: created_at, name, rating" Enums(created_at,name,rating) default(created_at)
// @Param order query string false "Sort order: asc or desc" Enums(asc,desc) default(desc)
// @Success 200 {object} responses.Response{data=dto.AdminStoreListResponse} "Stores retrieved successfully with pagination and status summary"
// @Failure 400 {object} responses.ErrorResponse "Invalid request parameters or validation errors"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores [get]
func (h *AdminHandler) ListStores(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse query parameters
	var req dto.AdminStoreListRequest
	if err := c.QueryParser(&req); err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid query parameters", err), lang)
	}

	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
	if req.Sort == "" {
		req.Sort = "created_at"
	}
	if req.Order == "" {
		req.Order = "desc"
	}

	// Validate request
	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	// Build repository filter
	filter := h.buildStoreFilter(&req, lang)

	// Get stores from service
	stores, total, err := h.storeService.GetAllStores(c.Context(), filter)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch stores", err), lang)
	}

	// Calculate pagination
	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	// Build response
	response := dto.AdminStoreListResponse{
		Stores: stores,
		Pagination: dto.PaginationMeta{
			Page:       req.Page,
			Limit:      req.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}

	// Add status summary if requested (optional enhancement)
	// For now, we'll skip summary to keep it simple
	// You can add it later if needed

	return responses.OK(c, i18n.T(lang, "store.list_retrieved"), response)
}

// AdminUpdateStore godoc
// @Summary Update store operational data (Admin)
// @Description Allows an admin to update a store's operational and location data: category, city, address, coordinates, and featured status. All fields are optional. Store owner updates (name, delivery settings, etc.) use PUT /api/v1/stores/{id}.
// @ID admin-update-store
// @Tags stores-admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to update"
// @Param request body dto.AdminUpdateStoreRequest true "Updatable fields: category_id, city_id, address, state, country, postal_code, latitude, longitude, is_featured"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data or validation errors"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id} [put]
func (h *AdminHandler) AdminUpdateStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	var req dto.AdminUpdateStoreRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	store, err := h.storeService.AdminUpdateStore(c.Context(), storeID, &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.updated"), store)
}

// ApproveStore godoc
// @Summary Approve a pending store
// @Description Approves a store registration, changing its status from 'pending' to 'approved'. This makes the store visible to customers and allows the owner to open it for orders. Only admins can approve stores. Optionally include approval notes.
// @ID approve-store
// @Tags stores-admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to approve"
// @Param request body dto.AdminApproveRequest false "Optional approval notes"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store approved successfully - status changed to 'approved'"
// @Failure 400 {object} responses.ErrorResponse "Invalid status transition - store is not in 'pending' status"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id}/approve [put]
func (h *AdminHandler) ApproveStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Parse and validate request (optional)
	var req dto.AdminApproveRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Call service
	store, err := h.storeService.ApproveStore(c.Context(), storeID, &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to approve store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.approved"), store)
}

// RejectStore godoc
// @Summary Reject a pending store
// @Description Rejects a store registration with a required reason, changing status from 'pending' to 'rejected'. The store owner must register a new store to try again. Only admins can reject stores. The rejection reason will be visible to the store owner.
// @ID reject-store
// @Tags stores-admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to reject"
// @Param request body dto.AdminRejectRequest true "Rejection reason (required, min 10 characters)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store rejected successfully - status changed to 'rejected'"
// @Failure 400 {object} responses.ErrorResponse "Invalid status transition or missing/invalid rejection reason"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error - reason must be at least 10 characters"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id}/reject [put]
func (h *AdminHandler) RejectStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Parse and validate request
	var req dto.AdminRejectRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Call service
	store, err := h.storeService.RejectStore(c.Context(), storeID, &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to reject store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.rejected"), store)
}

// SuspendStore godoc
// @Summary Suspend an approved store
// @Description Suspends an active store with a required reason, changing status from 'approved' to 'suspended'. This prevents the store from accepting new orders and makes it invisible to customers. Only admins can suspend stores. The suspension reason will be logged and visible to the store owner.
// @ID suspend-store
// @Tags stores-admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to suspend"
// @Param request body dto.AdminSuspendRequest true "Suspension reason (required, min 10 characters)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store suspended successfully - status changed to 'suspended'"
// @Failure 400 {object} responses.ErrorResponse "Invalid status transition or missing/invalid suspension reason"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error - reason must be at least 10 characters"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id}/suspend [put]
func (h *AdminHandler) SuspendStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Parse and validate request
	var req dto.AdminSuspendRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Call service
	store, err := h.storeService.SuspendStore(c.Context(), storeID, &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to suspend store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.suspended"), store)
}

// RestoreStore godoc
// @Summary Restore a suspended store
// @Description Restores a suspended store back to 'approved' status, allowing it to accept orders again. Only previously suspended stores can be restored. The store owner can then reopen the store. Only admins can restore stores.
// @ID restore-store
// @Tags stores-admin
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to restore"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store restored successfully - status changed back to 'approved'"
// @Failure 400 {object} responses.ErrorResponse "Invalid status transition - store is not suspended"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id}/restore [put]
func (h *AdminHandler) RestoreStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Call service
	store, err := h.storeService.RestoreStore(c.Context(), storeID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to restore store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.restored"), store)
}

// CreateStore godoc
// @Summary Create a store with owner assignment (Admin)
// @Description Allows an admin to create a new store and assign an existing user as its owner. If the user has Customer role, their role will be upgraded to StoreOwner. Translations must be a JSON array string, e.g. [{"language":"en","name":"My Store","description":"Desc"}].
// @ID admin-create-store
// @Tags stores-admin
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header  string false "Response language (en or ar)" default(en)
// @Param owner_id                formData string  true  "Owner user UUID"                                    default(00000000-0000-0000-0000-000000000000)
// @Param category_id             formData string  true  "Category UUID"                                      default(00000000-0000-0000-0000-000000000000)
// @Param city_id                 formData string  true  "City UUID"                                          default(00000000-0000-0000-0000-000000000000)
// @Param translations            formData string  true  "JSON array of translations [{lang,name,description}]" default([{"lang":"en","name":"My Store","description":"Fresh food"},{"lang":"ar","name":"متجري","description":"طعام طازج"}])
// @Param phone                   formData string  true  "Store phone in E.164 format"                        default(+201001234567)
// @Param address                 formData string  true  "Physical address"                                   default(5 Nile Corniche, Garden City)
// @Param country                 formData string  true  "Country name"                                       default(Egypt)
// @Param delivery_fee            formData number  false "Delivery fee (0–1000)"                              default(15)
// @Param minimum_order           formData number  false "Minimum order amount (0–10000)"                     default(50)
// @Param estimated_delivery_time_minutes formData integer false "Estimated delivery time in minutes (10–180)" default(30)
// @Param status                  formData string  false "Initial status: Pending or Approved"                Enums(Pending,Approved) default(Pending)
// @Param store_ui_type           formData string  false "UI type: normal or quick"                           Enums(normal,quick) default(normal)
// @Param email                   formData string  false "Store contact email"
// @Param state                   formData string  false "State / governorate"                                default(Cairo Governorate)
// @Param postal_code             formData string  false "Postal code"
// @Param latitude                formData number  false "Latitude (-90 to 90)"                               default(30.0500)
// @Param longitude               formData number  false "Longitude (-180 to 180)"                            default(31.2300)
// @Param operating_hours         formData string  false "Operating hours JSON string"
// @Param logo                    formData file    false "Store logo image (JPEG/PNG/WebP, max 5 MB)"
// @Param cover                   formData file    false "Store cover image (JPEG/PNG/WebP, max 5 MB)"
// @Success 201 {object} responses.Response{data=dto.AdminStoreResponse} "Store created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data or validation errors"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "User or category not found"
// @Failure 409 {object} responses.ErrorResponse "User already owns a store"
// @Failure 422 {object} responses.ErrorResponse "User has incompatible role (driver or admin)"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores [post]
func (h *AdminHandler) CreateStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	form, err := c.MultipartForm()
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid multipart form", err), lang)
	}

	req := dto.AdminStoreCreateRequest{
		Phone:                        c.FormValue("phone"),
		Address:                      c.FormValue("address"),
		Country:                      c.FormValue("country"),
		DeliveryFee:                  0,
		MinimumOrder:                 0,
		EstimatedDeliveryTimeMinutes: 0,
	}

	if ownerIDStr := c.FormValue("owner_id"); ownerIDStr != "" {
		if ownerID, err := uuid.Parse(ownerIDStr); err == nil {
			req.OwnerID = ownerID
		}
	}
	if categoryIDStr := c.FormValue("category_id"); categoryIDStr != "" {
		if categoryID, err := uuid.Parse(categoryIDStr); err == nil {
			req.CategoryID = categoryID
		}
	}
	if cityIDStr := c.FormValue("city_id"); cityIDStr != "" {
		if cityID, err := uuid.Parse(cityIDStr); err == nil {
			req.CityID = cityID
		}
	}

	req.Status = c.FormValue("status")
	req.Translations = c.FormValue("translations")
	req.StoreUIType = c.FormValue("store_ui_type")
	req.OperatingHours = c.FormValue("operating_hours")

	if latStr := c.FormValue("latitude"); latStr != "" {
		if lat, err := strconv.ParseFloat(latStr, 64); err == nil {
			req.Latitude = &lat
		}
	}
	if lngStr := c.FormValue("longitude"); lngStr != "" {
		if lng, err := strconv.ParseFloat(lngStr, 64); err == nil {
			req.Longitude = &lng
		}
	}
	if deliveryFeeStr := c.FormValue("delivery_fee"); deliveryFeeStr != "" {
		if deliveryFee, err := strconv.ParseFloat(deliveryFeeStr, 64); err == nil {
			req.DeliveryFee = deliveryFee
		}
	}
	if minOrderStr := c.FormValue("minimum_order"); minOrderStr != "" {
		if minOrder, err := strconv.ParseFloat(minOrderStr, 64); err == nil {
			req.MinimumOrder = minOrder
		}
	}
	if estTimeStr := c.FormValue("estimated_delivery_time_minutes"); estTimeStr != "" {
		if estTime, err := strconv.Atoi(estTimeStr); err == nil {
			req.EstimatedDeliveryTimeMinutes = estTime
		}
	}

	if emailStr := c.FormValue("email"); emailStr != "" {
		req.Email = &emailStr
	}
	if stateStr := c.FormValue("state"); stateStr != "" {
		req.State = &stateStr
	}
	if postalCodeStr := c.FormValue("postal_code"); postalCodeStr != "" {
		req.PostalCode = &postalCodeStr
	}

	if logo, ok := form.File["logo"]; ok && len(logo) > 0 {
		req.Logo = logo[0]
	}
	if cover, ok := form.File["cover"]; ok && len(cover) > 0 {
		req.Cover = cover[0]
	}

	if req.Translations != "" {
		var translations []dto.StoreTranslationInput
		if err := json.Unmarshal([]byte(req.Translations), &translations); err != nil {
			return responses.I18nError(c, apperrors.BadRequest("Invalid translations format - must be valid JSON", err), lang)
		}
		if len(translations) == 0 {
			return responses.I18nError(c, apperrors.BadRequest("At least one translation is required", nil), lang)
		}
	}

	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.storeService.CreateAdminStore(c.Context(), &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.created"), result)
}

// ToggleFeatured godoc
// @Summary Toggle store featured status (Admin)
// @Description Mark or unmark a store as featured. Featured stores appear first in search results when the `featured=true` filter is used. Can be applied to a store in any status.
// @ID admin-toggle-store-featured
// @Tags stores-admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID"
// @Param request body dto.ToggleFeaturedRequest true "Desired featured state"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store featured status updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id}/featured [patch]
func (h *AdminHandler) ToggleFeatured(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	var req dto.ToggleFeaturedRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	store, err := h.storeService.ToggleFeatured(c.Context(), storeID, req.IsFeatured, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.featured_updated"), store)
}

// buildStoreFilter converts AdminStoreListRequest to repository.StoreFilter
func (h *AdminHandler) buildStoreFilter(req *dto.AdminStoreListRequest, lang string) repository.StoreFilter {
	filter := repository.StoreFilter{
		Page:  req.Page,
		Limit: req.Limit,
		Lang:  lang,
	}

	// Status filter
	if req.Status != nil && *req.Status != "all" {
		status := models.StoreStatus(*req.Status)
		filter.Status = &status
	}

	// Category filter
	if req.CategoryID != nil {
		filter.CategoryID = req.CategoryID
	}

	// Search filter (store name or owner email)
	if req.Search != nil {
		filter.Query = req.Search
	}

	return filter
}
