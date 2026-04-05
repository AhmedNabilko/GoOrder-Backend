package dto

// Offer Benefit DTOs

type CreateOfferBenefitRequest struct {
	BenefitType    string   `json:"benefit_type" validate:"required,oneof=percentage_discount fixed_discount free_shipping"`
	BenefitValue   *float64 `json:"benefit_value,omitempty"`
	MaxDiscountCap *float64 `json:"max_discount_cap,omitempty"`
}

type OfferBenefitResponse struct {
	ID             string   `json:"id"`
	CampaignID     string   `json:"campaign_id"`
	BenefitType    string   `json:"benefit_type"`
	BenefitValue   *float64 `json:"benefit_value,omitempty"`
	MaxDiscountCap *float64 `json:"max_discount_cap,omitempty"`
}
