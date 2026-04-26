package dto

type CheckoutEvaluationRequest struct {
	CustomerID   string   `json:"customer_id" validate:"required,uuid"`
	StoreID      string   `json:"store_id" validate:"required,uuid"`
	VoucherCodes []string `json:"voucher_codes,omitempty"`
	Subtotal     float64  `json:"subtotal" validate:"gte=0"`
	DeliveryFee  float64  `json:"delivery_fee" validate:"gte=0"`
}

type AppliedPromotion struct {
	CampaignID       string  `json:"campaign_id"`
	CampaignType     string  `json:"campaign_type"`
	CampaignName    string  `json:"campaign_name"`
	OwnerType       string  `json:"owner_type"`
	AppliedDiscount float64 `json:"applied_discount"`
	DiscountType   string  `json:"discount_type"`
	IsStackable     bool    `json:"is_stackable"`
	Reason         string  `json:"reason"`
}

type RejectedPromotion struct {
	CampaignID    string `json:"campaign_id"`
	ReasonCode    string `json:"reason_code"`
	ReasonMessage string `json:"reason_message"`
}

type CheckoutEvaluationResponse struct {
	AppliedPromotions  []AppliedPromotion  `json:"applied_promotions"`
	RejectedPromotions []RejectedPromotion `json:"rejected_promotions"`
	TotalDiscount      float64             `json:"total_discount"`
	FinalTotal         float64             `json:"final_total"`
}

type CommitRedemptionRequest struct {
	OrderID             string   `json:"order_id" validate:"required,uuid"`
	CustomerID          string   `json:"customer_id" validate:"required,uuid"`
	StoreID             string   `json:"store_id" validate:"required,uuid"`
	IdempotencyKey      string   `json:"idempotency_key" validate:"required"`
	AppliedCampaignIDs  []string `json:"applied_campaign_ids" validate:"required,min=1"`
	CampaignVersionHint string   `json:"campaign_version_hint,omitempty"`
}

type CommitRedemptionResponse struct {
	CommittedCount int    `json:"committed_count"`
	OrderID        string `json:"order_id"`
}

type CartPromotionResult struct {
	Success          bool              `json:"success"`
	Message         string            `json:"message"`
	AppliedPromotion AppliedPromotion `json:"applied_promotion"`
	FreeShipping    bool              `json:"free_shipping"`
}

type CartDiscountSummary struct {
	TotalDiscount float64           `json:"total_discount"`
	FreeShipping  bool               `json:"free_shipping"`
	Promotions    []AppliedPromotion `json:"promotions"`
}
