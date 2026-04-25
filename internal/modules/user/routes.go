package user

import (
	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/middleware"
	"github.com/robaa12/goorder-backend/internal/modules/user/handlers"
)

func SetupUserRoutes(users fiber.Router, handler *handlers.UserHandler) {
	users.Get("", middleware.RequireAdmin(), handler.ListUsers)

	users.Get("/profile", handler.GetProfile)
	users.Put("/profile", handler.UpdateProfile)
	users.Delete("/profile", handler.DeleteMyAccount)

	// Addresses
	users.Post("/addresses", handler.CreateAddress)
	users.Get("/addresses", handler.GetAddresses)
	users.Get("/addresses/:id", handler.GetAddress)
	users.Put("/addresses/:id", handler.UpdateAddress)
	users.Delete("/addresses/:id", handler.DeleteAddress)
	users.Patch("/addresses/:id/default", handler.SetDefaultAddress)

	// Cards
	users.Post("/cards", handler.CreateCard)
	users.Get("/cards", handler.GetCards)
	users.Get("/cards/:id", handler.GetCard)
	users.Put("/cards/:id", handler.UpdateCard)
	users.Delete("/cards/:id", handler.DeleteCard)
	users.Patch("/cards/:id/default", handler.SetDefaultCard)

	users.Patch("/:id/role", middleware.RequireAdmin(), handler.UpgradeUserRole)
}
