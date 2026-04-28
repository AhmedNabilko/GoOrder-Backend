package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// RegisterReviewRoutes wires review endpoints under stores.
// Important: register GET (public) routes on plain group BEFORE authenticated group
// to avoid Fiber's Group-with-middleware acting as Use() for all subsequent routes.
func RegisterReviewRoutes(router fiber.Router, authMW fiber.Handler, prefLang fiber.Handler, handler *ReviewHandler) {
	// === Store reviews ===
	// Public GET - must be registered first on plain group
	storesReviews := router.Group("/stores/:store_id/reviews")
	storesReviews.Get("", prefLang, handler.ListReviews)

	// Protected POST - after public routes are registered
	storesAuth := router.Group("/stores/:store_id/reviews", authMW, prefLang)
	storesAuth.Post("", handler.CreateReview)

	// === Mall reviews ===
	// Public GET - must be registered first on plain group
	mallsReviews := router.Group("/malls/:mall_id/reviews")
	mallsReviews.Get("", prefLang, handler.ListMallReviews)

	// Protected POST - after public routes are registered
	mallsAuth := router.Group("/malls/:mall_id/reviews", authMW, prefLang)
	mallsAuth.Post("", handler.CreateMallReview)
}
