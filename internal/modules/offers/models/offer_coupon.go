package models

import (
	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// OfferCoupon stores coupon codes associated with an offer.
type OfferCoupon struct {
	commonModels.BaseModel

	OfferID uuid.UUID `gorm:"type:uuid;not null;index:idx_offer_coupons_offer_id" json:"offer_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Code    string    `gorm:"type:varchar(100);not null;index:idx_offer_coupons_code" json:"code" example:"SPRING10"`

	// Relationship
	Offer *Offer `gorm:"foreignKey:OfferID" json:"-"`
}

func (OfferCoupon) TableName() string {
	return "offer_coupons"
}
