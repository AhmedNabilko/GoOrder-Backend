package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	menuModels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
)

// ProductDiscount links an Offer to a MenuItem with a quantity
type ProductDiscount struct {
	commonModels.BaseModel

	OfferID   uuid.UUID `gorm:"type:uuid;not null;index:idx_product_discounts_offer_id;uniqueIndex:idx_product_discounts_offer_product" json:"offer_id"`
	ProductID uuid.UUID `gorm:"type:uuid;not null;index:idx_product_discounts_product_id;uniqueIndex:idx_product_discounts_offer_product" json:"product_id"`
	Quantity  int       `gorm:"type:integer;not null;default:1" json:"quantity"`

	// Relations
	Offer   Offer               `gorm:"foreignKey:OfferID" json:"-"`
	Product menuModels.MenuItem `gorm:"foreignKey:ProductID" json:"-"`
}

// TableName sets the table name for ProductDiscount
func (ProductDiscount) TableName() string {
	return "product_discounts"
}
