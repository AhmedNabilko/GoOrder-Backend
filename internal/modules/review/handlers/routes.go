package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// RegisterReviewRoutes wires review endpoints under stores.
func RegisterReviewRoutes(router fiber.Router, authMW fiber.Handler, prefLang fiber.Handler, handler *ReviewHandler) {
	// Public listing
	publicGroup := router.Group("/stores/:store_id/reviews", prefLang)
	publicGroup.Get("", handler.ListReviews)

	// Protected create
	protectedGroup := router.Group("/stores/:store_id/reviews", authMW, prefLang)
	protectedGroup.Post("", handler.CreateReview)

	// Public mall listing
	publicMallGroup := router.Group("/malls/:mall_id/reviews", prefLang)
	publicMallGroup.Get("", handler.ListMallReviews)

	// Protected mall create
	protectedMallGroup := router.Group("/malls/:mall_id/reviews", authMW, prefLang)
	protectedMallGroup.Post("", handler.CreateMallReview)
}
