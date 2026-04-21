package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type MallImage struct {
	commonModels.BaseModel

	MallID    uuid.UUID `gorm:"type:uuid;not null;index" json:"mall_id"`
	ImageURL  string    `gorm:"type:text;not null" json:"image_url"`
	IsDefault bool      `gorm:"not null;default:false" json:"is_default"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`
}

func (MallImage) TableName() string {
	return "mall_images"
}
