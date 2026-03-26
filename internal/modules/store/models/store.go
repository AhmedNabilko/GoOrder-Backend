package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	cityModels "github.com/robaa12/goorder-backend/internal/modules/cities/models"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/datatypes"
)

type StoreStatus string

const (
	StatusPending   StoreStatus = "pending"
	StatusApproved  StoreStatus = "approved"
	StatusRejected  StoreStatus = "rejected"
	StatusSuspended StoreStatus = "suspended"
)

type Store struct {
	commonModels.BaseModel

	// Ownership & Status
	OwnerID         uuid.UUID   `gorm:"type:uuid;not null;uniqueIndex" json:"owner_id"`
	CategoryID      uuid.UUID   `gorm:"type:uuid;not null;index" json:"category_id"`
	Status          StoreStatus `gorm:"type:varchar(20);not null;default:'pending';index" json:"status"`
	RejectionReason *string     `gorm:"type:text" json:"rejection_reason,omitempty"`
	IsOpen          bool        `gorm:"not null;default:false;index" json:"is_open"`

	// Contact Information
	Phone string  `gorm:"type:varchar(20);not null" json:"phone"`
	Email *string `gorm:"type:varchar(255)" json:"email,omitempty"`

	// Physical Address
	CityID     uuid.UUID `gorm:"type:uuid;not null;index" json:"city_id"`
	Address    string    `gorm:"type:text;not null" json:"address"`
	State      *string   `gorm:"type:varchar(100)" json:"state,omitempty"`
	Country    string    `gorm:"type:varchar(100);not null" json:"country"`
	PostalCode *string   `gorm:"type:varchar(20)" json:"postal_code,omitempty"`

	// Geolocation (for proximity search)
	Latitude  float64 `gorm:"type:decimal(10,8);not null;index" json:"latitude"`
	Longitude float64 `gorm:"type:decimal(11,8);not null;index" json:"longitude"`

	// Delivery Settings
	DeliveryRadius        float64 `gorm:"type:decimal(5,2);not null;default:5.0" json:"delivery_radius_km"`
	DeliveryFee           float64 `gorm:"type:decimal(10,2);not null;default:0.0" json:"delivery_fee"`
	MinimumOrder          float64 `gorm:"type:decimal(10,2);not null;default:0.0" json:"minimum_order"`
	EstimatedDeliveryTime int     `gorm:"not null;default:30" json:"estimated_delivery_time_minutes"`

	// Operating Hours (optional, informational only)
	OperatingHours datatypes.JSON `gorm:"type:jsonb" json:"operating_hours,omitempty"`

	// Branding
	LogoURL  *string `gorm:"type:text" json:"logo_url,omitempty"`
	CoverURL *string `gorm:"type:text" json:"cover_url,omitempty"`

	// Statistics (updated by future modules)
	Rating       float64 `gorm:"type:decimal(3,2);default:0.0" json:"rating"`
	TotalReviews int     `gorm:"not null;default:0" json:"total_reviews"`
	TotalOrders  int     `gorm:"not null;default:0" json:"total_orders"`
	IsFeatured   bool    `gorm:"not null;default:false;index" json:"is_featured"`

	// Relationships (not serialized directly)
	Owner        *userModels.User   `gorm:"foreignKey:OwnerID" json:"-"`
	Category     *StoreCategory     `gorm:"foreignKey:CategoryID" json:"-"`
	City         *cityModels.City   `gorm:"foreignKey:CityID" json:"-"`
	Translations []StoreTranslation `gorm:"foreignKey:StoreID" json:"-"`
}

// TableName overrides the default table name
func (Store) TableName() string {
	return "stores"
}

// IsApproved checks if the store is approved
func (s *Store) IsApproved() bool {
	return s.Status == StatusApproved
}

// IsPending checks if the store is pending approval
func (s *Store) IsPending() bool {
	return s.Status == StatusPending
}

// IsRejected checks if the store was rejected
func (s *Store) IsRejected() bool {
	return s.Status == StatusRejected
}

// IsSuspended checks if the store is suspended
func (s *Store) IsSuspended() bool {
	return s.Status == StatusSuspended
}

// CanAcceptOrders checks if the store can currently accept orders
func (s *Store) CanAcceptOrders() bool {
	return s.Status == StatusApproved && s.IsOpen
}
