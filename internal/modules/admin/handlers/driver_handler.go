package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	adminDto "github.com/robaa12/goorder-backend/internal/modules/admin/dto"
	"github.com/robaa12/goorder-backend/internal/modules/driver/service"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
)

// AdminDriverHandler handles admin-facing driver profile endpoints.
type AdminDriverHandler struct {
	driverService *service.DriverService
}

// NewAdminDriverHandler creates a new AdminDriverHandler.
func NewAdminDriverHandler(driverService *service.DriverService) *AdminDriverHandler {
	return &AdminDriverHandler{driverService: driverService}
}

// GetDriverProfile godoc
// @Summary      Get a driver's profile
// @Description  Returns the configured operational profile of a driver by user ID.
// @Description  This endpoint is intended for admins and returns 404 when the driver profile does not exist.
// @ID           admin-get-driver-profile
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Response language (en or ar)" default(en)
// @Param        driverId path string true "Driver's User ID (UUID format)" format(uuid) example(f47ac10b-58cc-4372-a567-0e02b2c3d479)
// @Success      200 {object} responses.Response{data=dto.DriverProfileResponse} "Driver profile retrieved successfully"
// @Failure      400 {object} responses.ErrorResponse "Invalid driver ID format"
// @Failure      401 {object} responses.ErrorResponse "Missing or invalid authentication token"
// @Failure      403 {object} responses.ErrorResponse "Authenticated user does not have admin role"
// @Failure      404 {object} responses.ErrorResponse "Driver profile not found"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/admin/drivers/{driverId}/profile [get]
func (h *AdminDriverHandler) GetDriverProfile(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	driverUserID, err := uuid.Parse(c.Params("driverId"))
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid driver ID", err), lang)
	}

	result, err := h.driverService.GetDriverProfile(c.Context(), driverUserID, lang)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to fetch driver profile", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "driver.profile_fetched"), result)
}

// UpdateDriverProfile godoc
// @Summary      Configure a driver's profile
// @Description  Allows an admin to create or update a driver's operational profile. The admin can assign the driver
// @Description  to a specific city, set the maximum number of concurrent orders the driver can handle, configure the
// @Description  platform commission percentage taken per order, and optionally record vehicle information.
// @Description  All request fields are optional — only provided fields are updated; omitted fields retain their current values.
// @Description  If the target user does not have the "driver" role, a 404 error is returned.
// @Description  A new driver profile is automatically created if one does not yet exist for the given user.
// @ID           admin-update-driver-profile
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Response language (en or ar)" default(en)
// @Param        driverId path string true "Driver's User ID (UUID format)" format(uuid) example(f47ac10b-58cc-4372-a567-0e02b2c3d479)
// @Param        request body dto.UpdateDriverProfileRequest true "Driver profile fields to update (all optional)"
// @Success      200 {object} responses.Response{data=dto.DriverProfileResponse} "Driver profile configured successfully"
// @Failure      400 {object} responses.ErrorResponse "Invalid driver ID format"
// @Failure      401 {object} responses.ErrorResponse "Missing or invalid authentication token"
// @Failure      403 {object} responses.ErrorResponse "Authenticated user does not have admin role"
// @Failure      404 {object} responses.ErrorResponse "User not found or user does not have the driver role"
// @Failure      422 {object} responses.ErrorResponse "Request body validation failed (e.g. commission > 100)"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/admin/drivers/{driverId}/profile [put]
func (h *AdminDriverHandler) UpdateDriverProfile(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)

	driverUserID, err := uuid.Parse(c.Params("driverId"))
	if err != nil {
		return responses.I18nError(c, apperrors.BadRequest("Invalid driver ID", err), lang)
	}

	var req adminDto.UpdateDriverProfileRequest
	if err := validators.ValidateRequestI18n(c, &req, lang); err != nil {
		return err
	}

	result, err := h.driverService.UpdateDriverProfile(c.Context(), driverUserID, &req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			return responses.I18nError(c, appErr, lang)
		}
		return responses.I18nError(c, apperrors.InternalServerError("Failed to update driver profile", err), lang)
	}

	return responses.OK(c, i18n.T(lang, "driver.profile_updated"), result)
}
