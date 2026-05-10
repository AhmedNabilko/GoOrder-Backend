package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/robaa12/goorder-backend/internal/common/contextutil"
	"github.com/robaa12/goorder-backend/internal/common/errors"
	"github.com/robaa12/goorder-backend/internal/common/responses"
	"github.com/robaa12/goorder-backend/internal/common/validators"
	"github.com/robaa12/goorder-backend/internal/middleware"
	orderdto "github.com/robaa12/goorder-backend/internal/modules/order/dto"
	ordermodels "github.com/robaa12/goorder-backend/internal/modules/order/models"
	orderservice "github.com/robaa12/goorder-backend/internal/modules/order/service"
)

type OrderHandler struct {
	svc orderservice.OrderService
}

func NewOrderHandler(svc orderservice.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// PlaceOrder godoc
// @Summary Place order from cart
// @Description Creates an order from the user's current cart. Clears the cart after successful order placement. Supports idempotency to prevent duplicate orders.
// @ID place-order
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param X-Idempotency-Key header string false "Idempotency key to prevent duplicate orders"
// @Param request body orderdto.PlaceOrderRequest true "Order placement details"
// @Success 201 {object} responses.Response{data=orderdto.OrderResponse} "Order placed successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request - validation failed or cart empty"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 409 {object} responses.ErrorResponse "Conflict - duplicate order (same idempotency key)"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/orders [post]
func (h *OrderHandler) PlaceOrder(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	var req orderdto.PlaceOrderRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*errors.AppError))
	}

	idempotencyKey := c.Get("X-Idempotency-Key")
	if idempotencyKey == "" && c.Get("Idempotency-Key") != "" {
		idempotencyKey = c.Get("Idempotency-Key")
	}

	deliveryNotes := req.DeliveryNotes

	couponeCode := req.CouponCode

	addressID, _ := uuid.Parse(req.AddressID)
	var cardID *uuid.UUID
	if req.CardID != "" {
		cardUUID, _ := uuid.Parse(req.CardID)
		cardID = &cardUUID
	}

	result, err := h.svc.PlaceOrderFromCart(c.Context(), &orderdto.PlaceOrderFromCartInput{
		CustomerID:     userID,
		AddressID:      addressID,
		CardID:         cardID,
		DeliveryNotes:  &deliveryNotes,
		PaymentMethod:  req.PaymentMethod,
		IdempotencyKey: idempotencyKey,
		CouponCode:     couponeCode,
	}, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to place order", err))
	}

	return responses.Created(c, "Order placed successfully", orderdto.ToOrderResponse(result, lang))
}

// GetOrder godoc
// @Summary Get order by ID
// @Description Returns detailed information about a specific order, including all items.
// @ID get-order
// @Tags orders
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param order_id path string true "Order UUID"
// @Success 200 {object} responses.Response{data=orderdto.OrderResponse} "Order retrieved successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/orders/{order_id} [get]
func (h *OrderHandler) GetOrder(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	orderID, err := uuid.Parse(c.Params("order_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid order ID", err))
	}

	order, err := h.svc.GetOrderByID(c.Context(), orderID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to get order", err))
	}

	return responses.OK(c, "Order retrieved", orderdto.ToOrderResponse(order, lang))
}

// GetCustomerOrders godoc
// @Summary List customer orders
// @Description Returns a paginated list of orders placed by the current user with optional sorting. Each order includes the store name, store logo, customer name, customer phone, address, and item count when available.
// @ID list-customer-orders
// @Tags orders
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Items per page (max 100)" default(20)
// @Param sort_by query string false "Sort field: created_at, order_number, total, status" default(created_at)
// @Param sort_dir query string false "Sort direction: asc, desc" default(desc)
// @Success 200 {object} responses.Response{data=orderdto.PaginatedOrdersResponse} "Orders retrieved successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/orders [get]
func (h *OrderHandler) GetCustomerOrders(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	userID, err := contextutil.GetUserID(c)
	if err != nil {
		return responses.Error(c, err.(*errors.AppError))
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	sortBy := c.Query("sort_by")
	sortDir := c.Query("sort_dir")

	result, err := h.svc.GetCustomerOrders(c.Context(), userID, page, pageSize, sortBy, sortDir, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to get orders", err))
	}

	return responses.OK(c, "Orders retrieved", result)
}

// GetStoreOrders godoc
// @Summary List store orders
// @Description Returns a paginated list of orders for a specific store (store owner or admin only) with optional sorting. Each order includes the store name, store logo, customer name, customer phone, address, and item count when available.
// @ID list-store-orders
// @Tags orders
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param store_id path string true "Store UUID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Items per page (max 100)" default(20)
// @Param order_number query string false "Filter by exact order number"
// @Param status query string false "Filter by order status: pending, confirmed, preparing, ready, out_for_delivery, delivered, cancelled"
// @Param payment_status query string false "Filter by payment status: pending, paid, failed, refunded"
// @Param sort_by query string false "Sort field: created_at, order_number, total, status" default(created_at)
// @Param sort_dir query string false "Sort direction: asc, desc" default(desc)
// @Success 200 {object} responses.Response{data=orderdto.PaginatedOrdersResponse} "Orders retrieved successfully"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not authorized to view this store's orders"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/stores/{store_id}/orders [get]
func (h *OrderHandler) GetStoreOrders(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	storeID, err := uuid.Parse(c.Params("store_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid store ID", err))
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	sortBy := c.Query("sort_by")
	sortDir := c.Query("sort_dir")
	orderNumber := strings.TrimSpace(c.Query("order_number"))
	status := strings.TrimSpace(c.Query("status"))
	paymentStatus := strings.TrimSpace(c.Query("payment_status"))

	if status != "" {
		switch status {
		case string(ordermodels.StatusPending), string(ordermodels.StatusConfirmed), string(ordermodels.StatusPreparing), string(ordermodels.StatusReady), string(ordermodels.StatusOutForDelivery), string(ordermodels.StatusDelivered), string(ordermodels.StatusCancelled):
		default:
			return responses.Error(c, errors.BadRequest("Invalid order status", nil))
		}
	}

	if paymentStatus != "" {
		switch paymentStatus {
		case string(ordermodels.PaymentPending), string(ordermodels.PaymentPaid), string(ordermodels.PaymentFailed), string(ordermodels.PaymentRefunded):
		default:
			return responses.Error(c, errors.BadRequest("Invalid payment status", nil))
		}
	}

	result, err := h.svc.GetStoreOrders(c.Context(), storeID, page, pageSize, &orderdto.StoreOrdersFilter{
		OrderNumber:   orderNumber,
		Status:        status,
		PaymentStatus: paymentStatus,
	}, sortBy, sortDir, lang)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to get orders", err))
	}

	return responses.OK(c, "Orders retrieved", result)
}

// UpdateOrderStatus godoc
// @Summary Update order status
// @Description Updates the status of an order. Valid transitions: pending→confirmed/cancelled, confirmed→preparing/cancelled, preparing→ready/cancelled, ready→out_for_delivery, out_for_delivery→delivered.
// @ID update-order-status
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param order_id path string true "Order UUID"
// @Param request body orderdto.UpdateOrderStatusRequest true "New status"
// @Success 200 {object} responses.Response{data=orderdto.OrderResponse} "Order status updated successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid status or invalid transition"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not authorized"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/orders/{order_id}/status [patch]
func (h *OrderHandler) UpdateOrderStatus(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	orderID, err := uuid.Parse(c.Params("order_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid order ID", err))
	}

	var req orderdto.UpdateOrderStatusRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	order, err := h.svc.UpdateOrderStatus(c.Context(), orderID, req.Status)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to update order status", err))
	}

	return responses.OK(c, "Order status updated", orderdto.ToOrderResponse(order, lang))
}

// CancelOrder godoc
// @Summary Cancel order
// @Description Cancels an order. Only orders with status 'pending' or 'confirmed' can be cancelled.
// @ID cancel-order
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param order_id path string true "Order UUID"
// @Param request body orderdto.CancelOrderRequest true "Cancellation reason"
// @Success 200 {object} responses.Response{data=orderdto.OrderResponse} "Order cancelled successfully"
// @Failure 400 {object} responses.ErrorResponse "Order cannot be cancelled in current status"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not authorized"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/orders/{order_id}/cancel [post]
func (h *OrderHandler) CancelOrder(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	orderID, err := uuid.Parse(c.Params("order_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid order ID", err))
	}

	var req orderdto.CancelOrderRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	order, err := h.svc.CancelOrder(c.Context(), orderID, req.Reason)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to cancel order", err))
	}

	return responses.OK(c, "Order cancelled", orderdto.ToOrderResponse(order, lang))
}

// AssignDriver godoc
// @Summary Assign driver to order
// @Description Manually assigns a driver to a specific order.
// @ID assign-driver
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param order_id path string true "Order UUID"
// @Param request body orderdto.AssignDriverRequest true "Driver ID"
// @Success 200 {object} responses.Response{data=orderdto.OrderResponse} "Driver assigned successfully"
// @Failure 400 {object} responses.ErrorResponse "Invalid request - validation failed or driver not found"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not authorized"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/orders/{order_id}/driver [patch]
func (h *OrderHandler) AssignDriver(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	orderID, err := uuid.Parse(c.Params("order_id"))
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid order ID", err))
	}

	var req orderdto.AssignDriverRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	driverID, err := uuid.Parse(req.DriverID)
	if err != nil {
		return responses.Error(c, errors.BadRequest("Invalid driver ID", err))
	}

	order, err := h.svc.AssignDriver(c.Context(), orderID, driverID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to assign driver", err))
	}

	return responses.OK(c, "Driver assigned", orderdto.ToOrderResponse(order, lang))
}

// AutoAssignDrivers godoc
// @Summary Auto-assign drivers to orders
// @Description Automatically assigns available drivers to multiple orders based on city matching and lowest order count.
// @ID auto-assign-drivers
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param Accept-Language header string false "Response language (en or ar)" default(en)
// @Param request body orderdto.AutoAssignRequest true "Order IDs to assign"
// @Success 200 {object} responses.Response{data=[]orderdto.OrderResponse} "Orders assigned to drivers"
// @Failure 400 {object} responses.ErrorResponse "Invalid request or no orders could be assigned"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized - missing or invalid authentication token"
// @Failure 403 {object} responses.ErrorResponse "Forbidden - not authorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/orders/auto-assign [post]
func (h *OrderHandler) AutoAssignDrivers(c *fiber.Ctx) error {
	lang := contextutil.GetLang(c)
	var req orderdto.AutoAssignRequest
	if err := validators.ValidateRequest(c, &req); err != nil {
		return err
	}

	orderIDs := make([]uuid.UUID, len(req.OrderIDs))
	for i, idStr := range req.OrderIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			return responses.Error(c, errors.BadRequest("Invalid order ID: "+idStr, err))
		}
		orderIDs[i] = id
	}

	orders, err := h.svc.AutoAssignDrivers(c.Context(), orderIDs)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to auto-assign drivers", err))
	}

	orderResponses := make([]orderdto.OrderResponse, len(orders))
	for i, order := range orders {
		orderResponses[i] = orderdto.ToOrderResponse(order, lang)
	}

	return responses.OK(c, "Drivers assigned", orderResponses)
}

// HandlePaymobWebhook godoc
// @Summary Handle Paymob payment webhook
// @Description Receives payment confirmation webhooks from Paymob and updates order payment status.
// @ID paymob-webhook
// @Tags webhooks
// @Accept json
// @Produce json
// @Param request body []byte true "Paymob webhook payload"
// @Success 200 {object} responses.Response "Webhook processed"
// @Failure 400 {object} responses.ErrorResponse "Invalid payload"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /api/v1/webhooks/paymob [post]
func (h *OrderHandler) HandlePaymobWebhook(c *fiber.Ctx) error {
	payload := c.Body()
	if len(payload) == 0 {
		return responses.Error(c, errors.BadRequest("Empty payload", nil))
	}

	if err := h.svc.HandlePaymentWebhook(c.Context(), payload); err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return responses.Error(c, appErr)
		}
		return responses.Error(c, errors.InternalServerError("Failed to process webhook", err))
	}

	return responses.OK(c, "Webhook processed", nil)
}

func RegisterOrderRoutes(router fiber.Router, authMW fiber.Handler, prefLang fiber.Handler, handler *OrderHandler) {
	orders := router.Group("/orders", authMW, prefLang)
	orders.Post("", handler.PlaceOrder)
	orders.Get("", handler.GetCustomerOrders)
	orders.Get("/:order_id", handler.GetOrder)
	orders.Patch("/:order_id/status", middleware.RequireAdminOrStoreOwner(), handler.UpdateOrderStatus)
	orders.Post("/:order_id/cancel", handler.CancelOrder)
	orders.Patch("/:order_id/driver", middleware.RequireAdminOrStoreOwner(), handler.AssignDriver)
	orders.Post("/auto-assign", middleware.RequireAdminOrStoreOwner(), handler.AutoAssignDrivers)

	storeOrders := router.Group("/stores/:store_id/orders", authMW, prefLang, middleware.RequireAdminOrStoreOwner())
	storeOrders.Get("", handler.GetStoreOrders)
}

func RegisterWebhookRoutes(router fiber.Router, handler *OrderHandler) {
	router.Post("/webhooks/paymob", handler.HandlePaymobWebhook)
}
