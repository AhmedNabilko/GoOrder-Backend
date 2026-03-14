package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	driverDto "github.com/robaa12/goorder-backend/internal/modules/driver/dto"
	"github.com/robaa12/goorder-backend/internal/modules/driver/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// DriverStatusHandler handles driver-facing status toggle endpoints.
type DriverStatusHandler struct {
	driverService *service.DriverService
}

// NewDriverStatusHandler creates a new DriverStatusHandler.
func NewDriverStatusHandler(driverService *service.DriverService) *DriverStatusHandler {
	return &DriverStatusHandler{driverService: driverService}
}

// UpdateStatus godoc
// @Summary      Toggle driver availability status
// @Description  Allows an authenticated driver to toggle their availability status between "online" and "offline".
// @Description  When a driver goes online, they become eligible to receive new delivery orders.
// @Description  When a driver goes offline, they will not receive any new orders.
// @Description  The driver must already have a profile configured by an admin before toggling status.
// @Description  If no driver profile exists, a 404 error is returned.
// @Description  The status field must be exactly "online" or "offline" — any other value returns a 422 validation error.
// @ID           driver-update-status
// @Tags         driver
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Response language (en or ar)" default(en)
// @Param        request body driverDto.UpdateStatusRequest true "New availability status"
// @Success      200 {object} responses.Response{data=driverDto.StatusResponse} "Driver status updated successfully"
// @Failure      401 {object} responses.ErrorResponse "Missing or invalid authentication token"
// @Failure      403 {object} responses.ErrorResponse "Authenticated user does not have the driver role"
// @Failure      404 {object} responses.ErrorResponse "Driver profile not found — admin must configure the profile first"
// @Failure      422 {object} responses.ErrorResponse "Validation failed — status must be 'online' or 'offline'"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/driver/status [patch]
func (h *DriverStatusHandler) UpdateStatus(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.I18nError(c, apperrors.Unauthorized("Unauthorized", err), lang)
	}

	var req driverDto.UpdateStatusRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.driverService.UpdateStatus(c.Context(), userID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update status", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "driver.status_updated"), result)
}
