package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// Coupon represents a code-based offer applied to the cart
type Coupon struct {
	commonModels.BaseModel

	OfferID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"offer_id"`
	Code    string    `gorm:"type:varchar(100);not null;index" json:"code"`
}

// TableName overrides the default table name
func (Coupon) TableName() string {
	return "offers_coupons"
}
