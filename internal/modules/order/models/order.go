package models

import (
	"time"

	"github.com/google/uuid"
	commonModels "github.com/robaa12/goorder-backend/internal/common/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/datatypes"
)

type OrderStatus string

const (
	StatusPending        OrderStatus = "pending"
	StatusConfirmed      OrderStatus = "confirmed"
	StatusPreparing      OrderStatus = "preparing"
	StatusReady          OrderStatus = "ready"
	StatusOutForDelivery OrderStatus = "out_for_delivery"
	StatusDelivered      OrderStatus = "delivered"
	StatusCancelled      OrderStatus = "cancelled"
)

type PaymentStatus string

const (
	PaymentPending  PaymentStatus = "pending"
	PaymentPaid     PaymentStatus = "paid"
	PaymentFailed   PaymentStatus = "failed"
	PaymentRefunded PaymentStatus = "refunded"
)

type PaymentMethod string

const (
	PaymentMethodCash PaymentMethod = "cash"
	PaymentMethodCard PaymentMethod = "card"
)

type Order struct {
	commonModels.BaseModel

	OrderNumber    string     `gorm:"type:varchar(20);not null;uniqueIndex" json:"order_number"`
	CustomerID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"customer_id"`
	StoreID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"store_id"`
	AddressID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"address_id"`
	CardID         *uuid.UUID `gorm:"type:uuid;index" json:"card_id,omitempty"`
	DriverID       *uuid.UUID `gorm:"type:uuid;index" json:"driver_id,omitempty"`
	IdempotencyKey *string    `gorm:"type:varchar(64);index" json:"idempotency_key,omitempty"`

	Status        OrderStatus   `gorm:"type:varchar(20);not null;default:'pending';index" json:"status" enums:"pending,confirmed,preparing,ready,out_for_delivery,delivered,cancelled"`
	PaymentStatus PaymentStatus `gorm:"type:varchar(20);not null;default:'pending'" json:"payment_status" enums:"pending,paid,failed,refunded"`
	PaymentMethod PaymentMethod `gorm:"type:varchar(20)" json:"payment_method,omitempty" enums:"cash,card"`
	PaymentRef    []byte        `gorm:"type:jsonb" json:"payment_ref"`

	ItemsTotal     float64 `gorm:"type:decimal(10,2);not null;default:0" json:"items_total"`
	DeliveryFee    float64 `gorm:"type:decimal(10,2);not null;default:0" json:"delivery_fee"`
	TaxAmount      float64 `gorm:"type:decimal(10,2);not null;default:0" json:"tax_amount"`
	DiscountAmount float64 `gorm:"type:decimal(10,2);not null;default:0" json:"discount_amount"`
	TotalAmount    float64 `gorm:"type:decimal(10,2);not null;default:0" json:"total_amount"`

	DeliveryNotes *string `gorm:"type:text" json:"delivery_notes,omitempty"`

	CancelledAt  *time.Time `gorm:"index" json:"cancelled_at,omitempty"`
	CancelReason *string    `gorm:"type:text" json:"cancel_reason,omitempty"`

	Items    []OrderItem         `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	Store    *storemodels.Store  `gorm:"foreignKey:StoreID" json:"-"`
	Customer *usermodels.User    `gorm:"foreignKey:CustomerID" json:"-"`
	Address  *usermodels.Address `gorm:"foreignKey:AddressID" json:"-"`
	Driver   *usermodels.User    `gorm:"foreignKey:DriverID" json:"-"`
}

func (Order) TableName() string {
	return "orders"
}

func (o *Order) IsCancellable() bool {
	return o.Status == StatusPending || o.Status == StatusConfirmed
}

func (o *Order) CanUpdateStatus() bool {
	return o.Status != StatusDelivered && o.Status != StatusCancelled
}

type OrderItem struct {
	commonModels.BaseModel

	OrderID           uuid.UUID      `gorm:"type:uuid;not null;index" json:"order_id"`
	BundleOfferID     *uuid.UUID     `gorm:"type:uuid;index" json:"bundle_offer_id,omitempty"`
	MenuItemID        *uuid.UUID     `gorm:"type:uuid;index" json:"menu_item_id,omitempty"`
	SelectionSnapshot datatypes.JSON `gorm:"type:jsonb;not null;default:'[]'" json:"selection_snapshot,omitempty"`
	Quantity          int            `gorm:"not null;default:1" json:"quantity"`
	UnitPrice         float64        `gorm:"type:decimal(10,2);not null" json:"unit_price"`
	TotalPrice        float64        `gorm:"type:decimal(10,2);not null" json:"total_price"`
	ItemName          string         `gorm:"type:text;not null" json:"item_name"`
	ItemDetails       string         `gorm:"type:text" json:"item_details,omitempty"`
	ImageURL          string         `gorm:"type:text" json:"image_url,omitempty"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
