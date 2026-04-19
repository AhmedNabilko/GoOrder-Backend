package models

import (
	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	citiesmodels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
)

// Zone represents a delivery/operational zone within a city
type Zone struct {
	commonModels.BaseModel

	Name      string    `gorm:"type:varchar(255);not null;index" json:"name"`
	CityID    uuid.UUID `gorm:"type:uuid;not null;index" json:"city_id"`
	Latitude  *float64  `gorm:"type:decimal(10,7)" json:"latitude,omitempty"`
	Longitude *float64  `gorm:"type:decimal(10,7)" json:"longitude,omitempty"`

	City *citiesmodels.City `gorm:"foreignKey:CityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"city,omitempty"`
}
