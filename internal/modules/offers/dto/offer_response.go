package dto

import (
	"time"

	"github.com/google/uuid"
)

type OfferResponse struct {
	ID            uuid.UUID              `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	StoreID       uuid.UUID              `json:"store_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Type          string                 `json:"type" example:"coupon"`
	DiscountType  string                 `json:"discount_type" example:"percentage"`
	Value         float64                `json:"value" example:"10"`
	StartAt       time.Time              `json:"start_at" example:"2026-05-01T00:00:00Z"`
	EndAt         *time.Time             `json:"end_at,omitempty" example:"2026-05-31T23:59:59Z"`
	Status        string                 `json:"status" example:"active"`
	MaxOfUsers    *int                   `json:"max_of_users,omitempty" example:"100"`
	CreatedBy     uuid.UUID              `json:"created_by" example:"550e8400-e29b-41d4-a716-446655440000"`
	StoreName     string                 `json:"store_name,omitempty" example:"Ahmed's Restaurant"`
	ImageURL      *string                `json:"image_url,omitempty" example:"https://cdn.example.com/offers/bundles/550e8400-e29b-41d4-a716-446655440000.jpg"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
	Name          LocalizedText          `json:"name"`
	Description   LocalizedText          `json:"description"`
	BundleItems   []BundleItemResponse   `json:"bundle_items,omitempty"`
	DiscountItems []DiscountItemResponse `json:"discount_items,omitempty"`
	Code          string                 `json:"code,omitempty"`
}
