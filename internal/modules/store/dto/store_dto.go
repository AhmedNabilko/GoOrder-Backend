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
	// Category
	CategoryID uuid.UUID `json:"category_id" validate:"required,uuid" example:"b3e1c2d4-1234-5678-abcd-ef0123456789"`

	// Translations (name and description per language)
	Translations []TranslationInput `json:"translations" validate:"required,min=1,dive"`

	// Contact Information
	Phone string  `json:"phone" validate:"required,e164" example:"+201001234567"`
	Email *string `json:"email,omitempty" validate:"omitempty,email" example:"store@example.com"`

	// Physical Address
	CityID     uuid.UUID `json:"city_id" validate:"required,uuid" example:"a1b2c3d4-5678-90ab-cdef-1234567890ab"`
	Address    string    `json:"address" validate:"required,min=5,max=500" example:"12 Tahrir Square, Downtown"`
	State      *string   `json:"state,omitempty" validate:"omitempty,min=2,max=100" example:"Cairo Governorate"`
	Country    string    `json:"country" validate:"required,min=2,max=100" example:"Egypt"`
	PostalCode *string   `json:"postal_code,omitempty" validate:"omitempty,min=2,max=20" example:"11511"`

	// Geolocation (optional)
	Latitude  *float64 `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90" example:"30.0444"`
	Longitude *float64 `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180" example:"31.2357"`

	// Delivery Settings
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
// Owners can only update branding, contact info, delivery settings, and translations.
// Operational data (location, category) is admin-only via AdminUpdateStoreRequest.
type UpdateStoreRequest struct {
	// Translations (optional, only updated languages need to be provided)
	Translations []TranslationInput `json:"translations,omitempty" validate:"omitempty,dive"`

	// Contact Information
	Phone *string `json:"phone,omitempty" validate:"omitempty,e164" example:"+201009876543"`
	Email *string `json:"email,omitempty" validate:"omitempty,email" example:"newcontact@store.com"`

	// Delivery Settings
	DeliveryFee                  *float64 `json:"delivery_fee,omitempty" validate:"omitempty,min=0,max=1000" example:"12.50"`
	MinimumOrder                 *float64 `json:"minimum_order,omitempty" validate:"omitempty,min=0,max=10000" example:"40.00"`
	EstimatedDeliveryTimeMinutes *int     `json:"estimated_delivery_time_minutes,omitempty" validate:"omitempty,min=10,max=180" example:"25"`

	// UI Type (normal or quick)
	StoreUIType *string `json:"store_ui_type,omitempty" validate:"omitempty,oneof=normal quick" example:"quick"`

	// Operating Hours (optional, informational only)
	OperatingHours map[string]interface{} `json:"operating_hours,omitempty"`
}

// AdminUpdateStoreRequest represents an admin's request to update operational store data.
// Admins can update location, category, and featured status.
type AdminUpdateStoreRequest struct {
	// Category
	CategoryID *uuid.UUID `json:"category_id,omitempty" validate:"omitempty,uuid" example:"b3e1c2d4-1234-5678-abcd-ef0123456789"`

	// Physical Address
	CityID     *uuid.UUID `json:"city_id,omitempty" validate:"omitempty,uuid" example:"a1b2c3d4-5678-90ab-cdef-1234567890ab"`
	Address    *string    `json:"address,omitempty" validate:"omitempty,min=5,max=500" example:"5 Nile Corniche, Garden City"`
	State      *string    `json:"state,omitempty" validate:"omitempty,min=2,max=100" example:"Cairo Governorate"`
	Country    *string    `json:"country,omitempty" validate:"omitempty,min=2,max=100" example:"Egypt"`
	PostalCode *string    `json:"postal_code,omitempty" validate:"omitempty,min=2,max=20" example:"11451"`

	// Geolocation
	Latitude  *float64 `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90" example:"30.0500"`
	Longitude *float64 `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180" example:"31.2300"`

	// Featured status
	IsFeatured *bool `json:"is_featured,omitempty" example:"true"`
}

// StoreSearchRequest represents the request for searching stores
type StoreSearchRequest struct {
	// Search query (searches in translations)
	Query *string `json:"query,omitempty" validate:"omitempty,min=1,max=100"`

	// Filter by category
	CategoryID *uuid.UUID `json:"category_id,omitempty" validate:"omitempty,uuid"`

	// Filter by city
	CityID *uuid.UUID `json:"city_id,omitempty" validate:"omitempty,uuid"`

	// Proximity search (requires all three fields)
	Latitude  *float64 `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90"`
	Longitude *float64 `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180"`
	RadiusKM  *float64 `json:"radius_km,omitempty" validate:"omitempty,min=0.1,max=100"`

	// Filter by featured status
	IsFeatured *bool `json:"is_featured,omitempty"`

	// Pagination
	Page     int `json:"page" validate:"min=1"`
	PageSize int `json:"page_size" validate:"min=1,max=100"`

	// Language for translations
	Lang string `json:"-"` // Set from Accept-Language header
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

// AdminStoreListRequest represents query parameters for admin store listing
type AdminStoreListRequest struct {
	Status     *string    `query:"status" validate:"omitempty,oneof=pending approved rejected suspended all" example:"pending"`
	City       *string    `query:"city" validate:"omitempty,min=2,max=100" example:"Cairo"`
	CategoryID *uuid.UUID `query:"category" validate:"omitempty,uuid"`
	Search     *string    `query:"search" validate:"omitempty,min=1,max=100" example:"pizza"`
	Page       int        `query:"page" validate:"min=1" example:"1"`
	Limit      int        `query:"limit" validate:"min=1,max=100" example:"20"`
	Sort       string     `query:"sort" validate:"omitempty,oneof=created_at name rating" example:"created_at"`
	Order      string     `query:"order" validate:"omitempty,oneof=asc desc" example:"desc"`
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

// StoreResponse represents a store in API responses
type StoreResponse struct {
	ID             uuid.UUID              `json:"id"`
	OwnerID        uuid.UUID              `json:"owner_id"`
	CategoryID     uuid.UUID              `json:"category_id"`
	CategoryName   string                 `json:"category_name"`
	Status         string                 `json:"status"`
	StoreUIType    string                 `json:"store_ui_type"`
	IsOpen         bool                   `json:"is_open"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	Phone          string                 `json:"phone"`
	Email          *string                `json:"email,omitempty"`
	CityID         uuid.UUID              `json:"city_id"`
	CityName       string                 `json:"city_name"`
	Address        string                 `json:"address"`
	State          *string                `json:"state,omitempty"`
	Country        string                 `json:"country"`
	PostalCode     *string                `json:"postal_code,omitempty"`
	Latitude       *float64               `json:"latitude,omitempty"`
	Longitude      *float64               `json:"longitude,omitempty"`
	Distance       *float64               `json:"distance_km,omitempty"` // Only included in proximity search
	DeliveryInfo   DeliveryInfoResponse   `json:"delivery_info"`
	Branding       BrandingResponse       `json:"branding"`
	Stats          StatsResponse          `json:"stats"`
	OperatingHours map[string]interface{} `json:"operating_hours,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// DeliveryInfoResponse contains delivery-related information
type DeliveryInfoResponse struct {
	Fee                          float64 `json:"fee"`
	MinimumOrder                 float64 `json:"minimum_order"`
	EstimatedDeliveryTimeMinutes int     `json:"estimated_delivery_time_minutes"`
}

// BrandingResponse contains branding-related information
type BrandingResponse struct {
	LogoURL  *string `json:"logo_url,omitempty"`
	CoverURL *string `json:"cover_url,omitempty"`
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

// AdminStoreCreateRequest represents admin creating a store with owner assignment (multipart form)
type AdminStoreCreateRequest struct {
	// Form fields with form tags for multipart parsing
	OwnerID                      uuid.UUID `form:"owner_id" validate:"required,uuid"`
	Status                       string    `form:"status" validate:"omitempty,oneof=Pending Approved"`
	CategoryID                   uuid.UUID `form:"category_id" validate:"required,uuid"`
	Translations                 string    `form:"translations" validate:"required"`
	CityID                       uuid.UUID `form:"city_id" validate:"required,uuid"`
	Phone                        string    `form:"phone" validate:"required,e164"`
	Email                        *string   `form:"email" validate:"omitempty,email"`
	Address                      string    `form:"address" validate:"required,min=5,max=500"`
	State                        *string   `form:"state"`
	Country                      string    `form:"country" validate:"required,min=2,max=100"`
	PostalCode                   *string   `form:"postal_code"`
	Latitude                     *float64  `form:"latitude" validate:"omitempty,min=-90,max=90"`
	Longitude                    *float64  `form:"longitude" validate:"omitempty,min=-180,max=180"`
	StoreUIType                  string    `form:"store_ui_type" validate:"omitempty,oneof=normal quick"`
	DeliveryFee                  float64   `form:"delivery_fee" validate:"gte=0,lte=1000"`
	MinimumOrder                 float64   `form:"minimum_order" validate:"gte=0,lte=10000"`
	EstimatedDeliveryTimeMinutes int       `form:"estimated_delivery_time_minutes" validate:"min=10,max=180"`
	OperatingHours               string    `form:"operating_hours"`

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
