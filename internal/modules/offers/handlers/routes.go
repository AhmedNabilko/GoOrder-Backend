package handlers

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterOfferRoutes(group fiber.Router, h *OffersHandler) {
	g := group.Group("/offers")
	g.Post("", h.Create)
	g.Get("all", h.List)
	g.Get(":offer_id", h.Get)
	g.Patch(":offer_id", h.Update)
	g.Patch(":offer_id/deactivate", h.Deactivate)
	g.Patch(":offer_id/activate", h.Activate)
	g.Delete(":offer_id", h.Delete)
}
