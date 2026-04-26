package dto

import "time"

type AddCartItemRequest struct {
	StoreID    string `json:"store_id" validate:"required,uuid4"`
	MenuItemID string `json:"menu_item_id" validate:"required,uuid4"`
	Quantity   int    `json:"quantity" validate:"required,min=1"`
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" validate:"required,min=1"`
}

type ApplyVoucherRequest struct {
	VoucherCode string `json:"voucher_code" validate:"required,min=1"`
}

type ApplyVoucherResponse struct {
	Success           bool                     `json:"success"`
	Message           string                   `json:"message"`
	AppliedPromotions []AppliedPromotionDTO   `json:"applied_promotions"`
	TotalDiscount    float64                  `json:"total_discount"`
	FreeShipping     bool                      `json:"free_shipping"`
}

type AppliedPromotionDTO struct {
	CampaignID     string  `json:"campaign_id"`
	CampaignType   string  `json:"campaign_type"`
	CampaignName   string  `json:"campaign_name"`
	DiscountAmount float64 `json:"discount_amount"`
	IsStackable    bool    `json:"is_stackable"`
}

type CartItemResponse struct {
	ID          string    `json:"id"`
	MenuItemID  string    `json:"menu_item_id"`
	Quantity    int       `json:"quantity"`
	UnitPrice   float64   `json:"unit_price"`
	TotalPrice  float64   `json:"total_price"`
	ItemName    string    `json:"item_name"`
	ItemDetails string    `json:"item_details,omitempty"`
	ImageURL    string    `json:"image_url,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CartResponse struct {
	ID                 string                 `json:"id"`
	Items              []CartItemResponse     `json:"items"`
	TotalQuantity     int                    `json:"total_quantity"`
	Subtotal          float64                `json:"subtotal"`
	DiscountAmount    float64                `json:"discount_amount"`
	FreeShipping      bool                   `json:"free_shipping"`
	DeliveryFee       float64                `json:"delivery_fee"`
	TotalAmount       float64                `json:"total_amount"`
	AppliedPromotions []AppliedPromotionDTO `json:"applied_promotions,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}
