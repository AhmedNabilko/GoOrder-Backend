package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type MenuItem struct {
	commonModels.BaseModel

	StoreID        uuid.UUID  `gorm:"type:uuid;not null;index"`
	CategoryID     *uuid.UUID `gorm:"type:uuid;index"`
	BasePrice      float64    `gorm:"type:decimal(10,2);not null;default:0.00"`
	CompareAtPrice *float64   `gorm:"type:decimal(10,2)"`
	IsAvailable    bool       `gorm:"not null;default:true;index"`
	IsActive       bool       `gorm:"not null;default:true;index"`
	SortOrder      int        `gorm:"not null;default:0"`

	// Relationships (not serialized directly)
	Translations []MenuItemTranslation `gorm:"foreignKey:MenuItemID" json:"-"`
	Images       []MenuItemImage       `gorm:"foreignKey:MenuItemID" json:"-"`
	OptionGroups []MenuItemOptionGroup `gorm:"foreignKey:MenuItemID" json:"-"`
}
