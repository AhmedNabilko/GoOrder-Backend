package dto

import "time"

// CheckUpdateRequest is the payload from a mobile client requesting update status.
type CheckUpdateRequest struct {
	AppKey         string `json:"app_key"         validate:"required"        example:"customer-app"`
	CurrentVersion string `json:"current_version" validate:"required,min=5"  example:"1.4.2"`
}

// CheckUpdateResponse describes the update decision returned to the mobile client.
type CheckUpdateResponse struct {
	UpdateAvailable bool   `json:"update_available" example:"true"`
	UpdateRequired  bool   `json:"update_required"  example:"false"`
	TargetVersion   string `json:"target_version,omitempty" example:"1.5.0"`
	Message         string `json:"message,omitempty"        example:"New version available"`
}

// UpsertUpdateConfigRequest is the admin payload for creating or updating an app's update configuration.
type UpsertUpdateConfigRequest struct {
	UpdateEnabled bool   `json:"update_enabled"  validate:"required"         example:"true"`
	LatestVersion string `json:"latest_version"  validate:"required,min=5"   example:"1.5.0"`
	UpdateType    string `json:"update_type"     validate:"required,oneof=optional required" example:"required"`
	UpdateMessage string `json:"update_message"  validate:"omitempty,max=500" example:"Critical update required"`
}

// UpdateConfigResponse represents a single app's update configuration returned to admins.
type UpdateConfigResponse struct {
	AppKey        string    `json:"app_key"          example:"customer-app"`
	UpdateEnabled bool      `json:"update_enabled"   example:"true"`
	LatestVersion string    `json:"latest_version"   example:"1.5.0"`
	UpdateType    string    `json:"update_type"      example:"required"`
	UpdateMessage string    `json:"update_message"   example:"Critical update required"`
	LastUpdatedAt time.Time `json:"last_updated_at"  example:"2026-04-01T06:00:00Z"`
}
