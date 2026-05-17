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

// @tag.name system
// @tag.description Health checks and API metadata

// @tag.name auth
// @tag.description Registration, login, logout, token refresh, password management

// @tag.name oauth
// @tag.description Google and Facebook OAuth2 flows and provider linking

// @tag.name users
// @tag.description User profile, addresses, and preferences

// @tag.name admin
// @tag.description Admin-only operations: user management, driver management, platform oversight

// @tag.name stores
// @tag.description Public store browsing and discovery

// @tag.name stores-owner
// @tag.description Store owner operations: manage your own store, menu, and settings

// @tag.name stores-admin
// @tag.description Admin store operations: approve, reject, suspend, and update any store

// @tag.name categories
// @tag.description Store categories management

// @tag.name cities
// @tag.description City management and delivery zone checks

// @tag.name banners
// @tag.description Admin-managed city banners and public city banner retrieval

// @tag.name menu-items
// @tag.description Menu item management with options, images, and translations

// @tag.name malls
// @tag.description Mall management, branding images, opening hours, and social links

// @tag.name activities
// @tag.description Activities management with images and localized names

// @tag.name driver
// @tag.description Driver registration and profile management

// @tag.name translations
// @tag.description Admin-managed i18n translation keys

// @tag.name promotions
// @tag.description Offers, bundles, vouchers lifecycle and checkout evaluation

// @tag.name offers
// @tag.description Offers lifecycle management: create, list, update, delete, and evaluate coupons and bundles

// @tag.name orders
// @tag.description Order placement, status management, and history

// @tag.name notifications
// @tag.description FCM token registration and push notifications

// @tag.name updates
// @tag.description Public mobile app update status checks

// @tag.name updates-admin
// @tag.description Admin update configuration management

// @tag.name analytics
// @tag.description Admin and store owner analytics for platform and store performance

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/database"
	"github.com/robaa12/goorder-backend/internal/middleware"
	activityHandlers "github.com/robaa12/goorder-backend/internal/modules/activities/handlers"
	activityRepository "github.com/robaa12/goorder-backend/internal/modules/activities/repository"
	activityService "github.com/robaa12/goorder-backend/internal/modules/activities/service"
	adminDriverHandlers "github.com/robaa12/goorder-backend/internal/modules/admin/handlers"
	analyticsHandlers "github.com/robaa12/goorder-backend/internal/modules/analytics/handlers"
	analyticsRepository "github.com/robaa12/goorder-backend/internal/modules/analytics/repository"
	analyticsService "github.com/robaa12/goorder-backend/internal/modules/analytics/service"
	authHandlers "github.com/robaa12/goorder-backend/internal/modules/auth/handlers"
	authRepo "github.com/robaa12/goorder-backend/internal/modules/auth/repository"
	authService "github.com/robaa12/goorder-backend/internal/modules/auth/service"
	bannerHandlers "github.com/robaa12/goorder-backend/internal/modules/banners/handlers"
	bannerRepository "github.com/robaa12/goorder-backend/internal/modules/banners/repository"
	bannerService "github.com/robaa12/goorder-backend/internal/modules/banners/service"
	cartHandlers "github.com/robaa12/goorder-backend/internal/modules/cart/handlers"
	cartRepository "github.com/robaa12/goorder-backend/internal/modules/cart/repository"
	cartService "github.com/robaa12/goorder-backend/internal/modules/cart/service"
	catalogimportHandlers "github.com/robaa12/goorder-backend/internal/modules/catalogimport/handlers"
	catalogimportRepo "github.com/robaa12/goorder-backend/internal/modules/catalogimport/repository"
	catalogimportService "github.com/robaa12/goorder-backend/internal/modules/catalogimport/service"
	categoryHandlers "github.com/robaa12/goorder-backend/internal/modules/categories/handlers"
	categoryRepository "github.com/robaa12/goorder-backend/internal/modules/categories/repository"
	categoryService "github.com/robaa12/goorder-backend/internal/modules/categories/service"
	cityHandlers "github.com/robaa12/goorder-backend/internal/modules/cities/handlers"
	cityRepository "github.com/robaa12/goorder-backend/internal/modules/cities/repository"
	cityService "github.com/robaa12/goorder-backend/internal/modules/cities/service"
	driverHandlers "github.com/robaa12/goorder-backend/internal/modules/driver/handlers"
	driverRepository "github.com/robaa12/goorder-backend/internal/modules/driver/repository"
	driverService "github.com/robaa12/goorder-backend/internal/modules/driver/service"
	favoriteHandlers "github.com/robaa12/goorder-backend/internal/modules/favorites/handlers"
	favoriteRepository "github.com/robaa12/goorder-backend/internal/modules/favorites/repository"
	favoriteService "github.com/robaa12/goorder-backend/internal/modules/favorites/service"
	i18nHandlers "github.com/robaa12/goorder-backend/internal/modules/i18n/handlers"
	i18nRepo "github.com/robaa12/goorder-backend/internal/modules/i18n/repository"
	i18nService "github.com/robaa12/goorder-backend/internal/modules/i18n/service"
	mallHandlers "github.com/robaa12/goorder-backend/internal/modules/malls/handlers"
	mallRepository "github.com/robaa12/goorder-backend/internal/modules/malls/repository"
	mallService "github.com/robaa12/goorder-backend/internal/modules/malls/service"
	menuHandlers "github.com/robaa12/goorder-backend/internal/modules/menu/handlers"
	menuRepository "github.com/robaa12/goorder-backend/internal/modules/menu/repository"
	menuService "github.com/robaa12/goorder-backend/internal/modules/menu/service"
	notifHandlerSvc "github.com/robaa12/goorder-backend/internal/modules/notifications/handlers"
	notificationRepo "github.com/robaa12/goorder-backend/internal/modules/notifications/repository"
	notificationSvc "github.com/robaa12/goorder-backend/internal/modules/notifications/service"
	offersHandlers "github.com/robaa12/goorder-backend/internal/modules/offers/handlers"
	offersRepository "github.com/robaa12/goorder-backend/internal/modules/offers/repository"
	offersService "github.com/robaa12/goorder-backend/internal/modules/offers/service"
	orderHandlers "github.com/robaa12/goorder-backend/internal/modules/order/handlers"
	orderRepository "github.com/robaa12/goorder-backend/internal/modules/order/repository"
	orderService "github.com/robaa12/goorder-backend/internal/modules/order/service"
	promotionsHandlers "github.com/robaa12/goorder-backend/internal/modules/promotions/handlers"
	promotionsRepo "github.com/robaa12/goorder-backend/internal/modules/promotions/repository"
	promotionsService "github.com/robaa12/goorder-backend/internal/modules/promotions/service"
	reviewHandlers "github.com/robaa12/goorder-backend/internal/modules/review/handlers"
	reviewRepository "github.com/robaa12/goorder-backend/internal/modules/review/repository"
	reviewService "github.com/robaa12/goorder-backend/internal/modules/review/service"
	storeHandlers "github.com/robaa12/goorder-backend/internal/modules/store/handlers"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	storeRepository "github.com/robaa12/goorder-backend/internal/modules/store/repository"
	storeService "github.com/robaa12/goorder-backend/internal/modules/store/services"
	updateModule "github.com/robaa12/goorder-backend/internal/modules/update"
	updateHandlers "github.com/robaa12/goorder-backend/internal/modules/update/handlers"
	updateRepository "github.com/robaa12/goorder-backend/internal/modules/update/repository"
	updateService "github.com/robaa12/goorder-backend/internal/modules/update/service"
	"github.com/robaa12/goorder-backend/internal/modules/user"
	userhandlers "github.com/robaa12/goorder-backend/internal/modules/user/handlers"
	userRepo "github.com/robaa12/goorder-backend/internal/modules/user/repository"
	userservice "github.com/robaa12/goorder-backend/internal/modules/user/service"
	walletHandlers "github.com/robaa12/goorder-backend/internal/modules/wallet/handlers"
	walletRepository "github.com/robaa12/goorder-backend/internal/modules/wallet/repository"
	walletService "github.com/robaa12/goorder-backend/internal/modules/wallet/service"
	zoneHandlers "github.com/robaa12/goorder-backend/internal/modules/zones/handlers"
	zoneRepository "github.com/robaa12/goorder-backend/internal/modules/zones/repository"
	zoneService "github.com/robaa12/goorder-backend/internal/modules/zones/service"
	"github.com/robaa12/goorder-backend/internal/pkg/bunny"
	"github.com/robaa12/goorder-backend/internal/pkg/cache"
	"github.com/robaa12/goorder-backend/internal/pkg/email"
	"github.com/robaa12/goorder-backend/internal/pkg/fcm"
	"github.com/robaa12/goorder-backend/internal/pkg/i18n"
	"github.com/robaa12/goorder-backend/internal/pkg/jwt"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
	"github.com/robaa12/goorder-backend/internal/pkg/oauth"
	paymobService "github.com/robaa12/goorder-backend/internal/pkg/paymob"
	"github.com/robaa12/goorder-backend/internal/pkg/sms"
	"github.com/robaa12/goorder-backend/internal/seed"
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

	if cfg.Server.Environment == "production" || cfg.Server.Environment == "prod" {
		if cfg.Email.SMTPHost == "" {
			errs = append(errs, "SMTP_HOST must be set in production")
		}
		if cfg.Email.SMTPPort <= 0 {
			errs = append(errs, "SMTP_PORT must be set to a valid port in production")
		}
		if cfg.Email.SMTPUser == "" {
			errs = append(errs, "SMTP_USER must be set in production")
		}
		if cfg.Email.SMTPPassword == "" {
			errs = append(errs, "SMTP_PASSWORD must be set in production")
		}
	}

	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "CONFIG ERROR: %s\n", e)
		}
		os.Exit(1)
	}
}

func main() {
	// Root context — cancelled on graceful shutdown to stop background goroutines.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// Initialize logger early so validation/startup failures are visible.
	logger.InitLogger(cfg.Server.Environment)
	logger.Info("Starting GoOrder Backend API")

	// Validate critical configuration values before starting
	validateConfig(cfg)
	if err := cfg.Validate(); err != nil {
		logger.Fatal(err, "Invalid configuration")
	}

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

	db := database.GetDB()
	logger.Info("Database schema migrations are managed by goose (runtime AutoMigrate disabled)")

	// Seed translations from locale JSON files (upsert — safe to re-run)
	localesDir := localesPath()
	if err := i18n.SeedTranslations(db, localesDir); err != nil {
		logger.Error(err, "Failed to seed translations (non-fatal)")
	}

	// Seed admin user from ADMIN_EMAIL / ADMIN_PASSWORD env vars (idempotent)
	seed.SeedAdmin(db)

	// Load translation cache into memory
	if err := i18n.Init(db); err != nil {
		logger.Error(err, "Failed to init i18n cache (non-fatal)")
	}

	// Start background reload every 60 seconds
	i18n.StartBackgroundReload(ctx, db, 60*time.Second)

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
		BodyLimit:    20 * 1024 * 1024, // 20MB for multipart file uploads
	})

	// Middleware
	app.Use(recover.New())
	app.Use(middleware.RequestLogger())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.App.FrontendURL,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Client-Type,X-Request-ID",
		ExposeHeaders:    "X-Request-ID",
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Routes
	setupRoutes(ctx, app, cfg, redisClient)

	// Start server in a goroutine
	go func() {
		addr := fmt.Sprintf(":%s", cfg.Server.Port)
		logger.Info(fmt.Sprintf("Server starting on %s", addr))
		if err := app.Listen(addr); err != nil {
			logger.Fatal(err, "Failed to start server")
		}
	}()

	// Graceful shutdown (cancel root ctx to stop background goroutines)
	gracefulShutdown(app, redisClient, cancel)
}

// localesPath returns the absolute path to the i18n locale JSON files.
// It resolves relative to the binary's source directory so it works both
// when running via `go run` and when running the compiled binary from repo root.
func localesPath() string {
	// Try the path relative to the repository root first (works for `make run` / Docker).
	if _, err := os.Stat("internal/modules/i18n/locales"); err == nil {
		return "internal/modules/i18n/locales"
	}
	// Fallback: derive from caller's source file location (works for `go test`).
	_, filename, _, ok := runtimeCallerZero()
	if ok {
		base := filepath.Dir(filepath.Dir(filepath.Dir(filename)))
		candidate := filepath.Join(base, "internal", "modules", "i18n", "locales")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return "internal/modules/i18n/locales"
}

// runtimeCallerZero wraps runtime.Caller(0) to allow localesPath to be tested.
func runtimeCallerZero() (uintptr, string, int, bool) {
	return runtime.Caller(2)
}

// webDistDir returns the absolute path to the web/dist directory.
func webDistDir() string {
	if _, err := os.Stat("web/dist"); err == nil {
		abs, _ := filepath.Abs("web/dist")
		return abs
	}
	// Fallback: resolve relative to this source file's location
	_, filename, _, ok := runtime.Caller(0)
	if ok {
		base := filepath.Dir(filepath.Dir(filepath.Dir(filename)))
		candidate := filepath.Join(base, "web", "dist")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	abs, _ := filepath.Abs("web/dist")
	return abs
}

// setupRoutes configures all application routes
func setupRoutes(ctx context.Context, app *fiber.App, cfg *config.Config, redisClient *cache.RedisClient) {
	// Get database instance
	db := database.GetDB()

	// Initialize JWT manager
	jwtManager, err := jwt.NewJWTManager(&cfg.JWT)
	if err != nil {
		logger.Fatal(err, "Failed to initialize JWT manager")
	}

	// Initialize repositories
	verificationRepository := authRepo.NewVerificationRepository(db)
	userRepository := userRepo.NewUserRepository(db, verificationRepository)
	sessionRepository := userRepo.NewSessionRepository(db)
	oauthRepository := userRepo.NewOAuthRepository(db)
	preferenceRepository := i18nRepo.NewPreferenceRepository(db)
	translationRepository := i18nRepo.NewTranslationRepository(db)

	bunnySvc, err := bunny.NewBunnyService(&cfg.Bunny)
	if err != nil {
		logger.Fatal(err, "Failed to initialize Bunny service")
	}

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
	appleProvider := oauth.NewAppleOAuth(
		cfg.OAuth.Apple.ClientID,
		cfg.OAuth.Apple.TeamID,
		cfg.OAuth.Apple.KeyID,
		cfg.OAuth.Apple.PrivateKey,
		cfg.OAuth.Apple.RedirectURL,
	)

	// Initialize services
	emailService := email.NewEmailService(&cfg.Email)
	smsService := sms.NewSMSService(&cfg.SMS)
	authSvc := authService.NewAuthService(userRepository, sessionRepository, verificationRepository, jwtManager, emailService, smsService)
	googleAllowedAudiences := []string{cfg.OAuth.Google.ClientID}
	googleAllowedAudiences = append(googleAllowedAudiences, cfg.OAuth.Google.MobileClientIDs...)
	oauthSvc := authService.NewOAuthService(
		userRepository,
		oauthRepository,
		authSvc,
		redisClient,
		googleProvider,
		facebookProvider,
		appleProvider,
		googleAllowedAudiences,
	)
	preferenceSvc := i18nService.NewPreferenceService(preferenceRepository)
	translationSvc := i18nService.NewTranslationService(translationRepository)
	// Wallet repository — initialized here (before userSvc) so ListUsers can attach wallet IDs
	walletRepo := walletRepository.NewWalletRepository(db)
	userSvc := userservice.NewUserService(userRepository, sessionRepository, bunnySvc, jwtManager, walletRepo)

	// Initialize handlers
	authHandler := authHandlers.NewAuthHandler(authSvc)
	oauthHandler := authHandlers.NewOAuthHandler(oauthSvc)
	preferenceHandler := i18nHandlers.NewPreferenceHandler(preferenceSvc)
	translationHandler := i18nHandlers.NewTranslationHandler(translationSvc)
	userHandler := userhandlers.NewUserHandler(userSvc)

	// Convenience alias for auth middleware (used in multiple route groups)
	authMW := middleware.AuthMiddleware(jwtManager, userRepository, sessionRepository)
	// Optional auth: populates role/userID from Bearer token if present, but does not reject anonymous requests.
	// Used on public endpoints that behave differently for authenticated store owners / admins.
	optionalAuthMW := middleware.OptionalAuthMiddleware(jwtManager, userRepository, sessionRepository)

	// Rate limiters
	authRateLimit := middleware.RateLimiter(20, time.Minute)  // 20 req/min for auth endpoints
	oauthRateLimit := middleware.RateLimiter(10, time.Minute) // 10 req/min for OAuth endpoints

	// Global i18n middleware: resolves lang from ?lang= query param, Accept-Language
	// header, or falls back to "en". Preference-based resolution (step 3) is handled
	// separately by PreferenceLanguageMiddleware on authenticated route groups, because
	// the global middleware runs before AuthMiddleware sets c.Locals("userID").
	app.Use(middleware.I18nMiddleware(nil))

	// Convenience alias: applied on every authenticated route group so that users who
	// set a language preference automatically get responses in their preferred language
	// when no explicit ?lang= or Accept-Language is present.
	prefLang := middleware.PreferenceLanguageMiddleware(preferenceRepository)

	// API v1 routes
	v1 := app.Group("/api/v1")

	// Swagger UI (conditionally compiled via build tags)
	setupSwagger(app)

	// Health check endpoint
	v1.Get("/health", healthCheckHandler)

	// Auth routes (public) — rate limited
	auth := v1.Group("/auth", authRateLimit)
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/forgot-password", authHandler.ForgotPassword)
	auth.Post("/reset-password", authHandler.ResetPassword)
	auth.Post("/verify-otp", authHandler.VerifyOTP)
	auth.Post("/resend-otp", authHandler.ResendOTP)
	auth.Post("/refresh", authHandler.RefreshToken)

	// OAuth routes (public) — rate limited
	oauthGroup := auth.Group("/oauth", oauthRateLimit)
	oauthGroup.Get("/google", oauthHandler.GoogleAuth)
	oauthGroup.Get("/google/callback", oauthHandler.GoogleCallback)
	oauthGroup.Get("/facebook", oauthHandler.FacebookAuth)
	oauthGroup.Get("/facebook/callback", oauthHandler.FacebookCallback)
	oauthGroup.Get("/apple", oauthHandler.AppleAuth)
	oauthGroup.Post("/apple/callback", oauthHandler.AppleCallback)
	oauthGroup.Post("/apple/verify", oauthHandler.AppleMobileVerify)
	oauthGroup.Post("/google/verify", oauthHandler.VerifyGoogleMobile)

	// OAuth link (protected)
	oauthProtected := auth.Group("/oauth", authMW, prefLang)
	oauthProtected.Post("/link", oauthHandler.LinkProvider)

	// Auth routes (protected)
	authProtected := v1.Group("/auth", authMW, prefLang)
	authProtected.Post("/logout", authHandler.Logout)
	authProtected.Post("/change-password", authHandler.ChangePassword)
	authProtected.Get("/sessions", authHandler.GetSessions)
	authProtected.Delete("/sessions/:id", authHandler.RevokeSession)

	// User routes (authenticated)
	users := v1.Group("/users", authMW, prefLang)
	users.Get("/preferences", preferenceHandler.GetPreference)
	users.Put("/preferences", preferenceHandler.UpdatePreference)

	user.SetupUserRoutes(users, userHandler)
	// Categories
	categoryRepo := categoryRepository.NewCategoryRepository(db)
	categorySvc := categoryService.NewCategoryService(categoryRepo)
	categoryHandler := categoryHandlers.NewCategoryHandler(categorySvc, bunnySvc)

	// Public category routes — I18nMiddleware already applied globally
	categories := v1.Group("/categories")
	categories.Get("", categoryHandler.List)
	categories.Get("/used", categoryHandler.ListUsed)
	// Export must be registered BEFORE /:identifier to prevent route collision
	categories.Get("/export", authMW, prefLang, middleware.RequireAdmin(), categoryHandler.ExportCSV)
	categories.Get("/:identifier", categoryHandler.GetByID)

	// Admin-only category routes
	categoriesAdmin := v1.Group("/categories",
		authMW,
		prefLang,
		middleware.RequireAdmin(),
	)
	categoriesAdmin.Post("", categoryHandler.Create)
	categoriesAdmin.Put("/:id", categoryHandler.Update)
	categoriesAdmin.Delete("/:id", categoryHandler.Delete)

	// Cities
	cityRepo := cityRepository.NewCityRepository(db)
	citySvc := cityService.NewCityService(cityRepo)
	cityHandler := cityHandlers.NewCityHandler(citySvc, bunnySvc)
	bannerRepo := bannerRepository.NewBannerRepository(db)
	bannerCityChecker := bannerService.NewCityExistenceChecker(cityRepo)
	bannerSvc := bannerService.NewBannerService(bannerRepo, bunnySvc, bannerCityChecker)
	bannerHandler := bannerHandlers.NewBannerHandler(bannerSvc, bunnySvc)

	// Zones
	zoneRepo := zoneRepository.NewZoneRepository(db)
	zoneSvc := zoneService.NewZoneService(zoneRepo, cityRepo, categoryRepo)
	zoneHandler := zoneHandlers.NewZoneHandler(zoneSvc)

	// Public city routes — delivery-check MUST be registered before /:id
	cityRoutes := v1.Group("/cities")
	cityRoutes.Get("/delivery-check", cityHandler.DeliveryCheck)
	cityRoutes.Get("", cityHandler.List)
	cityRoutes.Get("/:id", cityHandler.GetByID)

	cityBannerRoutes := v1.Group("/cities/:city_id/banners")
	cityBannerRoutes.Get("", bannerHandler.ListCityActive)
	// Public zone routes
	zones := v1.Group("/zones")
	zones.Get("", zoneHandler.List)
	zones.Get("/:id", zoneHandler.GetByID)

	// Admin zone routes
	adminZone := v1.Group("/zones",
		authMW,
		prefLang,
		middleware.RequireAdmin(),
	)
	adminZone.Post("", zoneHandler.Create)
	adminZone.Put("/:id", zoneHandler.Update)
	adminZone.Delete("/:id", zoneHandler.Delete)

	adminZoneDedicated := v1.Group("/admin/zones",
		authMW,
		prefLang,
		middleware.RequireAdmin(),
	)
	adminZoneDedicated.Get("/:id", zoneHandler.AdminGetByID)

	// Admin zone routes
	// adminZone := v1.Group("/zones",
	// 	authMW,
	// 	prefLang,
	// 	middleware.RequireAdmin(),
	// )
	// adminZone.Put("/:id", zoneHandler.Update)

	// Admin city routes
	adminCity := v1.Group("/cities",
		authMW,
		prefLang,
		middleware.RequireAdmin(),
	)
	adminCity.Post("", cityHandler.Create)
	adminCity.Put("/:id", cityHandler.Update)
	adminCity.Delete("/:id", cityHandler.Delete)

	adminBanners := v1.Group("/admin/banners",
		authMW,
		prefLang,
		middleware.RequireAdmin(),
	)
	adminBanners.Post("", bannerHandler.Create)
	adminBanners.Get("", bannerHandler.ListAdmin)
	adminBanners.Get("/:id", bannerHandler.GetByID)
	adminBanners.Put("/:id", bannerHandler.Update)
	adminBanners.Delete("/:id", bannerHandler.Delete)

	// Driver profile (admin-managed)
	driverRepo := driverRepository.NewDriverRepository(db)
	driverSvc := driverService.NewDriverService(driverRepo, userRepository, userRepository, bunnySvc)
	adminDriverHandler := adminDriverHandlers.NewAdminDriverHandler(driverSvc, userSvc)

	adminDrivers := v1.Group("/admin/drivers",
		authMW,
		prefLang,
		middleware.RequireAdmin(),
	)
	drivers := v1.Group("/drivers",
		authMW,
		prefLang,
		middleware.RequireAdminOrStoreOwner(),
	)
	drivers.Get("", adminDriverHandler.ListDrivers)
	adminDrivers.Get("/:driverId/profile", adminDriverHandler.GetDriverProfile)
	adminDrivers.Put("/:driverId/profile", adminDriverHandler.UpdateDriverProfile)

	// Public driver registration (no auth)
	publicDriverHandler := driverHandlers.NewPublicDriverHandler(userRepository, driverRepo)
	driversPublic := v1.Group("/drivers")
	driversPublic.Post("/register", publicDriverHandler.Register)

	// Driver self-service routes
	driverStatusHandler := driverHandlers.NewDriverStatusHandler(driverSvc)

	driverRoutes := v1.Group("/driver",
		authMW,
		prefLang,
		middleware.RequireDriver(),
	)
	driverRoutes.Patch("/status", driverStatusHandler.UpdateStatus)
	// Stores
	storeRepo := storeRepository.NewStoreRepository(db)
	favoriteRepo := favoriteRepository.NewFavoriteRepository(db)
	userServiceAdapter := storeService.NewUserServiceAdapter(userRepository)
	imageStoreSvc := storeService.NewImageService(bunnySvc)
	adminStoreSvc := storeService.NewAdminStoreService(storeRepo, categorySvc, cityRepo, zoneRepo, userServiceAdapter, imageStoreSvc)
	ownerStoreSvc := storeService.NewOwnerStoreService(storeRepo, categorySvc, cityRepo, zoneRepo, userServiceAdapter, imageStoreSvc)
	publicStoreSvc := storeService.NewPublicStoreService(storeRepo, categorySvc, cityRepo, zoneRepo, userServiceAdapter, imageStoreSvc, favoriteRepo)

	publicStoreHandler := storeHandlers.NewPublicHandler(publicStoreSvc)
	storeOwnerHandler := storeHandlers.NewStoreOwnerHandler(ownerStoreSvc, imageStoreSvc)
	adminStoreHandler := storeHandlers.NewAdminHandler(adminStoreSvc, imageStoreSvc)

	// Wallet module wiring — MUST be initialized before store routes so
	// /my-wallet can be registered in the stores group before /:id
	walletSvc := walletService.NewWalletService(db, walletRepo, storeRepo, cityRepo, userRepository)
	walletHandler := walletHandlers.NewWalletHandler(walletSvc)

	// Review module wiring - MUST be registered BEFORE mall routes
	// because RegisterMallRoutes creates a Group("/malls", auth, ...) which applies
	// auth middleware to ALL /malls/* routes via Use() internally in Fiber v2.
	// By registering review routes first, the public GET /malls/:mall_id/reviews
	// route is matched before the Use middleware runs.
	reviewRepo := reviewRepository.NewReviewRepository(db)
	reviewSvc := reviewService.NewReviewService(reviewRepo, storeRepo, userRepository)
	reviewHandler := reviewHandlers.NewReviewHandler(reviewSvc)
	reviewHandlers.RegisterReviewRoutes(v1, authMW, prefLang, reviewHandler)

	mallsRepo := mallRepository.NewMallRepository(db)
	mallsSvc := mallService.NewMallService(mallsRepo, categorySvc, zoneRepo, favoriteRepo)
	mallsHandler := mallHandlers.NewMallHandler(mallsSvc, imageStoreSvc)
	mallHandlers.RegisterMallRoutes(v1, authMW, optionalAuthMW, prefLang, middleware.RequireAdmin(), mallsHandler)
	activitiesRepo := activityRepository.NewActivityRepository(db)
	activitiesSvc := activityService.NewActivityService(activitiesRepo, cityRepo, zoneRepo)
	activitiesHandler := activityHandlers.NewActivityHandler(activitiesSvc, imageStoreSvc)
	activityHandlers.RegisterActivityRoutes(v1, authMW, prefLang, middleware.RequireAdmin(), activitiesHandler)

	offerRepo := offersRepository.NewOfferRepository(db)
	menuRepo := menuRepository.NewGORMMenuRepository(db)
	menuBaseSvc := menuService.NewMenuServiceBase(menuRepo, categorySvc, bunnySvc)
	adminMenuSvc := menuService.NewAdminMenuService(menuBaseSvc)
	ownerMenuSvc := menuService.NewOwnerMenuService(menuBaseSvc)
	publicMenuSvc := menuService.NewPublicMenuService(menuBaseSvc, offerRepo)
	menuHandler := menuHandlers.NewMenuHandler(adminMenuSvc, ownerMenuSvc, publicMenuSvc, bunnySvc)

	cartRepo := cartRepository.NewCartRepository(db)
	promotionRepository := promotionsRepo.NewPromotionsRepository(db)
	offerBenefitRepository := promotionsRepo.NewOfferBenefitRepository(db)
	bundleRepository := promotionsRepo.NewBundleRepository(db)
	voucherRepository := promotionsRepo.NewVoucherRepository(db)

	cartPromotionSvc := cartService.NewPromotionService(
		db,
		cartRepo,
		cartService.NewCartPromotionService(
			promotionRepository,
			promotionRepository,
			offerBenefitRepository,
			bundleRepository,
			voucherRepository,
		),
	)

	// Cart module - initialized after offers module (needs offerRepo)
	var cartSvc cartService.CartService

	// Notifications module
	notifRepo := notificationRepo.NewNotificationRepository(db)
	fcmTokenRepo := userRepo.NewFCMTokenRepository(db)
	fcmCfg := &fcm.FirebaseConfig{
		ServiceAccount: cfg.Firebase.ServiceAccount,
	}
	fcmClient := fcm.NewClient(fcmCfg)
	notifSvc := notificationSvc.NewNotificationService(notifRepo, fcmClient, fcmTokenRepo)
	notifHandler := notifHandlerSvc.NewNotificationHandler(notifSvc)
	notifHandlerSvc.RegisterNotificationRoutes(v1, authMW, notifHandler)

	// Order module placeholder - initialized after offers service is available

	// Favorites module
	favoriteSvc := favoriteService.NewFavoriteService(favoriteRepo)
	favoriteHandler := favoriteHandlers.NewFavoriteHandler(favoriteSvc)
	favoriteHandlers.RegisterFavoriteRoutes(v1, authMW, favoriteHandler)

	// Analytics module
	analyticsRepo := analyticsRepository.NewAnalyticsRepository(db)
	storeRepoAdapter := &storeRepoAdapter{repo: storeRepo}
	analyticsSvc := analyticsService.NewAnalyticsService(analyticsRepo, storeRepoAdapter)
	analyticsHandler := analyticsHandlers.NewAnalyticsHandler(analyticsSvc)
	analyticsHandlers.RegisterAnalyticsRoutes(v1.Group(""), authMW, middleware.RequireAdmin(), middleware.RequireAdminOrStoreOwner(), analyticsHandler)

	// In Fiber v2, Group(prefix, handlers...) calls app.Use(prefix, handlers...) internally.
	// This means any authenticated group on /stores registers its middleware as a Use handler
	// for ALL subsequent /stores/* requests — including routes added on other groups later.
	// Fix: register every GET route on the plain `stores` group BEFORE creating any
	// authenticated group, so those routes are matched before the Use middleware runs.
	// Static paths (/my-store) must appear before the parametric (/:id) to match first.
	stores := v1.Group("/stores")
	stores.Get("", optionalAuthMW, prefLang, publicStoreHandler.ListStores)
	stores.Get("/my-store", authMW, prefLang, middleware.RequireStoreOwner(), storeOwnerHandler.GetMyStore)
	stores.Get("/my-store/status-reason", authMW, prefLang, middleware.RequireStoreOwner(), storeOwnerHandler.GetStatusReason)
	stores.Get("/my-wallet", authMW, prefLang, walletHandler.GetMyWallet)
	stores.Get("/:id", optionalAuthMW, prefLang, publicStoreHandler.GetStoreByID)
	stores.Get("/:store_id/menu-items", optionalAuthMW, prefLang, menuHandler.List)
	stores.Get("/:store_id/menu-items/:id/edit", authMW, prefLang, middleware.RequireStoreOwner(), menuHandler.GetByIDForEdit)
	stores.Get("/:store_id/menu-items/:id", menuHandler.GetByID)
	stores.Get("/:store_id/menu", menuHandler.GetStoreSectionedMenu)

	// Store owner routes (authenticated + store_owner role) — non-GET only.
	// GET routes are handled above to avoid Use-middleware leakage.
	storeOwner := v1.Group("/stores",
		authMW,
		prefLang,
		middleware.RequireStoreOwner(),
	)
	storeOwner.Post("", storeOwnerHandler.CreateStore)
	storeOwner.Put("/my-store", storeOwnerHandler.UpdateStore)
	storeOwner.Post("/:id/upload-image", storeOwnerHandler.UploadImage)
	storeOwner.Post("/gallery-images", storeOwnerHandler.UploadGalleryImage)
	storeOwner.Delete("/gallery-images/:image_id", storeOwnerHandler.DeleteGalleryImage)
	storeOwner.Patch("/gallery-images/:image_id/sort-order", storeOwnerHandler.UpdateGalleryImageSortOrder)
	storeOwner.Post("/social-links", storeOwnerHandler.CreateSocialLink)
	storeOwner.Put("/social-links/:link_id", storeOwnerHandler.UpdateSocialLink)
	storeOwner.Delete("/social-links/:link_id", storeOwnerHandler.DeleteSocialLink)
	storeOwner.Delete("/:id", storeOwnerHandler.DeleteStore)

	storeOwner.Patch("/:store_id/menu-items/bulk-toggle", menuHandler.BulkToggle)
	storeOwner.Patch("/:store_id/menu-items/reorder", menuHandler.Reorder)
	storeOwner.Patch("/:store_id/menu-items/:id/toggle", menuHandler.Toggle)
	storeOwner.Post("/:store_id/menu-items", menuHandler.Create)
	storeOwner.Put("/:store_id/menu-items/:id", menuHandler.Update)
	storeOwner.Delete("/:store_id/menu-items/:id", menuHandler.Delete)

	// Shared store routes — accessible by both store_owner and admin
	storeShared := v1.Group("/stores",
		authMW,
		prefLang,
		middleware.RequireAdminOrStoreOwner(),
	)
	storeShared.Patch("/:id/toggle-open", storeOwnerHandler.ToggleOpen)

	menuItems := v1.Group("/menu-items",
		authMW,
		prefLang,
		middleware.RequireStoreOwner(),
	)
	menuItems.Post("/upload-image", menuHandler.UploadImage)

	// Admin store routes (authenticated + admin role)
	adminStore := v1.Group("/admin/stores",
		authMW,
		prefLang,
		middleware.RequireAdmin(),
	)
	adminStore.Get("", adminStoreHandler.ListStores)
	adminStore.Post("", adminStoreHandler.CreateStore)
	adminStore.Get("/:id", adminStoreHandler.AdminGetStore)
	adminStore.Put("/:id", adminStoreHandler.AdminUpdateStore)
	adminStore.Get("/:store_id/wallet", walletHandler.AdminGetWalletByStoreID)
	adminStore.Patch("/:id/status", adminStoreHandler.UpdateStoreStatus)
	adminStore.Patch("/:id/featured", adminStoreHandler.ToggleFeatured)
	adminStore.Get("/:id/status-reason", adminStoreHandler.GetStoreStatusReason)

	adminStore.Get("/:store_id/menu-items", menuHandler.AdminList)

	// Catalog import routes (admin only)
	catalogImportRepo := catalogimportRepo.NewImportRepository(db)
	categorySlugLookup := &categorySlugAdapter{repo: categoryRepo}
	catalogImportSvc := catalogimportService.NewImportService(catalogImportRepo, categorySlugLookup, bunnySvc, db)
	catalogImportHandler := catalogimportHandlers.NewImportHandler(catalogImportSvc)

	adminStore.Post("/:store_id/catalog/import", catalogImportHandler.Import)

	// Template download route (admin only)
	templateSvc := catalogimportService.NewTemplateService()
	templateRateLimiter := catalogimportService.NewRateLimiter()
	templateHandler := catalogimportHandlers.NewTemplateHandler(templateSvc, templateRateLimiter)
	adminStore.Get("/catalog/import/templates", templateHandler.DownloadTemplates)

	adminMenu := v1.Group("/admin/menu-items",
		authMW,
		prefLang,
		middleware.RequireAdmin(),
	)
	adminMenu.Delete("/:id", menuHandler.AdminDelete)

	// Translation admin routes (admin only)
	translations := v1.Group("/translations",
		authMW,
		prefLang,
		middleware.RequireAdmin(),
	)
	translations.Get("", translationHandler.ListTranslations)
	translations.Post("", translationHandler.CreateTranslation)
	translations.Put("/:key", translationHandler.UpdateTranslation)
	translations.Delete("/:key", translationHandler.DeleteTranslation)

	promotionCoreService := promotionsService.NewPromotionsService(promotionRepository)
	ownershipPolicyService := promotionsService.NewOwnershipPolicyService()
	promotionManagementService := promotionsService.NewCampaignManagementService(
		promotionCoreService,
		promotionRepository,
		offerBenefitRepository,
		bundleRepository,
		voucherRepository,
		ownershipPolicyService,
	)
	promotionLifecycleService := promotionsService.NewCampaignLifecycleService(promotionCoreService)
	promotionConflictService := promotionsService.NewConflictResolutionService()
	voucherService := promotionsService.NewVoucherService()
	promotionEvaluationService := promotionsService.NewCheckoutEvaluationService(
		promotionRepository,
		promotionRepository,
		offerBenefitRepository,
		bundleRepository,
		voucherRepository,
		voucherService,
		promotionConflictService,
	)
	promotionCommitService := promotionsService.NewRedemptionCommitService(
		promotionRepository,
		promotionRepository,
		voucherRepository,
	)
	promotionPerformanceService := promotionsService.NewPerformanceService(promotionRepository)
	promotionManagementHandler := promotionsHandlers.NewCampaignManagementHandler(promotionManagementService)
	promotionLifecycleHandler := promotionsHandlers.NewCampaignLifecycleHandler(promotionLifecycleService)
	promotionEvaluationHandler := promotionsHandlers.NewCheckoutEvaluationHandler(promotionEvaluationService)
	promotionCommitHandler := promotionsHandlers.NewCheckoutCommitHandler(promotionCommitService)
	promotionPerformanceHandler := promotionsHandlers.NewPerformanceHandler(promotionPerformanceService)
	offerCouponRepo := offersRepository.NewOfferCouponRepository(db)
	offerBundleItemRepo := offersRepository.NewBundleItemRepository(db)
	offerDiscountProductRepo := offersRepository.NewDiscountProductRepository(db)
	offerUsageRepo := offersRepository.NewOfferUsageRepository(db)
	offerService := offersService.NewOfferService(offerRepo, offerCouponRepo, offerBundleItemRepo, offerDiscountProductRepo, storeRepo, offerUsageRepo, cartRepo, menuRepo)
	offerHandler := offersHandlers.NewOfferHandler(offerService, bunnySvc)
	publicOfferHandler := offersHandlers.NewPublicOfferHandler(offerService)

	cartSvc = cartService.NewCartService(cartRepo, menuRepo, offerRepo, cartPromotionSvc)
	cartHandler := cartHandlers.NewCartHandler(cartSvc, cartPromotionSvc)
	cartHandlers.RegisterCartRoutes(v1, authMW, prefLang, cartHandler)

	// Order module
	orderRepo := orderRepository.NewOrderRepository(db)
	paymobSvc := paymobService.NewPaymobService(&cfg.PayMob)
	// Wallet module wiring
	// Admin wallet routes
	adminWallets := v1.Group("/admin/wallets", authMW, prefLang, middleware.RequireAdmin())
	adminWallets.Get("", walletHandler.AdminListWallets)
	adminWallets.Get("/:id", walletHandler.AdminGetWalletByID)
	adminWallets.Post("/:id/credit", walletHandler.AdminCreditWallet)
	orderSvc := orderService.NewOrderService(db, orderRepo, cartRepo, userRepository, storeRepo, driverRepo, paymobSvc, notifSvc, walletSvc, offerService, offerRepo, offerUsageRepo)
	orderHandler := orderHandlers.NewOrderHandler(orderSvc)
	orderHandlers.RegisterOrderRoutes(v1, authMW, prefLang, orderHandler)
	orderHandlers.RegisterWebhookRoutes(v1, orderHandler)

	// Update module
	// Register public update routes before any empty-prefix authenticated groups.
	// In Fiber, Group("", handlers...) behaves like Use and can affect subsequently
	// registered routes.
	updateRepo := updateRepository.NewUpdateRepository(db)
	updateSvc := updateService.NewUpdateService(updateRepo)
	updateHandler := updateHandlers.NewUpdateHandler(updateSvc)
	updateModule.SetupUpdateRoutes(v1, updateHandler, authMW)

	publicOffers := v1.Group("/public/offers")
	publicOffers.Get("", optionalAuthMW, prefLang, publicOfferHandler.ListActiveOffers)
	publicOffers.Get("/:id", optionalAuthMW, prefLang, publicOfferHandler.GetActiveOfferByID)

	offersHandlers.RegisterOfferRoutes(v1, authMW, prefLang, offerHandler)

	promotionsAdmin := v1.Group("",
		authMW,
		prefLang,
		middleware.RequireAdminOrStoreOwner(),
	)
	promotionsHandlers.RegisterPromotionRoutes(
		promotionsAdmin,
		promotionManagementHandler,
		promotionLifecycleHandler,
		promotionEvaluationHandler,
		promotionCommitHandler,
		promotionPerformanceHandler,
	)

	// Serve React frontend static files
	webDistPath := webDistDir()
	app.Static("/", webDistPath)
	// SPA fallback: unmatched routes return index.html
	app.Get("/*", func(c *fiber.Ctx) error {
		return c.SendFile(filepath.Join(webDistPath, "index.html"))
	})

	// Background: clean up expired sessions every hour
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				count, err := sessionRepository.DeleteExpired()
				if err != nil {
					logger.Error(err, "Failed to clean up expired sessions")
				} else if count > 0 {
					logger.Info(fmt.Sprintf("Cleaned up %d expired sessions", count))
				}
			}
		}
	}()
}

// healthCheckHandler handles health check requests
// @Summary Health check
// @Description Check the health status of the API and database connection
// @Tags system
// @Produce json
// @Success 200 {object} responses.Response "Service is healthy"
// @Failure 503 {object} responses.Response "Service unavailable - database connection failed"
// @Router /api/v1/health [get]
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

// categorySlugAdapter wraps CategoryRepository to match the CategoryLookup interface.
type categorySlugAdapter struct {
	repo categoryRepository.CategoryRepository
}

func (a *categorySlugAdapter) SlugExists(ctx context.Context, slug string) (bool, error) {
	return a.repo.SlugExists(ctx, slug, nil)
}

func (a *categorySlugAdapter) GetIDBySlug(ctx context.Context, slug string) (uuid.UUID, error) {
	cat, err := a.repo.GetBySlug(ctx, slug)
	if err != nil {
		return uuid.Nil, fmt.Errorf("category slug '%s' not found: %w", slug, err)
	}
	return cat.ID, nil
}

// errorHandler is a custom error handler for Fiber
func errorHandler(c *fiber.Ctx, err error) error {
	// Validation errors are already written to the response by ValidateRequest /
	// ValidateRequestI18n — nothing to do here.
	if err == validators.ErrValidationHandled {
		return nil
	}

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

// gracefulShutdown handles graceful shutdown of the application.
// cancelRoot cancels the root context, stopping background goroutines (e.g. i18n reload).
func gracefulShutdown(app *fiber.App, redisClient *cache.RedisClient, cancelRoot context.CancelFunc) {
	// Create channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Block until signal is received
	<-quit
	logger.Info("Shutting down server gracefully...")

	// Cancel root context to stop background goroutines
	cancelRoot()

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

type storeRepoAdapter struct {
	repo storeRepository.StoreRepository
}

func (a *storeRepoAdapter) GetByID(ctx context.Context, id uuid.UUID) (*storemodels.Store, error) {
	return a.repo.GetByID(ctx, id)
}

func (a *storeRepoAdapter) GetByOwnerID(ctx context.Context, ownerID uuid.UUID) (*storemodels.Store, error) {
	return a.repo.GetByOwnerID(ctx, ownerID)
}
