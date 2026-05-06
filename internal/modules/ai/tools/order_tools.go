package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/order/models"
	"github.com/robaa12/goorder-backend/internal/modules/order/dto"
	"github.com/robaa12/goorder-backend/internal/modules/order/service"
)

func NewMakeOrderTool(orderSvc service.OrderService) *Tool {
	breaker := newToolBreaker("ai.tool.makeOrder")
	return &Tool{
		Name:        "makeOrder",
		Description: "Place an order using the current items in the user's cart. You must provide an address_id and payment_method.",
		Category:    CategoryOrdering,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"address_id": {
					"type": "string",
					"description": "UUID of the saved delivery address"
				},
				"payment_method": {
					"type": "string",
					"enum": ["cash", "card"],
					"description": "Payment method to use"
				},
				"delivery_notes": {
					"type": "string",
					"description": "Optional notes for the delivery driver"
				}
			},
			"required": ["address_id", "payment_method"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			if input.UserID == "" {
				return ToolCallOutput{}, fmt.Errorf("user not authenticated")
			}
			userID, err := uuid.Parse(input.UserID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid user id: %w", err)
			}

			var args struct {
				AddressID     string `json:"address_id"`
				PaymentMethod string `json:"payment_method"`
				DeliveryNotes string `json:"delivery_notes"`
			}
			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			addressID, err := uuid.Parse(args.AddressID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid address_id: %w", err)
			}

			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			var deliveryNotes *string
			if args.DeliveryNotes != "" {
				deliveryNotes = &args.DeliveryNotes
			}

			req := &dto.PlaceOrderFromCartInput{
				CustomerID:     userID,
				AddressID:      addressID,
				PaymentMethod:  args.PaymentMethod,
				DeliveryNotes:  deliveryNotes,
				IdempotencyKey: uuid.New().String(), // Generate a unique key for this tool call
			}

			order, err := executeWithBreaker(breaker, func() (*models.Order, error) {
				return orderSvc.PlaceOrderFromCart(ctx, req, lang)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to place order: %w", err)
			}

			orderResp := dto.ToOrderResponse(order, lang)

			resultBytes, err := json.Marshal(orderResp)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to marshal result: %w", err)
			}

			return ToolCallOutput{
				Data:    json.RawMessage(resultBytes),
				Success: true,
			}, nil
		},
	}
}

func NewCancelOrderTool(orderSvc service.OrderService) *Tool {
	breaker := newToolBreaker("ai.tool.cancelOrder")
	return &Tool{
		Name:        "cancelOrder",
		Description: "Cancel an existing order. Orders can only be cancelled if they are in 'pending' or 'confirmed' status.",
		Category:    CategoryOrdering,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"order_id": {
					"type": "string",
					"description": "UUID of the order to cancel"
				},
				"reason": {
					"type": "string",
					"description": "Reason for cancellation"
				}
			},
			"required": ["order_id", "reason"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			if input.UserID == "" {
				return ToolCallOutput{}, fmt.Errorf("user not authenticated")
			}
			_, err := uuid.Parse(input.UserID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid user id: %w", err)
			}

			var args struct {
				OrderID string `json:"order_id"`
				Reason  string `json:"reason"`
			}
			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			orderID, err := uuid.Parse(args.OrderID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid order_id: %w", err)
			}

			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			order, err := executeWithBreaker(breaker, func() (*models.Order, error) {
				return orderSvc.CancelOrder(ctx, orderID, args.Reason)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to cancel order: %w", err)
			}

			orderResp := dto.ToOrderResponse(order, lang)

			resultBytes, err := json.Marshal(orderResp)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to marshal result: %w", err)
			}

			return ToolCallOutput{
				Data:    json.RawMessage(resultBytes),
				Success: true,
			}, nil
		},
	}
}

func NewGetOrderStatusTool(orderSvc service.OrderService) *Tool {
	breaker := newToolBreaker("ai.tool.getOrderStatus")
	return &Tool{
		Name:        "getOrderStatus",
		Description: "Check the status of an order. If order_id is not provided, it will list the user's recent orders so they can choose.",
		Category:    CategoryOrdering,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"order_id": {
					"type": "string",
					"description": "UUID of the order to check. Optional if the user hasn't specified one yet."
				}
			}
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			if input.UserID == "" {
				return ToolCallOutput{}, fmt.Errorf("user not authenticated")
			}
			userID, err := uuid.Parse(input.UserID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid user id: %w", err)
			}

			var args struct {
				OrderID string `json:"order_id"`
			}
			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			if args.OrderID == "" {
				// Fetch recent orders for disambiguation
				ordersResp, err := executeWithBreaker(breaker, func() (*dto.PaginatedOrdersResponse, error) {
					return orderSvc.GetCustomerOrders(ctx, userID, 1, 5, lang)
				})
				if err != nil {
					return ToolCallOutput{}, fmt.Errorf("failed to list recent orders: %w", err)
				}

				resultBytes, err := json.Marshal(ordersResp)
				if err != nil {
					return ToolCallOutput{}, fmt.Errorf("failed to marshal result: %w", err)
				}

				return ToolCallOutput{
					Data:    json.RawMessage(resultBytes),
					Success: true,
				}, nil
			}

			orderID, err := uuid.Parse(args.OrderID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid order_id: %w", err)
			}

			order, err := executeWithBreaker(breaker, func() (*models.Order, error) {
				return orderSvc.GetOrderByID(ctx, orderID)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get order: %w", err)
			}

			// Ensure the order belongs to the user
			if order.CustomerID != userID {
				return ToolCallOutput{}, fmt.Errorf("order not found or access denied")
			}

			orderResp := dto.ToOrderResponse(order, lang)

			resultBytes, err := json.Marshal(orderResp)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to marshal result: %w", err)
			}

			return ToolCallOutput{
				Data:    json.RawMessage(resultBytes),
				Success: true,
			}, nil
		},
	}
}
