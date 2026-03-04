package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/i18n/dto"
	"github.com/robaa12/goorder-backend/internal/modules/i18n/service"
)

// PreferenceHandler handles HTTP requests for user language preferences.
type PreferenceHandler struct {
	svc *service.PreferenceService
}

// NewPreferenceHandler creates a new PreferenceHandler.
func NewPreferenceHandler(svc *service.PreferenceService) *PreferenceHandler {
	return &PreferenceHandler{svc: svc}
}

// GetPreference godoc
// @Summary Get user language preferences
// @Description Retrieve the authenticated user's language/timezone/currency preferences. Returns defaults if none are saved yet.
// @Tags preferences
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.Response{data=dto.UserPreferenceResponse}
// @Failure 401 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/users/preferences [get]
func (h *PreferenceHandler) GetPreference(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	pref, err := h.svc.GetPreference(userID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to retrieve preferences", err), lang)
	}

	return responses.OK(c, "Preferences retrieved", pref)
}

// UpdatePreference godoc
// @Summary Update user language preferences
// @Description Create or update the authenticated user's language/timezone/currency preferences (upsert). Partial updates are supported.
// @Tags preferences
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdatePreferenceRequest true "Preference fields to update"
// @Success 200 {object} responses.Response{data=dto.UserPreferenceResponse}
// @Failure 401 {object} responses.Response
// @Failure 422 {object} responses.Response
// @Failure 500 {object} responses.Response
// @Router /api/v1/users/preferences [put]
func (h *PreferenceHandler) UpdatePreference(c *fiber.Ctx) error {
	lang := getLang(c)
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return responses.I18nError(c, errors.Unauthorized("Unauthorized", err), lang)
	}

	var req dto.UpdatePreferenceRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	pref, err := h.svc.UpdatePreference(userID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, errors.InternalServerError("Failed to update preferences", err), lang)
	}

	return responses.OK(c, "Preferences updated", pref)
}

// getLang extracts the resolved language from the Fiber context.
// Set by I18nMiddleware on every request; defaults to "en".
func getLang(c *fiber.Ctx) string {
	if lang, ok := c.Locals("lang").(string); ok && lang != "" {
		return lang
	}
	return "en"
}

// getUserIDFromContext extracts the user UUID stored by AuthMiddleware.
func getUserIDFromContext(c *fiber.Ctx) (uuid.UUID, error) {
	userIDValue := c.Locals("userID")
	if userIDValue == nil {
		return uuid.Nil, errors.Unauthorized("User ID not found in context", nil)
	}
	if userID, ok := userIDValue.(uuid.UUID); ok {
		return userID, nil
	}
	if str, ok := userIDValue.(string); ok {
		id, err := uuid.Parse(str)
		if err != nil {
			return uuid.Nil, errors.Unauthorized("Invalid user ID format", err)
		}
		return id, nil
	}
	return uuid.Nil, errors.Unauthorized("Invalid user ID type in context", nil)
}
