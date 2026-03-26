package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type MenuItemImage struct {
	commonModels.BaseModel

	MenuItemID uuid.UUID `gorm:"type:uuid;not null;index"`
	URL        string    `gorm:"type:text;not null"`
	IsPrimary  bool      `gorm:"not null;default:false"`
	SortOrder  int       `gorm:"not null;default:0"`
}
