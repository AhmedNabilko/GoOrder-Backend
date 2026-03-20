package models

import (
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type StoreCategory struct {
	commonModels.BaseModel

	// Unique identifier (e.g., "restaurant", "pharmacy")
	Slug string `gorm:"type:varchar(50);uniqueIndex;not null" json:"slug"`

	// English name (for admin UI and fallback)
	NameEn string `gorm:"type:varchar(100);not null" json:"name_en"`

	// Arabic name
	NameAr string `gorm:"type:varchar(100);not null" json:"name_ar"`

	// Optional icon URL
	IconURL *string `gorm:"type:text" json:"icon_url,omitempty"`

	// Display order (lower = higher priority)
	SortOrder int `gorm:"not null;default:0" json:"sort_order"`

	// Active status
	IsActive bool `gorm:"not null;default:true;index" json:"is_active"`

	// Relationships
	Stores []Store `gorm:"foreignKey:CategoryID" json:"-"`
}

func (StoreCategory) TableName() string {
	return "store_categories"
}
