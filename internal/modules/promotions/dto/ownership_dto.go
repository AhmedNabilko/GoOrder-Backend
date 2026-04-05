package dto

type OwnershipCheckRequest struct {
	ActorRole string  `json:"actor_role" validate:"required,oneof=admin store_owner"`
	OwnerType string  `json:"owner_type" validate:"required,oneof=system_admin store_owner"`
	OwnerID   *string `json:"owner_id,omitempty"`
	ScopeType string  `json:"scope_type" validate:"required,oneof=application_wide store_scoped"`
}
