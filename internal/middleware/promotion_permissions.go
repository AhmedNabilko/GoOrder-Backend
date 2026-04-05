package middleware

import "github.com/gofiber/fiber/v2"

func RequirePromotionAdminOrStoreOwner() fiber.Handler {
	return RequireAdminOrStoreOwner()
}
