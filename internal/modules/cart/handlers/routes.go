package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/modules/cart/service"
)

func RegisterCartRoutes(router fiber.Router, authMW fiber.Handler, prefLang fiber.Handler, cartSvc service.CartService, promoSvc service.PromotionService) {
	cartHandler := NewCartHandler(cartSvc, promoSvc)
	cart := router.Group("/cart", authMW, prefLang)
	cart.Get("", cartHandler.GetCart)
	cart.Post("/items", cartHandler.AddItem)
	cart.Put("/items/:item_id", cartHandler.UpdateItem)
	cart.Delete("/items/:item_id", cartHandler.RemoveItem)
	cart.Delete("", cartHandler.ClearCart)
	cart.Post("/voucher", cartHandler.ApplyVoucher)
	cart.Delete("/voucher/:campaign_id", cartHandler.RemoveVoucher)
}
