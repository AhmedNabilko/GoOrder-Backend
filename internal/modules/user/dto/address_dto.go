package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateAddressRequest struct {
	Label        string   `json:"label" validate:"omitempty,oneof=home work other" example:"home"`
	AddressLine1 string   `json:"address_line1" validate:"required" example:"123 Tahrir Street"`
	AddressLine2 string   `json:"address_line2" example:"Apartment 5B"`
	City         string   `json:"city" validate:"required" example:"Cairo"`
	State        string   `json:"state" example:"Cairo Governorate"`
	PostalCode   string   `json:"postal_code" example:"11511"`
	Country      string   `json:"country" validate:"required" example:"Egypt"`
	Latitude     *float64 `json:"latitude" validate:"omitempty" example:"30.0444"`
	Longitude    *float64 `json:"longitude" validate:"omitempty" example:"31.2357"`
	IsDefault    bool     `json:"is_default" example:"true"`
}

type UpdateAddressRequest struct {
	Label        *string  `json:"label,omitempty" validate:"omitempty,oneof=home work other" example:"work"`
	AddressLine1 *string  `json:"address_line1,omitempty" validate:"omitempty" example:"456 Nile Street"`
	AddressLine2 *string  `json:"address_line2,omitempty" validate:"omitempty" example:"Building A"`
	City         *string  `json:"city,omitempty" validate:"omitempty" example:"Giza"`
	State        *string  `json:"state,omitempty" validate:"omitempty" example:"Giza Governorate"`
	PostalCode   *string  `json:"postal_code,omitempty" validate:"omitempty" example:"12345"`
	Country      *string  `json:"country,omitempty" validate:"omitempty" example:"Egypt"`
	Latitude     *float64 `json:"latitude,omitempty" validate:"omitempty" example:"30.0131"`
	Longitude    *float64 `json:"longitude,omitempty" validate:"omitempty" example:"31.2089"`
	IsDefault    *bool    `json:"is_default,omitempty" example:"false"`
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
