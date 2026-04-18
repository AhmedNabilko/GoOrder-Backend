package dto

import "time"

// TranslationInput aligns with the existing EAV methodology.
// Fields is a dynamic map of field_name -> value (e.g. {"name": "Ramadan Sale", "description": "...", "heading": "..."})
// At minimum, translations for lang "en" must include the "name" key.
type TranslationInput struct {
	Lang   string            `json:"lang"   validate:"required,oneof=en ar" example:"en"`
	Fields map[string]string `json:"fields" validate:"required,min=1"`
}

// CodeInput allows adding specific promo codes upon campaign creation.
// Code is optional; if empty, it will be auto-generated from the campaign's English name.
type CodeInput struct {
	Code    *string `json:"code"     validate:"omitempty,min=3,max=50"`
	MaxUses int     `json:"max_uses" validate:"required,min=1"`
}

// CreateCampaignRequest encapsulates data for both Admin & StoreOwner operations.
// Service layer restricts Admin item mapping privileges if campaign applies to a separate StoreOwner.
type CreateCampaignRequest struct {
	StoreID               *string   `json:"store_id"                 validate:"required,uuid4"`
	Status                string    `json:"status"                   validate:"required,oneof=draft active inactive"`
	DiscountValue         float64   `json:"discount_value"           validate:"min=0"`
	IsDiscountPercentage  bool      `json:"is_discount_percentage"`
	ShippingDiscountValue float64   `json:"shipping_discount_value"  validate:"min=0"`
	IsShippingPercentage  bool      `json:"is_shipping_percentage"`
	IsCodeBased           bool      `json:"is_code_based"`
	GlobalLimit           int       `json:"global_limit"             validate:"min=0"`
	Priority              int       `json:"priority"                 validate:"min=0"`
	IsStackable           bool      `json:"is_stackable"`
	Color                 *string   `json:"color"                    validate:"omitempty,max=50"`
	ImageURL              *string   `json:"image_url"                validate:"omitempty,url"`
	Action                *string   `json:"action"                   validate:"omitempty,max=255"`
	StartsAt              time.Time `json:"starts_at"                validate:"required"`
	EndsAt                time.Time `json:"ends_at"                  validate:"required,gtfield=StartsAt"`

	Translations []TranslationInput `json:"translations"             validate:"required,min=1,dive"`

	ItemIDs []string    `json:"item_ids"                 validate:"omitempty,dive,uuid4"`
	Codes   []CodeInput `json:"codes"                    validate:"omitempty,dive"`
}

// UpdateCampaignRequest matches Create but fields are optional pointers
type UpdateCampaignRequest struct {
	Status                *string    `json:"status,omitempty"                  validate:"omitempty,oneof=draft active inactive"`
	DiscountValue         *float64   `json:"discount_value,omitempty"          validate:"omitempty,min=0"`
	IsDiscountPercentage  *bool      `json:"is_discount_percentage,omitempty"`
	ShippingDiscountValue *float64   `json:"shipping_discount_value,omitempty" validate:"omitempty,min=0"`
	IsShippingPercentage  *bool      `json:"is_shipping_percentage,omitempty"`
	IsCodeBased           *bool      `json:"is_code_based,omitempty"`
	GlobalLimit           *int       `json:"global_limit,omitempty"            validate:"omitempty,min=0"`
	Priority              *int       `json:"priority,omitempty"                validate:"omitempty,min=0"`
	IsStackable           *bool      `json:"is_stackable,omitempty"`
	Color                 *string    `json:"color,omitempty"                   validate:"omitempty,max=50"`
	ImageURL              *string    `json:"image_url,omitempty"               validate:"omitempty,url"`
	Action                *string    `json:"action,omitempty"                  validate:"omitempty,max=255"`
	StartsAt              *time.Time `json:"starts_at,omitempty"`
	EndsAt                *time.Time `json:"ends_at,omitempty"                 validate:"omitempty,gtfield=StartsAt"`

	Translations []TranslationInput `json:"translations,omitempty"            validate:"omitempty,dive"`
	ItemIDs      *[]string          `json:"item_ids,omitempty"                validate:"omitempty,dive,uuid4"`
}

// CampaignCodeResponse encapsulates campaign codes data
type CampaignCodeResponse struct {
	Code      string `json:"code"`
	MaxUses   int    `json:"max_uses"`
	UsedCount int    `json:"used_count"`
}

// CampaignResponse merges translation data directly onto the object based on the requested language
type CampaignResponse struct {
	ID                    string                 `json:"id"`
	StoreID               string                 `json:"store_id"`
	OwnerID               *string                `json:"owner_id,omitempty"`
	Status                string                 `json:"status"`
	Name                  string                 `json:"name"`
	Description           *string                `json:"description,omitempty"`
	DiscountValue         float64                `json:"discount_value"`
	IsDiscountPercentage  bool                   `json:"is_discount_percentage"`
	ShippingDiscountValue float64                `json:"shipping_discount_value"`
	IsShippingPercentage  bool                   `json:"is_shipping_percentage"`
	IsCodeBased           bool                   `json:"is_code_based"`
	GlobalLimit           int                    `json:"global_limit"`
	UsedCount             int                    `json:"used_count"`
	Priority              int                    `json:"priority"`
	IsStackable           bool                   `json:"is_stackable"`
	Color                 *string                `json:"color,omitempty"`
	ImageURL              *string                `json:"image_url,omitempty"`
	Action                *string                `json:"action,omitempty"`
	StartsAt              time.Time              `json:"starts_at"`
	EndsAt                time.Time              `json:"ends_at"`
	ItemIDs               []string               `json:"item_ids,omitempty"`
	Codes                 []CampaignCodeResponse `json:"codes,omitempty"`
	CreatedAt             time.Time              `json:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at"`
}

// ListCampaignFilters defines query parameters accepted by all List endpoints
type ListCampaignFilters struct {
	Lang         string  `json:"lang"          form:"lang"`          // language for name resolution, defaults to "en"
	SearchName   *string `json:"name"          form:"name"`          // substring search on translated name
	Status       *string `json:"status"        form:"status"`        // draft | active | inactive
	StartDate    *string `json:"start_date"    form:"start_date"`    // RFC3339 datetime lower bound
	EndDate      *string `json:"end_date"      form:"end_date"`      // RFC3339 datetime upper bound
	IsPercentage *bool   `json:"is_percentage" form:"is_percentage"` // filter percentage-type discounts
	FreeShipping *bool   `json:"free_shipping" form:"free_shipping"` // only free-shipping campaigns
	ItemDiscount *bool   `json:"item_discount" form:"item_discount"` // only item-discount campaigns
	Page         int     `json:"page"          form:"page"`          // 1-based
	Limit        int     `json:"limit"         form:"limit"`         // default 20
}

// ListCampaignsResponse wraps a paginated list result
type ListCampaignsResponse struct {
	Data       []*CampaignResponse `json:"campaigns"`
	TotalCount int64               `json:"total_count"`
	Page       int                 `json:"page"`
	Limit      int                 `json:"limit"`
}

// ─── Public API DTOs ─────────────────────────────────────────────────────────

// OfferDetails encapsulates combined discount rules for simple frontend consumption.
type OfferDetails struct {
	HasItemDiscount              bool    `json:"has_item_discount"`
	ItemDiscountValue            float64 `json:"item_discount_value"`
	IsItemDiscountPercentage     bool    `json:"is_item_discount_percentage"`
	HasShippingDiscount          bool    `json:"has_shipping_discount"`
	ShippingDiscountValue        float64 `json:"shipping_discount_value"`
	IsShippingDiscountPercentage bool    `json:"is_shipping_discount_percentage"`
}

// PublicCampaignResponse is a lean version of CampaignResponse for public disclosure.
type PublicCampaignResponse struct {
	ID          string       `json:"id"`
	StoreID     string       `json:"store_id"`
	Name        string       `json:"name"`
	Description *string      `json:"description,omitempty"`
	Offer       OfferDetails `json:"offer"`
	ItemIDs     []string     `json:"item_ids,omitempty"`
	Codes       []string     `json:"codes,omitempty"`
	EndsAt      time.Time    `json:"ends_at"`
}

// ValidateCodeRequest is the request payload for promo code validation.
type ValidateCodeRequest struct {
	Code string `json:"code" validate:"required,min=1"`
}

// ManageCampaignItemsRequest allows bulk adding or removing menu items from a campaign.
type ManageCampaignItemsRequest struct {
	ItemIDs []string `json:"item_ids" validate:"required,min=1,dive,uuid4"`
}

// StoreCampaignsResponse combines store info with its active campaigns.
type StoreCampaignsResponse struct {
	Store     MinimalStoreResponse     `json:"store"`
	Campaigns []PublicCampaignResponse `json:"campaigns"`
}

// MinimalStoreResponse is a lean version of StoreResponse for public discovery endpoints.
type MinimalStoreResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ImageURL string `json:"image_url"`
}

// CampaignDetailsResponse provides full campaign hydration including codes and items.
type CampaignDetailsResponse struct {
	PublicCampaignResponse
	Codes         []CampaignCodeResponse `json:"codes"`
	EligibleItems []HydratedItemResponse `json:"eligible_items"`
}

// HydratedItemResponse is a rich version of MenuItemResponse for public discovery endpoints.
type HydratedItemResponse struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	ImageURL string  `json:"image_url"`
}

// CityCampaignsResponse combines city info with latest campaigns in that city.
type CityCampaignsResponse struct {
	City      MinimalCityResponse      `json:"city"`
	Campaigns []PublicCampaignResponse `json:"campaigns"`
}

// MinimalCityResponse is a lean version of CityResponse for public discovery endpoints.
type MinimalCityResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	CurrencyCode string `json:"currency_code"`
}
