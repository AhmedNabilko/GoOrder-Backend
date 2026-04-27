package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	ordermodels "github.com/robaa12/goorder-backend/internal/modules/order/models"
)

type PlaceOrderRequest struct {
	AddressID     string `json:"address_id" validate:"required,uuid4"`
	CardID        string `json:"card_id,omitempty" validate:"omitempty,uuid4"`
	DeliveryNotes string `json:"delivery_notes,omitempty"`
	PaymentMethod string `json:"payment_method" validate:"required,oneof=cash card"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=confirmed preparing ready out_for_delivery delivered cancelled"`
}

type CancelOrderRequest struct {
	Reason string `json:"reason" validate:"required,min=5,max=500"`
}

type OrderItemResponse struct {
	ID          string    `json:"id"`
	MenuItemID  string    `json:"menu_item_id"`
	Quantity    int       `json:"quantity"`
	UnitPrice   float64   `json:"unit_price"`
	TotalPrice  float64   `json:"total_price"`
	ItemName    string    `json:"item_name"`
	ItemDetails string    `json:"item_details,omitempty"`
	ImageURL    string    `json:"image_url,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type OrderResponse struct {
	ID             string              `json:"id"`
	OrderNumber    string              `json:"order_number"`
	StoreID        string              `json:"store_id"`
	AddressID      string              `json:"address_id"`
	CardID         *string             `json:"card_id,omitempty"`
	DriverID       *string             `json:"driver_id,omitempty"`
	Status         string              `json:"status"`
	PaymentStatus  string              `json:"payment_status"`
	PaymentMethod  string              `json:"payment_method,omitempty"`
	PaymentRef     any                 `json:"payment_ref,omitempty"`
	ItemsTotal     float64             `json:"items_total"`
	DeliveryFee    float64             `json:"delivery_fee"`
	TaxAmount      float64             `json:"tax_amount"`
	DiscountAmount float64             `json:"discount_amount"`
	TotalAmount    float64             `json:"total_amount"`
	DeliveryNotes  *string             `json:"delivery_notes,omitempty"`
	CancelledAt    *time.Time          `json:"cancelled_at,omitempty"`
	CancelReason   *string             `json:"cancel_reason,omitempty"`
	Items          []OrderItemResponse `json:"items"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

type OrderListResponse struct {
	ID            string    `json:"id"`
	OrderNumber   string    `json:"order_number"`
	StoreID       string    `json:"store_id"`
	DriverID      *string   `json:"driver_id,omitempty"`
	Status        string    `json:"status"`
	PaymentStatus string    `json:"payment_status"`
	PaymentMethod string    `json:"payment_method,omitempty"`
	TotalAmount   float64   `json:"total_amount"`
	ItemsCount    int       `json:"items_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PaginatedOrdersResponse struct {
	Orders     []OrderListResponse `json:"orders"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"page_size"`
	TotalItems int64               `json:"total_items"`
	TotalPages int                 `json:"total_pages"`
}

type StoreOrdersFilter struct {
	OrderNumber   string
	Status        string
	PaymentStatus string
}

func ToOrderResponse(order *ordermodels.Order) OrderResponse {
	items := make([]OrderItemResponse, len(order.Items))
	for i, item := range order.Items {
		items[i] = OrderItemResponse{
			ID:          item.ID.String(),
			MenuItemID:  item.MenuItemID.String(),
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TotalPrice:  item.TotalPrice,
			ItemName:    item.ItemName,
			ItemDetails: item.ItemDetails,
			ImageURL:    item.ImageURL,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		}
	}

	var paymentRef any
	if len(order.PaymentRef) > 0 {
		var raw map[string]any
		if err := json.Unmarshal(order.PaymentRef, &raw); err == nil {
			paymentRef = raw
		}
	}

	var cardID *string
	if order.CardID != nil {
		cardIDStr := order.CardID.String()
		cardID = &cardIDStr
	}

	var driverID *string
	if order.DriverID != nil {
		driverIDStr := order.DriverID.String()
		driverID = &driverIDStr
	}

	var deliveryNotes *string
	if order.DeliveryNotes != nil {
		deliveryNotes = order.DeliveryNotes
	}

	var cancelledAt *time.Time
	if order.CancelledAt != nil {
		cancelledAt = order.CancelledAt
	}

	var cancelReason *string
	if order.CancelReason != nil {
		cancelReason = order.CancelReason
	}

	return OrderResponse{
		ID:             order.ID.String(),
		OrderNumber:    order.OrderNumber,
		StoreID:        order.StoreID.String(),
		AddressID:      order.AddressID.String(),
		CardID:         cardID,
		DriverID:       driverID,
		Status:         string(order.Status),
		PaymentStatus:  string(order.PaymentStatus),
		PaymentMethod:  string(order.PaymentMethod),
		PaymentRef:     paymentRef,
		ItemsTotal:     order.ItemsTotal,
		DeliveryFee:    order.DeliveryFee,
		TaxAmount:      order.TaxAmount,
		DiscountAmount: order.DiscountAmount,
		TotalAmount:    order.TotalAmount,
		DeliveryNotes:  deliveryNotes,
		CancelledAt:    cancelledAt,
		CancelReason:   cancelReason,
		Items:          items,
		CreatedAt:      order.CreatedAt,
		UpdatedAt:      order.UpdatedAt,
	}
}

func ToOrderListResponse(order *ordermodels.Order) OrderListResponse {
	var driverID *string
	if order.DriverID != nil {
		idStr := order.DriverID.String()
		driverID = &idStr
	}

	return OrderListResponse{
		ID:            order.ID.String(),
		OrderNumber:   order.OrderNumber,
		StoreID:       order.StoreID.String(),
		DriverID:      driverID,
		Status:        string(order.Status),
		PaymentStatus: string(order.PaymentStatus),
		PaymentMethod: string(order.PaymentMethod),
		TotalAmount:   order.TotalAmount,
		ItemsCount:    len(order.Items),
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
	}
}

type PlaceOrderFromCartInput struct {
	CustomerID        uuid.UUID
	StoreID           uuid.UUID
	AddressID         uuid.UUID
	CardID            *uuid.UUID
	CartItems         []CartItemInput
	AppliedPromotions []AppliedPromotionInput
	DiscountAmount   float64
	DeliveryNotes    *string
	PaymentMethod   string
	IdempotencyKey   string
}

type CartItemInput struct {
	MenuItemID  uuid.UUID
	Quantity    int
	UnitPrice   float64
	TotalPrice  float64
	ItemName    string
	ItemDetails string
	ImageURL    string
}

type AppliedPromotionInput struct {
	CampaignID     uuid.UUID
	CampaignType   string
	CampaignName   string
	DiscountAmount float64
}

type AssignDriverRequest struct {
	DriverID string `json:"driver_id" validate:"required,uuid4"`
}

type AutoAssignRequest struct {
	OrderIDs []string `json:"order_ids" validate:"required,min=1"`
}
