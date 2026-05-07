package dto

type UpdateOfferRequest struct {
	StartAt       *string        `json:"start_at,omitempty" validate:"omitempty" example:"2026-05-01T00:00:00Z"`
	EndAt         *string        `json:"end_at,omitempty" validate:"omitempty" example:"2026-05-31T23:59:59Z"`
	Name          *LocalizedText `json:"name,omitempty" validate:"omitempty"`
	Description   *LocalizedText `json:"description,omitempty" validate:"omitempty"`
	ImageURL      *string        `json:"image_url,omitempty" validate:"omitempty,url" example:"https://cdn.example.com/offers/bundles/550e8400-e29b-41d4-a716-446655440000.jpg"`
	EndAtProvided bool           `json:"-"`
}
