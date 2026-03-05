package dto

import (
	"time"

	"github.com/google/uuid"
)

// SetProductTranslationRequest is used to upsert a single field translation for
// a product entity (e.g. product name, product description).
type SetProductTranslationRequest struct {
	ProductID uuid.UUID `json:"product_id" validate:"required"`
	Field     string    `json:"field"      validate:"required,oneof=name description,max=100"`
	Lang      string    `json:"lang"       validate:"required,oneof=en ar"`
	Value     string    `json:"value"      validate:"required"`
}

// ProductTranslationResponse is returned after a successful upsert.
type ProductTranslationResponse struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	Field     string    `json:"field"`
	Lang      string    `json:"lang"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
