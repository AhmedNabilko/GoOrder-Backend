package models

import (
	"time"

	"github.com/google/uuid"

	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	orderModels "github.com/robaa12/goorder-backend/internal/modules/order/models"
	userModels "github.com/robaa12/goorder-backend/internal/modules/user/models"
)

// OfferUsage tracks when a user redeems an offer for a specific order.
type OfferUsage struct {
	commonModels.BaseModel

	OfferID uuid.UUID `gorm:"type:uuid;not null;index" json:"offer_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	UserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id" example:"550e8400-e29b-41d4-a716-446655440001"`
	OrderID uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id" example:"550e8400-e29b-41d4-a716-446655440002"`
	UsedAt  time.Time `gorm:"not null;default:CURRENT_TIMESTAMP" json:"used_at" example:"2026-05-03T12:00:00Z"`

	Offer *Offer             `gorm:"foreignKey:OfferID" json:"-"`
	User  *userModels.User   `gorm:"foreignKey:UserID" json:"-"`
	Order *orderModels.Order `gorm:"foreignKey:OrderID" json:"-"`
}

func (OfferUsage) TableName() string {
	return "offer_usages"
}
