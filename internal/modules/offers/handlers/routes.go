package handlers

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterOfferRoutes(group fiber.Router, h *OffersHandler) {
	g := group.Group("/offers")
	g.Post("", h.Create)
}
