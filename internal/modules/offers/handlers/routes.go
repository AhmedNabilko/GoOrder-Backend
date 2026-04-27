package handlers

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterOfferRoutes(group fiber.Router, h *OffersHandler) {
	g := group.Group("admin/offers")
	g.Post("", h.Create)
	g.Get("", h.List)
	g.Get(":offer_id", h.GetById)
	g.Patch(":offer_id", h.Update)
	g.Patch(":offer_id/deactivate", h.Deactivate)
	g.Patch(":offer_id/activate", h.Activate)
	g.Delete(":offer_id", h.Delete)

	// Bundle products management (admin or store owner only)
	g.Post(":offer_id/bundle/products", h.AddBundleProducts)
	g.Delete(":offer_id/bundle/products/:pid", h.RemoveBundleProduct)
}
