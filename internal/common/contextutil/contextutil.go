package contextutil

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
)

// GetLang extracts the resolved language from the Fiber context.
// Set by I18nMiddleware on every request; defaults to "en".
func GetLang(c *fiber.Ctx) string {
	if lang, ok := c.Locals("lang").(string); ok && lang != "" {
		return lang
	}
	return "en"
}

// GetUserID extracts the user UUID stored by AuthMiddleware.
func GetUserID(c *fiber.Ctx) (uuid.UUID, error) {
	userIDValue := c.Locals("userID")
	if userIDValue == nil {
		return uuid.Nil, apperrors.Unauthorized("User ID not found in context", nil)
	}
	if userID, ok := userIDValue.(uuid.UUID); ok {
		return userID, nil
	}
	if str, ok := userIDValue.(string); ok {
		id, err := uuid.Parse(str)
		if err != nil {
			return uuid.Nil, apperrors.Unauthorized("Invalid user ID in context", err)
		}
		return id, nil
	}
	return uuid.Nil, apperrors.Unauthorized("Invalid user ID type in context", nil)
}

// GetSessionID extracts the session UUID stored by AuthMiddleware.
func GetSessionID(c *fiber.Ctx) (uuid.UUID, error) {
	sessionIDValue := c.Locals("session_id")
	if sessionIDValue == nil {
		return uuid.Nil, apperrors.Unauthorized("Session ID not found in context", nil)
	}
	if sessionID, ok := sessionIDValue.(uuid.UUID); ok {
		return sessionID, nil
	}
	return uuid.Nil, apperrors.Unauthorized("Invalid session ID type in context", nil)
}
