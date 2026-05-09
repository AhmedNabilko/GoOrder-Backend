package handlers

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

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
	storeService services.AdminStoreService
	imageService *services.ImageService
}

// NewAdminHandler creates a new AdminHandler
func NewAdminHandler(storeService services.AdminStoreService, imageService *services.ImageService) *AdminHandler {
	return &AdminHandler{
		storeService: storeService,
		imageService: imageService,
	}
}

// ListStores godoc
// @Summary List all stores (Admin)
// @Description Retrieves a paginated list of all stores with filtering by status, city (ID or name), category, featured, open status, date range, branding completeness, and search query. Returns stores in all statuses (pending, approved, rejected, suspended). Default sort: most recent first (created_at desc). Admin-only endpoint.
// @ID admin-list-stores
// @Tags stores-admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param status       query string  false "Filter by status: pending, approved, rejected, suspended, all" Enums(pending,approved,rejected,suspended,all) default(all)
// @Param city_id      query string  false "Filter by city UUID"                                           example(a1b2c3d4-5678-90ab-cdef-1234567890ab)
// @Param city         query string  false "Filter by city name (partial match)"                           example(Cairo)
// @Param category     query string  false "Filter by category UUID"                                       example(b3e1c2d4-1234-5678-abcd-ef0123456789)
// @Param zone_id      query string  false "Filter by zone UUID"                                           example(c1d2e3f4-5678-90ab-cdef-1234567890ab)
// @Param search       query string  false "Search in store name or description"                           example(pizza)
// @Param is_featured  query boolean false "Filter by featured status"
// @Param is_open      query boolean false "Filter by open/closed status"
// @Param has_images   query boolean false "true = has logo AND cover; false = missing either"
// @Param created_from query string  false "Filter stores created on or after date (YYYY-MM-DD)"           example(2026-01-01)
// @Param created_to   query string  false "Filter stores created before date exclusive (YYYY-MM-DD)"      example(2026-12-31)
// @Param page         query int     false "Page number (default: 1)"                                      default(1)
// @Param limit        query int     false "Items per page (default: 20, max: 100)"                        default(20)
// @Param sort         query string  false "Sort field: created_at, name"                                  Enums(created_at,name) default(created_at)
// @Param order        query string  false "Sort order: asc or desc"                                       Enums(asc,desc) default(desc)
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

// AdminGetStore godoc
// @Summary Get full store details by ID (Admin)
// @Description Fetches complete store details for any store regardless of status. Intended for admin review and edit workflows. Returns all fields including owner ID, rejection reason, and internal status.
// @ID admin-get-store
// @Tags stores-admin
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store details retrieved successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid store UUID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id} [get]
func (h *AdminHandler) AdminGetStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	store, err := h.storeService.AdminGetStoreByID(c.Context(), storeID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.fetched"), store)
}

// AdminUpdateStore godoc
// @Summary Update any store data (Admin)
// @Description Allows an admin to update all store fields via multipart/form-data. All fields are optional. Supports owner reassignment, logo/cover image upload, translations, contact info, delivery settings, location, category, and featured status.
// @ID admin-update-store
// @Tags stores-admin
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to update"
// @Param owner_id formData string false "New owner user UUID"
// @Param categories formData string false "JSON array of category UUIDs (replace all when provided)"
// @Param city_id formData string false "City UUID"
// @Param zone_id formData string false "Zone UUID"
// @Param translations formData string false "JSON array of translations [{lang,name,description}]"
// @Param phone formData string false "Store phone in E.164 format"
// @Param email formData string false "Store contact email"
// @Param address formData string false "Physical address (min 5, max 500 chars)"
// @Param state formData string false "State / governorate"
// @Param country formData string false "Country name"
// @Param postal_code formData string false "Postal code"
// @Param latitude formData number false "Latitude (-90 to 90)"
// @Param longitude formData number false "Longitude (-180 to 180)"
// @Param delivery_fee formData number false "Delivery fee (0–1000)"
// @Param has_delivery formData boolean false "Whether the store offers delivery"
// @Param minimum_order formData number false "Minimum order amount (0–10000)"
// @Param estimated_delivery_time_minutes formData integer false "Estimated delivery time in minutes (10–180)"
// @Param store_ui_type formData string false "UI type: normal or quick" Enums(normal,quick)
// @Param operating_hours formData string false "Operating hours JSON string"
// @Param is_featured formData boolean false "Featured status"
// @Param old_image_ids formData string false "JSON array or CSV of existing gallery image UUIDs to delete"
// @Param new_images formData file false "New gallery images to upload and append"
// @Param images formData file false "Deprecated alias for new_images"
// @Param logo formData file false "Store logo image (JPEG/PNG/WebP, max 5 MB)"
// @Param cover formData file false "Store cover image (JPEG/PNG/WebP, max 5 MB)"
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

	form, err := c.MultipartForm()
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid multipart form", err), lang)
	}

	oldImageIDs, parseErr := parseStoreImageIDs(c.FormValue("old_image_ids"))
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	newImageFiles := form.File["new_images"]
	if len(newImageFiles) == 0 {
		newImageFiles = form.File["images"]
	}

	req := dto.AdminUpdateStoreRequest{}

	if v := c.FormValue("owner_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			req.OwnerID = &id
		} else {
			return responses.I18nError(c, apperrors.BadRequest("Invalid owner_id UUID", nil), lang)
		}
	}
	if v := c.FormValue("categories"); v != "" {
		req.CategoriesProvided = true
		if err := json.Unmarshal([]byte(v), &req.Categories); err != nil {
			return responses.I18nError(c, apperrors.BadRequest("Invalid categories format. Expected JSON array of UUIDs", err), lang)
		}
	}
	if v := c.FormValue("city_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			req.CityID = &id
		} else {
			return responses.I18nError(c, apperrors.BadRequest("Invalid city_id UUID", nil), lang)
		}
	}
	if v := c.FormValue("zone_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			req.ZoneID = &id
		} else {
			return responses.I18nError(c, apperrors.BadRequest("Invalid zone_id UUID", nil), lang)
		}
	}
	if v := c.FormValue("translations"); v != "" {
		req.Translations = v
	}
	if v := c.FormValue("phone"); v != "" {
		req.Phone = &v
	}
	if v := c.FormValue("email"); v != "" {
		req.Email = &v
	}
	if v := c.FormValue("address"); v != "" {
		req.Address = &v
	}
	if v := c.FormValue("state"); v != "" {
		req.State = &v
	}
	if v := c.FormValue("country"); v != "" {
		req.Country = &v
	}
	if v := c.FormValue("postal_code"); v != "" {
		req.PostalCode = &v
	}
	if v := c.FormValue("latitude"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			req.Latitude = &f
		}
	}
	if v := c.FormValue("longitude"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			req.Longitude = &f
		}
	}
	if v := c.FormValue("has_delivery"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return responses.I18nError(c, apperrors.BadRequest("Invalid has_delivery format", err), lang)
		}
		req.HasDelivery = &b
	}
	if v := c.FormValue("delivery_fee"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			req.DeliveryFee = &f
		}
	}
	if v := c.FormValue("minimum_order"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			req.MinimumOrder = &f
		}
	}
	if v := c.FormValue("estimated_delivery_time_minutes"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			req.EstimatedDeliveryTimeMinutes = &n
		}
	}
	if v := c.FormValue("store_ui_type"); v != "" {
		req.StoreUIType = &v
	}
	if v := c.FormValue("operating_hours"); v != "" {
		req.OperatingHours = v
	}
	if v := c.FormValue("is_featured"); v != "" {
		b := v == "true" || v == "1"
		req.IsFeatured = &b
	}
	if files, ok := form.File["logo"]; ok && len(files) > 0 {
		req.Logo = files[0]
	}
	if files, ok := form.File["cover"]; ok && len(files) > 0 {
		req.Cover = files[0]
	}

	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	store, err := h.storeService.AdminUpdateStore(c.Context(), storeID, &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update store", err), lang)
	}

	for _, imageID := range oldImageIDs {
		if err := h.storeService.AdminDeleteStoreGalleryImage(c.Context(), storeID, imageID, lang); err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				return responses.I18nError(c, appErr, lang)
			}
			return responses.I18nError(c, apperrors.InternalServerError("Failed to delete gallery image", err), lang)
		}
	}

	addedImageIDs := make([]uuid.UUID, 0, len(newImageFiles))
	for _, file := range newImageFiles {
		added, addErr := h.storeService.AdminAddStoreGalleryImage(c.Context(), storeID, file, lang)
		if addErr != nil {
			for _, addedID := range addedImageIDs {
				_ = h.storeService.AdminDeleteStoreGalleryImage(c.Context(), storeID, addedID, lang)
			}
			if appErr, ok := addErr.(*apperrors.AppError); ok {
				return responses.I18nError(c, appErr, lang)
			}
			return responses.I18nError(c, apperrors.InternalServerError("Failed to upload gallery image", addErr), lang)
		}
		addedImageIDs = append(addedImageIDs, added.ID)
	}

	return responses.OK(c, i18n.T(lang, "store.updated"), store)
}

// UpdateStoreStatus godoc
// @Summary Update store status (Admin)
// @Description Changes the status of a store. Use "approved" to approve a pending store or restore a suspended one. Use "rejected" or "suspended" with a required reason (min 10 chars).
// @ID admin-update-store-status
// @Tags stores-admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID"
// @Param request body dto.AdminUpdateStatusRequest true "New status and optional reason"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store status updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid status transition or missing reason"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id}/status [patch]
func (h *AdminHandler) UpdateStoreStatus(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	var req dto.AdminUpdateStatusRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	var store *dto.StoreResponse

	switch req.Status {
	case "approved":
		approveReq := &dto.AdminApproveRequest{}
		if req.Reason != nil {
			approveReq.Notes = req.Reason
		}
		store, err = h.storeService.ApproveStore(c.Context(), storeID, approveReq, lang)
	case "rejected":
		if req.Reason == nil {
			return responses.I18nError(c, apperrors.BadRequest("reason is required for rejection", nil), lang)
		}
		store, err = h.storeService.RejectStore(c.Context(), storeID, &dto.AdminRejectRequest{Reason: *req.Reason}, lang)
	case "suspended":
		if req.Reason == nil {
			return responses.I18nError(c, apperrors.BadRequest("reason is required for suspension", nil), lang)
		}
		store, err = h.storeService.SuspendStore(c.Context(), storeID, &dto.AdminSuspendRequest{Reason: *req.Reason}, lang)
	}

	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update store status", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.status_updated"), store)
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
// @Param categories              formData string  false "JSON array of category UUIDs"                       default(["d2f1c2d4-1234-5678-abcd-ef0123456789","e3f1c2d4-1234-5678-abcd-ef0123456789"])
// @Param city_id                 formData string  true  "City UUID"                                          default(00000000-0000-0000-0000-000000000000)
// @Param zone_id                 formData string  false "Zone UUID"                                          default(00000000-0000-0000-0000-000000000000)
// @Param translations            formData string  true  "JSON array of translations [{lang,name,description}]" default([{"lang":"en","name":"My Store","description":"Fresh food"},{"lang":"ar","name":"متجري","description":"طعام طازج"}])
// @Param phone                   formData string  true  "Store phone in E.164 format"                        default(+201001234567)
// @Param address                 formData string  true  "Physical address"                                   default(5 Nile Corniche, Garden City)
// @Param country                 formData string  true  "Country name"                                       default(Egypt)
// @Param has_delivery            formData boolean false "Whether the store offers delivery"
// @Param delivery_fee            formData number  false "Delivery fee (0–1000)"                              default(15)
// @Param minimum_order           formData number  false "Minimum order amount (0–10000)"                     default(50)
// @Param estimated_delivery_time_minutes formData integer false "Estimated delivery time in minutes (10–180)" default(30)
// @Param status                  formData string  false "Initial status: pending or approved"                Enums(pending,approved) default(pending)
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
		Phone:   c.FormValue("phone"),
		Address: c.FormValue("address"),
		Country: c.FormValue("country"),
	}

	if ownerIDStr := c.FormValue("owner_id"); ownerIDStr != "" {
		if ownerID, err := uuid.Parse(ownerIDStr); err == nil {
			req.OwnerID = ownerID
		}
	}
	if v := c.FormValue("categories"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.Categories); err != nil {
			return responses.I18nError(c, apperrors.BadRequest("Invalid categories format. Expected JSON array of UUIDs", err), lang)
		}
	}
	if cityIDStr := c.FormValue("city_id"); cityIDStr != "" {
		if cityID, err := uuid.Parse(cityIDStr); err == nil {
			req.CityID = cityID
		}
	}
	if zoneIDStr := c.FormValue("zone_id"); zoneIDStr != "" {
		if zoneID, err := uuid.Parse(zoneIDStr); err == nil {
			req.ZoneID = &zoneID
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
			df := deliveryFee
			req.DeliveryFee = &df
		}
	}
	if minOrderStr := c.FormValue("minimum_order"); minOrderStr != "" {
		if minOrder, err := strconv.ParseFloat(minOrderStr, 64); err == nil {
			mo := minOrder
			req.MinimumOrder = &mo
		}
	}
	if estTimeStr := c.FormValue("estimated_delivery_time_minutes"); estTimeStr != "" {
		if estTime, err := strconv.Atoi(estTimeStr); err == nil {
			et := estTime
			req.EstimatedDeliveryTimeMinutes = &et
		}
	}
	if v := c.FormValue("has_delivery"); v != "" {
		b := v == "true" || v == "1"
		req.HasDelivery = b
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

// GetStoreStatusReason godoc
// @Summary Get store suspension or rejection reason (Admin)
// @Description Returns the reason why a store was suspended or rejected. Returns 400 if the store is not in a suspended or rejected state.
// @ID admin-get-store-status-reason
// @Tags stores-admin
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID"
// @Success 200 {object} responses.Response{data=dto.StoreStatusReasonResponse} "Status reason retrieved successfully"
// @Failure 400 {object} responses.ErrorResponse "Store is not suspended or rejected"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/stores/{id}/status-reason [get]
func (h *AdminHandler) GetStoreStatusReason(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	result, err := h.storeService.GetStoreStatusReason(c.Context(), storeID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store status reason", err), lang)
	}

	return responses.OK(c, "Store status reason retrieved successfully", result)
}

// buildStoreFilter converts AdminStoreListRequest to repository.StoreFilter
func (h *AdminHandler) buildStoreFilter(req *dto.AdminStoreListRequest, lang string) repository.StoreFilter {
	filter := repository.StoreFilter{
		Page:  req.Page,
		Limit: req.Limit,
		Lang:  lang,
		Sort:  req.Sort,
		Order: req.Order,
	}

	if req.Status != nil && *req.Status != "all" {
		status := models.StoreStatus(*req.Status)
		filter.Status = &status
	}

	if req.CategoryID != nil {
		filter.CategoryID = req.CategoryID
	}

	// Zone filter
	if req.ZoneID != nil {
		filter.ZoneID = req.ZoneID
	}

	if req.CityID != nil {
		filter.CityID = req.CityID
	}

	if req.CityName != nil {
		filter.CityName = req.CityName
	}

	if req.Search != nil {
		filter.Query = req.Search
	}

	if req.IsFeatured != nil {
		filter.IsFeatured = req.IsFeatured
	}

	if req.IsOpen != nil {
		filter.IsOpen = req.IsOpen
	}

	if req.HasImages != nil {
		filter.HasImages = req.HasImages
	}

	// Parse date range filters (YYYY-MM-DD)
	if req.CreatedFrom != nil {
		if t, err := time.Parse("2006-01-02", *req.CreatedFrom); err == nil {
			filter.CreatedFrom = &t
		}
	}
	if req.CreatedTo != nil {
		if t, err := time.Parse("2006-01-02", *req.CreatedTo); err == nil {
			// Add one day so created_to is inclusive of the given date
			next := t.AddDate(0, 0, 1)
			filter.CreatedTo = &next
		}
	}

	return filter
}

func parseStoreImageIDs(raw string) ([]uuid.UUID, *apperrors.AppError) {
	if raw == "" {
		return []uuid.UUID{}, nil
	}

	ids := []uuid.UUID{}
	if err := json.Unmarshal([]byte(raw), &ids); err == nil {
		return ids, nil
	}

	parts := []string{}
	for _, part := range strings.Split(raw, ",") {
		v := strings.TrimSpace(part)
		if v != "" {
			parts = append(parts, v)
		}
	}

	if len(parts) == 0 {
		return []uuid.UUID{}, nil
	}

	ids = make([]uuid.UUID, 0, len(parts))
	for _, part := range parts {
		id, err := uuid.Parse(part)
		if err != nil {
			return nil, apperrors.BadRequest("old_image_ids must be a JSON array of UUIDs or a comma-separated list of UUIDs", err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}
