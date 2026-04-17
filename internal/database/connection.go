package database

import (
	"fmt"
	"time"

	"github.com/robaa12/goorder-backend/internal/config"
	authModels "github.com/robaa12/goorder-backend/internal/modules/auth/models"
	categoryModels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
	cityModels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	driverModels "github.com/robaa12/goorder-backend/internal/modules/driver/models"
	i18nModels "github.com/robaa12/goorder-backend/internal/modules/i18n/models"
	promotionModels "github.com/robaa12/goorder-backend/internal/modules/promotion/models"
	storeModels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Connect establishes a connection to the PostgreSQL database
func Connect(cfg *config.DatabaseConfig) error {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		cfg.Host,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.Port,
		cfg.SSLMode,
		cfg.TimeZone,
	)

	// Set GORM logger level
	var logLevel logger.LogLevel
	switch cfg.LogLevel {
	case "silent":
		logLevel = logger.Silent
	case "error":
		logLevel = logger.Error
	case "warn":
		logLevel = logger.Warn
	case "info":
		logLevel = logger.Info
	default:
		logLevel = logger.Info
	}

	// Open database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                 logger.Default.LogMode(logLevel),
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying sql.DB to configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Minute)

	DB = db
	return nil
}

// Migrate runs AutoMigrate for all registered models.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&userModels.User{},
		&userModels.Address{},
		&userModels.UserSession{},
		&authModels.OAuthProvider{},
		&i18nModels.Translation{},
		&i18nModels.UserPreference{},
		&categoryModels.Category{},
		&categoryModels.CategoryTranslation{},
		&cityModels.City{},
		&cityModels.CityTranslation{},
		&driverModels.DriverProfile{},
		&storeModels.Store{},
		&storeModels.StoreTranslation{},
		&promotionModels.Campaign{},
		&promotionModels.CampaignTranslation{},
		&promotionModels.CampaignCode{},
		&promotionModels.CampaignItem{},
		&promotionModels.CampaignAdmin{},
	); err != nil {
		return err
	}

	// Drop the legacy refresh_token column from users table (now managed via user_sessions)
	if db.Migrator().HasColumn(&userModels.User{}, "refresh_token") {
		_ = db.Migrator().DropColumn(&userModels.User{}, "refresh_token")
	}

	return nil
}

// Close closes the database connection
func Close() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return fmt.Errorf("failed to get database instance: %w", err)
		}
		return sqlDB.Close()
	}
	return nil
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}

// Ping checks if the database connection is alive
func Ping() error {
	if DB == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	return sqlDB.Ping()
}
