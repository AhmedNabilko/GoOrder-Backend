package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type MenuItemOptionGroup struct {
	commonModels.BaseModel

	MenuItemID    uuid.UUID `gorm:"type:uuid;not null;index"`
	IsRequired    bool      `gorm:"not null;default:false"` // true = variant, false = option
	MinSelections int       `gorm:"not null;default:0"`
	MaxSelections *int      `gorm:"type:integer"`           // NULL = unlimited
	SortOrder     int       `gorm:"not null;default:0"`

	// Relationships
	Translations []MenuItemOptionGroupTranslation `gorm:"foreignKey:OptionGroupID" json:"-"`
	Values       []MenuItemOptionValue            `gorm:"foreignKey:OptionGroupID" json:"-"`
}
