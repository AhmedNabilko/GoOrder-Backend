package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/robaa12/goorder-backend/internal/middleware"
)

func RegisterOfferRoutes(router fiber.Router, authMW fiber.Handler, prefLang fiber.Handler, handler *OfferHandler) {
	router.Post("/offers/coupons/evaluate", authMW, prefLang, handler.EvaluateCoupon)

	offers := router.Group("/offers", authMW, prefLang, middleware.RequireAdminOrStoreOwner())
	offers.Get("", handler.ListOffers)
	offers.Get("/:offer_id", handler.GetOfferByID)
	offers.Patch("/:offer_id", handler.UpdateOffer)
	offers.Patch("/:offer_id/status", handler.UpdateOfferStatus)
	offers.Delete("/:offer_id", handler.DeleteOffer)
	offers.Post("/coupons", handler.CreateCouponOffer)
	offers.Post("/discounts", handler.CreateDiscountOffer)
	offers.Post("/bundles", handler.CreateBundleOffer)
}
