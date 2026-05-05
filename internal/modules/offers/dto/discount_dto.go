package dto

import "github.com/google/uuid"

type CreateDiscountItemRequest struct {
	MenuItemID uuid.UUID `json:"menu_item_id" validate:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	VariantID  uuid.UUID `json:"variant_id" validate:"required" example:"550e8400-e29b-41d4-a716-446655440010"`
	ValueID    uuid.UUID `json:"value_id" validate:"required" example:"550e8400-e29b-41d4-a716-446655440020"`
	ItemName   string    `json:"item_name" validate:"required,max=255" example:"Burger"`
	Quantity   int       `json:"quantity" validate:"required,gt=0" example:"1"`
}

type CreateOfferDiscountRequest struct {
	Items []CreateDiscountItemRequest `json:"items" validate:"required,min=1,dive"`
}

type DiscountItemResponse struct {
	MenuItemID uuid.UUID `json:"menu_item_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	VariantID  uuid.UUID `json:"variant_id" example:"550e8400-e29b-41d4-a716-446655440010"`
	ValueID    uuid.UUID `json:"value_id" example:"550e8400-e29b-41d4-a716-446655440020"`
	ItemName   string    `json:"item_name" example:"Burger"`
	Quantity   int       `json:"quantity" example:"1"`
}
