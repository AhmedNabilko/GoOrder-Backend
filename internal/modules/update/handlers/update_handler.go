package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/update/dto"
	"github.com/robaa12/goorder-backend/internal/modules/update/service"
)

// UpdateHandler handles update-related HTTP requests.
type UpdateHandler struct {
	service service.UpdateService
}

// NewUpdateHandler creates a new UpdateHandler instance.
func NewUpdateHandler(svc service.UpdateService) *UpdateHandler {
	return &UpdateHandler{service: svc}
}

// CheckUpdate handles POST /updates/check — public endpoint for mobile clients.
// @Summary      Check update status
// @Description  Public endpoint used by mobile clients to evaluate update policy for their app/version. Returns whether an update is available, whether it is mandatory, and the target version/message when applicable.
// @ID           check-update-status
// @Tags         updates
// @Accept       json
// @Produce      json
// @Param        request body dto.CheckUpdateRequest true "Update check payload"
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Success      200 {object} responses.Response{data=dto.CheckUpdateResponse} "Update status fetched"
// @Failure      400 {object} responses.Response "Invalid semantic version format"
// @Failure      404 {object} responses.Response "Unknown application key"
// @Failure      422 {object} responses.Response "Validation error"
// @Failure      500 {object} responses.Response "Update check failed"
// @Router       /api/v1/updates/check [post]
func (h *UpdateHandler) CheckUpdate(c *fiber.Ctx) error {
	var req dto.CheckUpdateRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	result, err := h.service.CheckUpdate(c.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Update check failed", err))
	}

	return responses.OK(c, "Update status fetched", result)
}

// UpsertConfiguration handles PUT /admin/updates/:app_key — admin endpoint.
// @Summary      Upsert update configuration
// @Description  Admin endpoint to create or update one app's update policy. The app key is path-only and immutable in this request (not accepted in the body). Any non-empty app key is accepted; missing keys are auto-created as active applications before configuration is saved.
// @ID           upsert-update-configuration
// @Tags         updates-admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        app_key path string true "Application key (path-only, immutable in this request; any non-empty string)"
// @Param        request body dto.UpsertUpdateConfigRequest true "Update configuration payload"
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Success      200 {object} responses.Response{data=dto.UpdateConfigResponse} "Update configuration saved"
// @Failure      400 {object} responses.Response "Invalid semver or update_type"
// @Failure      401 {object} responses.Response "Unauthenticated"
// @Failure      403 {object} responses.Response "Non-admin role"
// @Failure      422 {object} responses.Response "Validation error"
// @Failure      500 {object} responses.Response "Failed to resolve application key or save configuration"
// @Router       /api/v1/admin/updates/{app_key} [put]
func (h *UpdateHandler) UpsertConfiguration(c *fiber.Ctx) error {
	appKey := c.Params("app_key")
	if appKey == "" {
		return responses.Error(c, errors.BadRequest("app_key is required", nil))
	}

	var req dto.UpsertUpdateConfigRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	adminID, appErr := getUserIDFromContext(c)
	if appErr != nil {
		return responses.Error(c, appErr)
	}

	result, err := h.service.UpsertConfiguration(c.Context(), appKey, adminID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to save configuration", err))
	}

	return responses.OK(c, "Update configuration saved", result)
}

// GetConfiguration handles GET /admin/updates/:app_key — admin endpoint.
// @Summary      Get update configuration
// @Description  Admin endpoint that returns the saved update configuration for the given app key.
// @ID           get-update-configuration
// @Tags         updates-admin
// @Produce      json
// @Security     BearerAuth
// @Param        app_key path string true "Application key"
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Success      200 {object} responses.Response{data=dto.UpdateConfigResponse} "Update configuration fetched"
// @Failure      400 {object} responses.Response "Missing app_key"
// @Failure      401 {object} responses.Response "Unauthenticated"
// @Failure      403 {object} responses.Response "Non-admin role"
// @Failure      404 {object} responses.Response "No update configuration found"
// @Failure      500 {object} responses.Response "Failed to fetch configuration"
// @Router       /api/v1/admin/updates/{app_key} [get]
func (h *UpdateHandler) GetConfiguration(c *fiber.Ctx) error {
	appKey := c.Params("app_key")
	if appKey == "" {
		return responses.Error(c, errors.BadRequest("app_key is required", nil))
	}

	result, err := h.service.GetConfiguration(c.Context(), appKey)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to fetch configuration", err))
	}

	return responses.OK(c, "Update configuration fetched", result)
}

// ListConfigurations handles GET /admin/updates — admin endpoint.
// @Summary      List all update configurations
// @Description  Admin endpoint that lists all active update configurations with their app keys.
// @ID           list-update-configurations
// @Tags         updates-admin
// @Produce      json
// @Security     BearerAuth
// @Param        Accept-Language header string false "Preferred language (en or ar). Default: en" default(en)
// @Success      200 {object} responses.Response{data=[]dto.UpdateConfigResponse} "Update configurations fetched"
// @Failure      401 {object} responses.Response "Unauthenticated"
// @Failure      403 {object} responses.Response "Non-admin role"
// @Failure      500 {object} responses.Response "Failed to list configurations"
// @Router       /api/v1/admin/updates [get]
func (h *UpdateHandler) ListConfigurations(c *fiber.Ctx) error {
	results, err := h.service.ListConfigurations(c.Context())
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to list configurations", err))
	}

	return responses.OK(c, "Update configurations fetched", results)
}

// getUserIDFromContext extracts the authenticated user's UUID from the Fiber context.
func getUserIDFromContext(c *fiber.Ctx) (uuid.UUID, *errors.AppError) {
	userIDValue := c.Locals("userID")
	if userID, ok := userIDValue.(uuid.UUID); ok {
		return userID, nil
	}
	if userIDStr, ok := userIDValue.(string); ok {
		id, err := uuid.Parse(userIDStr)
		if err != nil {
			return uuid.Nil, errors.Unauthorized("Invalid user ID", err)
		}
		return id, nil
	}
	return uuid.Nil, errors.Unauthorized("Invalid user ID", nil)
}
