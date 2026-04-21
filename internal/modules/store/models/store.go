package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	categoryModels "github.com/robaa12/goorder-backend/internal/modules/categories/models"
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

type StoreUIType string

const (
	StoreUITypeNormal StoreUIType = "normal"
	StoreUITypeQuick  StoreUIType = "quick"
)

type Store struct {
	commonModels.BaseModel

	// Ownership & Status
	OwnerID         uuid.UUID   `gorm:"type:uuid;not null;uniqueIndex" json:"owner_id" example:"660e8400-e29b-41d4-a716-446655440001"`
	Status          StoreStatus `gorm:"type:varchar(20);not null;default:'pending';index" json:"status" example:"approved" enums:"pending,approved,rejected,suspended"`
	RejectionReason *string     `gorm:"type:text" json:"rejection_reason,omitempty" example:"Missing business license document"`
	IsOpen          bool        `gorm:"not null;default:false;index" json:"is_open" example:"true"`

	// Contact Information
	Phone string  `gorm:"type:varchar(20);not null" json:"phone" example:"+201001234567"`
	Email *string `gorm:"type:varchar(255)" json:"email,omitempty" example:"contact@ahmeds-restaurant.com"`

	// Physical Address
	CityID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"city_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	MallID     *uuid.UUID `gorm:"type:uuid;index" json:"mall_id,omitempty" example:"660e8400-e29b-41d4-a716-446655440003"`
	ZoneID     *uuid.UUID `gorm:"type:uuid;index" json:"zone_id,omitempty"`
	Address    string     `gorm:"type:text;not null" json:"address" example:"123 Tahrir Square, Downtown"`
	State      *string    `gorm:"type:varchar(100)" json:"state,omitempty" example:"Cairo Governorate"`
	Country    string     `gorm:"type:varchar(100);not null" json:"country" example:"Egypt"`
	PostalCode *string    `gorm:"type:varchar(20)" json:"postal_code,omitempty" example:"11511"`

	// Geolocation (for proximity search, optional)
	Latitude  *float64 `gorm:"type:decimal(10,8);index" json:"latitude,omitempty" example:"30.0444"`
	Longitude *float64 `gorm:"type:decimal(11,8);index" json:"longitude,omitempty" example:"31.2357"`

	// Delivery Settings
	// HasDelivery indicates whether the store offers delivery service.
	HasDelivery bool `gorm:"not null;default:false;index" json:"has_delivery" example:"false"`

	// Delivery fields are nullable: when HasDelivery is false they should be NULL.
	DeliveryFee           *float64 `gorm:"type:decimal(10,2)" json:"delivery_fee,omitempty" example:"15"`
	MinimumOrder          *float64 `gorm:"type:decimal(10,2)" json:"minimum_order,omitempty" example:"50"`
	EstimatedDeliveryTime *int     `gorm:"column:estimated_delivery_time_minutes" json:"estimated_delivery_time_minutes,omitempty" example:"30"`

	// UI Type
	StoreUIType StoreUIType `gorm:"type:varchar(10);not null;default:'normal'" json:"store_ui_type" example:"normal" enums:"normal,quick"`

	// Operating Hours (optional, informational only)
	OperatingHours datatypes.JSON `gorm:"type:jsonb" json:"operating_hours,omitempty" example:"{\"monday\":{\"open\":\"09:00\",\"close\":\"22:00\",\"closed\":false}}"`

	// Branding
	LogoURL  *string `gorm:"type:text" json:"logo_url,omitempty" example:"https://cdn.goorder.com/stores/store-1/logo.jpg"`
	CoverURL *string `gorm:"type:text" json:"cover_url,omitempty" example:"https://cdn.goorder.com/stores/store-1/cover.jpg"`

	// Statistics (updated by future modules)
	Rating       float64 `gorm:"type:decimal(3,2);default:0.0" json:"rating" example:"4.6"`
	TotalReviews int     `gorm:"not null;default:0" json:"total_reviews" example:"128"`
	TotalOrders  int     `gorm:"not null;default:0" json:"total_orders" example:"543"`
	IsFeatured   bool    `gorm:"not null;default:false;index" json:"is_featured" example:"true"`

	// Relationships (not serialized directly)
	Owner         *userModels.User          `gorm:"foreignKey:OwnerID" json:"-"`
	Categories    []categoryModels.Category `gorm:"many2many:store_optional_categories;" json:"-"`
	City          *cityModels.City          `gorm:"foreignKey:CityID" json:"-"`
	Translations  []StoreTranslation        `gorm:"foreignKey:StoreID" json:"-"`
	GalleryImages []StoreGalleryImage       `gorm:"foreignKey:StoreID" json:"-"`
	SocialLinks   []StoreSocialLink         `gorm:"foreignKey:StoreID" json:"-"`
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
