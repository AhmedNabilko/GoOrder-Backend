package dto

type CampaignCreateRequest struct {
	CampaignType     string  `json:"campaign_type" validate:"required,oneof=offer bundle voucher"`
	OwnerType        string  `json:"owner_type" validate:"required,oneof=system_admin store_owner"`
	OwnerID          *string `json:"owner_id,omitempty"`
	ScopeType        string  `json:"scope_type" validate:"required,oneof=application_wide store_scoped"`
	Name             string  `json:"name" validate:"required,min=3,max=120"`
	Description      *string `json:"description,omitempty"`
	StartsAt         string  `json:"starts_at" validate:"required"`
	EndsAt           string  `json:"ends_at" validate:"required"`
	IsFirstOrderOnly bool    `json:"is_first_order_only"`
	IsStackable      bool    `json:"is_stackable"`
}

type CampaignLifecycleRequest struct {
	CampaignID string `json:"campaign_id" validate:"required,uuid"`
}

type CampaignResponse struct {
	ID           string `json:"id"`
	CampaignType string `json:"campaign_type"`
	OwnerType    string `json:"owner_type"`
	ScopeType    string `json:"scope_type"`
	Status       string `json:"status"`
	Name         string `json:"name"`
}
