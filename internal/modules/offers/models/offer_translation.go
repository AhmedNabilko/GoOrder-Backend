package models

import (
	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// OfferTranslation stores translatable fields for offers per language.
type OfferTranslation struct {
	commonModels.BaseModel

	OfferID uuid.UUID `gorm:"type:uuid;not null;index" json:"offer_id" example:"f47ac10b-58cc-4372-a567-0e02b2c3d479"`
	Field   string    `gorm:"type:varchar(100);not null" json:"field" enums:"name,description"`
	Lang    string    `gorm:"type:varchar(10);not null" json:"lang" enums:"en,ar"`
	Value   string    `gorm:"type:text;not null" json:"value"`

	// Relationship
	Offer *Offer `gorm:"foreignKey:OfferID" json:"-"`
}

func (OfferTranslation) TableName() string {
	return "offer_translations"
}
