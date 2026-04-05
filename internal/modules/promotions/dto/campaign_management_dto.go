package dto

type CampaignFilterRequest struct {
	OwnerType *string `query:"owner_type" validate:"omitempty,oneof=system_admin store_owner"`
	ScopeType *string `query:"scope_type" validate:"omitempty,oneof=application_wide store_scoped"`
	Status    *string `query:"status" validate:"omitempty,oneof=draft active paused expired retired capped"`
	Page      int     `query:"page"`
	Limit     int     `query:"limit"`
}
