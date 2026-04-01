package update

import (
	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/middleware"
	"github.com/robaa12/goorder-backend/internal/modules/update/handlers"
)

// SetupUpdateRoutes registers public and admin update routes on the given router.
func SetupUpdateRoutes(v1 fiber.Router, handler *handlers.UpdateHandler, authMW fiber.Handler) {
	// Public: mobile app update check (no auth required)
	updates := v1.Group("/updates")
	updates.Post("/check", handler.CheckUpdate)

	// Admin: update configuration management (JWT + admin RBAC)
	adminUpdates := v1.Group("/admin/updates",
		authMW,
		middleware.RequireAdmin(),
	)
	adminUpdates.Get("", handler.ListConfigurations)
	adminUpdates.Get("/:app_key", handler.GetConfiguration)
	adminUpdates.Put("/:app_key", handler.UpsertConfiguration)
}
