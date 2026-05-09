package dto

import (
	"time"

	"github.com/google/uuid"
)

type PublicOfferListRequest struct {
	StoreID      *uuid.UUID
	Type         *string
	DiscountType *string
	Page         int
	PageSize     int
	SortBy       string
	SortDir      string
}

type PublicBundleItemResponse struct {
	MenuItemID  uuid.UUID `json:"menu_item_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	VariantID   uuid.UUID `json:"variant_id" example:"550e8400-e29b-41d4-a716-446655440010"`
	ValueID     uuid.UUID `json:"value_id" example:"550e8400-e29b-41d4-a716-446655440020"`
	ItemName    string    `json:"item_name" example:"Burger"`
	ItemImage   *string   `json:"item_image,omitempty" example:"https://cdn.example.com/menu/550e8400-e29b-41d4-a716-446655440000.jpg"`
	VariantName string    `json:"variant_name,omitempty" example:"Size"`
	ValueName   string    `json:"value_name,omitempty" example:"Large"`
	Quantity    int       `json:"quantity" example:"1"`
}

type PublicDiscountItemResponse struct {
	MenuItemID  uuid.UUID `json:"menu_item_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	VariantID   uuid.UUID `json:"variant_id" example:"550e8400-e29b-41d4-a716-446655440010"`
	ValueID     uuid.UUID `json:"value_id" example:"550e8400-e29b-41d4-a716-446655440020"`
	ItemName    string    `json:"item_name" example:"Burger"`
	ItemImage   *string   `json:"item_image,omitempty" example:"https://cdn.example.com/menu/550e8400-e29b-41d4-a716-446655440000.jpg"`
	VariantName string    `json:"variant_name,omitempty" example:"Size"`
	ValueName   string    `json:"value_name,omitempty" example:"Large"`
	Quantity    int       `json:"quantity" example:"1"`
	PriceBefore float64   `json:"price_before" example:"15.00"`
	PriceAfter  float64   `json:"price_after" example:"12.00"`
}

type PublicOfferResponse struct {
	ID            uuid.UUID                    `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	StoreID       uuid.UUID                    `json:"store_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Type          string                       `json:"type" example:"coupon"`
	DiscountType  string                       `json:"discount_type" example:"percentage"`
	Value         float64                      `json:"value" example:"10"`
	StartAt       time.Time                    `json:"start_at" example:"2026-05-01T00:00:00Z"`
	EndAt         *time.Time                   `json:"end_at,omitempty" example:"2026-05-31T23:59:59Z"`
	StoreName     string                       `json:"store_name,omitempty" example:"Ahmed's Restaurant"`
	ImageURL      *string                      `json:"image_url,omitempty" example:"https://cdn.example.com/offers/bundles/550e8400-e29b-41d4-a716-446655440000.jpg"`
	Name          LocalizedText                `json:"name"`
	Description   LocalizedText                `json:"description"`
	BundleItems   []PublicBundleItemResponse   `json:"bundle_items,omitempty"`
	DiscountItems []PublicDiscountItemResponse `json:"discount_items,omitempty"`
	Code          string                       `json:"code,omitempty" example:"SPRING10"`
}
