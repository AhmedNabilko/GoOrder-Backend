package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateCardRequest struct {
	CardNumber     string `json:"card_number" validate:"required,min=13,max=19" example:"4111111111111111"`
	CardHolderName string `json:"card_holder_name" validate:"required" example:"John Doe"`
	ExpiryMonth    int    `json:"expiry_month" validate:"required,min=1,max=12" example:"12"`
	ExpiryYear     int    `json:"expiry_year" validate:"required,min=24" example:"2027"`
	CVV            string `json:"cvv" validate:"required,min=3,max=4" example:"123"`
	IsDefault      bool   `json:"is_default" example:"true"`
}

type UpdateCardRequest struct {
	CardHolderName *string `json:"card_holder_name,omitempty" validate:"omitempty" example:"John Doe"`
	ExpiryMonth    *int    `json:"expiry_month,omitempty" validate:"omitempty,min=1,max=12" example:"12"`
	ExpiryYear     *int    `json:"expiry_year,omitempty" validate:"omitempty,min=24" example:"2028"`
	IsDefault      *bool   `json:"is_default,omitempty" example:"false"`
}

type CardResponse struct {
	ID             uuid.UUID `json:"id"`
	Last4          string    `json:"last4" example:"1111"`
	Brand          string    `json:"brand" example:"visa"`
	ExpiryMonth    int       `json:"expiry_month" example:"12"`
	ExpiryYear     int       `json:"expiry_year" example:"2027"`
	CardHolderName string    `json:"card_holder_name" example:"John Doe"`
	IsDefault      bool      `json:"is_default" example:"true"`
	CreatedAt      time.Time `json:"created_at"`
}
