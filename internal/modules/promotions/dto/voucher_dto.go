package dto

// Voucher DTOs

type CreateVoucherCodeRequest struct {
	Code               string  `json:"code" validate:"required,min=3,max=100"`
	CodeType           string  `json:"code_type" validate:"required,oneof=shared unique"`
	AssignedCustomerID *string `json:"assigned_customer_id,omitempty" validate:"omitempty,uuid"`
}

type CreateVoucherCodesRequest struct {
	Codes []CreateVoucherCodeRequest `json:"codes" validate:"required,min=1,dive"`
}

type VoucherCodeResponse struct {
	ID                 string  `json:"id"`
	CampaignID         string  `json:"campaign_id"`
	Code               string  `json:"code"`
	CodeType           string  `json:"code_type"`
	AssignedCustomerID *string `json:"assigned_customer_id,omitempty"`
	Status             string  `json:"status"`
	RedeemedCount      int     `json:"redeemed_count"`
}

type VoucherValidationResponse struct {
	IsValid         bool    `json:"is_valid"`
	VoucherID       *string `json:"voucher_id,omitempty"`
	RejectionReason *string `json:"rejection_reason,omitempty"`
	DiscountAmount  float64 `json:"discount_amount"`
}
