package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type MenuItemOptionValue struct {
	commonModels.BaseModel

	OptionGroupID   uuid.UUID `gorm:"type:uuid;not null;index"`
	PriceAdjustment float64   `gorm:"type:decimal(10,2);not null;default:0.00"` // can be negative
	IsAvailable     bool      `gorm:"not null;default:true"`
	SortOrder       int       `gorm:"not null;default:0"`

	// Relationships
	Translations []MenuItemOptionValueTranslation `gorm:"foreignKey:OptionValueID" json:"-"`
}
