package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/i18n/dto"
	"github.com/robaa12/goorder-backend/internal/modules/i18n/service"
)

// TranslationHandler handles HTTP requests for admin-managed translation keys.
type TranslationHandler struct {
	svc *service.TranslationService
}

// NewTranslationHandler creates a new TranslationHandler.
func NewTranslationHandler(svc *service.TranslationService) *TranslationHandler {
	return &TranslationHandler{svc: svc}
}

// ListTranslations godoc
// @Summary List translation keys
// @Description Returns all translation entries with optional filtering by category and pagination. Supports ?category= filter (auth|validation|error|notification|general) and ?page=/?limit= pagination parameters. Default page is 1, default limit is 20 (max 100).
// @ID           list-translations
// @Tags translations
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param category query string false "Filter by category (auth|validation|error|notification|general)"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Items per page (default 20, max 100)"
// @Success 200 {object} responses.Response{data=[]dto.TranslationResponse} "Translations retrieved successfully"
// @Failure 403 {object} responses.Response "Forbidden - admin only"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/translations [get]
func (h *TranslationHandler) ListTranslations(c *fiber.Ctx) error {
	lang := getLang(c)
	category := c.Query("category")
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 20)
	sortBy := c.Query("sort_by")
	sortDir := c.Query("sort_dir")

	items, total, err := h.svc.List(category, page, limit, sortBy, sortDir)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to list translations", err), lang)
	}

	meta := responses.NewMeta(page, limit, total)
	return responses.SuccessWithMeta(c, fiber.StatusOK, "Translations retrieved", items, meta)
}

// CreateTranslation godoc
// @Summary Create a translation key
// @Description Adds a new translation entry with English and Arabic values. The key should be in dot-notation format (e.g., auth.invalid_credentials). Category is optional and helps organize translations by type.
// @ID           create-translation
// @Tags translations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param request body dto.CreateTranslationRequest true "Translation data"
// @Success 201 {object} responses.Response{data=dto.TranslationResponse} "Translation created successfully"
// @Failure 403 {object} responses.Response "Forbidden - admin only"
// @Failure 409 {object} responses.Response "Translation key already exists"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/translations [post]
func (h *TranslationHandler) CreateTranslation(c *fiber.Ctx) error {
	lang := getLang(c)
	var req dto.CreateTranslationRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	created, err := h.svc.Create(&req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to create translation", err), lang)
	}

	return responses.Created(c, "Translation created", created)
}

// UpdateTranslation godoc
// @Summary Update a translation key
// @Description Updates an existing translation entry identified by its dot-notation key. At least one of the English, Arabic, or category fields must be provided. Only provided fields are updated.
// @ID           update-translation
// @Tags translations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param key path string true "Translation key (e.g. auth.invalid_credentials)"
// @Param request body dto.UpdateTranslationRequest true "Fields to update"
// @Success 200 {object} responses.Response{data=dto.TranslationResponse} "Translation updated successfully"
// @Failure 403 {object} responses.Response "Forbidden - admin only"
// @Failure 404 {object} responses.Response "Translation key not found"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/translations/{key} [put]
func (h *TranslationHandler) UpdateTranslation(c *fiber.Ctx) error {
	lang := getLang(c)
	key := c.Params("key")
	if key == "" {
		return responses.I18nError(c, errors.BadRequest("Translation key is required", nil), lang)
	}

	var req dto.UpdateTranslationRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	updated, err := h.svc.Update(key, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to update translation", err), lang)
	}

	return responses.OK(c, "Translation updated", updated)
}

// DeleteTranslation godoc
// @Summary Delete a translation key
// @Description Soft-deletes a translation entry by its dot-notation key. The translation is marked as deleted but remains in the database for audit purposes.
// @ID           delete-translation
// @Tags translations
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en"
// @Param key path string true "Translation key (e.g. auth.invalid_credentials)"
// @Success 204 "No Content"
// @Failure 403 {object} responses.Response "Forbidden - admin only"
// @Failure 404 {object} responses.Response "Translation key not found"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/translations/{key} [delete]
func (h *TranslationHandler) DeleteTranslation(c *fiber.Ctx) error {
	lang := getLang(c)
	key := c.Params("key")
	if key == "" {
		return responses.I18nError(c, errors.BadRequest("Translation key is required", nil), lang)
	}

	if err := h.svc.Delete(key); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to delete translation", err), lang)
	}

	return responses.NoContent(c)
}
