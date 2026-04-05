package models

import (
	"errors"

	"github.com/google/uuid"
	commonmodels "github.com/robaa12/goorder-backend/internal/common/models"
)

type BundleDefinition struct {
	commonmodels.BaseModel
	CampaignID        uuid.UUID         `gorm:"type:uuid;not null;uniqueIndex"`
	BundleType        BundleType        `gorm:"type:varchar(30);not null"`
	PricingMode       BundlePricingMode `gorm:"type:varchar(30);not null"`
	PricingValue      float64           `gorm:"type:decimal(12,2);not null"`
	MinSelectionCount *int              `gorm:"type:int"`
	MaxSelectionCount *int              `gorm:"type:int"`
	Items             []BundleItem      `gorm:"foreignKey:BundleID;constraint:OnDelete:CASCADE"`
}

// TableName specifies the table name for the BundleDefinition model
func (BundleDefinition) TableName() string {
	return "bundle_definitions"
}

// Validate ensures the bundle definition has valid configuration
func (b *BundleDefinition) Validate() error {
	if b.CampaignID == uuid.Nil {
		return errors.New("campaign ID is required")
	}

	if b.BundleType != BundleTypeFixed && b.BundleType != BundleTypeMixAndMatch {
		return errors.New("invalid bundle type")
	}

	if b.PricingMode != BundlePricingFixedPrice &&
		b.PricingMode != BundlePricingPercentageDiscount &&
		b.PricingMode != BundlePricingFixedDiscount {
		return errors.New("invalid pricing mode")
	}

	if b.PricingValue <= 0 {
		return errors.New("pricing value must be greater than 0")
	}

	if b.PricingMode == BundlePricingPercentageDiscount && b.PricingValue > 100 {
		return errors.New("percentage discount cannot exceed 100%")
	}

	if b.MinSelectionCount != nil && b.MaxSelectionCount != nil {
		if *b.MinSelectionCount > *b.MaxSelectionCount {
			return errors.New("min selection count cannot exceed max selection count")
		}
		if *b.MinSelectionCount < 1 {
			return errors.New("min selection count must be at least 1")
		}
	}

	return nil
}

type BundleItem struct {
	commonmodels.BaseModel
	BundleID   uuid.UUID  `gorm:"type:uuid;not null;index"`
	ItemID     *uuid.UUID `gorm:"type:uuid"`
	CategoryID *uuid.UUID `gorm:"type:uuid"`
	Quantity   int        `gorm:"not null;default:1"`
	IsRequired bool       `gorm:"not null;default:false"`
}

// TableName specifies the table name for the BundleItem model
func (BundleItem) TableName() string {
	return "bundle_items"
}

// Validate ensures the bundle item has valid configuration
func (bi *BundleItem) Validate() error {
	if bi.BundleID == uuid.Nil {
		return errors.New("bundle ID is required")
	}

	// Must have either item ID or category ID
	if bi.ItemID == nil && bi.CategoryID == nil {
		return errors.New("either item ID or category ID is required")
	}

	if bi.Quantity < 1 {
		return errors.New("quantity must be at least 1")
	}

	return nil
}
