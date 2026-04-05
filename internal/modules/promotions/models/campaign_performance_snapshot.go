package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	commonmodels "github.com/robaa12/goorder-backend/internal/common/models"
)

type CampaignPerformanceSnapshot struct {
	commonmodels.BaseModel
	CampaignID                uuid.UUID `gorm:"type:uuid;not null;index"`
	SnapshotDate              time.Time `gorm:"type:date;not null"`
	RedemptionCount           int       `gorm:"not null;default:0"`
	InvalidAttemptCount       int       `gorm:"not null;default:0"`
	DiscountSpendAmount       float64   `gorm:"type:decimal(12,2);not null;default:0"`
	AttributableRevenueAmount float64   `gorm:"type:decimal(12,2);not null;default:0"`
	AbuseFlagCount            int       `gorm:"not null;default:0"`
}

// TableName specifies the table name for the CampaignPerformanceSnapshot model
func (CampaignPerformanceSnapshot) TableName() string {
	return "campaign_performance_snapshots"
}

// Validate ensures the performance snapshot has valid data
func (c *CampaignPerformanceSnapshot) Validate() error {
	if c.CampaignID == uuid.Nil {
		return errors.New("campaign ID is required")
	}

	if c.SnapshotDate.IsZero() {
		return errors.New("snapshot date is required")
	}

	if c.RedemptionCount < 0 {
		return errors.New("redemption count cannot be negative")
	}

	if c.InvalidAttemptCount < 0 {
		return errors.New("invalid attempt count cannot be negative")
	}

	if c.DiscountSpendAmount < 0 {
		return errors.New("discount spend amount cannot be negative")
	}

	if c.AttributableRevenueAmount < 0 {
		return errors.New("attributable revenue amount cannot be negative")
	}

	if c.AbuseFlagCount < 0 {
		return errors.New("abuse flag count cannot be negative")
	}

	return nil
}
