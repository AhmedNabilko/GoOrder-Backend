package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateStoreRequest represents the request to create a new store.
// Store status is automatically set to 'pending' and requires admin approval before going live.
type CreateStoreRequest struct {
	// Category
	CategoryID uuid.UUID `json:"category_id" validate:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000"`

	// Bilingual name
	NameEn string `json:"name_en" validate:"required,min=2,max=100" example:"Ahmed's Restaurant"`
	NameAr string `json:"name_ar" validate:"required,min=2,max=100" example:"مطعم أحمد"`

	// Bilingual description
	DescriptionEn string `json:"description_en" validate:"required,min=10,max=5000" example:"Traditional Egyptian cuisine with modern flavors. We serve authentic dishes made from fresh local ingredients."`
	DescriptionAr string `json:"description_ar" validate:"required,min=10,max=5000" example:"مطبخ مصري تقليدي بنكهات عصرية. نقدم أطباق أصيلة مصنوعة من مكونات محلية طازجة."`

	// Contact Information
	Phone string  `json:"phone" validate:"required,e164" example:"+201001234567"`
	Email *string `json:"email,omitempty" validate:"omitempty,email" example:"contact@ahmeds-restaurant.com"`

	// Physical Address
	Address    string  `json:"address" validate:"required,min=5,max=500" example:"123 Tahrir Square, Downtown"`
	City       string  `json:"city" validate:"required,min=2,max=100" example:"Cairo"`
	State      *string `json:"state,omitempty" validate:"omitempty,min=2,max=100" example:"Cairo Governorate"`
	Country    string  `json:"country" validate:"required,min=2,max=100" example:"Egypt"`
	PostalCode *string `json:"postal_code,omitempty" validate:"omitempty,min=2,max=20" example:"11511"`

	// Geolocation
	Latitude  float64 `json:"latitude" validate:"required,min=-90,max=90" example:"30.0444"`
	Longitude float64 `json:"longitude" validate:"required,min=-180,max=180" example:"31.2357"`

	// Delivery Settings
	DeliveryRadiusKM             float64 `json:"delivery_radius_km" validate:"required,min=1,max=50" example:"5"`
	DeliveryFee                  float64 `json:"delivery_fee" validate:"required,min=0,max=1000" example:"15"`
	MinimumOrder                 float64 `json:"minimum_order" validate:"required,min=0,max=10000" example:"50"`
	EstimatedDeliveryTimeMinutes int     `json:"estimated_delivery_time_minutes" validate:"required,min=10,max=180" example:"30"`

	// Operating Hours (optional, informational only)
	// Example: {"monday":{"open":"09:00","close":"22:00"},"tuesday":{"open":"09:00","close":"22:00"}}
	OperatingHours map[string]interface{} `json:"operating_hours,omitempty" swaggertype:"object"`
}

// UpdateStoreRequest represents the request to update store information.
// All fields are optional. Only provide fields that should be updated.
type UpdateStoreRequest struct {
	// Bilingual name
	NameEn *string `json:"name_en,omitempty" validate:"omitempty,min=2,max=100" example:"Ahmed's Restaurant"`
	NameAr *string `json:"name_ar,omitempty" validate:"omitempty,min=2,max=100" example:"مطعم أحمد"`

	// Bilingual description
	DescriptionEn *string `json:"description_en,omitempty" validate:"omitempty,min=10,max=5000" example:"Traditional Egyptian cuisine with modern flavors. We serve authentic dishes made from fresh local ingredients."`
	DescriptionAr *string `json:"description_ar,omitempty" validate:"omitempty,min=10,max=5000" example:"مطبخ مصري تقليدي بنكهات عصرية. نقدم أطباق أصيلة مصنوعة من مكونات محلية طازجة."`

	// Contact Information
	Phone *string `json:"phone,omitempty" validate:"omitempty,e164" example:"+201001234567"`
	Email *string `json:"email,omitempty" validate:"omitempty,email" example:"contact@ahmeds-restaurant.com"`

	// Physical Address
	Address    *string `json:"address,omitempty" validate:"omitempty,min=5,max=500" example:"123 Tahrir Square, Downtown"`
	City       *string `json:"city,omitempty" validate:"omitempty,min=2,max=100" example:"Cairo"`
	State      *string `json:"state,omitempty" validate:"omitempty,min=2,max=100" example:"Cairo Governorate"`
	Country    *string `json:"country,omitempty" validate:"omitempty,min=2,max=100" example:"Egypt"`
	PostalCode *string `json:"postal_code,omitempty" validate:"omitempty,min=2,max=20" example:"11511"`

	// Geolocation
	Latitude  *float64 `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90" example:"30.0444"`
	Longitude *float64 `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180" example:"31.2357"`

	// Delivery Settings
	DeliveryRadiusKM             *float64 `json:"delivery_radius_km,omitempty" validate:"omitempty,min=1,max=50" example:"5"`
	DeliveryFee                  *float64 `json:"delivery_fee,omitempty" validate:"omitempty,min=0,max=1000" example:"15"`
	MinimumOrder                 *float64 `json:"minimum_order,omitempty" validate:"omitempty,min=0,max=10000" example:"50"`
	EstimatedDeliveryTimeMinutes *int     `json:"estimated_delivery_time_minutes,omitempty" validate:"omitempty,min=10,max=180" example:"30"`

	// Operating Hours (optional, informational only)
	// Example: {"monday":{"open":"09:00","close":"22:00"},"tuesday":{"open":"09:00","close":"22:00"}}
	OperatingHours map[string]interface{} `json:"operating_hours,omitempty" swaggertype:"object"`
}

// StoreSearchRequest represents the request for searching stores
type StoreSearchRequest struct {
	// Search query (searches in translations)
	Query *string `json:"query,omitempty" validate:"omitempty,min=1,max=100"`

	// Filter by category
	CategoryID *uuid.UUID `json:"category_id,omitempty" validate:"omitempty,uuid"`

	// Filter by city
	City *string `json:"city,omitempty" validate:"omitempty,min=2,max=100"`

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

// AdminApproveRequest represents admin approval with optional notes
type AdminApproveRequest struct {
	Notes *string `json:"notes,omitempty" validate:"omitempty,max=500" example:"All documents verified and approved"`
}

// AdminRejectRequest represents admin rejection with required reason
type AdminRejectRequest struct {
	Reason string `json:"reason" validate:"required,min=10,max=500" example:"Missing valid business license documentation"`
}

// AdminSuspendRequest represents admin suspension with required reason
type AdminSuspendRequest struct {
	Reason string `json:"reason" validate:"required,min=10,max=500" example:"Multiple customer complaints about food quality and late deliveries"`
}

// UploadImageRequest represents the type of image being uploaded
type UploadImageRequest struct {
	ImageType string `json:"image_type" validate:"required,oneof=logo cover"`
}

// StoreResponse represents a store in API responses
type StoreResponse struct {
	ID           uuid.UUID            `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	OwnerID      uuid.UUID            `json:"owner_id" example:"660e8400-e29b-41d4-a716-446655440001"`
	CategoryID   uuid.UUID            `json:"category_id" example:"770e8400-e29b-41d4-a716-446655440002"`
	CategoryName string               `json:"category_name" example:"Restaurants"`
	Status       string               `json:"status" example:"approved" enums:"pending,approved,rejected,suspended"`
	IsOpen       bool                 `json:"is_open" example:"true"`
	Name         string               `json:"name" example:"Ahmed's Restaurant"`
	Description  string               `json:"description" example:"Traditional Egyptian cuisine with modern flavors"`
	Phone        string               `json:"phone" example:"+201001234567"`
	Email        *string              `json:"email,omitempty" example:"contact@ahmeds-restaurant.com"`
	Address      string               `json:"address" example:"123 Tahrir Square, Downtown"`
	City         string               `json:"city" example:"Cairo"`
	State        *string              `json:"state,omitempty" example:"Cairo Governorate"`
	Country      string               `json:"country" example:"Egypt"`
	PostalCode   *string              `json:"postal_code,omitempty" example:"11511"`
	Latitude     float64              `json:"latitude" example:"30.0444"`
	Longitude    float64              `json:"longitude" example:"31.2357"`
	Distance     *float64             `json:"distance_km,omitempty" example:"2.5"` // Only included in proximity search
	DeliveryInfo DeliveryInfoResponse `json:"delivery_info"`
	Branding     BrandingResponse     `json:"branding"`
	Stats        StatsResponse        `json:"stats"`
	// Operating Hours (optional, informational only)
	// Example: {"monday":{"open":"09:00","close":"22:00"},"tuesday":{"open":"09:00","close":"22:00"}}
	OperatingHours map[string]interface{} `json:"operating_hours,omitempty" swaggertype:"object"`
	CreatedAt      time.Time              `json:"created_at" example:"2024-01-15T10:30:00Z"`
	UpdatedAt      time.Time              `json:"updated_at" example:"2024-01-20T14:45:00Z"`
}

// DeliveryInfoResponse contains delivery-related information
type DeliveryInfoResponse struct {
	RadiusKM                     float64 `json:"radius_km" example:"5"`
	Fee                          float64 `json:"fee" example:"15"`
	MinimumOrder                 float64 `json:"minimum_order" example:"50"`
	EstimatedDeliveryTimeMinutes int     `json:"estimated_delivery_time_minutes" example:"30"`
}

// BrandingResponse contains branding-related information
type BrandingResponse struct {
	LogoURL  *string `json:"logo_url,omitempty" example:"https://s3.amazonaws.com/goorder/stores/logo-123.jpg"`
	CoverURL *string `json:"cover_url,omitempty" example:"https://s3.amazonaws.com/goorder/stores/cover-123.jpg"`
}

// StatsResponse contains statistics information
type StatsResponse struct {
	Rating       float64 `json:"rating" example:"4.5"`
	TotalReviews int     `json:"total_reviews" example:"128"`
	TotalOrders  int     `json:"total_orders" example:"543"`
	IsFeatured   bool    `json:"is_featured" example:"true"`
}

// StoreCategoryResponse represents a store category
type StoreCategoryResponse struct {
	ID        uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Slug      string    `json:"slug" example:"restaurants"`
	Name      string    `json:"name" example:"Restaurants"`
	IconURL   *string   `json:"icon_url,omitempty" example:"https://s3.amazonaws.com/goorder/icons/restaurant.svg"`
	SortOrder int       `json:"sort_order" example:"1"`
	IsActive  bool      `json:"is_active" example:"true"`
}

// StoreListResponse represents a paginated list of stores
type StoreListResponse struct {
	Stores     []StoreResponse `json:"stores"`
	Total      int64           `json:"total" example:"150"`
	Page       int             `json:"page" example:"1"`
	PageSize   int             `json:"page_size" example:"20"`
	TotalPages int             `json:"total_pages" example:"8"`
}
