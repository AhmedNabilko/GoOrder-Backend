package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type CategoryImage struct {
	commonModels.BaseModel
	CategoryID uuid.UUID `gorm:"type:uuid;not null;index" json:"category_id"`
	URL        string    `gorm:"type:text;not null" json:"url"`
	SortOrder  int       `gorm:"not null;default:0" json:"sort_order"`
	Category   *Category `gorm:"foreignKey:CategoryID" json:"-"`
}

func (CategoryImage) TableName() string {
	return "category_images"
}
