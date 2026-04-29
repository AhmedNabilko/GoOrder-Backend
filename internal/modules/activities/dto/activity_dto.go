package dto

import (
	"time"

	"github.com/google/uuid"
)

type ActivityListRequest struct {
	Query      *string    `json:"query,omitempty"`
	CategoryID *uuid.UUID `json:"category_id,omitempty"`
	CityID     *uuid.UUID `json:"city_id,omitempty"`
	ZoneID     *uuid.UUID `json:"zone_id,omitempty"`
	IsActive   *bool      `json:"is_active,omitempty"`
	Sort       string     `json:"sort,omitempty"`
	Order      string     `json:"order,omitempty"`
}

type TranslationInput struct {
	Lang string `json:"lang" validate:"required,oneof=en ar"`
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type ActivityImageResponse struct {
	ID        uuid.UUID `json:"id"`
	ImageURL  string    `json:"image_url"`
	IsDefault bool      `json:"is_default"`
	SortOrder int       `json:"sort_order"`
}

type ActivityLangTranslation struct {
	Lang string `json:"lang"`
	Name string `json:"name"`
}

type ActivityResponse struct {
	ID         uuid.UUID               `json:"id"`
	Name       string                  `json:"name"`
	CategoryID uuid.UUID               `json:"category_id"`
	ZoneID     *uuid.UUID              `json:"zone_id,omitempty"`
	Price      float64                 `json:"price"`
	Date       time.Time               `json:"date"`
	Address    string                  `json:"address"`
	CityID     uuid.UUID               `json:"city_id"`
	MapURL     *string                 `json:"map_url,omitempty"`
	IsActive   bool                    `json:"is_active"`
	Images     []ActivityImageResponse `json:"images"`
}

type AdminActivityResponse struct {
	ID           uuid.UUID                 `json:"id"`
	CategoryID   uuid.UUID                 `json:"category_id"`
	ZoneID       *uuid.UUID                `json:"zone_id,omitempty"`
	Price        float64                   `json:"price"`
	Date         time.Time                 `json:"date"`
	Address      string                    `json:"address"`
	CityID       uuid.UUID                 `json:"city_id"`
	MapURL       *string                   `json:"map_url,omitempty"`
	IsActive     bool                      `json:"is_active"`
	Images       []ActivityImageResponse   `json:"images"`
	Translations []ActivityLangTranslation `json:"translations"`
	CreatedAt    time.Time                 `json:"created_at"`
	UpdatedAt    time.Time                 `json:"updated_at"`
}
