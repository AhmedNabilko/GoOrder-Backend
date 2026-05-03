package models

import (
	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	"gorm.io/datatypes"
)

type Cart struct {
	commonModels.BaseModel

	CustomerID        uuid.UUID              `gorm:"type:uuid;not null;uniqueIndex" json:"customer_id"`
	StoreID           *uuid.UUID             `gorm:"type:uuid;index" json:"store_id,omitempty"`
	Items             []CartItem             `gorm:"foreignKey:CartID" json:"items,omitempty"`
	DiscountAmount    float64                `gorm:"type:decimal(12,2);not null;default:0" json:"discount_amount"`
	FreeShipping      bool                   `gorm:"not null;default:false" json:"free_shipping"`
	AppliedPromotions []CartAppliedPromotion `gorm:"foreignKey:CartID" json:"applied_promotions,omitempty"`
}

type CartAppliedPromotion struct {
	commonModels.BaseModel
	CartID         uuid.UUID `gorm:"type:uuid;not null;index" json:"cart_id"`
	CampaignID     uuid.UUID `gorm:"type:uuid;not null;index" json:"campaign_id"`
	CampaignType   string    `gorm:"type:varchar(20);not null" json:"campaign_type"`
	CampaignName   string    `gorm:"type:varchar(120);not null" json:"campaign_name"`
	DiscountAmount float64   `gorm:"type:decimal(12,2);not null;default:0" json:"discount_amount"`
	IsStackable    bool      `gorm:"not null;default:false" json:"is_stackable"`
}

type CartItem struct {
	commonModels.BaseModel

	CartID            uuid.UUID      `gorm:"type:uuid;not null;index:idx_cart_items_cart_id_menu_item_selection,priority:1" json:"cart_id"`
	BundleOfferID     *uuid.UUID     `gorm:"type:uuid;index" json:"bundle_offer_id,omitempty"`
	MenuItemID        *uuid.UUID     `gorm:"type:uuid;index:idx_cart_items_cart_id_menu_item_selection,priority:2" json:"menu_item_id,omitempty"`
	SelectionKey      string         `gorm:"type:varchar(128);not null;default:'';index:idx_cart_items_cart_id_menu_item_selection,priority:3" json:"selection_key"`
	SelectionSnapshot datatypes.JSON `gorm:"type:jsonb;not null;default:'[]'" json:"selection_snapshot,omitempty"`
	Quantity          int            `gorm:"not null;default:1" json:"quantity"`
	UnitPrice         float64        `gorm:"type:decimal(10,2);not null;default:0.00" json:"unit_price"`
	TotalPrice        float64        `gorm:"type:decimal(10,2);not null;default:0.00" json:"total_price"`
	ItemName          string         `gorm:"type:text;not null" json:"item_name"`
	ItemDetails       string         `gorm:"type:text" json:"item_details,omitempty"`
	ImageURL          string         `gorm:"type:text" json:"image_url,omitempty"`
}
