package dto

import (
	"time"

	"github.com/google/uuid"
)

// SetEntityTranslationRequest is used to upsert a single field translation for
// a polymorphic entity (e.g. store name, product description).
type SetEntityTranslationRequest struct {
	EntityID   uuid.UUID `json:"entity_id"   validate:"required"`
	EntityType string    `json:"entity_type" validate:"required,max=50"`
	Field      string    `json:"field"       validate:"required,max=100"`
	Lang       string    `json:"lang"        validate:"required,oneof=en ar"`
	Value      string    `json:"value"       validate:"required"`
}

// EntityTranslationResponse is returned after a successful upsert.
type EntityTranslationResponse struct {
	ID         string    `json:"id"`
	EntityID   string    `json:"entity_id"`
	EntityType string    `json:"entity_type"`
	Field      string    `json:"field"`
	Lang       string    `json:"lang"`
	Value      string    `json:"value"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
