// @title GoOrder Backend API
// @version 1.0
// @description Multi-role delivery application backend API
// @termsOfService http://swagger.io/terms/

// @contact.name GoOrder Support
// @contact.email support@goorder.com

// @license.name MIT

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the JWT token

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	_ "github.com/robaa12/goorder-backend/docs"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/database"
	"github.com/robaa12/goorder-backend/internal/middleware"
	authHandlers "github.com/robaa12/goorder-backend/internal/modules/auth/handlers"
	authService "github.com/robaa12/goorder-backend/internal/modules/auth/service"
	userRepo "github.com/robaa12/goorder-backend/internal/modules/user/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/cache"
	"github.com/robaa12/goorder-backend/internal/pkg/jwt"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
	"github.com/robaa12/goorder-backend/internal/pkg/oauth"
)

// validateConfig checks that critical configuration values are present and sane.
// It panics on startup rather than silently running with a broken config.
func validateConfig(cfg *config.Config) {
	var errs []string

	if len(cfg.JWT.Secret) < 32 {
		errs = append(errs, "JWT_SECRET must be at least 32 characters long")
	}
	if cfg.OAuth.Google.ClientID == "" || cfg.OAuth.Google.ClientSecret == "" {
		errs = append(errs, "GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET must be set")
	}
	if cfg.OAuth.Google.RedirectURL == "" {
		errs = append(errs, "GOOGLE_REDIRECT_URL must be set")
	}
	if cfg.OAuth.Facebook.ClientID == "" || cfg.OAuth.Facebook.ClientSecret == "" {
		errs = append(errs, "FACEBOOK_APP_ID and FACEBOOK_APP_SECRET must be set")
	}
	if cfg.OAuth.Facebook.RedirectURL == "" {
		errs = append(errs, "FACEBOOK_REDIRECT_URL must be set")
	}

	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "CONFIG ERROR: %s\n", e)
		}
		os.Exit(1)
	}
}

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// Validate critical configuration values before starting
	validateConfig(cfg)

	// Initialize logger
	logger.InitLogger(cfg.Server.Environment)
	logger.Info("Starting GoOrder Backend API")

	// Initialize validator
	validators.InitValidator()

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		logger.Fatal(err, "Failed to connect to database")
	}
	logger.Info("Database connection established")

	// Ping database to verify connection
	if err := database.Ping(); err != nil {
		logger.Fatal(err, "Failed to ping database")
	}

	// Initialize Redis client
	redisClient, err := cache.NewRedisClient(&cfg.Redis)
	if err != nil {
		logger.Fatal(err, "Failed to connect to Redis")
	}
	logger.Info("Redis connection established")

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
		AppName:      cfg.App.Name,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.App.FrontendURL,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Routes
	setupRoutes(app, cfg, redisClient)

	// Start server in a goroutine
	go func() {
		addr := fmt.Sprintf(":%s", cfg.Server.Port)
		logger.Info(fmt.Sprintf("Server starting on %s", addr))
		if err := app.Listen(addr); err != nil {
			logger.Fatal(err, "Failed to start server")
		}
	}()

	// Graceful shutdown
	gracefulShutdown(app, redisClient)
}

// setupRoutes configures all application routes
func setupRoutes(app *fiber.App, cfg *config.Config, redisClient *cache.RedisClient) {
	// Get database instance
	db := database.GetDB()

	// Initialize JWT manager
	jwtManager := jwt.NewJWTManager(&cfg.JWT)

	// Initialize repositories
	userRepository := userRepo.NewUserRepository(db)
	oauthRepository := userRepo.NewOAuthRepository(db)

	// Initialize OAuth providers
	googleProvider := oauth.NewGoogleOAuth(
		cfg.OAuth.Google.ClientID,
		cfg.OAuth.Google.ClientSecret,
		cfg.OAuth.Google.RedirectURL,
	)
	facebookProvider := oauth.NewFacebookOAuth(
		cfg.OAuth.Facebook.ClientID,
		cfg.OAuth.Facebook.ClientSecret,
		cfg.OAuth.Facebook.RedirectURL,
	)

	// Initialize services
	authSvc := authService.NewAuthService(userRepository, jwtManager)
	oauthSvc := authService.NewOAuthService(
		userRepository,
		oauthRepository,
		jwtManager,
		redisClient,
		googleProvider,
		facebookProvider,
	)

	// Initialize handlers
	authHandler := authHandlers.NewAuthHandler(authSvc)
	oauthHandler := authHandlers.NewOAuthHandler(oauthSvc)

	// Rate limiters
	authRateLimit := middleware.RateLimiter(20, time.Minute)  // 20 req/min for auth endpoints
	oauthRateLimit := middleware.RateLimiter(10, time.Minute) // 10 req/min for OAuth endpoints

	// API v1 routes
	v1 := app.Group("/api/v1")

	// Swagger UI
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	// Health check endpoint
	v1.Get("/health", healthCheckHandler)

	// Auth routes (public) — rate limited
	auth := v1.Group("/auth", authRateLimit)
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.RefreshToken)

	// OAuth routes (public) — rate limited
	oauthGroup := auth.Group("/oauth", oauthRateLimit)
	oauthGroup.Get("/google", oauthHandler.GoogleAuth)
	oauthGroup.Get("/google/callback", oauthHandler.GoogleCallback)
	oauthGroup.Get("/facebook", oauthHandler.FacebookAuth)
	oauthGroup.Get("/facebook/callback", oauthHandler.FacebookCallback)

	// OAuth link (protected)
	oauthProtected := auth.Group("/oauth", middleware.AuthMiddleware(jwtManager))
	oauthProtected.Post("/link", oauthHandler.LinkProvider)

	// Auth routes (protected)
	authProtected := v1.Group("/auth", middleware.AuthMiddleware(jwtManager))
	authProtected.Post("/logout", authHandler.Logout)
	authProtected.Post("/change-password", authHandler.ChangePassword)
	authProtected.Get("/profile", authHandler.GetProfile)
	authProtected.Put("/profile", authHandler.UpdateProfile)

	// TODO: Add more route groups here as we develop modules
	// users := v1.Group("/users", middleware.AuthMiddleware(jwtManager))
	// stores := v1.Group("/stores", middleware.AuthMiddleware(jwtManager))
	// etc.
}

// healthCheckHandler handles health check requests
func healthCheckHandler(c *fiber.Ctx) error {
	// Check database connection
	if err := database.Ping(); err != nil {
		return responses.Error(c, errors.ServiceUnavailable("Database connection failed", err))
	}

	return responses.OK(c, "Service is healthy", fiber.Map{
		"status":    "ok",
		"timestamp": time.Now().Unix(),
		"service":   "GoOrder Backend API",
	})
}

// errorHandler is a custom error handler for Fiber
func errorHandler(c *fiber.Ctx, err error) error {
	// Log the error
	logger.Error(err, "Request error")

	// Default error response
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	// Check if it's a Fiber error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	// Return error response
	return c.Status(code).JSON(responses.Response{
		Success: false,
		Error: &responses.ErrorInfo{
			Code:    fmt.Sprintf("HTTP_%d", code),
			Message: message,
		},
	})
}

// gracefulShutdown handles graceful shutdown of the application
func gracefulShutdown(app *fiber.App, redisClient *cache.RedisClient) {
	// Create channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Block until signal is received
	<-quit
	logger.Info("Shutting down server gracefully...")

	// Create context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutdown Fiber server
	if err := app.ShutdownWithContext(ctx); err != nil {
		logger.Fatal(err, "Server forced to shutdown")
	}

	// Close database connection
	if err := database.Close(); err != nil {
		logger.Error(err, "Failed to close database connection")
	}

	// Close Redis connection
	if redisClient != nil {
		if err := redisClient.Close(); err != nil {
			logger.Error(err, "Failed to close Redis connection")
		}
	}

	logger.Info("Server stopped")
}
