package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateAddressRequest struct {
	Label        string   `json:"label" validate:"omitempty,oneof=home work other"`
	AddressLine1 string   `json:"address_line1" validate:"required"`
	AddressLine2 string   `json:"address_line2"`
	City         string   `json:"city" validate:"required"`
	State        string   `json:"state"`
	PostalCode   string   `json:"postal_code"`
	Country      string   `json:"country" validate:"required"`
	Latitude     *float64 `json:"latitude" validate:"omitempty"`
	Longitude    *float64 `json:"longitude" validate:"omitempty"`
	IsDefault    bool     `json:"is_default"`
}

type UpdateAddressRequest struct {
	Label        *string  `json:"label,omitempty" validate:"omitempty,oneof=home work other"`
	AddressLine1 *string  `json:"address_line1,omitempty" validate:"omitempty"`
	AddressLine2 *string  `json:"address_line2,omitempty" validate:"omitempty"`
	City         *string  `json:"city,omitempty" validate:"omitempty"`
	State        *string  `json:"state,omitempty" validate:"omitempty"`
	PostalCode   *string  `json:"postal_code,omitempty" validate:"omitempty"`
	Country      *string  `json:"country,omitempty" validate:"omitempty"`
	Latitude     *float64 `json:"latitude,omitempty" validate:"omitempty"`
	Longitude    *float64 `json:"longitude,omitempty" validate:"omitempty"`
	IsDefault    *bool    `json:"is_default,omitempty"`
}

type AddressResponse struct {
	ID           uuid.UUID `json:"id"`
	Label        string    `json:"label"`
	AddressLine1 string    `json:"address_line1"`
	AddressLine2 *string   `json:"address_line2,omitempty"`
	City         string    `json:"city"`
	State        *string   `json:"state,omitempty"`
	PostalCode   *string   `json:"postal_code,omitempty"`
	Country      string    `json:"country"`
	Latitude     *float64  `json:"latitude,omitempty"`
	Longitude    *float64  `json:"longitude,omitempty"`
	IsDefault    bool      `json:"is_default"`
	CreatedAt    time.Time `json:"created_at"`
}
