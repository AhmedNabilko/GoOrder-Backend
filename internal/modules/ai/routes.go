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
	cartService "github.com/robaa12/goorder-backend/internal/modules/cart/service"
	categoryService "github.com/robaa12/goorder-backend/internal/modules/categories/service"
	cityService "github.com/robaa12/goorder-backend/internal/modules/cities/service"
	menuService "github.com/robaa12/goorder-backend/internal/modules/menu/service"
	mallService "github.com/robaa12/goorder-backend/internal/modules/malls/service"
	orderService "github.com/robaa12/goorder-backend/internal/modules/order/service"
	storeService "github.com/robaa12/goorder-backend/internal/modules/store/services"
	userservice "github.com/robaa12/goorder-backend/internal/modules/user/service"
	offerService "github.com/robaa12/goorder-backend/internal/modules/offers/service"
	zoneservice "github.com/robaa12/goorder-backend/internal/modules/zones/service"
)

// RegisterRoutes initializes all AI dependencies, sets up the /api/v1/ai/chat route,
// and returns the tool registry so other modules can register their tools.
func RegisterRoutes(
	router fiber.Router,
	authMW fiber.Handler,
	cfg *config.AIConfig,
	redisClient *cache.RedisClient,
	menuSvc menuService.PublicMenuService,
	storeSvc storeService.PublicStoreService,
	citySvc cityService.CityService,
	userSvc *userservice.UserService,
	cartSvc cartService.CartService,
	orderSvc orderService.OrderService,
	offerSvc offerService.OfferService,
	categorySvc categoryService.CategoryService,
	mallSvc *mallService.MallService,
	zoneSvc zoneservice.ZoneService,
) *tools.Registry {
	// Initialize AI module dependencies
	sessionStore := service.NewRedisSessionStore(redisClient, cfg.MaxMessages)
	registry := tools.NewRegistry()

	// Register Discovery Tools
	_ = registry.Register(tools.NewSearchItemsTool(menuSvc))
	_ = registry.Register(tools.NewGetItemDetailsTool(menuSvc))
	_ = registry.Register(tools.NewSearchStoresTool(storeSvc))
	_ = registry.Register(tools.NewGetStoreDetailsTool(storeSvc))
	_ = registry.Register(tools.NewSearchMallsTool(mallSvc))
	_ = registry.Register(tools.NewGetMallDetailsTool(mallSvc))
	_ = registry.Register(tools.NewSearchCategoriesTool(categorySvc))
	_ = registry.Register(tools.NewGetAvailableCitiesTool(citySvc))
	_ = registry.Register(tools.NewGetStoreOffersTool(offerSvc))
	_ = registry.Register(tools.NewSuggestOffersTool(offerSvc))

	// Register Location Tools
	_ = registry.Register(tools.NewRequestLocationTool())
	_ = registry.Register(tools.NewGetUserAddressesTool(userSvc))
	_ = registry.Register(tools.NewSearchCityTool(citySvc))
	_ = registry.Register(tools.NewCheckLocationAvailabilityTool(citySvc))
	_ = registry.Register(tools.NewSearchZonesTool(zoneSvc))
	_ = registry.Register(tools.NewGetZoneDetailsTool(zoneSvc))

	// Register Cart and Order Tools
	_ = registry.Register(tools.NewGetCartTool(cartSvc))
	_ = registry.Register(tools.NewUpdateCartTool(cartSvc))
	_ = registry.Register(tools.NewMakeOrderTool(orderSvc))
	_ = registry.Register(tools.NewCancelOrderTool(orderSvc))
	_ = registry.Register(tools.NewGetOrderStatusTool(orderSvc))

	idempotencyStore := service.NewRedisIdempotencyStore(redisClient, cfg.IdempotencyTTL)
	llmClient := service.NewOpenAIClient(cfg)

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
