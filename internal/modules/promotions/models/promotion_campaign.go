package models

import (
	"github.com/google/uuid"
	commonmodels "github.com/robaa12/goorder-backend/internal/common/models"
)

type PromotionCampaign struct {
	commonmodels.BaseModel
	CampaignType         CampaignType   `gorm:"type:varchar(20);not null"`
	OwnerType            OwnerType      `gorm:"type:varchar(20);not null"`
	OwnerID              *uuid.UUID     `gorm:"type:uuid"`
	ScopeType            ScopeType      `gorm:"type:varchar(30);not null"`
	Name                 string         `gorm:"type:varchar(120);not null"`
	Description          *string        `gorm:"type:text"`
	Status               CampaignStatus `gorm:"type:varchar(20);not null;default:'draft'"`
	StartsAt             string         `gorm:"type:timestamptz;not null"`
	EndsAt               string         `gorm:"type:timestamptz;not null"`
	IsFirstOrderOnly     bool           `gorm:"not null;default:false"`
	Priority             int            `gorm:"not null;default:0"`
	IsStackable          bool           `gorm:"not null;default:false"`
	GlobalUsageLimit     *int           `gorm:"type:int"`
	PerCustomerLimit     *int           `gorm:"type:int"`
	PerOrderLimit        *int           `gorm:"type:int"`
	BudgetCapAmount      *float64       `gorm:"type:decimal(12,2)"`
	RedeemedCount        int            `gorm:"not null;default:0"`
	ConsumedBudgetAmount float64        `gorm:"type:decimal(12,2);not null;default:0"`
	CreatedBy            uuid.UUID      `gorm:"type:uuid;not null"`
	UpdatedBy            uuid.UUID      `gorm:"type:uuid;not null"`
}
