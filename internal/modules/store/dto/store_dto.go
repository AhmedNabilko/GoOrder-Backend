package dto

import (
	"mime/multipart"
	"time"

	"github.com/google/uuid"
)

// TranslationInput — one entry per language for store translations
type TranslationInput struct {
	Lang        string `json:"lang" validate:"required,oneof=en ar" example:"en"`
	Name        string `json:"name" validate:"required,min=2,max=100" example:"Cairo Grill"`
	Description string `json:"description" validate:"required,min=10,max=5000" example:"Authentic Egyptian grilled meats and sides delivered fast."`
}

// StoreTranslationInput — for unmarshaling JSON string from multipart form field
type StoreTranslationInput struct {
	Lang        string `json:"lang" validate:"required,oneof=en ar"`
	Name        string `json:"name" validate:"required,min=2,max=100"`
	Description string `json:"description" validate:"required,min=10,max=5000"`
}

// CreateStoreRequest represents the request to create a new store
type CreateStoreRequest struct {
	// Categories
	Categories []uuid.UUID `json:"categories,omitempty" validate:"omitempty,dive,uuid"`

	// Translations (name and description per language)
	Translations []TranslationInput `json:"translations" validate:"required,min=1,dive"`

	// Contact Information
	Phone string  `json:"phone" validate:"required,e164" example:"+201001234567"`
	Email *string `json:"email,omitempty" validate:"omitempty,email" example:"store@example.com"`

	// Physical Address
	CityID     uuid.UUID  `json:"city_id" validate:"required,uuid" example:"a1b2c3d4-5678-90ab-cdef-1234567890ab"`
	ZoneID     *uuid.UUID `json:"zone_id,omitempty" validate:"omitempty,uuid" example:"c1d2e3f4-5678-90ab-cdef-1234567890ab"`
	Address    string     `json:"address" validate:"required,min=5,max=500" example:"12 Tahrir Square, Downtown"`
	State      *string    `json:"state,omitempty" validate:"omitempty,min=2,max=100" example:"Cairo Governorate"`
	Country    string     `json:"country" validate:"required,min=2,max=100" example:"Egypt"`
	PostalCode *string    `json:"postal_code,omitempty" validate:"omitempty,min=2,max=20" example:"11511"`

	// Geolocation (optional)
	Latitude  *float64 `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90" example:"30.0444"`
	Longitude *float64 `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180" example:"31.2357"`

	// Delivery Settings
	HasDelivery                  bool    `json:"has_delivery" example:"false"`
	DeliveryFee                  float64 `json:"delivery_fee" validate:"required,min=0,max=1000" example:"15.00"`
	MinimumOrder                 float64 `json:"minimum_order" validate:"required,min=0,max=10000" example:"50.00"`
	EstimatedDeliveryTimeMinutes int     `json:"estimated_delivery_time_minutes" validate:"required,min=10,max=180" example:"30"`

	// UI Type (normal or quick)
	StoreUIType string `json:"store_ui_type,omitempty" validate:"omitempty,oneof=normal quick" example:"normal"`

	// Operating Hours (optional, informational only)
	OperatingHours map[string]interface{} `json:"operating_hours,omitempty"`

	// Image URLs (set internally after upload, not from form input)
	LogoURL  *string `json:"-"`
	CoverURL *string `json:"-"`
}

// UpdateStoreRequest represents the store owner's request to update representational store data.
// Owners can update branding, contact info, delivery settings, translations, location, and categories.
// Cannot update rejected stores.
type UpdateStoreRequest struct {
	// Translations (optional, only updated languages need to be provided)
	Translations []TranslationInput `json:"translations,omitempty" validate:"omitempty,dive"`
	// Categories (replace all when provided)
	Categories         []uuid.UUID `json:"categories,omitempty" validate:"omitempty,dive,uuid"`
	CategoriesProvided bool        `json:"-"`

	// Contact Information
	Phone  *string    `json:"phone,omitempty" validate:"omitempty,e164" example:"+201009876543"`
	CityID *uuid.UUID `json:"city_id,omitempty" validate:"omitempty,uuid" example:"a1b2c3d4-5678-90ab-cdef-1234567890ab"`
	ZoneID *uuid.UUID `json:"zone_id,omitempty" validate:"omitempty,uuid"`
	Email  *string    `json:"email,omitempty" validate:"omitempty,email" example:"newcontact@store.com"`

	// Physical Address
	Address    *string  `json:"address,omitempty" validate:"omitempty,min=5,max=500" example:"123 Tahrir Square, Downtown"`
	State      *string  `json:"state,omitempty" validate:"omitempty,min=2,max=100" example:"Cairo Governorate"`
	Country    *string  `json:"country,omitempty" validate:"omitempty,min=2,max=100" example:"Egypt"`
	PostalCode *string  `json:"postal_code,omitempty" validate:"omitempty,min=2,max=20" example:"11511"`

	// Geolocation
	Latitude  *float64 `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90" example:"30.0444"`
	Longitude *float64 `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180" example:"31.2357"`

	// Delivery Settings
	HasDelivery                  *bool    `json:"has_delivery,omitempty" form:"has_delivery"`
	DeliveryFee                  *float64 `json:"delivery_fee,omitempty" validate:"omitempty,min=0,max=1000" example:"12.50"`
	MinimumOrder                 *float64 `json:"minimum_order,omitempty" validate:"omitempty,min=0,max=10000" example:"40.00"`
	EstimatedDeliveryTimeMinutes *int     `json:"estimated_delivery_time_minutes,omitempty" validate:"omitempty,min=10,max=180" example:"25"`

	// UI Type (normal or quick)
	StoreUIType *string `json:"store_ui_type,omitempty" validate:"omitempty,oneof=normal quick" example:"quick"`

	// Operating Hours (optional, informational only)
	OperatingHours map[string]interface{} `json:"operating_hours,omitempty"`

	// Image URLs — set internally by handler after upload, not from form input
	LogoURL  *string `json:"-"`
	CoverURL *string `json:"-"`
}

// AdminUpdateStoreRequest represents an admin's multipart/form-data request to update any store data.
// All fields are optional. Admins can update all store fields including owner, images, translations, and delivery settings.
type AdminUpdateStoreRequest struct {
	// Owner reassignment
	OwnerID *uuid.UUID `form:"owner_id"`

	// Categories (replace all when provided)
	Categories         []uuid.UUID `form:"-" validate:"omitempty,dive,uuid"`
	CategoriesProvided bool        `form:"-"`

	// Translations as JSON string: [{"lang":"en","name":"...","description":"..."}]
	Translations string `form:"translations"`

	// Contact Information
	Phone *string `form:"phone" validate:"omitempty,e164"`
	Email *string `form:"email" validate:"omitempty,email"`

	// Physical Address
	CityID     *uuid.UUID `form:"city_id"`
	ZoneID     *uuid.UUID `form:"zone_id"`
	Address    *string    `form:"address" validate:"omitempty,min=5,max=500"`
	State      *string    `form:"state" validate:"omitempty,min=2,max=100"`
	Country    *string    `form:"country" validate:"omitempty,min=2,max=100"`
	PostalCode *string    `form:"postal_code" validate:"omitempty,min=2,max=20"`

	// Geolocation
	Latitude  *float64 `form:"latitude" validate:"omitempty,min=-90,max=90"`
	Longitude *float64 `form:"longitude" validate:"omitempty,min=-180,max=180"`

	// Delivery Settings
	HasDelivery                  *bool    `form:"has_delivery"`
	DeliveryFee                  *float64 `form:"delivery_fee" validate:"omitempty,min=0,max=1000"`
	MinimumOrder                 *float64 `form:"minimum_order" validate:"omitempty,min=0,max=10000"`
	EstimatedDeliveryTimeMinutes *int     `form:"estimated_delivery_time_minutes" validate:"omitempty,min=10,max=180"`

	// UI Type
	StoreUIType *string `form:"store_ui_type" validate:"omitempty,oneof=normal quick"`

	// Operating Hours as JSON string
	OperatingHours string `form:"operating_hours"`

	// Featured status
	IsFeatured *bool `form:"is_featured"`

	// Image uploads (handled separately in handler, not parsed from form tags)
	Logo  *multipart.FileHeader `form:"-"`
	Cover *multipart.FileHeader `form:"-"`
}

// StoreSearchRequest represents the request for searching stores
type StoreSearchRequest struct {
	// Search query (searches in translations)
	Query *string `json:"query,omitempty" validate:"omitempty,min=1,max=100"`

	// Filter by category
	CategoryID *uuid.UUID `json:"category_id,omitempty" validate:"omitempty,uuid"`

	// Filter by city UUID
	CityID *uuid.UUID `json:"city_id,omitempty" validate:"omitempty,uuid"`
	// Filter by zone UUID
	ZoneID *uuid.UUID `json:"zone_id,omitempty" validate:"omitempty,uuid"`

	// Filter by mall UUID
	MallID *uuid.UUID `json:"mall_id,omitempty" validate:"omitempty,uuid"`

	// Filter by city name (partial match)
	CityName *string `json:"city,omitempty" validate:"omitempty,min=1,max=100"`

	// Proximity search (requires all three fields)
	Latitude  *float64 `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90"`
	Longitude *float64 `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180"`
	RadiusKM  *float64 `json:"radius_km,omitempty" validate:"omitempty,min=0.1,max=100"`

	// Filter by featured status
	IsFeatured *bool `json:"is_featured,omitempty"`

	// Filter by open status (defaults to true in public endpoint)
	IsOpen *bool `json:"is_open,omitempty"`

	// Max delivery fee filter
	DeliveryFeeMax *float64 `json:"delivery_fee_max,omitempty" validate:"omitempty,min=0"`

	// Sorting
	Sort  string `json:"sort,omitempty" validate:"omitempty,oneof=created_at name"`
	Order string `json:"order,omitempty" validate:"omitempty,oneof=asc desc"`

	// Pagination
	Page     int `json:"page" validate:"min=1"`
	PageSize int `json:"page_size" validate:"min=1,max=100"`

	// Language for translations
	Lang string `json:"-"` // Set from Accept-Language header

	// Current authenticated user, if any (set by optional auth middleware)
	CurrentUserID uuid.UUID `json:"-"`
}

// ToggleFeaturedRequest is the request body for PATCH /api/v1/admin/stores/:id/featured
type ToggleFeaturedRequest struct {
	IsFeatured bool `json:"is_featured" example:"true"`
}

// AdminApproveRequest represents admin approval with optional reason
type AdminApproveRequest struct {
	Notes *string `json:"notes,omitempty" validate:"omitempty,max=500" example:"All documents verified, store approved."`
}

// AdminRejectRequest represents admin rejection with required reason
type AdminRejectRequest struct {
	Reason string `json:"reason" validate:"required,min=10,max=500" example:"Incomplete documentation submitted. Please resubmit with valid trade license."`
}

// AdminSuspendRequest represents admin suspension with required reason
type AdminSuspendRequest struct {
	Reason string `json:"reason" validate:"required,min=10,max=500" example:"Multiple customer complaints received. Store suspended pending review."`
}

// AdminUpdateStatusRequest represents the unified admin status update request.
// Use status="approved" to approve a pending store or restore a suspended one.
// reason is optional for approved, required (min 10 chars) for rejected and suspended.
type AdminUpdateStatusRequest struct {
	Status string  `json:"status" validate:"required,oneof=approved rejected suspended" example:"approved"`
	Reason *string `json:"reason,omitempty" validate:"omitempty,min=10,max=500" example:"Incomplete documentation submitted."`
}

// AdminStoreListRequest represents query parameters for admin store listing
type AdminStoreListRequest struct {
	Status      *string    `query:"status"       validate:"omitempty,oneof=pending approved rejected suspended all" example:"pending"`
	CityID      *uuid.UUID `query:"city_id"      validate:"omitempty,uuid"                                         example:"a1b2c3d4-5678-90ab-cdef-1234567890ab"`
	CityName    *string    `query:"city"         validate:"omitempty,min=1,max=100"                                example:"Cairo"`
	CategoryID  *uuid.UUID `query:"category"     validate:"omitempty,uuid"`
	ZoneID      *uuid.UUID `query:"zone_id"      validate:"omitempty,uuid"                                         example:"c1d2e3f4-5678-90ab-cdef-1234567890ab"`
	Search      *string    `query:"search"       validate:"omitempty,min=1,max=100"                                example:"pizza"`
	IsFeatured  *bool      `query:"is_featured"  validate:"omitempty"`
	IsOpen      *bool      `query:"is_open"      validate:"omitempty"`
	HasImages   *bool      `query:"has_images"   validate:"omitempty"`
	CreatedFrom *string    `query:"created_from" validate:"omitempty"                                              example:"2026-01-01"`
	CreatedTo   *string    `query:"created_to"   validate:"omitempty"                                              example:"2026-12-31"`
	Page        int        `query:"page"         validate:"min=1"                                                  example:"1"`
	Limit       int        `query:"limit"        validate:"min=1,max=100"                                          example:"20"`
	Sort        string     `query:"sort"         validate:"omitempty,oneof=created_at name"                        example:"created_at"`
	Order       string     `query:"order"        validate:"omitempty,oneof=asc desc"                               example:"desc"`
}

// AdminStoreListResponse represents paginated admin store list with summary
type AdminStoreListResponse struct {
	Stores     []StoreResponse     `json:"stores"`
	Pagination PaginationMeta      `json:"pagination"`
	Summary    *StoreStatusSummary `json:"summary,omitempty"`
}

// PaginationMeta represents pagination metadata
type PaginationMeta struct {
	Page       int   `json:"page" example:"1"`
	Limit      int   `json:"limit" example:"20"`
	Total      int64 `json:"total" example:"150"`
	TotalPages int   `json:"total_pages" example:"8"`
}

// StoreStatusSummary represents count of stores by status
type StoreStatusSummary struct {
	Pending   int64 `json:"pending" example:"5"`
	Approved  int64 `json:"approved" example:"120"`
	Rejected  int64 `json:"rejected" example:"8"`
	Suspended int64 `json:"suspended" example:"2"`
}

// UploadImageRequest represents the type of image being uploaded
type UploadImageRequest struct {
	ImageType string `json:"image_type" validate:"required,oneof=logo cover" example:"logo"`
}

// StoreStatusReasonResponse is returned when a store is suspended or rejected
type StoreStatusReasonResponse struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// StoreLangTranslation holds a store's name and description for a single language
type StoreLangTranslation struct {
	Lang        string `json:"lang"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// OwnerResponse holds basic owner info returned on admin store endpoints
type OwnerResponse struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone,omitempty"`
}

// StoreResponse represents a store in API responses
type StoreResponse struct {
	ID          uuid.UUID               `json:"id"`
	OwnerID     uuid.UUID               `json:"owner_id"`
	Categories  []StoreAssignedCategory `json:"categories,omitempty"`
	Status      string                  `json:"status"`
	StoreUIType string                  `json:"store_ui_type"`
	IsOpen      bool                    `json:"is_open"`
	// Owner contains basic owner info. Populated only on admin single-store endpoints.
	Owner          *OwnerResponse         `json:"owner,omitempty"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	Phone          string                 `json:"phone"`
	Email          *string                `json:"email,omitempty"`
	CityID         uuid.UUID              `json:"city_id"`
	ZoneID         *uuid.UUID             `json:"zone_id,omitempty"`
	CityName       string                 `json:"city_name"`
	Address        string                 `json:"address"`
	State          *string                `json:"state,omitempty"`
	Country        string                 `json:"country"`
	PostalCode     *string                `json:"postal_code,omitempty"`
	Latitude       *float64               `json:"latitude,omitempty"`
	Longitude      *float64               `json:"longitude,omitempty"`
	Distance       *float64               `json:"distance_km,omitempty"` // Only included in proximity search
	HasDelivery    bool                   `json:"has_delivery"`
	DeliveryInfo   DeliveryInfoResponse   `json:"delivery_info"`
	Branding       BrandingResponse       `json:"branding"`
	Stats          StatsResponse          `json:"stats"`
	OperatingHours map[string]interface{} `json:"operating_hours,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	IsFavorite     bool                   `json:"is_favorite"`
}

type StoreAssignedCategory struct {
	ID   uuid.UUID `json:"id"`
	Slug string    `json:"slug"`
	Name string    `json:"name"`
}

// DeliveryInfoResponse contains delivery-related information
type DeliveryInfoResponse struct {
	Fee                          *float64 `json:"fee,omitempty"`
	MinimumOrder                 *float64 `json:"minimum_order,omitempty"`
	EstimatedDeliveryTimeMinutes *int     `json:"estimated_delivery_time_minutes,omitempty"`
}

// BrandingResponse contains branding-related information
type GalleryImageResponse struct {
	ID        uuid.UUID `json:"id"`
	URL       string    `json:"url"`
	SortOrder int       `json:"sort_order"`
}

type UpdateGalleryImageSortOrderRequest struct {
	SortOrder int `json:"sort_order" validate:"min=0"`
}

type SocialLinkResponse struct {
	ID         uuid.UUID `json:"id"`
	Type       string    `json:"type"`
	Value      string    `json:"value"`
	CustomName *string   `json:"custom_name,omitempty"`
}

type CreateSocialLinkRequest struct {
	Type       string  `json:"type" validate:"required,oneof=facebook instagram tiktok phone custom"`
	Value      string  `json:"value" validate:"required,min=1,max=500"`
	CustomName *string `json:"custom_name,omitempty" validate:"omitempty,max=100"`
}

type UpdateSocialLinkRequest struct {
	Type       string  `json:"type" validate:"required,oneof=facebook instagram tiktok phone custom"`
	Value      string  `json:"value" validate:"required,min=1,max=500"`
	CustomName *string `json:"custom_name,omitempty" validate:"omitempty,max=100"`
}

type BrandingResponse struct {
	LogoURL     *string                `json:"logo_url,omitempty"`
	CoverURL    *string                `json:"cover_url,omitempty"`
	Gallery     []GalleryImageResponse `json:"gallery,omitempty"`
	SocialLinks []SocialLinkResponse   `json:"social_links,omitempty"`
}

// StatsResponse contains statistics information
type StatsResponse struct {
	Rating       float64 `json:"rating"`
	TotalReviews int     `json:"total_reviews"`
	TotalOrders  int     `json:"total_orders"`
	IsFeatured   bool    `json:"is_featured"`
}

// StoreCategoryResponse represents a store category
type StoreCategoryResponse struct {
	ID        uuid.UUID `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	IconURL   *string   `json:"icon_url,omitempty"`
	SortOrder int       `json:"sort_order"`
	IsActive  bool      `json:"is_active"`
}

// StoreListResponse represents a paginated list of stores
type StoreListResponse struct {
	Stores     []StoreResponse `json:"stores"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
}

// PublicStoreResponse is the public-facing store response with no sensitive fields.
type PublicStoreResponse struct {
	ID             uuid.UUID               `json:"id"`
	Categories     []StoreAssignedCategory `json:"categories,omitempty"`
	Status         string                  `json:"status"`
	StoreUIType    string                  `json:"store_ui_type"`
	IsOpen         bool                    `json:"is_open"`
	HasDelivery    bool                    `json:"has_delivery"`
	Name           string                  `json:"name"`
	Description    string                  `json:"description"`
	Phone          string                  `json:"phone"`
	Email          *string                 `json:"email,omitempty"`
	CityID         uuid.UUID               `json:"city_id"`
	CityName       string                  `json:"city_name"`
	IsFavorite     bool                    `json:"is_favorite"`
	Address        string                  `json:"address"`
	State          *string                 `json:"state,omitempty"`
	Country        string                  `json:"country"`
	PostalCode     *string                 `json:"postal_code,omitempty"`
	Latitude       *float64                `json:"latitude,omitempty"`
	Longitude      *float64                `json:"longitude,omitempty"`
	Distance       *float64                `json:"distance_km,omitempty"`
	DeliveryInfo   DeliveryInfoResponse    `json:"delivery_info"`
	Branding       BrandingResponse        `json:"branding"`
	Stats          StatsResponse           `json:"stats"`
	OperatingHours map[string]interface{}  `json:"operating_hours,omitempty"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`
	ZoneID         *uuid.UUID              `json:"zone_id,omitempty"`
}

// PublicStoreListResponse represents a paginated public list of stores.
type PublicStoreListResponse struct {
	Stores     []PublicStoreResponse `json:"stores"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	PageSize   int                   `json:"page_size"`
	TotalPages int                   `json:"total_pages"`
}

// AdminStoreCreateRequest represents admin creating a store with owner assignment (multipart form)
type AdminStoreCreateRequest struct {
	// Form fields with form tags for multipart parsing
	OwnerID                      uuid.UUID   `form:"owner_id" validate:"required,uuid"`
	Status                       string      `form:"status" validate:"omitempty,oneof=pending approved Pending Approved"`
	Categories                   []uuid.UUID `form:"-" validate:"omitempty,dive,uuid"`
	Translations                 string      `form:"translations" validate:"required"`
	CityID                       uuid.UUID   `form:"city_id" validate:"required,uuid"`
	Phone                        string      `form:"phone" validate:"required,e164"`
	Email                        *string     `form:"email" validate:"omitempty,email"`
	Address                      string      `form:"address" validate:"required,min=5,max=500"`
	State                        *string     `form:"state"`
	Country                      string      `form:"country" validate:"required,min=2,max=100"`
	PostalCode                   *string     `form:"postal_code"`
	Latitude                     *float64    `form:"latitude" validate:"omitempty,min=-90,max=90"`
	Longitude                    *float64    `form:"longitude" validate:"omitempty,min=-180,max=180"`
	StoreUIType                  string      `form:"store_ui_type" validate:"omitempty,oneof=normal quick"`
	HasDelivery                  bool        `form:"has_delivery"`
	DeliveryFee                  *float64    `form:"delivery_fee" validate:"omitempty,gte=0,lte=1000"`
	MinimumOrder                 *float64    `form:"minimum_order" validate:"omitempty,gte=0,lte=10000"`
	EstimatedDeliveryTimeMinutes *int        `form:"estimated_delivery_time_minutes" validate:"omitempty,min=10,max=180"`
	OperatingHours               string      `form:"operating_hours"`
	ZoneID                       *uuid.UUID  `form:"zone_id" validate:"omitempty,uuid"`

	// File uploads (handled separately in handler)
	Logo  *multipart.FileHeader `form:"-"`
	Cover *multipart.FileHeader `form:"-"`
}

// RoleUpgradeMeta contains role upgrade information in response
type RoleUpgradeMeta struct {
	RoleUpgraded bool   `json:"role_upgraded"`
	PreviousRole string `json:"previous_role"`
	NewRole      string `json:"new_role"`
}

// AdminStoreResponse represents response for admin store creation
type AdminStoreResponse struct {
	Store StoreResponse    `json:"data"`
	Meta  *RoleUpgradeMeta `json:"meta,omitempty"`
}
