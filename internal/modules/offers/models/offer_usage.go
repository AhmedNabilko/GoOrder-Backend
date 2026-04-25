package models

import (
	"time"

	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// OfferUsage tracks when a user used an offer for an order
type OfferUsage struct {
	commonModels.BaseModel

	OfferID uuid.UUID  `gorm:"type:uuid;not null;index" json:"offer_id"`
	UserID  uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderID *uuid.UUID `gorm:"type:uuid;index" json:"order_id,omitempty"`
	UsedAt  time.Time  `gorm:"type:timestamptz;not null;index" json:"used_at"`
}

// TableName overrides the default table name
func (OfferUsage) TableName() string {
	return "offer_usages"
}
