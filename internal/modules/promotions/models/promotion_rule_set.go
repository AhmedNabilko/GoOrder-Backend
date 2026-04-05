package models

import commonmodels "github.com/robaa12/goorder-backend/internal/common/models"

type PromotionRuleSet struct {
	commonmodels.BaseModel
	CampaignID          string            `gorm:"type:uuid;not null;index"`
	MinOrderAmount      *float64          `gorm:"type:decimal(12,2)"`
	EligibleSegment     *string           `gorm:"type:varchar(100)"`
	EligibleLocations   *string           `gorm:"type:text"`
	EligibleChannels    *string           `gorm:"type:text"`
	IncludedItemIDs     *string           `gorm:"type:text"`
	ExcludedItemIDs     *string           `gorm:"type:text"`
	IncludedCategoryIDs *string           `gorm:"type:text"`
	ExcludedCategoryIDs *string           `gorm:"type:text"`
	CompatibilityMode   CompatibilityMode `gorm:"type:varchar(20);not null;default:'exclusive'"`
}
