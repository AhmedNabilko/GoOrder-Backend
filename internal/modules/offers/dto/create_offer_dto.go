package dto

import (
	"time"

	"github.com/google/uuid"
)

// TranslationDTO holds name/description for a single language
// TranslationDTO holds localized name and description for a single language.
// Supported languages: `en`, `ar`.
type TranslationDTO struct {
	// Language code (en or ar)
	Lang string `json:"lang" validate:"required,oneof=en ar" example:"en"`
	// Localized name
	Name string `json:"name" validate:"required" example:"Welcome 10%"`
	// Localized description
	Description string `json:"description" validate:"required" example:"10% off for new customers"`
}

// BundleProductDTO represents a product inside a bundle
// BundleProductDTO represents a product inside a bundle with required quantity.
type BundleProductDTO struct {
	// Product UUID (menu item)
	ProductID uuid.UUID `json:"product_id" validate:"required" example:"00000000-0000-0000-0000-000000000000"`
	// Quantity required in the bundle (must be >=1)
	Quantity int `json:"quantity" validate:"required,min=1" example:"1"`
}

// AddBundleProductsRequest is the payload for adding or updating bundle products
type AddBundleProductsRequest struct {
	Items []BundleProductDTO `json:"items" validate:"required,dive"`
}

// CreateOfferRequest is the payload for creating an offer
// CreateOfferRequest represents the JSON body for POST /api/v1/offers.
//
// `type` must be one of: `coupon`, `bundle`, `discount`.
// `discount_type` must be one of: `value`, `percentage`, `free_shipping`.
type CreateOfferRequest struct {
	// Store UUID that owns this offer
	StoreID uuid.UUID `json:"store_id" validate:"required" example:"00000000-0000-0000-0000-000000000000"`

	// Offer type: `coupon`, `bundle`, or `discount`
	Type string `json:"type" validate:"required,oneof=coupon bundle discount" example:"coupon"`

	// Discount application: `value`, `percentage`, or `free_shipping`
	DiscountType string `json:"discount_type" validate:"required" example:"percentage"`

	// Numeric discount value (meaning depends on DiscountType)
	Value *float64 `json:"value,omitempty" example:"10"`

	// Offer validity window
	StartAt time.Time  `json:"start_at" validate:"required" example:"2026-05-01T10:00:00Z"`
	EndAt   *time.Time `json:"end_at,omitempty" example:"2026-05-31T23:59:59Z"`

	// Optional caps
	MaxOfUsages *int `json:"max_of_usages,omitempty" example:"100"`
	MaxPerUser  *int `json:"max_per_user,omitempty" example:"2"`

	// Coupon-specific
	CouponCode string `json:"coupon_code,omitempty" example:"WELCOME10"`

	// Bundle-specific items
	BundleItems []BundleProductDTO `json:"bundle_items,omitempty"`

	// Discount-specific items
	DiscountItems []BundleProductDTO `json:"discount_items,omitempty"`

	// Localized name & description entries (must contain both en and ar)
	Translations []TranslationDTO `json:"translations" validate:"required,dive"`
}
