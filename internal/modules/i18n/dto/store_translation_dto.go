package dto

import (
	"time"

	"github.com/google/uuid"
)

// SetStoreTranslationRequest is used to upsert a single field translation for
// a store entity (e.g. store name, store description).
type SetStoreTranslationRequest struct {
	StoreID uuid.UUID `json:"store_id" validate:"required"`
	Field   string    `json:"field"    validate:"required,oneof=name description,max=100"`
	Lang    string    `json:"lang"     validate:"required,oneof=en ar"`
	Value   string    `json:"value"    validate:"required"`
}

// StoreTranslationResponse is returned after a successful upsert.
type StoreTranslationResponse struct {
	ID        string    `json:"id"`
	StoreID   string    `json:"store_id"`
	Field     string    `json:"field"`
	Lang      string    `json:"lang"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
