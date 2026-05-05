package dto

type LocalizedText struct {
	En string `json:"en" validate:"required" example:"Spring sale"`
	Ar string `json:"ar" validate:"required" example:"عرض الربيع"`
}

type CreateOfferCouponRequest struct {
	Code string `json:"code" validate:"required" example:"SPRING10"`
}

type CreateOfferRequest struct {
	StoreID       string                      `json:"store_id" validate:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	Type          string                      `json:"type" validate:"required,oneof=coupon bundle discount" example:"coupon"`
	DiscountType  string                      `json:"discount_type" validate:"required,oneof=value percentage free_shipping" example:"percentage"`
	Value         float64                     `json:"value" validate:"required,gt=0" example:"10"`
	StartAt       string                      `json:"start_at" validate:"required" example:"2026-05-01T00:00:00Z"`
	EndAt         *string                     `json:"end_at,omitempty" validate:"omitempty" example:"2026-05-31T23:59:59Z"`
	MaxOfUsers    *int                        `json:"max_of_users,omitempty" validate:"omitempty,min=1" example:"100"`
	Name          LocalizedText               `json:"name" validate:"required"`
	Description   LocalizedText               `json:"description" validate:"required"`
	ImageURL      *string                     `json:"image_url,omitempty" validate:"omitempty,url" example:"https://cdn.example.com/offers/bundles/550e8400-e29b-41d4-a716-446655440000.jpg"`
	Coupon        *CreateOfferCouponRequest   `json:"coupon,omitempty" validate:"omitempty"`
	Bundle        *CreateOfferBundleRequest   `json:"bundle,omitempty" validate:"omitempty"`
	DiscountItems *CreateOfferDiscountRequest `json:"discount_items,omitempty" validate:"omitempty"`
}
