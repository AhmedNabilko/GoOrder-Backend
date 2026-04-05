package models

import (
	"errors"

	"github.com/google/uuid"
	commonmodels "github.com/robaa12/goorder-backend/internal/common/models"
)

type OfferBenefit struct {
	commonmodels.BaseModel
	CampaignID     uuid.UUID   `gorm:"type:uuid;not null;uniqueIndex"`
	BenefitType    BenefitType `gorm:"type:varchar(30);not null"`
	BenefitValue   *float64    `gorm:"type:decimal(12,2)"`
	MaxDiscountCap *float64    `gorm:"type:decimal(12,2)"`
}

// TableName specifies the table name for the OfferBenefit model
func (OfferBenefit) TableName() string {
	return "offer_benefits"
}

// Validate ensures the offer benefit has valid configuration
func (o *OfferBenefit) Validate() error {
	if o.CampaignID == uuid.Nil {
		return errors.New("campaign ID is required")
	}

	switch o.BenefitType {
	case BenefitTypeFreeShipping:
		// Free shipping should not have a benefit value
		if o.BenefitValue != nil {
			return errors.New("free shipping benefit should not have a benefit value")
		}
	case BenefitTypePercentageDiscount, BenefitTypeFixedDiscount:
		// Discount benefits require a benefit value
		if o.BenefitValue == nil {
			return errors.New("discount benefits require a benefit value")
		}
		if *o.BenefitValue <= 0 {
			return errors.New("benefit value must be greater than 0")
		}
		if o.BenefitType == BenefitTypePercentageDiscount && *o.BenefitValue > 100 {
			return errors.New("percentage discount cannot exceed 100%")
		}
	default:
		return errors.New("invalid benefit type")
	}

	// Validate max discount cap
	if o.MaxDiscountCap != nil && *o.MaxDiscountCap < 0 {
		return errors.New("max discount cap cannot be negative")
	}

	return nil
}
