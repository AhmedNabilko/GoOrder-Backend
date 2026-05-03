package dto

type EvaluateCouponRequest struct {
	StoreID    string `json:"store_id" validate:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	CouponCode string `json:"coupon_code" validate:"required" example:"SPRING10"`
}

type EvaluateCouponResponse struct {
	NewSubtotal   float64 `json:"new_subtotal" example:"120.5"`
	DeliveryFee   float64 `json:"delivery_fee" example:"15"`
	AppliedAmount float64 `json:"applied_amount" example:"10"`
	FinalTotal    float64 `json:"final_total" example:"135.5"`
}
