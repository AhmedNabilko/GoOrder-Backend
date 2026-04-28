package models

import (
	"time"

	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	storeModels "github.com/robaa12/goorder-backend/internal/modules/store/models"
)

// OfferType represents the kind of offer
type OfferType string

const (
	OfferTypeCoupon   OfferType = "coupon"
	OfferTypeBundle   OfferType = "bundle"
	OfferTypeDiscount OfferType = "discount"
)

// OfferStatus represents lifecycle status of an offer
type OfferStatus string

const (
	OfferStatusDraft  OfferStatus = "draft"
	OfferStatusActive OfferStatus = "active"
)

// DiscountType describes how the discount is applied
type DiscountType string

const (
	DiscountTypeValue        DiscountType = "value"
	DiscountTypePercentage   DiscountType = "percentage"
	DiscountTypeFreeShipping DiscountType = "free_shipping"
)

// Offer is the main offers table
type Offer struct {
	commonModels.BaseModel

	StoreID uuid.UUID `gorm:"type:uuid;not null;index" json:"store_id"`
	Type    OfferType `gorm:"type:varchar(20);not null;index" json:"type"`
	// Name and Description moved to translations (offer_translations)
	Status       OfferStatus  `gorm:"type:varchar(20);not null;default:'draft';index" json:"status"`
	DiscountType DiscountType `gorm:"type:varchar(30);not null" json:"discount_type"`
	Value        *float64     `gorm:"type:decimal(10,2)" json:"value,omitempty"`
	StartAt      time.Time    `gorm:"type:timestamptz;not null;index" json:"start_at"`
	EndAt        *time.Time   `gorm:"type:timestamptz" json:"end_at,omitempty"`
	MaxOfUsages  *int         `gorm:"type:integer" json:"max_of_usages,omitempty"`
	MaxPerUser   *int         `gorm:"type:integer" json:"max_per_user,omitempty"`
	CreatedBy    uuid.UUID    `gorm:"type:uuid;not null;index" json:"created_by"`

	// Relationships (not serialized directly) - one-to-one per offer
	Coupon *Coupon `gorm:"foreignKey:OfferID" json:"-"`
	Bundle *Bundle `gorm:"foreignKey:OfferID" json:"-"`

	// Translations for name and description (language-specific)
	Translations []OfferTranslation `gorm:"foreignKey:OfferID" json:"-"`

	// Relationship to store for response mapping
	Store *storeModels.Store `gorm:"foreignKey:StoreID" json:"-"`

	// Discounted products linked to this offer
	DiscountProducts []ProductDiscount `gorm:"foreignKey:OfferID" json:"-"`
}

// TableName overrides the default table name
func (Offer) TableName() string {
	return "offers"
}
