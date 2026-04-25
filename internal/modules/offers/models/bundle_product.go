package models

import (
	"github.com/google/uuid"
	menuModels "github.com/robaa12/goorder-backend/internal/modules/menu/models"
)

// BundleProduct links a bundle to menu items with a quantity
type BundleProduct struct {
	// reuse BaseModel only for timestamps and ID if desired; we'll not embed to make composite PK
	BundleID  uuid.UUID            `gorm:"type:uuid;not null;index" json:"bundle_id"`
	ProductID uuid.UUID            `gorm:"type:uuid;not null;index" json:"product_id"`
	Quantity  int                  `gorm:"type:integer;not null;default:1" json:"quantity"`
	Product   *menuModels.MenuItem `gorm:"foreignKey:ProductID" json:"-"`
}

// TableName overrides the default table name
func (BundleProduct) TableName() string {
	return "offers_bundle_products"
}
