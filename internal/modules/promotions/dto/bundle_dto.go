package dto

// Bundle DTOs

type CreateBundleRequest struct {
	BundleType        string              `json:"bundle_type" validate:"required,oneof=fixed_bundle mix_and_match"`
	PricingMode       string              `json:"pricing_mode" validate:"required,oneof=fixed_price percentage_discount fixed_discount"`
	PricingValue      float64             `json:"pricing_value" validate:"required,gt=0"`
	MinSelectionCount *int                `json:"min_selection_count,omitempty"`
	MaxSelectionCount *int                `json:"max_selection_count,omitempty"`
	Items             []BundleItemRequest `json:"items" validate:"required,min=1,dive"`
}

type BundleItemRequest struct {
	ItemID     *string `json:"item_id,omitempty" validate:"omitempty,uuid"`
	CategoryID *string `json:"category_id,omitempty" validate:"omitempty,uuid"`
	Quantity   int     `json:"quantity" validate:"required,min=1"`
	IsRequired bool    `json:"is_required"`
}

type BundleDefinitionResponse struct {
	ID                string               `json:"id"`
	CampaignID        string               `json:"campaign_id"`
	BundleType        string               `json:"bundle_type"`
	PricingMode       string               `json:"pricing_mode"`
	PricingValue      float64              `json:"pricing_value"`
	MinSelectionCount *int                 `json:"min_selection_count,omitempty"`
	MaxSelectionCount *int                 `json:"max_selection_count,omitempty"`
	Items             []BundleItemResponse `json:"items,omitempty"`
}

type BundleItemResponse struct {
	ID         string  `json:"id"`
	BundleID   string  `json:"bundle_id"`
	ItemID     *string `json:"item_id,omitempty"`
	CategoryID *string `json:"category_id,omitempty"`
	Quantity   int     `json:"quantity"`
	IsRequired bool    `json:"is_required"`
}
