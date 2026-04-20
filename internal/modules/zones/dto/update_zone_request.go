package dto

// UpdateZoneRequest represents the payload for updating a Zone.
// All fields are optional; only provided fields will be updated.
type UpdateZoneRequest struct {
	Translations []ZoneTranslationInput `json:"translations,omitempty" validate:"omitempty,dive"`
	CityID       *string                `json:"city_id,omitempty" validate:"omitempty,uuid4" example:"550e8400-e29b-41d4-a716-446655440000"`
	Latitude     *float64               `json:"latitude,omitempty" validate:"omitempty,gte=-90,lte=90" example:"30.0444"`
	Longitude    *float64               `json:"longitude,omitempty" validate:"omitempty,gte=-180,lte=180" example:"31.2357"`
}
