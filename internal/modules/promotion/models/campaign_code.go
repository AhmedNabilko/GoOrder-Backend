package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// CampaignCode represents explicit voucher strings tied to a code-based campaign.
type CampaignCode struct {
	commonModels.BaseModel
	CampaignID uuid.UUID `gorm:"type:uuid;not null;index"`
	Code       string    `gorm:"type:varchar(50);uniqueIndex;not null"`
	MaxUses    int       `gorm:"default:1"`
	UsedCount  int       `gorm:"default:0"`
}
