package dto

import "time"

// UpdatePreferenceRequest is the request body for PUT /users/preferences.
// All fields are optional; only provided fields are applied to the stored record.
type UpdatePreferenceRequest struct {
	Language string `json:"language" validate:"omitempty,oneof=en ar" example:"ar"`
	Timezone string `json:"timezone" validate:"omitempty,max=50" example:"Africa/Cairo"`
	Currency string `json:"currency" validate:"omitempty,max=10" example:"EGP"`
}

// UserPreferenceResponse is returned by GET and PUT /users/preferences.
type UserPreferenceResponse struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Language  string    `json:"language"`
	Timezone  string    `json:"timezone"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
