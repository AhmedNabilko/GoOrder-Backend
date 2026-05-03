package models

import (
	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// OfferTranslation stores EAV translations for offer fields (e.g. name, description) per language.
type OfferTranslation struct {
	commonModels.BaseModel

	OfferID uuid.UUID `gorm:"type:uuid;not null;index" json:"offer_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Field   string    `gorm:"type:varchar(100);not null" json:"field" example:"name" enums:"name,description"`
	Lang    string    `gorm:"type:varchar(10);not null" json:"lang" example:"en" enums:"en,ar"`
	Value   string    `gorm:"type:text;not null" json:"value" example:"Spring discount offer"`

	// Relationship
	Offer *Offer `gorm:"foreignKey:OfferID" json:"-"`
}

func (OfferTranslation) TableName() string {
	return "offer_translations"
}
