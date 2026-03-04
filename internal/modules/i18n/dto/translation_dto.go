package dto

import "time"

// CreateTranslationRequest is the request body for POST /translations.
type CreateTranslationRequest struct {
	Key      string `json:"key"      validate:"required,max=255"`
	En       string `json:"en"       validate:"required"`
	Ar       string `json:"ar"       validate:"required"`
	Category string `json:"category" validate:"omitempty,oneof=auth validation error notification general"`
}

// UpdateTranslationRequest is the request body for PUT /translations/:key.
// At least one field must be provided.
type UpdateTranslationRequest struct {
	En       string `json:"en"       validate:"omitempty"`
	Ar       string `json:"ar"       validate:"omitempty"`
	Category string `json:"category" validate:"omitempty,oneof=auth validation error notification general"`
}

// TranslationResponse is the response shape for a single translation entry.
type TranslationResponse struct {
	ID        string    `json:"id"`
	Key       string    `json:"key"`
	En        string    `json:"en"`
	Ar        string    `json:"ar"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
