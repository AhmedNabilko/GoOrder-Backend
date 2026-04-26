package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
)

// Bundle represents a pre-packaged set of products sold together
type Bundle struct {
	commonModels.BaseModel

	OfferID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"offer_id"`
	// associated products for this bundle
	BundleProducts []BundleProduct `gorm:"foreignKey:BundleID" json:"-"`
}

// TableName overrides the default table name
func (Bundle) TableName() string {
	return "offers_bundles"
}
