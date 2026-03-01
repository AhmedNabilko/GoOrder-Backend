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
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/database"
	"github.com/robaa12/goorder-backend/internal/middleware"
	authHandlers "github.com/robaa12/goorder-backend/internal/modules/auth/handlers"
	authService "github.com/robaa12/goorder-backend/internal/modules/auth/service"
	userRepo "github.com/robaa12/goorder-backend/internal/modules/user/repository"
	"github.com/robaa12/goorder-backend/internal/pkg/jwt"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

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

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
		AppName:      cfg.App.Name,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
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
	setupRoutes(app)

	// Start server in a goroutine
	go func() {
		addr := fmt.Sprintf(":%s", cfg.Server.Port)
		logger.Info(fmt.Sprintf("Server starting on %s", addr))
		if err := app.Listen(addr); err != nil {
			logger.Fatal(err, "Failed to start server")
		}
	}()

	// Graceful shutdown
	gracefulShutdown(app)
}

// setupRoutes configures all application routes
func setupRoutes(app *fiber.App) {
	// Get database instance
	db := database.GetDB()

	// Load config for JWT
	cfg, _ := config.LoadConfig()

	// Initialize JWT manager
	jwtManager := jwt.NewJWTManager(&cfg.JWT)

	// Initialize repositories
	userRepository := userRepo.NewUserRepository(db)

	// Initialize services
	authSvc := authService.NewAuthService(userRepository, jwtManager)

	// Initialize handlers
	authHandler := authHandlers.NewAuthHandler(authSvc)

	// API v1 routes
	v1 := app.Group("/api/v1")

	// Health check endpoint
	v1.Get("/health", healthCheckHandler)

	// Auth routes (public)
	auth := v1.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.RefreshToken)
	auth.Post("/oauth", authHandler.OAuthLogin)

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
func gracefulShutdown(app *fiber.App) {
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

	logger.Info("Server stopped")
}
