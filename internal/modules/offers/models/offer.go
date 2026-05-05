package models

import (
	"time"

	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	storeModels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// OfferType is the type of offer.
type OfferType string

// DiscountType is the type of discount applied by an offer.
type DiscountType string

const (
	OfferTypeCoupon   OfferType = "coupon"
	OfferTypeBundle   OfferType = "bundle"
	OfferTypeDiscount OfferType = "discount"

	DiscountTypeValue        DiscountType = "value"
	DiscountTypePercentage   DiscountType = "percentage"
	DiscountTypeFreeShipping DiscountType = "free_shipping"
)

// Offer represents a store offer such as coupon, bundle, or discount.
type Offer struct {
	commonModels.BaseModel

	StoreID      uuid.UUID    `gorm:"type:uuid;not null;index" json:"store_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Type         OfferType    `gorm:"type:varchar(50);not null" json:"type" example:"coupon" enums:"coupon,bundle,discount"`
	DiscountType DiscountType `gorm:"type:varchar(50);not null" json:"discount_type" example:"percentage" enums:"value,percentage,free_shipping"`
	Value        float64      `gorm:"not null;default:0" json:"value" example:"10"`
	StartAt      time.Time    `gorm:"not null" json:"start_at" example:"2026-05-01T00:00:00Z"`
	EndAt        *time.Time   `gorm:"default:null" json:"end_at,omitempty" example:"2026-05-31T23:59:59Z"`
	Status       string       `gorm:"type:varchar(50);not null;default:'active'" json:"status" example:"active" enums:"active,inactive,expired"`
	MaxOfUsers   *int         `gorm:"default:null" json:"max_of_users,omitempty" example:"100"`
	CreatedBy    uuid.UUID    `gorm:"type:uuid;not null;index" json:"created_by" example:"550e8400-e29b-41d4-a716-446655440000"`
	ImageURL     *string      `gorm:"type:text" json:"image_url,omitempty" example:"https://cdn.example.com/offers/bundles/550e8400-e29b-41d4-a716-446655440000.jpg"`

	// Relationships
	Store            *storeModels.Store `gorm:"foreignKey:StoreID" json:"-"`
	CreatedByUser    *userModels.User   `gorm:"foreignKey:CreatedBy" json:"-"`
	Translations     []OfferTranslation `gorm:"foreignKey:OfferID" json:"translations,omitempty"`
	BundleItems      []BundleItem       `gorm:"foreignKey:OfferID" json:"bundle_items,omitempty"`
	DiscountProducts []DiscountProduct  `gorm:"foreignKey:OfferID" json:"discount_products,omitempty"`
	CupondeCode      OfferCoupon        `gorm:"foreignKey:OfferID" json:"offer_coupon,omitempty"`
}

func (Offer) TableName() string {
	return "offers"
}
