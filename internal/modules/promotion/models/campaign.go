package models

import (
	"time"

	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// Campaign represents the main promotional campaign entity.
// Text attributes (Name/Description) are stored in CampaignTranslation.
type Campaign struct {
	commonModels.BaseModel
	Status                string     `gorm:"type:varchar(20);not null;default:'draft';index"`
	StoreID               uuid.UUID  `gorm:"type:uuid;not null;index"`
	OwnerID               *uuid.UUID `gorm:"type:uuid;index"` // Nullable: If null, created by an Admin
	DiscountValue         float64    `gorm:"type:decimal(10,2);default:0.00"`
	IsDiscountPercentage  bool       `gorm:"default:false"`
	ShippingDiscountValue float64    `gorm:"type:decimal(10,2);default:0.00"`
	IsShippingPercentage  bool       `gorm:"default:false"`
	IsCodeBased           bool       `gorm:"default:false"`
	GlobalLimit           int        `gorm:"default:0"`
	UsedCount             int        `gorm:"default:0"`
	Priority              int        `gorm:"default:0"`
	IsStackable           bool       `gorm:"default:false"`
	Color                 *string    `gorm:"type:varchar(50)"`
	ImageURL              *string    `gorm:"type:text"`
	Action                *string    `gorm:"type:varchar(255)"`
	StartsAt              time.Time  `gorm:"not null;index:idx_campaign_dates"`
	EndsAt                time.Time  `gorm:"not null;index:idx_campaign_dates"`

	// Relationships (not serialized directly)
	Store        *storemodels.Store    `gorm:"foreignKey:StoreID;constraint:OnDelete:CASCADE;" json:"-"`
	Owner        *usermodels.User      `gorm:"foreignKey:OwnerID;constraint:OnDelete:SET NULL;"  json:"-"`
	Translations []CampaignTranslation `gorm:"foreignKey:CampaignID;constraint:OnDelete:CASCADE;" json:"-"`
	Codes        []CampaignCode        `gorm:"foreignKey:CampaignID;constraint:OnDelete:CASCADE;" json:"-"`
	Items        []CampaignItem        `gorm:"foreignKey:CampaignID;constraint:OnDelete:CASCADE;" json:"-"`
	Admin        *CampaignAdmin        `gorm:"foreignKey:CampaignID;constraint:OnDelete:CASCADE;" json:"-"`
}
