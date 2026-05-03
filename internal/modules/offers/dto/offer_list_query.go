package dto

type OfferListQueryRequest struct {
	StoreID      *string `query:"store_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Type         *string `query:"type" example:"coupon" enums:"coupon,bundle,discount"`
	DiscountType *string `query:"discount_type" example:"percentage" enums:"value,percentage,free_shipping"`
	Status       *string `query:"status" example:"active" enums:"active,inactive,expired"`
	Page         int     `query:"page" example:"1"`
	Limit        int     `query:"limit" example:"20"`
}
