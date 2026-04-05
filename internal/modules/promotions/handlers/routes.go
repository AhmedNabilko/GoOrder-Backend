package handlers

import "github.com/gofiber/fiber/v2"

func RegisterPromotionRoutes(
	router fiber.Router,
	management *CampaignManagementHandler,
	lifecycle *CampaignLifecycleHandler,
	evaluation *CheckoutEvaluationHandler,
	commit *CheckoutCommitHandler,
	performance *PerformanceHandler,
) {
	promotions := router.Group("/promotions")

	campaigns := promotions.Group("/campaigns")
	campaigns.Get("", management.List)
	campaigns.Get("/:campaignId", management.GetByID)
	campaigns.Post("", management.Create)
	campaigns.Post("/:campaignId/activate", lifecycle.Activate)
	campaigns.Post("/:campaignId/pause", lifecycle.Pause)
	campaigns.Post("/:campaignId/retire", lifecycle.Retire)

	checkout := promotions.Group("/checkout")
	checkout.Post("/evaluate", evaluation.Evaluate)
	checkout.Post("/commit", commit.Commit)

	promotions.Get("/performance", performance.List)
}
