package usermodels

import (
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/models"
)

type Address struct {
	models.BaseModel
	UserID       uuid.UUID `gorm:"not null;index" json:"user_id"`
	Label        string    `json:"label"`
	AddressLine1 string    `gorm:"not null" json:"address_line1"`
	AddressLine2 *string   `json:"address_line2,omitempty"`
	City         string    `gorm:"not null" json:"city"`
	State        *string   `json:"state,omitempty"`
	PostalCode   *string   `json:"postal_code,omitempty"`
	Country      string    `gorm:"not null" json:"country"`
	Latitude     *float64  `json:"latitude,omitempty"`
	Longitude    *float64  `json:"longitude,omitempty"`
	IsDefault    bool      `gorm:"not null;default:false" json:"is_default"`
}

func (Address) TableName() string { return "addresses" }
