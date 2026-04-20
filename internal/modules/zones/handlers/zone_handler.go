package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	zonesdto "github.com/robaa12/goorder-backend/internal/modules/zones/dto"
	"github.com/robaa12/goorder-backend/internal/modules/zones/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// ZoneHandler handles HTTP requests for zones.
type ZoneHandler struct {
	svc service.ZoneService
}

// NewZoneHandler constructs a ZoneHandler.
func NewZoneHandler(svc service.ZoneService) *ZoneHandler {
	return &ZoneHandler{svc: svc}
}

// Create godoc
// @Summary Create a zone
// @Description Create a new operational/delivery zone linked to a city. Provide translations for supported languages (en, ar) in the `translations` array. Example translations: [{"lang":"en","name":"Downtown"},{"lang":"ar","name":"وسط المدينة"}]
// @ID create-zone
// @Tags zones
// @Accept json
// @Produce json
// @Param Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Param request body zonesdto.CreateZoneRequest true "Zone details. Field `translations` must include entries for all supported languages." example({"translations":[{"lang":"en","name":"Downtown"},{"lang":"ar","name":"وسط المدينة"}],"city_id":"550e8400-e29b-41d4-a716-446655440000","latitude":30.0444,"longitude":31.2357})
// @Success 201 {object} responses.Response{data=zonesdto.ZoneResponse} "Zone created successfully"
// @Failure 400 {object} responses.Response "Invalid request body or city UUID"
// @Failure 401 {object} responses.Response "Unauthorized"
// @Failure 422 {object} responses.Response "Validation error"
// @Failure 500 {object} responses.Response "Internal server error"
// @Router /api/v1/zones [post]
func (h *ZoneHandler) Create(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	var req zonesdto.CreateZoneRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.svc.Create(c.Context(), &req, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to create zone", err), lang)
	}

	return responses.Created(c, i18n.T(lang, "zone.created"), result)
}
