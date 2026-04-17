package models

import (
	"github.com/google/uuid"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// CampaignAdmin ensures 1 Admin creates Many Campaigns seamlessly without breaking the Zero-Nulls architecture rule.
type CampaignAdmin struct {
	CampaignID  uuid.UUID `gorm:"type:uuid;primaryKey"` // A campaign tracks precisely one admin mapping
	AdminUserID uuid.UUID `gorm:"type:uuid;not null;index"`

	// Relationships (not serialized directly)
	Admin usermodels.User `gorm:"foreignKey:AdminUserID;constraint:OnDelete:CASCADE;" json:"-"`
}
