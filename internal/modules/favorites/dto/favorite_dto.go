package dto

import (
	"time"

	"github.com/google/uuid"
)

type AddFavoriteRequest struct {
	EntityID   uuid.UUID `json:"entity_id" validate:"required,uuid" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	EntityType string    `json:"entity_type" validate:"required,oneof=mall store" example:"store"`
}

type FavoriteResponse struct {
	ID          uuid.UUID `json:"id" example:"f1a2b3c4-d5e6-7890-abcd-ef1234567890"`
	EntityID    uuid.UUID `json:"entity_id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	EntityType  string    `json:"entity_type" example:"store"`
	EntityName  string    `json:"entity_name" example:"Cairo Grill"`
	EntityImage *string   `json:"entity_image,omitempty" example:"https://cdn.goorder.com/stores/logo.webp"`
	CreatedAt   time.Time `json:"created_at" example:"2026-04-28T12:00:00Z"`
}

type FavoriteListResponse struct {
	Items    []FavoriteResponse `json:"items"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

type FavoriteSearchRequest struct {
	Query      *string `json:"query,omitempty" query:"query"`
	EntityType *string `json:"entity_type,omitempty" query:"entity_type" validate:"omitempty,oneof=mall store"`
	Page       int     `json:"page,omitempty" query:"page"`
	PageSize   int     `json:"page_size,omitempty" query:"page_size"`
	SortBy     string  `json:"sort_by,omitempty" query:"sort_by" validate:"omitempty,oneof=created_at entity_name"`
	SortDir    string  `json:"sort_dir,omitempty" query:"sort_dir" validate:"omitempty,oneof=asc desc ASC DESC"`
}
