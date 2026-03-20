package handlers

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/services"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
	s3pkg "github.com/robaa12/goorder-backend/internal/pkg/s3"
)

const maxStoreImageSize = 5 * 1024 * 1024 // 5 MB

// StoreOwnerHandler handles store owner endpoints
type StoreOwnerHandler struct {
	storeService services.StoreService
	imageService *services.ImageService
	s3Service    *s3pkg.S3Service
}

// NewStoreOwnerHandler creates a new StoreOwnerHandler
func NewStoreOwnerHandler(
	storeService services.StoreService,
	imageService *services.ImageService,
	s3Service *s3pkg.S3Service,
) *StoreOwnerHandler {
	return &StoreOwnerHandler{
		storeService: storeService,
		imageService: imageService,
		s3Service:    s3Service,
	}
}

// CreateStore godoc
// @Summary Register a new store
// @Description Allows a store owner to register their business. Store status is set to 'pending' and requires admin approval.
// @Tags stores (owner)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.CreateStoreRequest true "Store registration details"
// @Success 201 {object} responses.Response{data=dto.StoreResponse} "Store registered successfully"
// @Failure 400 {object} responses.Response "Invalid request data"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - store owner role required"
// @Failure 409 {object} responses.Response "Owner already has a store"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/stores [post]
func (h *StoreOwnerHandler) CreateStore(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	// Get owner ID from context (set by auth middleware)
	ownerID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Authentication required", nil), lang)
	}

	// Parse and validate request
	var req dto.CreateStoreRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Call service
	store, err := h.storeService.CreateStore(c.Context(), &req, ownerID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create store", err), lang)
	}

	return responses.Created(c, i18n.T(lang, "store.created"), store)
}

// UpdateStore godoc
// @Summary Update store information
// @Description Allows store owner to update their store details. Cannot update rejected stores.
// @Tags stores (owner)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Store UUID"
// @Param request body dto.UpdateStoreRequest true "Store update details"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store updated successfully"
// @Failure 400 {object} responses.Response "Invalid request data"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - not store owner or wrong store"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/stores/{id} [put]
func (h *StoreOwnerHandler) UpdateStore(c *fiber.Ctx) error {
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

	// Parse and validate request
	var req dto.UpdateStoreRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	// Call service
	store, err := h.storeService.UpdateStore(c.Context(), storeID, &req, ownerID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update store", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "store.updated"), store)
}

// GetMyStore godoc
// @Summary Get my store details
// @Description Fetches the authenticated store owner's store information
// @Tags stores (owner)
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store fetched successfully"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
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

// ToggleOpen godoc
// @Summary Toggle store open/closed status
// @Description Opens or closes the store for accepting orders. Only approved stores can toggle.
// @Tags stores (owner)
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Store UUID"
// @Param is_open query boolean true "Open status (true=open, false=closed)"
// @Success 200 {object} responses.Response{data=dto.StoreResponse} "Store status updated"
// @Failure 400 {object} responses.Response "Invalid request"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - store not approved or wrong owner"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/stores/{id}/toggle-open [patch]
func (h *StoreOwnerHandler) ToggleOpen(c *fiber.Ctx) error {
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

	// Parse is_open query param
	isOpenStr := c.Query("is_open")
	var isOpen bool
	if isOpenStr == "true" {
		isOpen = true
	} else if isOpenStr == "false" {
		isOpen = false
	} else {
		return responses.I18nError(c, apperrors.BadRequest("is_open query parameter required (true or false)", nil), lang)
	}

	// Call service
	store, err := h.storeService.ToggleOpen(c.Context(), storeID, ownerID, isOpen)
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
// @Description Uploads and replaces store logo or cover image. Old image is automatically deleted.
// @Tags stores (owner)
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Store UUID"
// @Param image_type formData string true "Image type (logo or cover)"
// @Param image formData file true "Image file (JPG, PNG, WEBP, max 5MB)"
// @Success 200 {object} responses.Response{data=object{url=string}} "Image uploaded successfully"
// @Failure 400 {object} responses.Response "Invalid image or parameters"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - wrong owner"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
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
	imageURL, err := h.imageService.UploadStoreImage(c.Context(), fileHeader, storeID, imageType)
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

// DeleteStore godoc
// @Summary Delete store
// @Description Soft-deletes the store owner's store
// @Tags stores (owner)
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param id path string true "Store UUID"
// @Success 200 {object} responses.Response "Store deleted successfully"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 403 {object} responses.Response "Forbidden - wrong owner"
// @Failure 404 {object} responses.Response "Store not found"
// @Failure 500 {object} responses.Response "Internal server error"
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

// Helper function to upload and validate store image
func (h *StoreOwnerHandler) uploadStoreImage(ctx context.Context, fileHeader *multipart.FileHeader) (string, *apperrors.AppError) {
	// Validate file size
	if fileHeader.Size > maxStoreImageSize {
		return "", apperrors.BadRequest("Image file too large (max 5 MB)", nil)
	}

	// Validate content type
	contentType := strings.TrimSpace(fileHeader.Header.Get("Content-Type"))
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return "", apperrors.BadRequest("Unsupported image format. Use JPEG, PNG, or WebP", nil)
	}

	// Determine extension
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	switch {
	case contentType == "image/jpeg" && (ext == "" || ext == ".jpeg"):
		ext = ".jpg"
	case contentType == "image/png" && ext == "":
		ext = ".png"
	case contentType == "image/webp" && ext == "":
		ext = ".webp"
	}

	// Open file
	file, err := fileHeader.Open()
	if err != nil {
		return "", apperrors.InternalServerError("Failed to open image file", err)
	}
	defer file.Close()

	// Generate unique key
	key := fmt.Sprintf("stores/%s%s", uuid.New().String(), ext)

	// Upload to S3
	url, err := h.s3Service.UploadFile(ctx, key, file, contentType)
	if err != nil {
		return "", apperrors.InternalServerError("Failed to upload store image", err)
	}

	return url, nil
}
