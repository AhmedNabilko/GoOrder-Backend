package dto

// ZoneTranslationInput represents a translation entry for a Zone.
// Example (English): {"lang":"en","name":"Downtown"}
// Example (Arabic) : {"lang":"ar","name":"وسط المدينة"}
//
// swagger:model ZoneTranslationInput
type ZoneTranslationInput struct {
	Lang string `json:"lang" validate:"required,oneof=en ar" example:"en"`
	Name string `json:"name" validate:"required,min=1,max=255" example:"Downtown"`
}
