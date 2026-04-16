package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// StoreGalleryImage represents a store gallery image.
type StoreGalleryImage struct {
	commonModels.BaseModel

	StoreID   uuid.UUID `gorm:"type:uuid;not null;index" json:"store_id"`
	URL       string    `gorm:"type:text;not null" json:"url"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`

	Store *Store `gorm:"foreignKey:StoreID" json:"-"`
}

// TableName overrides the default table name.
func (StoreGalleryImage) TableName() string {
	return "store_gallery_images"
}
