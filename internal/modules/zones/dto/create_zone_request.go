package dto

// CreateZoneRequest represents the payload for creating a Zone.
// Translations (at least one) and CityID are required. Latitude and Longitude are optional.
type CreateZoneRequest struct {
	Translations []ZoneTranslationInput `json:"translations" validate:"required,dive" example:"[{\"lang\":\"en\", \"name\":\"Downtown\"}]"`
	CityID       string                 `json:"city_id" validate:"required,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	Latitude     *float64               `json:"latitude,omitempty" validate:"omitempty,gte=-90,lte=90" example:"30.0444"`
	Longitude    *float64               `json:"longitude,omitempty" validate:"omitempty,gte=-180,lte=180" example:"31.2357"`
}
