package dto

import "time"

// TranslationInput — one entry per language; name required, description optional per lang
type TranslationInput struct {
	Lang        string  `json:"lang"        validate:"required,oneof=en ar"`
	Name        string  `json:"name"        validate:"required,min=1,max=200"`
	Description *string `json:"description" validate:"omitempty,max=1000"`
}

type CreateCategoryRequest struct {
	ParentID     *string            `json:"parent_id"     validate:"omitempty,uuid4"`
	ImageURL     *string            `json:"image_url"     validate:"omitempty,url"`
	Href         *string            `json:"href"          validate:"omitempty,max=500"`
	Color        *string            `json:"color"         validate:"omitempty,max=50"`
	IsNew        bool               `json:"is_new"`
	IsComingSoon bool               `json:"is_coming_soon"`
	IsPublished  bool               `json:"is_published"`
	SortOrder    int                `json:"sort_order"    validate:"min=0"`
	Translations []TranslationInput `json:"translations"  validate:"required,min=1,dive"`
}

type UpdateCategoryRequest struct {
	ParentID     *string            `json:"parent_id"     validate:"omitempty,uuid4"`
	ImageURL     *string            `json:"image_url"     validate:"omitempty,url"`
	Href         *string            `json:"href"          validate:"omitempty,max=500"`
	Color        *string            `json:"color"         validate:"omitempty,max=50"`
	IsNew        *bool              `json:"is_new"`
	IsComingSoon *bool              `json:"is_coming_soon"`
	IsPublished  *bool              `json:"is_published"`
	SortOrder    *int               `json:"sort_order"    validate:"omitempty,min=0"`
	Translations []TranslationInput `json:"translations"  validate:"omitempty,dive"`
}

// CategoryResponse — name/description resolved from EAV rows for the request language
type CategoryResponse struct {
	ID           string             `json:"id"`
	ParentID     *string            `json:"parent_id,omitempty"`
	ImageURL     *string            `json:"image_url,omitempty"`
	Href         *string            `json:"href,omitempty"`
	Color        *string            `json:"color,omitempty"`
	IsNew        bool               `json:"is_new"`
	IsComingSoon bool               `json:"is_coming_soon"`
	IsPublished  bool               `json:"is_published"`
	SortOrder    int                `json:"sort_order"`
	Name         string             `json:"name"`
	Description  *string            `json:"description,omitempty"`
	Children     []CategoryResponse `json:"children,omitempty"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}
