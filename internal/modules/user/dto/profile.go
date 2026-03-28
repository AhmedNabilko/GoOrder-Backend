package dto

import (
	"github.com/google/uuid"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// DriverProfileInfo represents driver-specific data included in profile responses.
// This block is only present when the authenticated user has the "driver" role.
// assigned_city_name is resolved from city_translations using the Accept-Language header (falls back to "en").
type DriverProfileInfo struct {
	AssignedCityID      *uuid.UUID `json:"assigned_city_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440000"`
	AssignedCityName    *string    `json:"assigned_city_name,omitempty" example:"Cairo"`
	MaxConcurrentOrders int        `json:"max_concurrent_orders" example:"3"`
	AvailabilityStatus  string     `json:"availability_status" example:"online"`
	PlatformCommission  *float64   `json:"platform_commission,omitempty" example:"15.5"`
	VehicleType         *string    `json:"vehicle_type,omitempty" example:"motorcycle"`
	LicensePlate        *string    `json:"license_plate,omitempty" example:"ABC-1234"`
	IDImageFront        *string    `json:"id_image_front,omitempty" example:"https://s3.amazonaws.com/bucket/driver-documents/abc123.jpg"`
	IDImageBack         *string    `json:"id_image_back,omitempty" example:"https://s3.amazonaws.com/bucket/driver-documents/def456.jpg"`
	DrivingLicenceImage *string    `json:"driving_licence_image,omitempty" example:"https://s3.amazonaws.com/bucket/driver-documents/ghi789.jpg"`
	ProfileCompleted    bool       `json:"profile_completed" example:"true"`
}

// ProfileResponse extends PublicUser with an optional driver profile block.
// When the authenticated user has the "driver" role and a driver profile exists,
// the driver_profile field is populated with the driver's configuration.
type ProfileResponse struct {
	*usermodels.PublicUser
	DriverProfile *DriverProfileInfo `json:"driver_profile,omitempty"`
}
