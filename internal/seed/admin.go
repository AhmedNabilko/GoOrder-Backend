package seed

import (
	"os"

	"gorm.io/gorm"

	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"github.com/robaa12/goorder-backend/internal/pkg/hash"
	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

func SeedAdmin(db *gorm.DB) {
	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminPassword := os.Getenv("ADMIN_PASSWORD")

	if adminEmail == "" || adminPassword == "" {
		logger.Info("ADMIN_EMAIL or ADMIN_PASSWORD not set, skipping admin seed")
		return
	}

	var count int64
	if err := db.Model(&usermodels.User{}).Where("role = ?", usermodels.RoleAdmin).Count(&count).Error; err != nil {
		logger.Error(err, "Failed to check for existing admin")
		return
	}
	if count > 0 {
		logger.Info("Admin user already exists, skipping admin seed")
		return
	}

	hashedPassword, err := hash.HashPassword(adminPassword)
	if err != nil {
		logger.Fatal(err, "Failed to hash admin password")
	}

	admin := &usermodels.User{
		Email:        adminEmail,
		PasswordHash: hashedPassword,
		FirstName:    "System",
		LastName:     "Admin",
		Role:         usermodels.RoleAdmin,
		Status:       usermodels.StatusActive,
		Provider:     usermodels.ProviderLocal,
		Language:     "en",
	}

	if err := db.Create(admin).Error; err != nil {
		logger.Fatal(err, "Failed to create admin user")
	}

	logger.Info("Admin user seeded successfully")
}
