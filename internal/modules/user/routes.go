package user

import (
	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/modules/user/handlers"
)

func SetupUserRoutes(v1 fiber.Router, handler *handlers.UserHandler) {
	users := v1.Group("/users")
	users.Get("/profile", handler.GetProfile)
	users.Put("/profile", handler.UpdateProfile)
	users.Post("/avatar", handler.UploadAvatar)
	users.Delete("/avatar", handler.DeleteAvatar)
	users.Post("/addresses", handler.CreateAddress)
	users.Get("/addresses", handler.GetAddresses)
	users.Get("/addresses/:id", handler.GetAddress)
	users.Put("/addresses/:id", handler.UpdateAddress)
	users.Delete("/addresses/:id", handler.DeleteAddress)
	users.Patch("/addresses/:id/default", handler.SetDefaultAddress)
}
