package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	apperrors "github.com/robaa12/goorder-backend/internal/common/errors"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// parseActorAndRole extracts `userID` and `role` from the request context
// and returns them as plain strings. It tolerates multiple stored types
// (string, uuid.UUID, usermodels.UserRole, or any type implementing String()).
func parseActorAndRole(c *fiber.Ctx) (actorID string, role string) {
	// userID
	switch v := c.Locals("userID").(type) {
	case string:
		actorID = v
	case uuid.UUID:
		actorID = v.String()
	case interface{ String() string }:
		actorID = v.String()
	default:
		actorID = ""
	}

	// role
	switch v := c.Locals("role").(type) {
	case string:
		role = v
	case usermodels.UserRole:
		role = string(v)
	case interface{ String() string }:
		role = v.String()
	default:
		role = ""
	}

	return actorID, role
}

// parseUUIDParam validates a path parameter and returns a uuid.UUID or
// an AppError suitable for returning from a handler.
func parseUUIDParam(c *fiber.Ctx, name string) (uuid.UUID, error) {
	s := c.Params(name)
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil, apperrors.BadRequest("invalid "+name, err)
	}
	return id, nil
}
