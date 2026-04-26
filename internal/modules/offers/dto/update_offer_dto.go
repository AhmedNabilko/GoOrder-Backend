package dto

import (
	"time"

	"github.com/google/uuid"
)

// UpdateOfferRequest is the payload for PATCH /api/v1/offers/{offer_id}
// Fields are pointers to allow partial updates.
type UpdateOfferRequest struct {
	// Editable only in draft: DiscountType
	DiscountType *string `json:"discount_type,omitempty" validate:"omitempty,oneof=value percentage free_shipping"`
	// Editable only in draft: Value
	Value *float64 `json:"value,omitempty"`
	// Editable only in draft: StartAt
	StartAt *time.Time `json:"start_at,omitempty"`
	// Editable at any status: EndAt
	EndAt **time.Time `json:"end_at,omitempty"`
	// Editable at any status
	MaxOfUsages *int `json:"max_of_usages,omitempty"`
	MaxPerUser  *int `json:"max_per_user,omitempty"`

	// Coupon-specific editable field (only when type == coupon)
	CouponCode *string `json:"coupon_code,omitempty"`

	// Bundle-specific replacement list (optional)
	BundleItems *[]BundleProductDTO `json:"bundle_items,omitempty"`

	// Translations replacement / upsert (optional)
	Translations *[]TranslationDTO `json:"translations,omitempty"`

	// Note: store_id and type are intentionally not present (never editable)
	// Helper: include OfferID for convenience when handler forwards
	OfferID uuid.UUID `json:"-"`
}
