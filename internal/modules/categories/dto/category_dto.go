package dto

import (
	"time"

	"github.com/google/uuid"
)

// TranslationInput — one entry per language; name required, description optional per lang
type TranslationInput struct {
	Lang        string  `json:"lang"        validate:"required,oneof=en ar"  example:"en"`
	Name        string  `json:"name"        validate:"required,min=1,max=200" example:"Electronics"`
	Description *string `json:"description" validate:"omitempty,max=1000"     example:"All electronic devices and accessories"`
}

type CreateCategoryRequest struct {
	ParentID     *string            `json:"parent_id"     validate:"omitempty,uuid4"  example:"550e8400-e29b-41d4-a716-446655440000"`
	Slug         *string            `json:"slug"          validate:"omitempty,min=1,max=255" example:"electronics"`
	ImageURL     *string            `json:"image_url"     validate:"omitempty,url"     example:"https://cdn.goorder.com/categories/electronics.webp"`
	ImageURLs    []string           `json:"-"`
	Href         *string            `json:"href"          validate:"omitempty,max=500" example:"/categories/electronics"`
	Color        *string            `json:"color"         validate:"omitempty,max=50"  example:"#FF5733"`
	IsNew        bool               `json:"is_new"                                      example:"false"`
	IsComingSoon bool               `json:"is_coming_soon"                              example:"false"`
	IsPublished  bool               `json:"is_published"                                example:"true"`
	SortOrder    int                `json:"sort_order"    validate:"min=0"              example:"1"`
	Translations []TranslationInput `json:"translations"  validate:"required,min=1,dive"`
}

type UpdateCategoryRequest struct {
	ParentID      *string            `json:"parent_id"         validate:"omitempty,uuid4"  example:"550e8400-e29b-41d4-a716-446655440000"`
	ClearParentID bool               `json:"clear_parent_id"  validate:"omitempty"        example:"true"`
	ImageURL      *string            `json:"image_url"         validate:"omitempty,url"     example:"https://cdn.goorder.com/categories/electronics.webp"`
	ImageURLs     []string           `json:"-"`
	Href          *string            `json:"href"              validate:"omitempty,max=500" example:"/categories/electronics"`
	Color         *string            `json:"color"             validate:"omitempty,max=50"  example:"#FF5733"`
	IsNew         *bool              `json:"is_new"                                        example:"false"`
	IsComingSoon  *bool              `json:"is_coming_soon"                            example:"false"`
	IsPublished   *bool              `json:"is_published"                              example:"true"`
	SortOrder     *int               `json:"sort_order"        validate:"omitempty,min=0"   example:"1"`
	Translations  []TranslationInput `json:"translations"      validate:"omitempty,dive"`
}

type CategoryImageResponse struct {
	ID        uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440001"`
	URL       string    `json:"url" example:"https://cdn.goorder.com/categories/electronics-1.webp"`
	SortOrder int       `json:"sort_order" example:"0"`
}

// CategoryResponse — name/description resolved from EAV rows for the request language
type CategoryResponse struct {
	ID           string                  `json:"id"                       example:"550e8400-e29b-41d4-a716-446655440000"`
	Slug         string                  `json:"slug"                     example:"electronics"`
	ParentID     *string                 `json:"parent_id,omitempty"      example:"7f3d9c2e-8b4a-4f1e-9d6c-123456789abc"`
	ImageURL     *string                 `json:"image_url,omitempty"      example:"https://cdn.goorder.com/categories/electronics.webp"`
	Images       []CategoryImageResponse `json:"images,omitempty"`
	Href         *string                 `json:"href,omitempty"           example:"/categories/electronics"`
	Color        *string                 `json:"color,omitempty"          example:"#FF5733"`
	IsNew        bool                    `json:"is_new"                   example:"false"`
	IsComingSoon bool                    `json:"is_coming_soon"           example:"false"`
	IsPublished  bool                    `json:"is_published"             example:"true"`
	SortOrder    int                     `json:"sort_order"               example:"1"`
	Name         string                  `json:"name"                     example:"Electronics"`
	Description  *string                 `json:"description,omitempty"    example:"All electronic devices and accessories"`
	Children     []CategoryResponse      `json:"children,omitempty"`
	CreatedAt    time.Time               `json:"created_at"               example:"2026-03-01T12:00:00Z"`
	UpdatedAt    time.Time               `json:"updated_at"               example:"2026-03-10T08:30:00Z"`
	StoreCount   int                     `json:"store_count"              example:"5"`
}
