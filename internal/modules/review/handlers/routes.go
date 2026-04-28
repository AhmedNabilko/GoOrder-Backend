package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// RegisterReviewRoutes wires review endpoints under stores.
// Important: register GET (public) routes on plain group BEFORE authenticated group
// to avoid Fiber's Group-with-middleware acting as Use() for all subsequent routes.
func RegisterReviewRoutes(router fiber.Router, authMW fiber.Handler, prefLang fiber.Handler, handler *ReviewHandler) {
	// === Store reviews ===
	// Use a single group for both routes to avoid Fiber routing issues
	storeReviewsGroup := router.Group("/stores/:store_id/reviews")
	storeReviewsGroup.Get("", prefLang, handler.ListReviews)           // Public GET
	storeReviewsGroup.Post("", authMW, prefLang, handler.CreateReview) // Protected POST

	// === Mall reviews ===
	// Use a single group for both routes to avoid Fiber routing issues
	mallReviewsGroup := router.Group("/malls/:mall_id/reviews")
	mallReviewsGroup.Get("", prefLang, handler.ListMallReviews)           // Public GET
	mallReviewsGroup.Post("", authMW, prefLang, handler.CreateMallReview) // Protected POST
}
