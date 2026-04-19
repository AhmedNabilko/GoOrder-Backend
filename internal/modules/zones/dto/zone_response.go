package dto

import (
	"time"

	citiesdto "github.com/robaa12/goorder-backend/internal/modules/cities/dto"
)

// ZoneResponse is returned when fetching a single zone by ID.
// It includes the zone's data plus the resolved city response.
type ZoneResponse struct {
	ID        string                 `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name      string                 `json:"name" example:"Downtown"`
	CityID    string                 `json:"city_id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	City      citiesdto.CityResponse `json:"city"`
	Latitude  *float64               `json:"latitude,omitempty" example:"30.0444"`
	Longitude *float64               `json:"longitude,omitempty" example:"31.2357"`
	CreatedAt time.Time              `json:"created_at" example:"2026-03-24T00:00:00Z"`
	UpdatedAt time.Time              `json:"updated_at" example:"2026-03-24T00:00:00Z"`
}

// ZoneListItem is a lightweight representation for listing zones.
// It includes only zone metadata and the associated city ID.
type ZoneListItem struct {
	ID        string    `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name      string    `json:"name" example:"Downtown"`
	CityID    string    `json:"city_id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	Latitude  *float64  `json:"latitude,omitempty" example:"30.0444"`
	Longitude *float64  `json:"longitude,omitempty" example:"31.2357"`
	CreatedAt time.Time `json:"created_at" example:"2026-03-24T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2026-03-24T00:00:00Z"`
}
