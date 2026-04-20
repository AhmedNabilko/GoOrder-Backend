package dto

// ZoneTranslationInput represents a translation entry for a Zone.
type ZoneTranslationInput struct {
	Lang string `json:"lang" validate:"required,oneof=en ar" example:"en"`
	Name string `json:"name" validate:"required,min=1,max=255" example:"Downtown"`
}
