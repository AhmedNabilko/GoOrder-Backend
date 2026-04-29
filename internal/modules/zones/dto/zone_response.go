package dto

import (
	"time"

	categorydto "github.com/robaa12/goorder-backend/internal/modules/categories/dto"
)

// ZoneResponse is returned when fetching a single zone by ID.
// It includes the zone's data plus the resolved city response.
type ZoneResponse struct {
	ID          string                         `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name        string                         `json:"name" example:"Downtown"`
	CityID      string                         `json:"city_id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	CityName    string                         `json:"city_name" example:"Cairo"`
	StoresCount int                            `json:"stores_count" example:"12"`
	MallsCount  int                            `json:"malls_count" example:"3"`
	Categories  []categorydto.CategoryResponse `json:"categories,omitempty"`
	Latitude    *float64                       `json:"latitude,omitempty" example:"30.0444"`
	Longitude   *float64                       `json:"longitude,omitempty" example:"31.2357"`
	CreatedAt   time.Time                      `json:"created_at" example:"2026-03-24T00:00:00Z"`
	UpdatedAt   time.Time                      `json:"updated_at" example:"2026-03-24T00:00:00Z"`
}

// ZoneListItem is a lightweight representation for listing zones.
// It includes only zone metadata and the associated city ID.
type ZoneListItem struct {
	ID          string    `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name        string    `json:"name" example:"Downtown"`
	CityID      string    `json:"city_id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	CityName    string    `json:"city_name" example:"Cairo"`
	StoresCount int       `json:"stores_count" example:"12"`
	MallsCount  int       `json:"malls_count" example:"3"`
	Latitude    *float64  `json:"latitude,omitempty" example:"30.0444"`
	Longitude   *float64  `json:"longitude,omitempty" example:"31.2357"`
	CreatedAt   time.Time `json:"created_at" example:"2026-03-24T00:00:00Z"`
	UpdatedAt   time.Time `json:"updated_at" example:"2026-03-24T00:00:00Z"`
}

// AdminZoneResponse is returned when fetching a zone for admin editing.
// It includes all translations instead of a resolved name string.
type AdminZoneResponse struct {
	ID           string                         `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Translations []ZoneTranslationInput         `json:"translations"`
	CityID       string                         `json:"city_id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	StoresCount  int                            `json:"stores_count" example:"12"`
	MallsCount   int                            `json:"malls_count" example:"3"`
	Categories   []categorydto.CategoryResponse `json:"categories,omitempty"`
	Latitude     *float64                       `json:"latitude,omitempty" example:"30.0444"`
	Longitude    *float64                       `json:"longitude,omitempty" example:"31.2357"`
	CreatedAt    time.Time                      `json:"created_at" example:"2026-03-24T00:00:00Z"`
	UpdatedAt    time.Time                      `json:"updated_at" example:"2026-03-24T00:00:00Z"`
}
