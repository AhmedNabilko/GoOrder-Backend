package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// CampaignTranslation stores explicit localized strings for campaigns (name, description, etc).
type CampaignTranslation struct {
	commonModels.BaseModel
	CampaignID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_campaign_trans"`
	Field      string    `gorm:"type:varchar(100);not null;uniqueIndex:idx_campaign_trans"`
	Lang       string    `gorm:"type:varchar(10);not null;uniqueIndex:idx_campaign_trans"`
	Value      string    `gorm:"type:text;not null;index:idx_campaign_trans_value,class:btree"`
}
