package dto

import "time"

type TranslationInput struct {
	Lang        string  `json:"lang" validate:"required,oneof=en ar" example:"en"`
	Name        string  `json:"name" validate:"required,min=1,max=200" example:"Classic Burger"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=1000" example:"A delicious classic burger"`
}

type OptionValueTranslationInput struct {
	Lang string `json:"lang" validate:"required,oneof=en ar" example:"en"`
	Name string `json:"name" validate:"required,min=1,max=200" example:"Large"`
}

type OptionGroupTranslationInput struct {
	Lang string `json:"lang" validate:"required,oneof=en ar" example:"en"`
	Name string `json:"name" validate:"required,min=1,max=200" example:"Size"`
}

type OptionValueInput struct {
	ID              *string                       `json:"id,omitempty" validate:"omitempty,uuid4" example:"123e4567-e89b-12d3-a456-426614174000"`
	PriceAdjustment float64                       `json:"price_adjustment" example:"2.50"`
	IsAvailable     bool                          `json:"is_available" example:"true"`
	SortOrder       int                           `json:"sort_order" example:"1"`
	Translations    []OptionValueTranslationInput `json:"translations" validate:"required,min=1,dive"`
}

type OptionGroupInput struct {
	ID            *string                       `json:"id,omitempty" validate:"omitempty,uuid4" example:"123e4567-e89b-12d3-a456-426614174000"`
	MinSelections int                           `json:"min_selections" example:"1"`
	MaxSelections *int                          `json:"max_selections,omitempty" example:"1"`
	SortOrder     int                           `json:"sort_order" example:"1"`
	Translations  []OptionGroupTranslationInput `json:"translations" validate:"required,min=1,dive"`
	Values        []OptionValueInput            `json:"values" validate:"required,min=1,dive"`
}

type PriceInput struct {
	Base      float64  `json:"base" validate:"required,min=0" example:"15.00"`
	CompareAt *float64 `json:"compare_at,omitempty" validate:"omitempty,min=0" example:"18.00"`
}

type PriceResponse struct {
	Base      float64  `json:"base" example:"15.00"`
	CompareAt *float64 `json:"compare_at,omitempty" example:"18.00"`
}

type ImageInput struct {
	URL       string `json:"url" validate:"required,url" example:"https://example.com/image.jpg"`
	IsPrimary bool   `json:"is_primary" example:"true"`
}

type ImageResponse struct {
	ID        string `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	URL       string `json:"url" example:"https://example.com/image.jpg"`
	IsPrimary bool   `json:"is_primary" example:"true"`
	SortOrder int    `json:"sort_order" example:"0"`
}

type ImageUploadResponse struct {
	URL string `json:"url" example:"https://example.com/image.jpg"`
}

type CreateMenuItemRequest struct {
	CategoryID   *string            `json:"category_id,omitempty" validate:"omitempty,uuid4" example:"123e4567-e89b-12d3-a456-426614174000"`
	Price        PriceInput         `json:"price" validate:"required"`
	IsAvailable  bool               `json:"is_available" example:"true"`
	IsActive     bool               `json:"is_active" example:"true"`
	SortOrder    int                `json:"sort_order" example:"1"`
	Translations []TranslationInput `json:"translations" validate:"required,min=1,dive"`
	Images       []ImageInput       `json:"images,omitempty" validate:"omitempty,dive"`
	Variants     []OptionGroupInput `json:"variants,omitempty" validate:"omitempty,dive"`
	Options      []OptionGroupInput `json:"options,omitempty" validate:"omitempty,dive"`
}

type MenuItemListResponse struct {
	ID              string         `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	StoreID         string         `json:"store_id" example:"123e4567-e89b-12d3-a456-426614174001"`
	CategoryID      *string        `json:"category_id,omitempty" example:"123e4567-e89b-12d3-a456-426614174002"`
	Name            string         `json:"name" example:"Classic Burger"`
	Description     *string        `json:"description,omitempty" example:"A delicious classic burger"`
	Price           PriceResponse  `json:"price"`
	PriceBefore     float64        `json:"price_before" example:"15.00"`
	PriceAfter      float64        `json:"price_after" example:"12.00"`
	DiscountOfferID *string        `json:"discount_offer_id,omitempty" example:"123e4567-e89b-12d3-a456-426614174000"`
	IsAvailable     bool           `json:"is_available" example:"true"`
	IsActive        bool           `json:"is_active" example:"true"`
	SortOrder       int            `json:"sort_order" example:"1"`
	PrimaryImage    *ImageResponse `json:"primary_image,omitempty"`
	CreatedAt       time.Time      `json:"created_at" example:"2026-03-24T00:00:00Z"`
	UpdatedAt       time.Time      `json:"updated_at" example:"2026-03-24T00:00:00Z"`
}

type MenuItemResponse struct {
	ID              string                `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	StoreID         string                `json:"store_id" example:"123e4567-e89b-12d3-a456-426614174001"`
	CategoryID      *string               `json:"category_id,omitempty" example:"123e4567-e89b-12d3-a456-426614174002"`
	Name            string                `json:"name" example:"Classic Burger"`
	Description     *string               `json:"description,omitempty" example:"A delicious classic burger"`
	Price           PriceResponse         `json:"price"`
	PriceBefore     float64               `json:"price_before" example:"15.00"`
	PriceAfter      float64               `json:"price_after" example:"12.00"`
	DiscountOfferID *string               `json:"discount_offer_id,omitempty" example:"123e4567-e89b-12d3-a456-426614174000"`
	IsAvailable     bool                  `json:"is_available" example:"true"`
	IsActive        bool                  `json:"is_active" example:"true"`
	SortOrder       int                   `json:"sort_order" example:"1"`
	Images          []ImageResponse       `json:"images"`
	Variants        []OptionGroupResponse `json:"variants"`
	Options         []OptionGroupResponse `json:"options"`
	CreatedAt       time.Time             `json:"created_at" example:"2026-03-24T00:00:00Z"`
	UpdatedAt       time.Time             `json:"updated_at" example:"2026-03-24T00:00:00Z"`
}

type OptionGroupResponse struct {
	ID            string                `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Name          string                `json:"name" example:"Size"`
	IsRequired    bool                  `json:"is_required" example:"true"`
	MinSelections int                   `json:"min_selections" example:"1"`
	MaxSelections *int                  `json:"max_selections,omitempty" example:"1"`
	SortOrder     int                   `json:"sort_order" example:"1"`
	Values        []OptionValueResponse `json:"values"`
}

type OptionValueResponse struct {
	ID              string  `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Name            string  `json:"name" example:"Large"`
	PriceAdjustment float64 `json:"price_adjustment" example:"2.50"`
	IsAvailable     bool    `json:"is_available" example:"true"`
	SortOrder       int     `json:"sort_order" example:"1"`
}

type ListMenuItemsFilter struct {
	CategoryID  *string  `query:"category_id" validate:"omitempty,uuid4" example:"123e4567-e89b-12d3-a456-426614174000"`
	IsAvailable *bool    `query:"is_available" example:"true"`
	IsActive    *bool    `query:"is_active" example:"true"`
	Search      string   `query:"search" validate:"omitempty,max=200" example:"burger"`
	MinPrice    *float64 `query:"min_price" validate:"omitempty,min=0" example:"5.00"`
	MaxPrice    *float64 `query:"max_price" validate:"omitempty,min=0" example:"50.00"`
	SortBy      string   `query:"sort_by" validate:"omitempty,oneof=price sort_order created_at" example:"price"`
	SortDir     string   `query:"sort_dir" validate:"omitempty,oneof=asc desc" example:"asc"`
	Page        int      `query:"page" validate:"omitempty,min=1" example:"1"`
	Limit       int      `query:"limit" validate:"omitempty,min=1,max=100" example:"20"`
}

type BulkToggleRequest struct {
	IDs         []string `json:"ids" validate:"required,min=1,dive,uuid4" example:"123e4567-e89b-12d3-a456-426614174000,123e4567-e89b-12d3-a456-426614174001"`
	IsAvailable *bool    `json:"is_available,omitempty" example:"true"`
	IsActive    *bool    `json:"is_active,omitempty" example:"true"`
}

type BulkToggleResponse struct {
	UpdatedCount int `json:"updated_count" example:"2"`
}

type UpdateMenuItemRequest struct {
	CategoryID   *string            `json:"category_id,omitempty" validate:"omitempty,uuid4" example:"123e4567-e89b-12d3-a456-426614174000"`
	Price        *PriceInput        `json:"price,omitempty" validate:"omitempty"`
	IsAvailable  *bool              `json:"is_available,omitempty" example:"true"`
	IsActive     *bool              `json:"is_active,omitempty" example:"true"`
	SortOrder    *int               `json:"sort_order,omitempty" validate:"omitempty,min=0" example:"1"`
	Translations []TranslationInput `json:"translations,omitempty" validate:"omitempty,dive"`
	Images       []ImageInput       `json:"images,omitempty" validate:"omitempty,dive"`
	Variants     []OptionGroupInput `json:"variants,omitempty" validate:"omitempty,dive"`
	Options      []OptionGroupInput `json:"options,omitempty" validate:"omitempty,dive"`
}

type AdminListMenuItemsFilter struct {
	CategoryID     *string  `query:"category_id" validate:"omitempty,uuid4" example:"123e4567-e89b-12d3-a456-426614174000"`
	IsAvailable    *bool    `query:"is_available" example:"true"`
	IsActive       *bool    `query:"is_active" example:"true"`
	Search         string   `query:"search" validate:"omitempty,max=200" example:"burger"`
	MinPrice       *float64 `query:"min_price" validate:"omitempty,min=0" example:"5.00"`
	MaxPrice       *float64 `query:"max_price" validate:"omitempty,min=0" example:"50.00"`
	SortBy         string   `query:"sort_by" validate:"omitempty,oneof=price sort_order created_at" example:"price"`
	SortDir        string   `query:"sort_dir" validate:"omitempty,oneof=asc desc" example:"asc"`
	Page           int      `query:"page" validate:"omitempty,min=1" example:"1"`
	Limit          int      `query:"limit" validate:"omitempty,min=1,max=100" example:"20"`
	IncludeDeleted bool     `query:"include_deleted" example:"false"`
}

// MenuSection groups full menu items under a single category for the store menu endpoint
type MenuSection struct {
	CategoryID   *string            `json:"category_id"`
	CategoryName string             `json:"category_name"`
	Items        []MenuItemResponse `json:"items"`
}

// StoreSectionedMenuResponse is the top-level response for GET /stores/{store_id}/menu
type StoreSectionedMenuResponse struct {
	Sections []MenuSection `json:"sections"`
}

// --- Edit endpoint DTOs (all translations returned for store owner editing) ---

type MenuItemTranslationData struct {
	Lang        string  `json:"lang" example:"en"`
	Name        string  `json:"name" example:"Classic Burger"`
	Description *string `json:"description,omitempty" example:"A delicious classic burger"`
}

type OptionValueTranslationData struct {
	Lang string `json:"lang" example:"en"`
	Name string `json:"name" example:"Large"`
}

type OptionGroupTranslationData struct {
	Lang string `json:"lang" example:"en"`
	Name string `json:"name" example:"Size"`
}

type OptionValueEditResponse struct {
	ID              string                       `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	PriceAdjustment float64                      `json:"price_adjustment" example:"2.50"`
	IsAvailable     bool                         `json:"is_available" example:"true"`
	SortOrder       int                          `json:"sort_order" example:"1"`
	Translations    []OptionValueTranslationData `json:"translations"`
}

type OptionGroupEditResponse struct {
	ID            string                       `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	IsRequired    bool                         `json:"is_required" example:"true"`
	MinSelections int                          `json:"min_selections" example:"1"`
	MaxSelections *int                         `json:"max_selections,omitempty" example:"1"`
	SortOrder     int                          `json:"sort_order" example:"1"`
	Translations  []OptionGroupTranslationData `json:"translations"`
	Values        []OptionValueEditResponse    `json:"values"`
}

type MenuItemEditResponse struct {
	ID           string                    `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	StoreID      string                    `json:"store_id" example:"123e4567-e89b-12d3-a456-426614174001"`
	CategoryID   *string                   `json:"category_id,omitempty" example:"123e4567-e89b-12d3-a456-426614174002"`
	Price        PriceResponse             `json:"price"`
	IsAvailable  bool                      `json:"is_available" example:"true"`
	IsActive     bool                      `json:"is_active" example:"true"`
	SortOrder    int                       `json:"sort_order" example:"1"`
	Images       []ImageResponse           `json:"images"`
	Translations []MenuItemTranslationData `json:"translations"`
	Variants     []OptionGroupEditResponse `json:"variants"`
	Options      []OptionGroupEditResponse `json:"options"`
	CreatedAt    time.Time                 `json:"created_at" example:"2026-03-24T00:00:00Z"`
	UpdatedAt    time.Time                 `json:"updated_at" example:"2026-03-24T00:00:00Z"`
}

// --- Reorder DTOs ---

type ReorderItem struct {
	ID        string `json:"id" validate:"required,uuid4" example:"123e4567-e89b-12d3-a456-426614174000"`
	SortOrder int    `json:"sort_order" validate:"min=0" example:"1"`
}

type ReorderRequest struct {
	Items []ReorderItem `json:"items" validate:"required,min=1,dive"`
}

type ReorderResponse struct {
	UpdatedCount int `json:"updated_count" example:"3"`
}

// --- Single-item toggle DTO ---

type ToggleMenuItemRequest struct {
	IsAvailable *bool `json:"is_available,omitempty" example:"true"`
	IsActive    *bool `json:"is_active,omitempty" example:"true"`
}
