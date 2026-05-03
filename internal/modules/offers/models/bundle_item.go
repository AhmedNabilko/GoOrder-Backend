package models

import (
	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// BundleItem represents a menu item with a specific variant option included in a bundle offer.
type BundleItem struct {
	commonModels.BaseModel

	OfferID    uuid.UUID `gorm:"type:uuid;not null;index:idx_bundle_items_offer_id" json:"offer_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	MenuItemID uuid.UUID `gorm:"type:uuid;not null;index" json:"menu_item_id" example:"550e8400-e29b-41d4-a716-446655440001"`
	VariantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"variant_id" example:"550e8400-e29b-41d4-a716-446655440010"`
	ValueID    uuid.UUID `gorm:"type:uuid;not null;index" json:"value_id" example:"550e8400-e29b-41d4-a716-446655440020"`
	Quantity   int       `gorm:"not null;default:1" json:"quantity" example:"1"`
	ItemName   string    `gorm:"type:varchar(255);not null" json:"item_name" example:"Burger"`

	// Relationships
	Offer *Offer `gorm:"foreignKey:OfferID" json:"-"`
}

func (BundleItem) TableName() string {
	return "bundle_items"
}
