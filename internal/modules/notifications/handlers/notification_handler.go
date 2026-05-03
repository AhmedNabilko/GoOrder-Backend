package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/modules/notifications/dto"
	"github.com/robaa12/goorder-backend/internal/modules/notifications/service"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

type NotificationHandler struct {
	svc *service.NotificationService
}

func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

func getUserID(c *fiber.Ctx) (uuid.UUID, error) {
	return contextutil.GetUserID(c)
}

func getUserRole(c *fiber.Ctx) usermodels.UserRole {
	return contextutil.GetUserRole(c)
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

// SendNotification godoc
// @Summary      Send notification to a user
// @Description  Sends a push notification to a specific user. Requires admin or appropriate role.
// @ID           send-notification
// @Tags         notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body dto.SendNotificationRequest true "Notification payload"
// @Success      200 {object} responses.Response "Notification sent"
// @Failure      400 {object} responses.ErrorResponse "Invalid request body"
// @Failure      401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure      404 {object} responses.ErrorResponse "User not found"
// @Failure      500 {object} responses.ErrorResponse "Internal server error"
// @Router       /api/v1/notifications/send [post]
func (h *NotificationHandler) SendNotification(c *fiber.Ctx) error {
	// Check if user has admin role or notifications permission
	role := getUserRole(c)
	if role != usermodels.RoleAdmin && role != usermodels.RoleStoreOwner {
		return responses.Error(c, errors.Unauthorized("Only admins and store owners can send notifications", nil))
	}

	var req dto.SendNotificationRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	targetUserID, err := uuid.Parse(req.UserID)
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid user ID format", nil))
	}

	if err := h.svc.SendToUser(c.Context(), targetUserID, req.Title, req.Body, req.Data); err != nil {
		return responses.Error(c, errors.InternalServerError("Failed to send notification", err))
	}

	return responses.Success(c, 200, "Notification sent", nil)
}

func RegisterNotificationRoutes(v1 fiber.Router, auth fiber.Handler, h *NotificationHandler) {
	g := v1.Group("/notifications", auth)
	g.Post("/register-device", h.RegisterDevice)
	g.Delete("/unregister-device", h.UnregisterDevice)
	g.Post("/send", h.SendNotification)
}
