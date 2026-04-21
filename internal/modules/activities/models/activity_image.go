package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type ActivityImage struct {
	commonModels.BaseModel

	ActivityID uuid.UUID `gorm:"type:uuid;not null;index" json:"activity_id"`
	ImageURL   string    `gorm:"type:text;not null" json:"image_url"`
	IsDefault  bool      `gorm:"not null;default:false" json:"is_default"`
	SortOrder  int       `gorm:"not null;default:0" json:"sort_order"`
}

func (ActivityImage) TableName() string {
	return "activity_images"
}
