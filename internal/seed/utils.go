package seed

import (
	"gorm.io/gorm"

	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// DemoDataExists checks if demo data already exists in the database
// by looking for the demo customer user email
func DemoDataExists(db *gorm.DB) bool {
	var count int64
	err := db.Model(&usermodels.User{}).
		Where("email = ?", DemoCustomerEmail).
		Count(&count).Error

	if err != nil {
		return false
	}

	return count > 0
}
