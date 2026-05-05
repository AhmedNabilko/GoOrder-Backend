package dto

import "time"

type AddCartItemRequest struct {
	StoreID    string               `json:"store_id" validate:"required,uuid4"`
	MenuItemID string               `json:"menu_item_id" validate:"required,uuid4"`
	Quantity   int                  `json:"quantity" validate:"required,min=1"`
	Variants   []SelectedGroupInput `json:"variants,omitempty" validate:"omitempty,dive"`
	Options    []SelectedGroupInput `json:"options,omitempty" validate:"omitempty,dive"`
}

type SelectedGroupInput struct {
	GroupID  string   `json:"group_id" validate:"required,uuid4"`
	ValueIDs []string `json:"value_ids" validate:"required,min=1,dive,uuid4"`
}

type SelectedValueResponse struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	PriceAdjustment float64 `json:"price_adjustment"`
}

type SelectionGroupResponse struct {
	ID              string                  `json:"id"`
	Name            string                  `json:"name"`
	IsRequired      bool                    `json:"is_required"`
	MinSelections   int                     `json:"min_selections"`
	MaxSelections   *int                    `json:"max_selections,omitempty"`
	SortOrder       int                     `json:"sort_order"`
	PriceAdjustment float64                 `json:"price_adjustment"`
	Values          []SelectedValueResponse `json:"values"`
}

type SelectionSnapshotResponse struct {
	BasePrice float64                  `json:"base_price"`
	UnitPrice float64                  `json:"unit_price"`
	Variants  []SelectionGroupResponse `json:"variants,omitempty"`
	Options   []SelectionGroupResponse `json:"options,omitempty"`
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" validate:"required,min=1"`
}

type ApplyVoucherRequest struct {
	VoucherCode string `json:"voucher_code" validate:"required,min=1"`
}

type ApplyVoucherResponse struct {
	Success           bool                  `json:"success"`
	Message           string                `json:"message"`
	AppliedPromotions []AppliedPromotionDTO `json:"applied_promotions"`
	TotalDiscount     float64               `json:"total_discount"`
	FreeShipping      bool                  `json:"free_shipping"`
}

type AppliedPromotionDTO struct {
	CampaignID     string  `json:"campaign_id"`
	CampaignType   string  `json:"campaign_type"`
	CampaignName   string  `json:"campaign_name"`
	DiscountAmount float64 `json:"discount_amount"`
	IsStackable    bool    `json:"is_stackable"`
}

type CartItemResponse struct {
	ID            string                     `json:"id"`
	BundleOfferID *string                    `json:"bundle_offer_id,omitempty"`
	MenuItemID    string                     `json:"menu_item_id,omitempty"`
	Quantity      int                        `json:"quantity"`
	UnitPrice     float64                    `json:"unit_price"`
	PriceBefore   float64                    `json:"price_before"`
	PriceAfter    float64                    `json:"price_after"`
	TotalPrice    float64                    `json:"total_price"`
	ItemName      string                     `json:"item_name"`
	ItemDetails   string                     `json:"item_details,omitempty"`
	ImageURL      string                     `json:"image_url,omitempty"`
	Selections    *SelectionSnapshotResponse `json:"selections,omitempty"`
	BundleItems   []BundleCartItem           `json:"bundle_items,omitempty"`
	CreatedAt     time.Time                  `json:"created_at"`
	UpdatedAt     time.Time                  `json:"updated_at"`
}

type CartResponse struct {
	ID                string                `json:"id"`
	Items             []CartItemResponse    `json:"items"`
	TotalQuantity     int                   `json:"total_quantity"`
	Subtotal          float64               `json:"subtotal"`
	DiscountAmount    float64               `json:"discount_amount"`
	FreeShipping      bool                  `json:"free_shipping"`
	DeliveryFee       float64               `json:"delivery_fee"`
	TotalAmount       float64               `json:"total_amount"`
	AppliedPromotions []AppliedPromotionDTO `json:"applied_promotions,omitempty"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`
}
