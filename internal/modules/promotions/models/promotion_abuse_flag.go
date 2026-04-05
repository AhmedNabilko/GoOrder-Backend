package models

import commonmodels "github.com/robaa12/goorder-backend/internal/common/models"

type PromotionAbuseFlag struct {
	commonmodels.BaseModel
	CampaignID string  `gorm:"type:uuid;not null;index"`
	CustomerID *string `gorm:"type:uuid;index"`
	StoreID    *string `gorm:"type:uuid"`
	Reason     string  `gorm:"type:varchar(255);not null"`
	Score      int     `gorm:"not null;default:0"`
}
