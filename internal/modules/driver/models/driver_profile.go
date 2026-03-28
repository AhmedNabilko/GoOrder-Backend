package models

import (
	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/common/models"
	cityModels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// AvailabilityStatus represents the driver's current availability.
type AvailabilityStatus string

const (
	StatusOnline  AvailabilityStatus = "online"
	StatusOffline AvailabilityStatus = "offline"
)

// DriverProfile holds driver-specific configuration linked one-to-one with a User.
type DriverProfile struct {
	models.BaseModel

	UserID              uuid.UUID          `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	AssignedCityID      *uuid.UUID         `gorm:"type:uuid" json:"assigned_city_id,omitempty"`
	MaxConcurrentOrders int                `gorm:"not null;default:0" json:"max_concurrent_orders"`
	AvailabilityStatus  AvailabilityStatus `gorm:"type:varchar(20);not null;default:'offline'" json:"availability_status"`
	PlatformCommission  *float64           `gorm:"type:decimal(5,2)" json:"platform_commission,omitempty"`
	VehicleType         *string            `gorm:"type:varchar(50)" json:"vehicle_type,omitempty"`
	LicensePlate        *string            `gorm:"type:varchar(50)" json:"license_plate,omitempty"`
	IDImageFront        *string            `gorm:"type:text" json:"id_image_front,omitempty"`
	IDImageBack         *string            `gorm:"type:text" json:"id_image_back,omitempty"`
	DrivingLicenceImage *string            `gorm:"type:text" json:"driving_licence_image,omitempty"`

	// Relationships
	User         userModels.User  `gorm:"foreignKey:UserID" json:"-"`
	AssignedCity *cityModels.City `gorm:"foreignKey:AssignedCityID" json:"-"`
}

// TableName specifies the table name for the DriverProfile model.
func (DriverProfile) TableName() string {
	return "driver_profiles"
}
