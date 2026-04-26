package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/notifications/dto"
	"github.com/robaa12/goorder-backend/internal/modules/notifications/service"
)

type NotificationHandler struct {
	svc *service.NotificationService
}

func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

func getUserID(c *fiber.Ctx) (uuid.UUID, error) {
	v := c.Locals("userID")
	if id, ok := v.(uuid.UUID); ok {
		return id, nil
	}
	if s, ok := v.(string); ok {
		return uuid.Parse(s)
	}
	return uuid.Nil, errors.Unauthorized("Unauthorized", nil)
}

// RegisterDevice godoc
// @Summary      Register device for push notifications
// @Description  Registers an FCM token for the authenticated user. If the token already exists, the operation is idempotent.
// @ID           register-device-token
// @Tags         notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.RegisterDeviceRequest true "FCM token payload"
// @Success      200 {object} responses.Response "Device registered"
// @Failure      400 {object} responses.ErrorResponse "Invalid request body"
// @Failure      401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/notifications/register-device [post]
func (h *NotificationHandler) RegisterDevice(c *fiber.Ctx) error {
	userID, err := getUserID(c)
	if err != nil {
		return responses.Error(c, errors.Unauthorized("Unauthorized", nil))
	}

	var req dto.RegisterDeviceRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	if err := h.svc.RegisterToken(c.Context(), userID, req.FCMToken, req.Platform, req.DeviceName); err != nil {
		return responses.Error(c, errors.InternalServerError("Failed to register token", err))
	}

	return responses.Success(c, 200, "Device registered", nil)
}

// UnregisterDevice godoc
// @Summary      Unregister device from push notifications
// @Description  Removes an FCM token from the authenticated user's registered devices.
// @ID           unregister-device-token
// @Tags         notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.RegisterDeviceRequest true "FCM token payload"
// @Success      200 {object} responses.Response "Device unregistered"
// @Failure      400 {object} responses.ErrorResponse "Invalid request body"
// @Failure      401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/notifications/unregister-device [delete]
func (h *NotificationHandler) UnregisterDevice(c *fiber.Ctx) error {
	userID, err := getUserID(c)
	if err != nil {
		return responses.Error(c, errors.Unauthorized("Unauthorized", nil))
	}

	var req dto.RegisterDeviceRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	if err := h.svc.UnregisterToken(c.Context(), userID, req.FCMToken); err != nil {
		return responses.Error(c, errors.InternalServerError("Failed to unregister token", err))
	}

	return responses.Success(c, 200, "Device unregistered", nil)
}

func RegisterNotificationRoutes(v1 fiber.Router, auth fiber.Handler, h *NotificationHandler) {
	g := v1.Group("/notifications", auth)
	g.Post("/register-device", h.RegisterDevice)
	g.Delete("/unregister-device", h.UnregisterDevice)
}
