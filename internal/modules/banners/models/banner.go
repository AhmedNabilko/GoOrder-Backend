package models

import (
	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	citymodels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	storeModels "github.com/robaa12/goorder-backend/internal/modules/store/models"
)

// Banner represents a city-scoped promotional banner.
type Banner struct {
	commonModels.BaseModel
	CityID       uuid.UUID           `gorm:"type:uuid;not null;index" json:"city_id"`
	StoreID      *uuid.UUID          `gorm:"type:uuid;index" json:"store_id,omitempty"`
	ImageURL     *string             `gorm:"type:text" json:"image_url,omitempty"`
	Action       *string             `gorm:"type:text" json:"action,omitempty"`
	Heading      *string             `gorm:"type:varchar(255)" json:"heading,omitempty"`
	Description  *string             `gorm:"type:text" json:"description,omitempty"`
	OverlayColor *string             `gorm:"type:varchar(32)" json:"overlay_color,omitempty"`
	DisplayOrder *int                `gorm:"index" json:"display_order,omitempty"`
	IsActive     bool                `gorm:"not null;default:true" json:"is_active"`
	City         citymodels.City     `gorm:"foreignKey:CityID" json:"-"`
	Store        *storeModels.Store  `gorm:"foreignKey:StoreID" json:"-"`
	Translations []BannerTranslation `gorm:"foreignKey:BannerID" json:"-"`
}

func (Banner) TableName() string {
	return "banners"
}
