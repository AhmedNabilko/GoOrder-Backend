package dto

import "time"

// CreateTranslationRequest is the request body for POST /translations.
type CreateTranslationRequest struct {
	Key      string `json:"key"      validate:"required,max=255" example:"auth.invalid_credentials"`
	En       string `json:"en"       validate:"required" example:"Invalid credentials"`
	Ar       string `json:"ar"       validate:"required" example:"بيانات اعتماد غير صحيحة"`
	Category string `json:"category" validate:"omitempty,oneof=auth validation error notification general" example:"auth"`
}

// UpdateTranslationRequest is the request body for PUT /translations/:key.
// At least one field must be provided.
type UpdateTranslationRequest struct {
	En       string `json:"en"       validate:"omitempty" example:"Invalid credentials"`
	Ar       string `json:"ar"       validate:"omitempty" example:"بيانات اعتماد غير صحيحة"`
	Category string `json:"category" validate:"omitempty,oneof=auth validation error notification general" example:"auth"`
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
