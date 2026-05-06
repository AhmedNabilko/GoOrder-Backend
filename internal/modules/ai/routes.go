package ai

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/middleware"
	"github.com/robaa12/goorder-backend/internal/modules/ai/handlers"
	"github.com/robaa12/goorder-backend/internal/modules/ai/service"
	"github.com/robaa12/goorder-backend/internal/modules/ai/tools"
	"github.com/robaa12/goorder-backend/internal/pkg/cache"
)

// RegisterRoutes initializes all AI dependencies, sets up the /api/v1/ai/chat route,
// and returns the tool registry so other modules can register their tools.
func RegisterRoutes(
	router fiber.Router,
	authMW fiber.Handler,
	cfg *config.AIConfig,
	redisClient *cache.RedisClient,
) *tools.Registry {
	// Initialize AI module dependencies
	sessionStore := service.NewRedisSessionStore(redisClient, cfg.MaxMessages)
	idempotencyStore := service.NewRedisIdempotencyStore(redisClient, cfg.IdempotencyTTL)
	llmClient := service.NewOpenAIClient(cfg)
	registry := tools.NewRegistry()

	orchestrator := service.NewOrchestrator(
		sessionStore,
		llmClient,
		registry,
		idempotencyStore,
		cfg,
	)

	chatHandler := handlers.NewChatHandler(orchestrator)

	// Configure AI-specific rate limiter (stricter than default API)
	limit := cfg.RateLimit
	if limit <= 0 {
		limit = 10
	}
	aiRateLimit := middleware.RateLimiter(limit, time.Minute)

	// Set up the AI route group
	aiGroup := router.Group("/ai", authMW, aiRateLimit)
	aiGroup.Post("/chat", chatHandler.HandleChat)

	return registry
}
