package dto

import "time"

// GeoPointInput represents a single lat/lng coordinate in a boundary polygon.
type GeoPointInput struct {
	Lat float64 `json:"lat" validate:"required,min=-90,max=90"   example:"30.0444"`
	Lng float64 `json:"lng" validate:"required,min=-180,max=180" example:"31.2357"`
}

// TranslationInput represents one language entry for a city field.
type TranslationInput struct {
	Lang        string  `json:"lang"        validate:"required,oneof=en ar"  example:"en"`
	Name        string  `json:"name"        validate:"required,min=1,max=200" example:"Cairo"`
	Description *string `json:"description" validate:"omitempty,max=1000"     example:"The capital city of Egypt"`
}

// CreateCityRequest is the request body for creating a city.
type CreateCityRequest struct {
	ImageURL          *string            `json:"image_url"           validate:"omitempty,url"       example:"https://cdn.goorder.com/cities/cairo.webp"`
	CountryCode       string             `json:"country_code"        validate:"required,max=10"     example:"EG"`
	CountryName       string             `json:"country_name"        validate:"required,max=100"    example:"Egypt"`
	CurrencyCode      string             `json:"currency_code"       validate:"required,max=10"     example:"EGP"`
	Latitude          float64            `json:"latitude"            validate:"required"             example:"30.0444"`
	Longitude         float64            `json:"longitude"           validate:"required"             example:"31.2357"`
	BoundaryPolygon   []GeoPointInput    `json:"boundary_polygon"    validate:"omitempty,min=3,dive"`
	Status            bool               `json:"status"                                              example:"true"`
	IsDeliveryEnabled bool               `json:"is_delivery_enabled"                                 example:"true"`
	BaseDeliveryFee   float64            `json:"base_delivery_fee"   validate:"min=0"                example:"15.00"`
	ServiceFeeRate    float64            `json:"service_fee_rate"    validate:"min=0,max=1"          example:"0.05"`
	SupportPhone      *string            `json:"support_phone"       validate:"omitempty,max=20"     example:"+201001234567"`
	Translations      []TranslationInput `json:"translations"      validate:"required,min=1,dive"`
}

// UpdateCityRequest is the request body for updating a city (all fields optional).
type UpdateCityRequest struct {
	ImageURL          *string            `json:"image_url"           validate:"omitempty,url"       example:"https://cdn.goorder.com/cities/cairo.webp"`
	CountryCode       *string            `json:"country_code"        validate:"omitempty,max=10"    example:"EG"`
	CountryName       *string            `json:"country_name"        validate:"omitempty,max=100"   example:"Egypt"`
	CurrencyCode      *string            `json:"currency_code"       validate:"omitempty,max=10"    example:"EGP"`
	Latitude          *float64           `json:"latitude"            validate:"omitempty"            example:"30.0444"`
	Longitude         *float64           `json:"longitude"           validate:"omitempty"            example:"31.2357"`
	BoundaryPolygon   []GeoPointInput    `json:"boundary_polygon"    validate:"omitempty,min=3,dive"`
	Status            *bool              `json:"status"                                              example:"true"`
	IsDeliveryEnabled *bool              `json:"is_delivery_enabled"                                 example:"true"`
	BaseDeliveryFee   *float64           `json:"base_delivery_fee"   validate:"omitempty,min=0"      example:"15.00"`
	ServiceFeeRate    *float64           `json:"service_fee_rate"    validate:"omitempty,min=0,max=1" example:"0.05"`
	SupportPhone      *string            `json:"support_phone"       validate:"omitempty,max=20"     example:"+201001234567"`
	Translations      []TranslationInput `json:"translations"      validate:"omitempty,dive"`
}

// CityResponse is the public-facing city representation with resolved translations.
type CityResponse struct {
	ID                string          `json:"id"                      example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	ImageURL          *string         `json:"image_url,omitempty"     example:"https://cdn.goorder.com/cities/cairo.webp"`
	CountryCode       string          `json:"country_code"            example:"EG"`
	CountryName       string          `json:"country_name"            example:"Egypt"`
	CurrencyCode      string          `json:"currency_code"           example:"EGP"`
	Latitude          float64         `json:"latitude"                example:"30.0444"`
	Longitude         float64         `json:"longitude"               example:"31.2357"`
	BoundaryPolygon   []GeoPointInput `json:"boundary_polygon,omitempty"`
	Status            bool            `json:"status"                  example:"true"`
	IsDeliveryEnabled bool            `json:"is_delivery_enabled"     example:"true"`
	BaseDeliveryFee   float64         `json:"base_delivery_fee"       example:"15.00"`
	ServiceFeeRate    float64         `json:"service_fee_rate"        example:"0.05"`
	SupportPhone      *string         `json:"support_phone,omitempty" example:"+201001234567"`
	Name              string          `json:"name"                    example:"Cairo"`
	Description       *string         `json:"description,omitempty"   example:"The capital city of Egypt"`
	CreatedAt         time.Time       `json:"created_at"              example:"2026-03-01T12:00:00Z"`
	UpdatedAt         time.Time       `json:"updated_at"              example:"2026-03-10T08:30:00Z"`
}

// DeliveryInfoResponse contains delivery-specific city information.
type DeliveryInfoResponse struct {
	ID              string  `json:"id"                example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	Name            string  `json:"name"              example:"Cairo"`
	BaseDeliveryFee float64 `json:"base_delivery_fee" example:"15.00"`
	ServiceFeeRate  float64 `json:"service_fee_rate"  example:"0.05"`
	SupportPhone    *string `json:"support_phone,omitempty" example:"+201001234567"`
	CurrencyCode    string  `json:"currency_code"     example:"EGP"`
}

// DeliveryCheckResponse is returned by the delivery-check endpoint.
type DeliveryCheckResponse struct {
	IsAvailable bool                  `json:"is_available" example:"true"`
	City        *DeliveryInfoResponse `json:"city,omitempty"`
}

// MinimalCityResponse is a lean version of CityResponse for public discovery endpoints.
type MinimalCityResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	CurrencyCode string `json:"currency_code"`
}
