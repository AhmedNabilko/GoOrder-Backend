package dto

import (
	"time"

	"github.com/google/uuid"
)

// TranslationDTO holds name/description for a single language
type TranslationDTO struct {
	Lang        string `json:"lang" validate:"required,oneof=en ar"`
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"required"`
}

// BundleProductDTO represents a product inside a bundle
type BundleProductDTO struct {
	ProductID uuid.UUID `json:"product_id" validate:"required"`
	Quantity  int       `json:"quantity" validate:"required,min=1"`
}

// CreateOfferRequest is the payload for creating an offer
type CreateOfferRequest struct {
	StoreID      uuid.UUID          `json:"store_id" validate:"required"`
	Type         string             `json:"type" validate:"required,oneof=coupon bundle"`
	DiscountType string             `json:"discount_type" validate:"required"`
	Value        *float64           `json:"value,omitempty"`
	StartAt      time.Time          `json:"start_at" validate:"required"`
	EndAt        *time.Time         `json:"end_at,omitempty"`
	MaxOfUsages  *int               `json:"max_of_usages,omitempty"`
	MaxPerUser   *int               `json:"max_per_user,omitempty"`
	CouponCode   string             `json:"coupon_code,omitempty"`
	BundleItems  []BundleProductDTO `json:"bundle_items,omitempty"`
	Translations []TranslationDTO   `json:"translations" validate:"required,dive"`
}
