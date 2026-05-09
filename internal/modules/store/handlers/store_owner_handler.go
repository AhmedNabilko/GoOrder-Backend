package handlers

import (
	"context"
	"encoding/json"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/models"
	"github.com/robaa12/goorder-backend/internal/modules/store/services"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// StoreOwnerHandler handles store owner endpoints
type StoreOwnerHandler struct {
	storeService services.OwnerStoreService
	imageService *services.ImageService
}

// NewStoreOwnerHandler creates a new StoreOwnerHandler
func NewStoreOwnerHandler(
	storeService services.OwnerStoreService,
	imageService *services.ImageService,
) *StoreOwnerHandler {
	return &StoreOwnerHandler{
		storeService: storeService,
		imageService: imageService,
	}
}

// CreateStore godoc
// @Summary Register a new store
// @Description Allows a store owner to register their business. Store status is automatically set to 'pending' and requires admin approval before becoming visible to customers. The authenticated user becomes the store owner. A store owner can only register one store.
// @ID create-store
// @Tags stores-owner
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param categories formData string false "JSON array of category UUIDs" default(["d2f1c2d4-1234-5678-abcd-ef0123456789","e3f1c2d4-1234-5678-abcd-ef0123456789"])
// @Param translations formData string true "JSON array of translations [{lang, name, description}]" default([{"lang":"en","name":"Cairo Grill","description":"Authentic Egyptian grilled meats and sides delivered fast."},{"lang":"ar","name":"كايرو جريل","description":"لحوم مشوية مصرية أصيلة تُسلَّم بسرعة."}])
// @Param phone formData string true "Phone number (E.164 format)" default(+201001234567)
// @Param email formData string false "Email address" default(store@example.com)
// @Param address formData string true "Physical address" default(12 Tahrir Square, Downtown)
// @Param city_id formData string true "City UUID" default(a1b2c3d4-5678-90ab-cdef-1234567890ab)
// @Param zone_id formData string false "Zone UUID" default(00000000-0000-0000-0000-000000000000)
// @Param state formData string false "State/Province" default(Cairo Governorate)
// @Param country formData string true "Country name" default(Egypt)
// @Param postal_code formData string false "Postal/ZIP code" default(11511)
// @Param latitude formData number false "Latitude (-90 to 90)" default(30.0444)
// @Param longitude formData number false "Longitude (-180 to 180)" default(31.2357)
// @Param store_ui_type formData string false "Store UI type" Enums(normal, quick) default(normal)
// @Param delivery_fee formData number true "Delivery fee (0-1000)" default(15.00)
// @Param minimum_order formData number true "Minimum order amount (0-10000)" default(50.00)
// @Param estimated_delivery_time_minutes formData integer true "Estimated delivery time in minutes (10-180)" default(30)
// @Param operating_hours formData string false "JSON object of operating hours" default({"monday":{"open":"09:00","close":"22:00","closed":false},"friday":{"open":"14:00","close":"23:00","closed":false}})
// @Param zone_id formData string false "Zone UUID" default(00000000-0000-0000-0000-000000000000)
// @Param logo formData file false "Store logo image (JPG, PNG, WEBP, max 5MB)"
// @Param cover formData file false "Store cover image (JPG, PNG, WEBP, max 5MB)"
// @Success 201 {object} responses.Response{data=dto.StoreResponse} "Store registered successfully - awaiting admin approval"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data or validation errors"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - store owner role required"
// @Failure 409 {object} responses.ErrorResponse "Conflict - owner already has a registered store"
// @Failure 422 {object} responses.ErrorResponse "Validation error - check field requirements"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores [post]
func (h *StoreOwnerHandler) CreateStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Get owner ID from context (set by auth middleware)
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Parse multipart form
	form, err := c.MultipartForm()
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid form data", err), lang)
	}

	// Parse and validate request from form data
	req, err := h.parseCreateStoreRequest(c, form)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		// Return the actual error for better debugging
		if err == validators.ErrValidationHandled {
			return err
		}
		return responses.I18nError(c, apperrors.BadRequest("Invalid request data", err), lang)
	}

	// Handle optional logo upload
	if logoFiles := form.File["logo"]; len(logoFiles) > 0 && logoFiles[0].Size > 0 {
		logoURL, err := h.imageService.UploadStoreImage(c.Context(), logoFiles[0])
		if err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				return responses.I18nError(c, appErr, lang)
			}
			return responses.I18nError(c, apperrors.InternalServerError("Failed to upload logo", err), lang)
		}
		req.LogoURL = &logoURL
	}

	// Handle optional cover upload
	if coverFiles := form.File["cover"]; len(coverFiles) > 0 && coverFiles[0].Size > 0 {
		coverURL, err := h.imageService.UploadStoreImage(c.Context(), coverFiles[0])
		if err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				return responses.I18nError(c, appErr, lang)
			}
			return responses.I18nError(c, apperrors.InternalServerError("Failed to upload cover", err), lang)
		}
		req.CoverURL = &coverURL
	}

	// Call service
	store, err := h.storeService.CreateStore(c.Context(), req, ownerID, lang)
	if err != nil {
		// Clean up uploaded images if store creation fails
		if req.LogoURL != nil {
			_ = h.imageService.DeleteStoreImage(c.Context(), *req.LogoURL)
		}
		if req.CoverURL != nil {
			_ = h.imageService.DeleteStoreImage(c.Context(), *req.CoverURL)
		}

		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create store", err), lang)
	}

	return responses.Created(c, i18n.T(lang, "store.created"), store)
}

// UpdateStore godoc
// @Summary Update store representational
// @Description Allows a store owner to update their store's presentational, delivery, and location information. All fields are optional. Cannot update rejected stores. Featured status is managed by admins only (PUT /api/v1/admin/stores/{id}).
// @ID update-store
// @Tags stores-owner
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param translations formData string false "JSON array of translations [{lang, name, description}]"
// @Param categories formData string false "JSON array of category UUIDs (replace all when provided)"
// @Param phone formData string false "Phone number (E.164 format)"
// @Param city_id formData string false "City UUID (resetting zone when changed)"
// @Param zone_id formData string false "Zone UUID (must belong to the store's city)"
// @Param email formData string false "Email address"
// @Param has_delivery formData boolean false "Whether the store offers delivery"
// @Param delivery_fee formData number false "Delivery fee (0-1000)"
// @Param minimum_order formData number false "Minimum order amount (0-10000)"
// @Param estimated_delivery_time_minutes formData integer false "Estimated delivery time in minutes (10-180)"
// @Param store_ui_type formData string false "Store UI type" Enums(normal, quick)
// @Param operating_hours formData string false "JSON object of operating hours"
// @Param old_image_ids formData string false "JSON array or CSV of existing gallery image UUIDs to delete"
// @Param new_images formData file false "New gallery images to upload and append"
// @Param images formData file false "Deprecated alias for new_images"
// @Param logo formData file false "Store logo image (JPEG, PNG, WebP, max 5MB)"
// @Param cover formData file false "Store cover image (JPEG, PNG, WebP, max 5MB)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data or validation errors"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not store owner or attempting to update rejected store"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error - check field requirements"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/my-store [put]
func (h *StoreOwnerHandler) UpdateStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	form, err := c.MultipartForm()
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid form data", err), lang)
	}

	oldImageIDs, parseErr := parseImageIDs(c.FormValue("old_image_ids"))
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	newImageFiles := form.File["new_images"]
	if len(newImageFiles) == 0 {
		newImageFiles = form.File["images"]
	}

	req, err := h.parseUpdateStoreRequest(c, form)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.BadRequest("Invalid request data", err), lang)
	}

	// Fetch current branding to delete replaced images later
	currentStore, err := h.storeService.GetMyStore(c.Context(), ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}
	storeID := currentStore.ID

	// Upload logo if provided
	if logoFiles := form.File["logo"]; len(logoFiles) > 0 && logoFiles[0].Size > 0 {
		logoURL, uploadErr := h.imageService.UploadStoreImage(c.Context(), logoFiles[0])
		if uploadErr != nil {
			if appErr, ok := uploadErr.(*apperrors.AppError); ok {
				return responses.I18nError(c, appErr, lang)
			}
			return responses.I18nError(c, apperrors.InternalServerError("Failed to upload logo", uploadErr), lang)
		}
		req.LogoURL = &logoURL
	}

	// Upload cover if provided
	if coverFiles := form.File["cover"]; len(coverFiles) > 0 && coverFiles[0].Size > 0 {
		coverURL, uploadErr := h.imageService.UploadStoreImage(c.Context(), coverFiles[0])
		if uploadErr != nil {
			if appErr, ok := uploadErr.(*apperrors.AppError); ok {
				// Clean up logo if cover fails
				if req.LogoURL != nil {
					go func() { _ = h.imageService.DeleteStoreImage(c.Context(), *req.LogoURL) }()
				}
				return responses.I18nError(c, appErr, lang)
			}
			return responses.I18nError(c, apperrors.InternalServerError("Failed to upload cover", uploadErr), lang)
		}
		req.CoverURL = &coverURL
	}

	store, err := h.storeService.UpdateStore(c.Context(), storeID, req, ownerID, lang)
	if err != nil {
		// Clean up newly uploaded images on failure
		if req.LogoURL != nil {
			go func() { _ = h.imageService.DeleteStoreImage(c.Context(), *req.LogoURL) }()
		}
		if req.CoverURL != nil {
			go func() { _ = h.imageService.DeleteStoreImage(c.Context(), *req.CoverURL) }()
		}
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update store", err), lang)
	}

	// Delete replaced images in background
	if req.LogoURL != nil && currentStore.Branding.LogoURL != nil {
		old := *currentStore.Branding.LogoURL
		go func() { _ = h.imageService.DeleteStoreImage(context.Background(), old) }()
	}
	if req.CoverURL != nil && currentStore.Branding.CoverURL != nil {
		old := *currentStore.Branding.CoverURL
		go func() { _ = h.imageService.DeleteStoreImage(context.Background(), old) }()
	}

	for _, imageID := range oldImageIDs {
		if err := h.storeService.DeleteStoreGalleryImage(c.Context(), storeID, imageID, ownerID, lang); err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				return responses.I18nError(c, appErr, lang)
			}
			return responses.I18nError(c, apperrors.InternalServerError("Failed to delete gallery image", err), lang)
		}
	}

	addedImageIDs := make([]uuid.UUID, 0, len(newImageFiles))
	for _, file := range newImageFiles {
		added, addErr := h.storeService.AddStoreGalleryImage(c.Context(), storeID, file, ownerID, lang)
		if addErr != nil {
			for _, addedID := range addedImageIDs {
				_ = h.storeService.DeleteStoreGalleryImage(context.Background(), storeID, addedID, ownerID, lang)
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

// GetMyStore godoc
// @Summary Get my store details
// @Description Fetches the authenticated store owner's complete store information including status, settings, branding, and statistics. Always includes a translations array with all stored language variants (en/ar) so clients can pre-populate edit forms. The top-level name and description fields are a convenience copy in the requested Accept-Language.
// @ID get-my-store
// @Tags stores-owner
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store details retrieved successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - store owner role required"
// @Failure 404 {object} responses.ErrorResponse "Store not found - owner has not registered a store yet"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/my-store [get]
func (h *StoreOwnerHandler) GetMyStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Get owner ID from context
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Call service
	store, err := h.storeService.GetMyStore(c.Context(), ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.fetched"), store)
}

// GetStatusReason godoc
// @Summary Get store suspension or rejection reason
// @Description Returns the reason why the authenticated owner's store was suspended or rejected. Returns 400 if the store is not in a suspended or rejected state.
// @ID get-store-status-reason
// @Tags stores-owner
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Success 200 {object} responses.Response{data=dto.StoreStatusReasonResponse} "Status reason retrieved successfully"
// @Failure 400 {object} responses.ErrorResponse "Store is not suspended or rejected"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/my-store/status-reason [get]
func (h *StoreOwnerHandler) GetStatusReason(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	result, err := h.storeService.GetMyStoreStatusReason(c.Context(), ownerID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store status reason", err), lang)
	}

	return responses.OK(c, "Store status reason retrieved successfully", result)
}

// ToggleOpen godoc
// @Summary Toggle store open/closed status
// @Description Opens or closes a store. Accessible by store owners (own store only) and admins (any store). Only approved stores can be toggled.
// @ID toggle-store-status
// @Tags stores-owner
// @Tags stores-admin
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID"
// @Param is_open query boolean true "Open status: true=open, false=closed" Enums(true, false) default(true)
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store status updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid is_open parameter or store not approved"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - must be store owner or admin"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/{id}/toggle-open [patch]
func (h *StoreOwnerHandler) ToggleOpen(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	callerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	isOpenStr := c.Query("is_open")
	var isOpen bool
	if isOpenStr == "true" {
		isOpen = true
	} else if isOpenStr == "false" {
		isOpen = false
	} else {
		return responses.I18nError(c, apperrors.BadRequest("is_open query parameter required (true or false)", nil), lang)
	}

	var store *dto.StoreResponse
	if contextutil.GetUserRole(c) == "admin" {
		store, err = h.storeService.AdminToggleOpen(c.Context(), storeID, isOpen, lang)
	} else {
		store, err = h.storeService.ToggleOpen(c.Context(), storeID, callerID, isOpen, lang)
	}
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to toggle store status", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.toggled"), store)
}

// UploadImage godoc
// @Summary Upload store logo or cover image
// @Description Uploads and replaces store logo or cover image using Bunny storage. Old image is automatically deleted. Supported formats: JPEG, PNG, WebP. Maximum file size: 5MB. The authenticated user must be the store owner.
// @ID upload-store-image
// @Tags stores-owner
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID"
// @Param image_type formData string true "Image type" Enums(logo, cover) default(logo)
// @Param image formData file true "Image file (JPEG, PNG, WebP, max 5MB)"
// @Success 200 {object} responses.Response{data=object{url=string}} "Image uploaded successfully - returns file URL"
// @Failure 400 {object} responses.ErrorResponse "Invalid image format, size exceeds 5MB, or invalid image_type"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not the store owner"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/{id}/upload-image [post]
func (h *StoreOwnerHandler) UploadImage(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Get owner ID from context
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Parse image type
	imageType := c.FormValue("image_type")
	if imageType != "logo" && imageType != "cover" {
		return responses.I18nError(c, apperrors.BadRequest("image_type must be 'logo' or 'cover'", nil), lang)
	}

	// Get uploaded file
	fileHeader, err := c.FormFile("image")
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Image file required", err), lang)
	}

	// Verify store ownership first
	store, err := h.storeService.GetMyStore(c.Context(), ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	if store.ID != storeID {
		return responses.I18nError(c, apperrors.Forbidden("You do not own this store", nil), lang)
	}

	// Upload image
	imageURL, err := h.imageService.UploadStoreImage(c.Context(), fileHeader)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to upload image", err), lang)
	}

	// Delete old image if exists
	var oldImageURL string
	if imageType == "logo" && store.Branding.LogoURL != nil {
		oldImageURL = *store.Branding.LogoURL
	} else if imageType == "cover" && store.Branding.CoverURL != nil {
		oldImageURL = *store.Branding.CoverURL
	}

	if oldImageURL != "" {
		// Delete in background (don't fail if deletion fails)
		go func() {
			ctx := context.Background()
			_ = h.imageService.DeleteStoreImage(ctx, oldImageURL)
		}()
	}

	return responses.OK(c, i18n.T(lang, "store.image_uploaded"), map[string]string{
		"url": imageURL,
	})
}

// UploadGalleryImage godoc
// @Summary Upload a store gallery image
// @Description Uploads a single gallery image for the authenticated store owner. Maximum 20 gallery images per store. Supported formats: JPEG, PNG, WebP. Maximum file size: 5MB.
// @ID upload-store-gallery-image
// @Tags stores-owner
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param gallery_image formData file true "Gallery image file (JPEG, PNG, WebP, max 5MB)"
// @Success 201 {object} responses.Response{data=dto.GalleryImageResponse} "Gallery image uploaded successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid image format, too many gallery images, or file too large"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not the store owner"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/gallery-images [post]
func (h *StoreOwnerHandler) UploadGalleryImage(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Get the owner's store
	store, err := h.storeService.GetMyStore(c.Context(), ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	fileHeader, err := c.FormFile("gallery_image")
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Gallery image file required", err), lang)
	}

	result, err := h.storeService.AddStoreGalleryImage(c.Context(), store.ID, fileHeader, ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to upload gallery image", err), lang)
	}

	return responses.Created(c, "Gallery image uploaded successfully", result)
}

// DeleteGalleryImage godoc
// @Summary Delete a store gallery image
// @Description Deletes a gallery image from the authenticated owner's store. The image URL is also deleted from storage in the background.
// @ID delete-store-gallery-image
// @Tags stores-owner
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param image_id path string true "Gallery image UUID"
// @Success 200 {object} responses.Response "Gallery image deleted successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not the store owner"
// @Failure 404 {object} responses.ErrorResponse "Store or gallery image not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/gallery-images/{image_id} [delete]
func (h *StoreOwnerHandler) DeleteGalleryImage(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Get the owner's store
	store, err := h.storeService.GetMyStore(c.Context(), ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	imageID, err := uuid.Parse(c.Params("image_id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Gallery image not found", err), lang)
	}

	if err := h.storeService.DeleteStoreGalleryImage(c.Context(), store.ID, imageID, ownerID, lang); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to delete gallery image", err), lang)
	}

	return responses.OK(c, "Gallery image deleted successfully", nil)
}

// UpdateGalleryImageSortOrder godoc
// @Summary Update gallery image sort order
// @Description Updates the sort order of a gallery image. If the new sort order conflicts with another image, their sort orders will be swapped.
// @ID update-gallery-image-sort-order
// @Tags stores-owner
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param image_id path string true "Gallery image UUID"
// @Param request body dto.UpdateGalleryImageSortOrderRequest true "Sort order update request"
// @Success 200 {object} responses.Response "Gallery image sort order updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not the store owner"
// @Failure 404 {object} responses.ErrorResponse "Store or gallery image not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/gallery-images/{image_id}/sort-order [patch]
func (h *StoreOwnerHandler) UpdateGalleryImageSortOrder(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Get the owner's store
	store, err := h.storeService.GetMyStore(c.Context(), ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	imageID, err := uuid.Parse(c.Params("image_id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Gallery image not found", err), lang)
	}

	var req dto.UpdateGalleryImageSortOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid request body", err), lang)
	}

	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	if err := h.storeService.UpdateGalleryImageSortOrder(c.Context(), store.ID, imageID, req.SortOrder, ownerID, lang); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update gallery image sort order", err), lang)
	}

	return responses.OK(c, "Gallery image sort order updated successfully", nil)
}

// CreateSocialLink godoc
// @Summary Create a social link for the store
// @Description Creates a new social media link for the authenticated owner's store
// @ID create-store-social-link
// @Tags stores-owner
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body dto.CreateSocialLinkRequest true "Social link creation request"
// @Success 201 {object} responses.Response{data=dto.SocialLinkResponse} "Social link created successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not the store owner"
// @Failure 404 {object} responses.ErrorResponse "Store not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/social-links [post]
func (h *StoreOwnerHandler) CreateSocialLink(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Get the owner's store
	store, err := h.storeService.GetMyStore(c.Context(), ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	var req dto.CreateSocialLinkRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid request body", err), lang)
	}

	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	linkType := models.SocialLinkType(req.Type)
	result, err := h.storeService.CreateSocialLink(c.Context(), store.ID, linkType, req.Value, req.CustomName, ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create social link", err), lang)
	}

	return responses.Created(c, "Social link created successfully", result)
}

// UpdateSocialLink godoc
// @Summary Update a social link
// @Description Updates an existing social link for the authenticated owner's store
// @ID update-store-social-link
// @Tags stores-owner
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param link_id path string true "Social link UUID"
// @Param request body dto.UpdateSocialLinkRequest true "Social link update request"
// @Success 200 {object} responses.Response "Social link updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not the store owner"
// @Failure 404 {object} responses.ErrorResponse "Store or social link not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/social-links/{link_id} [put]
func (h *StoreOwnerHandler) UpdateSocialLink(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Get the owner's store
	store, err := h.storeService.GetMyStore(c.Context(), ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	linkID, err := uuid.Parse(c.Params("link_id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Social link not found", err), lang)
	}

	var req dto.UpdateSocialLinkRequest
	if err := c.BodyParser(&req); err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid request body", err), lang)
	}

	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return err
	}

	linkType := models.SocialLinkType(req.Type)
	if err := h.storeService.UpdateSocialLink(c.Context(), store.ID, linkID, linkType, req.Value, req.CustomName, ownerID, lang); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update social link", err), lang)
	}

	return responses.OK(c, "Social link updated successfully", nil)
}

// DeleteSocialLink godoc
// @Summary Delete a social link
// @Description Deletes a social link from the authenticated owner's store
// @ID delete-store-social-link
// @Tags stores-owner
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param link_id path string true "Social link UUID"
// @Success 200 {object} responses.Response "Social link deleted successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request data"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not the store owner"
// @Failure 404 {object} responses.ErrorResponse "Store or social link not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/social-links/{link_id} [delete]
func (h *StoreOwnerHandler) DeleteSocialLink(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Get the owner's store
	store, err := h.storeService.GetMyStore(c.Context(), ownerID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch store", err), lang)
	}

	linkID, err := uuid.Parse(c.Params("link_id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Social link not found", err), lang)
	}

	if err := h.storeService.DeleteSocialLink(c.Context(), store.ID, linkID, ownerID, lang); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to delete social link", err), lang)
	}

	return responses.OK(c, "Social link deleted successfully", nil)
}

// DeleteStore godoc
// @Summary Delete store
// @Description Soft-deletes the store owner's store. The store is marked as deleted but data is retained in the database. The authenticated user must be the store owner. This operation cannot be undone by the store owner.
// @ID delete-store
// @Tags stores-owner
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Store UUID to delete"
// @Success 200 {object} responses.EmptyResponse "Store deleted successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not the store owner"
// @Failure 404 {object} responses.ErrorResponse "Store not found or already deleted"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/{id} [delete]
func (h *StoreOwnerHandler) DeleteStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Get owner ID from context
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Parse store ID
	storeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NotFound("Store not found", err), lang)
	}

	// Call service
	if err := h.storeService.DeleteStore(c.Context(), storeID, ownerID); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to delete store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.deleted"), nil)
}

// parseCreateStoreRequest parses CreateStoreRequest from multipart form data
func (h *StoreOwnerHandler) parseCreateStoreRequest(c *fiber.Ctx, form *multipart.Form) (*dto.CreateStoreRequest, error) {
	var req dto.CreateStoreRequest
	var err error

	if v := c.FormValue("categories"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.Categories); err != nil {
			return nil, apperrors.BadRequest("Invalid categories format. Expected JSON array of UUIDs", err)
		}
	}

	// Parse translations (JSON array)
	translationsStr := c.FormValue("translations")
	if translationsStr == "" {
		return nil, apperrors.BadRequest("translations is required", nil)
	}
	if err := json.Unmarshal([]byte(translationsStr), &req.Translations); err != nil {
		return nil, apperrors.BadRequest("Invalid translations format. Expected JSON array", err)
	}

	// Parse required string fields
	req.Phone = c.FormValue("phone")
	if req.Phone == "" {
		return nil, apperrors.BadRequest("phone is required", nil)
	}

	if email := c.FormValue("email"); email != "" {
		req.Email = &email
	}

	req.Address = c.FormValue("address")
	if req.Address == "" {
		return nil, apperrors.BadRequest("address is required", nil)
	}

	// Parse city_id
	cityIDStr := c.FormValue("city_id")
	if cityIDStr == "" {
		return nil, apperrors.BadRequest("city_id is required", nil)
	}
	req.CityID, err = uuid.Parse(cityIDStr)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid city_id format", err)
	}

	// Optional zone_id
	zoneIDStr := c.FormValue("zone_id")
	if zoneIDStr != "" {
		zid, err := uuid.Parse(zoneIDStr)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid zone_id", err)
		}
		req.ZoneID = &zid
	}

	if state := c.FormValue("state"); state != "" {
		req.State = &state
	}

	req.Country = c.FormValue("country")
	if req.Country == "" {
		return nil, apperrors.BadRequest("country is required", nil)
	}

	if postalCode := c.FormValue("postal_code"); postalCode != "" {
		req.PostalCode = &postalCode
	}

	// Parse float fields (lat/lng optional)
	if latStr := c.FormValue("latitude"); latStr != "" {
		lat, parseErr := strconv.ParseFloat(latStr, 64)
		if parseErr != nil {
			return nil, apperrors.BadRequest("Invalid latitude format", parseErr)
		}
		req.Latitude = &lat
	}

	if lngStr := c.FormValue("longitude"); lngStr != "" {
		lng, parseErr := strconv.ParseFloat(lngStr, 64)
		if parseErr != nil {
			return nil, apperrors.BadRequest("Invalid longitude format", parseErr)
		}
		req.Longitude = &lng
	}

	// Parse store UI type (optional)
	if uiType := c.FormValue("store_ui_type"); uiType != "" {
		req.StoreUIType = uiType
	}

	if feeStr := c.FormValue("delivery_fee"); feeStr != "" {
		req.DeliveryFee, err = strconv.ParseFloat(feeStr, 64)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid delivery_fee format", err)
		}
	} else {
		return nil, apperrors.BadRequest("delivery_fee is required", nil)
	}

	if minOrderStr := c.FormValue("minimum_order"); minOrderStr != "" {
		req.MinimumOrder, err = strconv.ParseFloat(minOrderStr, 64)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid minimum_order format", err)
		}
	} else {
		return nil, apperrors.BadRequest("minimum_order is required", nil)
	}

	// Parse integer fields
	if deliveryTimeStr := c.FormValue("estimated_delivery_time_minutes"); deliveryTimeStr != "" {
		req.EstimatedDeliveryTimeMinutes, err = strconv.Atoi(deliveryTimeStr)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid estimated_delivery_time_minutes format", err)
		}
	} else {
		return nil, apperrors.BadRequest("estimated_delivery_time_minutes is required", nil)
	}

	// Parse optional operating hours (JSON object)
	if operatingHoursStr := c.FormValue("operating_hours"); operatingHoursStr != "" {
		if err := json.Unmarshal([]byte(operatingHoursStr), &req.OperatingHours); err != nil {
			return nil, apperrors.BadRequest("Invalid operating_hours format. Expected JSON object", err)
		}
	}

	// Validate the request using validator with i18n
	lang := contextutil.GetLang(c)
	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return nil, err
	}

	return &req, nil
}

// parseUpdateStoreRequest parses UpdateStoreRequest from multipart form data
func (h *StoreOwnerHandler) parseUpdateStoreRequest(c *fiber.Ctx, form *multipart.Form) (*dto.UpdateStoreRequest, error) {
	var req dto.UpdateStoreRequest

	if v := c.FormValue("translations"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.Translations); err != nil {
			return nil, apperrors.BadRequest("Invalid translations format. Expected JSON array", err)
		}
	}
	if v := c.FormValue("categories"); v != "" {
		req.CategoriesProvided = true
		if err := json.Unmarshal([]byte(v), &req.Categories); err != nil {
			return nil, apperrors.BadRequest("Invalid categories format. Expected JSON array of UUIDs", err)
		}
	}
	if v := c.FormValue("phone"); v != "" {
		req.Phone = &v
	}
	if v := c.FormValue("email"); v != "" {
		req.Email = &v
	}
	if v := c.FormValue("city_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			req.CityID = &id
		} else {
			return nil, apperrors.BadRequest("Invalid city_id", err)
		}
	}
	if v := c.FormValue("zone_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			req.ZoneID = &id
		} else {
			return nil, apperrors.BadRequest("Invalid zone_id", err)
		}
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
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid latitude format", err)
		}
		req.Latitude = &f
	}
	if v := c.FormValue("longitude"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid longitude format", err)
		}
		req.Longitude = &f
	}
	if v := c.FormValue("has_delivery"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid has_delivery format", err)
		}
		req.HasDelivery = &b
	}
	if v := c.FormValue("delivery_fee"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid delivery_fee format", err)
		}
		req.DeliveryFee = &f
	}
	if v := c.FormValue("minimum_order"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid minimum_order format", err)
		}
		req.MinimumOrder = &f
	}
	if v := c.FormValue("estimated_delivery_time_minutes"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid estimated_delivery_time_minutes format", err)
		}
		req.EstimatedDeliveryTimeMinutes = &n
	}
	if v := c.FormValue("store_ui_type"); v != "" {
		req.StoreUIType = &v
	}
	if v := c.FormValue("operating_hours"); v != "" {
		if err := json.Unmarshal([]byte(v), &req.OperatingHours); err != nil {
			return nil, apperrors.BadRequest("Invalid operating_hours format. Expected JSON object", err)
		}
	}

	lang := contextutil.GetLang(c)
	if err := validators.ValidateStructI18n(c, &req, lang); err != nil {
		return nil, err
	}

	return &req, nil
}

func parseImageIDs(raw string) ([]uuid.UUID, *apperrors.AppError) {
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

// Helper function to upload and validate store image
