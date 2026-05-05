package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// RegisterReviewRoutes wires review endpoints under stores.
// Important: register GET (public) routes on plain group BEFORE authenticated group
// to avoid Fiber's Group-with-middleware acting as Use() for all subsequent routes.
func RegisterReviewRoutes(router fiber.Router, authMW fiber.Handler, prefLang fiber.Handler, handler *ReviewHandler) {
	// === Store reviews ===
	storeReviewsGroup := router.Group("/stores/:store_id/reviews")
	storeReviewsGroup.Get("", prefLang, handler.ListReviews)           // Public GET
	storeReviewsGroup.Post("", authMW, prefLang, handler.CreateReview) // Protected POST

	// === Mall reviews ===
	mallReviewsGroup := router.Group("/malls/:mall_id/reviews")
	mallReviewsGroup.Get("", prefLang, handler.ListMallReviews)           // Public GET
	mallReviewsGroup.Post("", authMW, prefLang, handler.CreateMallReview) // Protected POST

	// === Review management (update/delete own reviews) ===
	reviewsGroup := router.Group("/reviews", authMW)
	reviewsGroup.Put("/:review_id", prefLang, handler.UpdateReview)
	reviewsGroup.Delete("/:review_id", prefLang, handler.DeleteReview)
}
