package seed

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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

// UpsertWithConstraint performs an upsert operation using ON CONFLICT clause
// Updates all fields if record exists, inserts if not.
// This uses GORM's clause.OnConflict for database-level upsert.
func UpsertWithConstraint(db *gorm.DB, model interface{}, uniqueConstraint string, updateColumns ...string) error {
	if len(updateColumns) == 0 {
		// Update all columns except primary key and timestamps if not specified
		return db.Clauses(clause.OnConflict{
			UpdateAll: true,
		}).Create(model).Error
	}

	// Update only specified columns
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: uniqueConstraint}},
		DoUpdates: clause.AssignmentColumns(updateColumns),
	}).Create(model).Error
}
