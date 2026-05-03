package models

import (
	"encoding/json"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

type City struct {
	commonModels.BaseModel
	ImageURL          *string         `gorm:"type:text"`
	CountryCode       string          `gorm:"type:varchar(10);not null"`
	CountryName       string          `gorm:"type:varchar(100);not null"`
	CurrencyCode      string          `gorm:"type:varchar(10);not null"`
	Latitude          float64         `gorm:"type:decimal(10,7);not null"`
	Longitude         float64         `gorm:"type:decimal(10,7);not null"`
	BoundaryPolygon   json.RawMessage `gorm:"type:jsonb"`
	Status            bool            `gorm:"not null;default:true"`
	IsDeliveryEnabled bool            `gorm:"not null;default:true"`
	BaseDeliveryFee   float64         `gorm:"type:decimal(10,2);not null;default:0"`
	ServiceFeeFixed   float64         `gorm:"type:decimal(10,2);not null;default:0"`
	SupportPhone      *string         `gorm:"type:varchar(20)"`

	Translations []CityTranslation `gorm:"foreignKey:CityID" json:"-"`
}
