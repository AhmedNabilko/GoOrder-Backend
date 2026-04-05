package models

import commonmodels "github.com/robaa12/goorder-backend/internal/common/models"

type RedemptionRecord struct {
	commonmodels.BaseModel
	CampaignID          string          `gorm:"type:uuid;not null;index"`
	CampaignVersion     string          `gorm:"type:varchar(50);not null"`
	OrderID             string          `gorm:"type:uuid;not null;index"`
	CustomerID          string          `gorm:"type:uuid;not null;index"`
	StoreID             string          `gorm:"type:uuid;not null;index"`
	VoucherCodeID       *string         `gorm:"type:uuid"`
	DecisionOutcome     DecisionOutcome `gorm:"type:varchar(20);not null"`
	DecisionReason      string          `gorm:"type:varchar(255);not null"`
	DiscountAmount      float64         `gorm:"type:decimal(12,2);not null;default:0"`
	ShippingDiscountAmt float64         `gorm:"type:decimal(12,2);not null;default:0"`
	IdempotencyKey      string          `gorm:"type:varchar(120);not null;index"`
}
