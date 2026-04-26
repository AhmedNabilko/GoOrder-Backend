package models

import (
	"time"

	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	categorymodels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
	cityModels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
)

type Activity struct {
	commonModels.BaseModel

	CategoryID uuid.UUID `gorm:"type:uuid;not null;index" json:"category_id"`
	Price      float64   `gorm:"type:decimal(10,2);not null;default:0" json:"price"`
	Date       time.Time `gorm:"type:timestamptz;not null;index" json:"date"`
	Address    string    `gorm:"type:text;not null" json:"address"`
	CityID     uuid.UUID `gorm:"type:uuid;not null;index" json:"city_id"`
	MapURL     *string   `gorm:"type:text" json:"map_url,omitempty"`
	IsActive   bool      `gorm:"not null;default:true;index" json:"is_active"`

	Images       []ActivityImage       `gorm:"foreignKey:ActivityID" json:"images,omitempty"`
	Translations []ActivityTranslation `gorm:"foreignKey:ActivityID" json:"-"`
	Category     *categorymodels.Category `gorm:"foreignKey:CategoryID" json:"-"`
	City         *cityModels.City      `gorm:"foreignKey:CityID" json:"-"`
}

func (Activity) TableName() string {
	return "activities"
}
