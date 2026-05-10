package handlers

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/banners/dto"
	"github.com/robaa12/goorder-backend/internal/modules/banners/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
	"github.com/robaa12/goorder-backend/internal/pkg/storage"
)

const maxBannerImageSize = 5 * 1024 * 1024

type BannerHandler struct {
	svc     service.BannerService
	storage storage.StorageBackend
}

func NewBannerHandler(svc service.BannerService, storageBackend storage.StorageBackend) *BannerHandler {
	return &BannerHandler{svc: svc, storage: storageBackend}
}

// Create godoc
// @Summary Create city banner (Admin)
// @Description Create a city banner in one multipart request. At least one of `image` or a localized `heading` in `translations` is required.
// @ID admin-create-banner
// @Tags banners
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param city_id formData string true "City UUID" example(8e2a8e67-4b4b-4f4e-9732-d3fcb39fa2c6)
// @Param store_id formData string false "Store UUID (optional)" format(uuid)
// @Param image formData file false "Banner image (JPEG/PNG/WebP, max 5 MB)"
// @Param action formData string false "URL or deep link action" example(app://stores/123)
// @Param translations formData string false "JSON array of localized content objects" default([{"lang":"en","heading":"Weekend Offers","description":"Up to 30 percent off in your city.","cta_action_text":"Shop now"},{"lang":"ar","heading":"عروض نهاية الأسبوع","description":"خصومات حتى 30 بالمائة في مدينتك.","cta_action_text":"تسوق الآن"}])
// @Param overlay_color formData string false "Overlay color" example(#1A1A1A99)
// @Param display_order formData int false "Carousel order (>= 0)" minimum(0) example(1)
// @Param is_active formData bool false "Banner active status" default(true)
// @Success 201 {object} responses.Response{data=dto.BannerResponse} "Banner created successfully"
// @Failure 400 {object} responses.ErrorResponse "Validation error"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "City not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/banners [post]
func (h *BannerHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	req, parseErr := dto.ParseCreateBannerRequest(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	if fileHeader, err := c.FormFile("image"); err == nil {
		imageURL, uploadErr := h.uploadBannerImage(c.Context(), fileHeader)
		if uploadErr != nil {
			return responses.I18nError(c, uploadErr, lang)
		}
		req.ImageURL = &imageURL
	}

	if err := validators.ValidateStructI18n(c, req, lang); err != nil {
		return err
	}

	banner, err := h.svc.Create(c.Context(), req, lang)
	if err != nil {
		return h.respondServiceError(c, err, lang, "banner.create_failed", "Failed to create banner")
	}

	return responses.Created(c, i18n.T(lang, "banner.created"), banner)
}

// ListAdmin godoc
// @Summary List city banners (Admin)
// @Description List banners with optional filters by city, active status, and sorting. Returns city_name for each banner.
// @ID admin-list-banners
// @Tags banners
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param city_id query string false "City UUID" format(uuid)
// @Param store_id query string false "Store UUID (optional)" format(uuid)
// @Param is_active query bool false "Filter by active status"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Param sort_by query string false "Sort field: created_at, name" default(created_at)
// @Param sort_dir query string false "Sort direction: asc, desc" default(desc)
// @Success 200 {object} responses.Response{data=[]dto.BannerResponse} "Banners retrieved successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid query params"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/banners [get]
func (h *BannerHandler) ListAdmin(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	query, parseErr := dto.ParseListBannersQuery(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	banners, total, err := h.svc.List(c.Context(), query, lang)
	if err != nil {
		return h.respondServiceError(c, err, lang, "banner.list_failed", "Failed to list banners")
	}

	meta := responses.NewMeta(query.Page, query.Limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, i18n.T(lang, "banner.listed"), banners, meta)
}

// GetByID godoc
// @Summary Get banner by id (Admin)
// @Description Retrieve a single banner by UUID. Returns both language-resolved fields and full `translations` for admin edit forms.
// @ID admin-get-banner
// @Tags banners
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Banner UUID" format(uuid)
// @Success 200 {object} responses.Response{data=dto.BannerResponse} "Banner retrieved successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid banner ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Banner not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/banners/{id} [get]
func (h *BannerHandler) GetByID(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	bannerID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("banner.invalid_banner_id", "Invalid banner id", fiber.StatusBadRequest, err), lang)
	}

	banner, serviceErr := h.svc.GetByID(c.Context(), bannerID, lang)
	if serviceErr != nil {
		return h.respondServiceError(c, serviceErr, lang, "banner.fetch_failed", "Failed to fetch banner")
	}

	return responses.OK(c, i18n.T(lang, "banner.fetched"), banner)
}

// Update godoc
// @Summary Update banner (Admin)
// @Description Update one or more banner fields in multipart form. Sending empty value clears clearable optional fields.
// @ID admin-update-banner
// @Tags banners
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Banner UUID" format(uuid)
// @Param city_id formData string false "City UUID" format(uuid)
// @Param store_id formData string false "Store UUID (optional, empty clears)" format(uuid)
// @Param image formData file false "Banner image (JPEG/PNG/WebP, max 5 MB)"
// @Param image_url formData string false "Image URL override or empty to clear" example(https://zone.b-cdn.net/banners/new-banner.jpg)
// @Param action formData string false "URL or deep link action" example(app://stores/123)
// @Param translations formData string false "JSON array of localized content patch objects" default([{"lang":"en","heading":"Weekend Offers Updated","cta_action_text":"Order now"},{"lang":"ar","heading":"عروض محدثة","cta_action_text":"اطلب الآن"}])
// @Param overlay_color formData string false "Overlay color (empty clears)" example(#1A1A1A99)
// @Param display_order formData int false "Carousel order (>= 0, empty clears)" minimum(0) example(1)
// @Param is_active formData bool false "Banner active status"
// @Success 200 {object} responses.Response{data=dto.BannerResponse} "Banner updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Validation error"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Banner or city not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/banners/{id} [put]
func (h *BannerHandler) Update(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	bannerID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("banner.invalid_banner_id", "Invalid banner id", fiber.StatusBadRequest, err), lang)
	}

	req, parseErr := dto.ParseUpdateBannerRequest(c)
	if parseErr != nil {
		return responses.I18nError(c, parseErr, lang)
	}

	if fileHeader, fileErr := c.FormFile("image"); fileErr == nil {
		imageURL, uploadErr := h.uploadBannerImage(c.Context(), fileHeader)
		if uploadErr != nil {
			return responses.I18nError(c, uploadErr, lang)
		}
		req.ImageURL = &imageURL
		req.ImageURLSet = true
	}

	if err := validators.ValidateStructI18n(c, req, lang); err != nil {
		return err
	}

	banner, serviceErr := h.svc.Update(c.Context(), bannerID, req, lang)
	if serviceErr != nil {
		return h.respondServiceError(c, serviceErr, lang, "banner.update_failed", "Failed to update banner")
	}

	return responses.OK(c, i18n.T(lang, "banner.updated"), banner)
}

// Delete godoc
// @Summary Delete banner (Admin)
// @Description Soft-delete a banner by UUID.
// @ID admin-delete-banner
// @Tags banners
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param id path string true "Banner UUID" format(uuid)
// @Success 200 {object} responses.Response "Banner deleted successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid banner ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - admin role required"
// @Failure 404 {object} responses.ErrorResponse "Banner not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/admin/banners/{id} [delete]
func (h *BannerHandler) Delete(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	bannerID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("banner.invalid_banner_id", "Invalid banner id", fiber.StatusBadRequest, err), lang)
	}

	if serviceErr := h.svc.Delete(c.Context(), bannerID); serviceErr != nil {
		return h.respondServiceError(c, serviceErr, lang, "banner.delete_failed", "Failed to delete banner")
	}

	return responses.OK(c, i18n.T(lang, "banner.deleted"), nil)
}

// ListCityActive godoc
// @Summary List active city banners
// @Description Public endpoint that returns only active banners for a city in carousel order.
// @ID public-list-city-banners
// @Tags banners
// @Produce json
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param city_id path string true "City UUID" format(uuid)
// @Success 200 {object} responses.Response{data=[]dto.BannerResponse} "Active city banners retrieved successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid city ID"
// @Failure 404 {object} responses.ErrorResponse "City not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/cities/{city_id}/banners [get]
func (h *BannerHandler) ListCityActive(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	cityID, err := uuid.Parse(c.Params("city_id"))
	if err != nil {
		return responses.I18nError(c, apperrors.NewAppError("banner.invalid_city_id", "Invalid city_id", fiber.StatusBadRequest, err), lang)
	}

	banners, serviceErr := h.svc.ListActiveByCity(c.Context(), cityID, lang)
	if serviceErr != nil {
		return h.respondServiceError(c, serviceErr, lang, "banner.list_city_failed", "Failed to list city banners")
	}

	return responses.OK(c, i18n.T(lang, "banner.listed"), banners)
}

func (h *BannerHandler) respondServiceError(c *fiber.Ctx, err error, lang string, fallbackCode, fallbackMessage string) error {
	if appErr, ok := err.(*apperrors.AppError); ok {
		return responses.I18nError(c, appErr, lang)
	}
	return responses.I18nError(c, apperrors.NewAppError(fallbackCode, fallbackMessage, fiber.StatusInternalServerError, err), lang)
}

func (h *BannerHandler) uploadBannerImage(ctx context.Context, fileHeader *multipart.FileHeader) (string, *apperrors.AppError) {
	if fileHeader.Size > maxBannerImageSize {
		return "", apperrors.NewAppError("banner.image_too_large", "Image file too large (max 5 MB)", http.StatusBadRequest, nil)
	}

	contentType := strings.TrimSpace(fileHeader.Header.Get("Content-Type"))
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return "", apperrors.NewAppError("banner.unsupported_image_format", "Unsupported image format. Use JPEG, PNG, or WebP", http.StatusBadRequest, nil)
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	switch {
	case contentType == "image/jpeg" && (ext == "" || ext == ".jpeg"):
		ext = ".jpg"
	case contentType == "image/png" && ext == "":
		ext = ".png"
	case contentType == "image/webp" && ext == "":
		ext = ".webp"
	}

	file, err := fileHeader.Open()
	if err != nil {
		return "", apperrors.NewAppError("banner.open_image_failed", "Failed to open image file", http.StatusInternalServerError, err)
	}
	defer file.Close()

	key := fmt.Sprintf("banners/%s%s", uuid.New().String(), ext)
	url, err := h.storage.UploadFile(ctx, key, file, contentType)
	if err != nil {
		return "", apperrors.NewAppError("banner.upload_failed", "Failed to upload banner image", http.StatusInternalServerError, err)
	}

	return url, nil
}
