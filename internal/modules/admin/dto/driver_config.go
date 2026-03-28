package dto

import "github.com/google/uuid"

// UpdateDriverProfileRequest is the request body for PUT /api/v1/admin/drivers/:driverId/profile.
// All profile fields are REQUIRED. Images are handled as optional file uploads.
type UpdateDriverProfileRequest struct {
	AssignedCityID      uuid.UUID `form:"assigned_city_id" validate:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	MaxConcurrentOrders int       `form:"max_concurrent_orders" validate:"required,gte=1" example:"5"`
	PlatformCommission  float64   `form:"platform_commission" validate:"required,gte=0,lte=100" example:"15.5"`
	VehicleType         string    `form:"vehicle_type" validate:"required,max=50" example:"motorcycle"`
	LicensePlate        string    `form:"license_plate" validate:"required,max=50" example:"ABC-1234"`
}

// DriverProfileResponse is the response payload for driver profile endpoints.
type DriverProfileResponse struct {
	ID                  uuid.UUID  `json:"id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890"`
	UserID              uuid.UUID  `json:"user_id" example:"f47ac10b-58cc-4372-a567-0e02b2c3d479"`
	AssignedCityID      *uuid.UUID `json:"assigned_city_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
	AssignedCityName    *string    `json:"assigned_city_name,omitempty" example:"Cairo"`
	MaxConcurrentOrders int        `json:"max_concurrent_orders" example:"5"`
	AvailabilityStatus  string     `json:"availability_status" example:"offline"`
	PlatformCommission  *float64   `json:"platform_commission,omitempty" example:"15.5"`
	VehicleType         *string    `json:"vehicle_type,omitempty" example:"motorcycle"`
	LicensePlate        *string    `json:"license_plate,omitempty" example:"ABC-1234"`
	IDImageFront        *string    `json:"id_image_front,omitempty" example:"https://s3.amazonaws.com/bucket/driver-documents/abc123.jpg"`
	IDImageBack         *string    `json:"id_image_back,omitempty" example:"https://s3.amazonaws.com/bucket/driver-documents/def456.jpg"`
	DrivingLicenceImage *string    `json:"driving_licence_image,omitempty" example:"https://s3.amazonaws.com/bucket/driver-documents/ghi789.jpg"`
}
