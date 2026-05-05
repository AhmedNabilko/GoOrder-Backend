package dto

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	cartdto "github.com/robaa12/goorder-backend/internal/modules/cart/dto"
	ordermodels "github.com/robaa12/goorder-backend/internal/modules/order/models"
	storemodels "github.com/robaa12/goorder-backend/internal/modules/store/models"
	usermodels "github.com/robaa12/goorder-backend/internal/modules/user/models"
	"gorm.io/datatypes"
)

type PlaceOrderRequest struct {
	AddressID     string  `json:"address_id" validate:"required,uuid4"`
	CardID        string  `json:"card_id,omitempty" validate:"omitempty,uuid4"`
	DeliveryNotes string  `json:"delivery_notes,omitempty"`
	PaymentMethod string  `json:"payment_method" validate:"required,oneof=cash card"`
	CouponCode    *string `json:"coupon_code" validate:"omitempty"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=confirmed preparing ready out_for_delivery delivered cancelled"`
}

type CancelOrderRequest struct {
	Reason string `json:"reason" validate:"required,min=5,max=500"`
}

type OrderItemResponse struct {
	ID          string                             `json:"id"`
	MenuItemID  string                             `json:"menu_item_id,omitempty"`
	Quantity    int                                `json:"quantity"`
	UnitPrice   float64                            `json:"unit_price"`
	TotalPrice  float64                            `json:"total_price"`
	ItemName    string                             `json:"item_name"`
	ItemDetails string                             `json:"item_details,omitempty"`
	ImageURL    string                             `json:"image_url,omitempty"`
	Selections  *cartdto.SelectionSnapshotResponse `json:"selections,omitempty"`
	CreatedAt   time.Time                          `json:"created_at"`
	UpdatedAt   time.Time                          `json:"updated_at"`
}

type OrderResponse struct {
	ID             string              `json:"id"`
	OrderNumber    string              `json:"order_number"`
	StoreID        string              `json:"store_id"`
	StoreName      string              `json:"store_name,omitempty"`
	StoreLogo      *string             `json:"store_logo,omitempty"`
	CustomerName   string              `json:"customer_name,omitempty"`
	CustomerPhone  string              `json:"customer_phone,omitempty"`
	DriverName     *string             `json:"driver_name,omitempty"`
	DriverPhone    *string             `json:"driver_phone,omitempty"`
	Address        string              `json:"address,omitempty"`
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
	StoreName     string    `json:"store_name,omitempty"`
	StoreLogo     *string   `json:"store_logo,omitempty"`
	CustomerName  string    `json:"customer_name,omitempty"`
	CustomerPhone string    `json:"customer_phone,omitempty"`
	DriverName    *string   `json:"driver_name,omitempty"`
	DriverPhone   *string   `json:"driver_phone,omitempty"`
	Address       string    `json:"address,omitempty"`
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

func ToOrderResponse(order *ordermodels.Order, lang string) OrderResponse {
	items := make([]OrderItemResponse, len(order.Items))
	for i, item := range order.Items {
		resp := OrderItemResponse{
			ID:          item.ID.String(),
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TotalPrice:  item.TotalPrice,
			ItemName:    item.ItemName,
			ItemDetails: item.ItemDetails,
			ImageURL:    item.ImageURL,
			Selections:  decodeSelectionSnapshot(item.SelectionSnapshot),
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		}
		if item.MenuItemID != nil {
			resp.MenuItemID = item.MenuItemID.String()
		}
		items[i] = resp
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

	storeName := ""
	storeLogo := (*string)(nil)
	if order.Store != nil {
		storeName = resolveStoreName(order.Store.Translations, lang)
		storeLogo = order.Store.LogoURL
	}

	customerName := ""
	customerPhone := ""
	if order.Customer != nil {
		customerName = strings.TrimSpace(order.Customer.FirstName + " " + order.Customer.LastName)
		customerPhone = order.Customer.Phone
	}

	var driverName *string
	var driverPhone *string
	if order.Driver != nil {
		name := strings.TrimSpace(order.Driver.FirstName + " " + order.Driver.LastName)
		driverName = &name
		driverPhone = &order.Driver.Phone
	}

	address := formatAddress(order.Address)

	return OrderResponse{
		ID:             order.ID.String(),
		OrderNumber:    order.OrderNumber,
		StoreID:        order.StoreID.String(),
		StoreName:      storeName,
		StoreLogo:      storeLogo,
		CustomerName:   customerName,
		CustomerPhone:  customerPhone,
		DriverName:     driverName,
		DriverPhone:    driverPhone,
		Address:        address,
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

func ToOrderListResponse(order *ordermodels.Order, lang string) OrderListResponse {
	var driverID *string
	if order.DriverID != nil {
		idStr := order.DriverID.String()
		driverID = &idStr
	}

	storeName := ""
	storeLogo := (*string)(nil)
	if order.Store != nil {
		storeName = resolveStoreName(order.Store.Translations, lang)
		storeLogo = order.Store.LogoURL
	}

	customerName := ""
	customerPhone := ""
	if order.Customer != nil {
		customerName = strings.TrimSpace(order.Customer.FirstName + " " + order.Customer.LastName)
		customerPhone = order.Customer.Phone
	}

	var driverName *string
	var driverPhone *string
	if order.Driver != nil {
		name := strings.TrimSpace(order.Driver.FirstName + " " + order.Driver.LastName)
		driverName = &name
		driverPhone = &order.Driver.Phone
	}

	return OrderListResponse{
		ID:            order.ID.String(),
		OrderNumber:   order.OrderNumber,
		StoreID:       order.StoreID.String(),
		StoreName:     storeName,
		StoreLogo:     storeLogo,
		CustomerName:  customerName,
		CustomerPhone: customerPhone,
		DriverName:    driverName,
		DriverPhone:   driverPhone,
		Address:       formatAddress(order.Address),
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

func resolveStoreName(translations []storemodels.StoreTranslation, lang string) string {
	var fallback string
	for _, t := range translations {
		if t.Field != "name" {
			continue
		}
		if t.Lang == lang {
			return t.Value
		}
		if t.Lang == "en" {
			fallback = t.Value
		}
	}
	return fallback
}

func formatAddress(address *usermodels.Address) string {
	if address == nil {
		return ""
	}

	parts := []string{address.AddressLine1}
	if address.AddressLine2 != nil && *address.AddressLine2 != "" {
		parts = append(parts, *address.AddressLine2)
	}
	if address.City != "" {
		parts = append(parts, address.City)
	}
	if address.State != nil && *address.State != "" {
		parts = append(parts, *address.State)
	}
	if address.Country != "" {
		parts = append(parts, address.Country)
	}

	return strings.Join(parts, ", ")
}

func decodeSelectionSnapshot(raw datatypes.JSON) *cartdto.SelectionSnapshotResponse {
	if len(raw) == 0 {
		return nil
	}

	var snapshot cartdto.SelectionSnapshotResponse
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil
	}
	return &snapshot
}

type PlaceOrderFromCartInput struct {
	CustomerID        uuid.UUID
	StoreID           uuid.UUID
	AddressID         uuid.UUID
	CardID            *uuid.UUID
	CartItems         []CartItemInput
	AppliedPromotions []AppliedPromotionInput
	DiscountAmount    float64
	DeliveryNotes     *string
	PaymentMethod     string
	IdempotencyKey    string
	CouponCode        *string
}

type CartItemInput struct {
	MenuItemID        *uuid.UUID
	BundleOfferID     *uuid.UUID
	SelectionSnapshot datatypes.JSON
	Quantity          int
	UnitPrice         float64
	TotalPrice        float64
	ItemName          string
	ItemDetails       string
	ImageURL          string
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
