package models

import (
	"github.com/google/uuid"
	menumodels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
)

// CampaignItem provides explicitly typed intersection mapping to menu.MenuItem
type CampaignItem struct {
	CampaignID uuid.UUID `gorm:"type:uuid;primaryKey"`
	MenuItemID uuid.UUID `gorm:"type:uuid;primaryKey"`

	// Relationships (not serialized directly)
	MenuItem menumodels.MenuItem `gorm:"foreignKey:MenuItemID;constraint:OnDelete:CASCADE;" json:"-"`
}
