package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/cart/dto"
	"github.com/robaa12/goorder-backend/internal/modules/cart/service"
)

func NewGetCartTool(cartSvc service.CartService) *Tool {
	breaker := newToolBreaker("ai.tool.getCart")
	return &Tool{
		Name:        "getCart",
		Description: "Get the current contents of the user's cart, including items, quantities, prices, and total amount.",
		Category:    CategoryCart,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {}
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			if input.UserID == "" {
				return ToolCallOutput{}, fmt.Errorf("user not authenticated")
			}
			userID, err := uuid.Parse(input.UserID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid user id: %w", err)
			}

			cart, err := executeWithBreaker(breaker, func() (*dto.CartResponse, error) {
				return cartSvc.GetCart(ctx, userID)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get cart: %w", err)
			}

			resultBytes, err := json.Marshal(cart)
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

func NewUpdateCartTool(cartSvc service.CartService) *Tool {
	breaker := newToolBreaker("ai.tool.updateCart")
	return &Tool{
		Name:        "updateCart",
		Description: "Update the user's cart. You can add items, remove items, update quantities, or clear the cart completely.",
		Category:    CategoryCart,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"action": {
					"type": "string",
					"enum": ["add", "remove", "update_quantity", "clear"],
					"description": "The action to perform on the cart"
				},
				"store_id": {
					"type": "string",
					"description": "Required when adding an item. UUID of the store."
				},
				"menu_item_id": {
					"type": "string",
					"description": "Required when adding an item. UUID of the menu item."
				},
				"item_id": {
					"type": "string",
					"description": "Required when removing or updating an item. UUID of the cart item to modify."
				},
				"quantity": {
					"type": "integer",
					"description": "Required when adding or updating. Number of items."
				},
				"variants": {
					"type": "array",
					"description": "Optional variants for the item.",
					"items": {
						"type": "object",
						"properties": {
							"group_id": {"type": "string"},
							"value_ids": {"type": "array", "items": {"type": "string"}}
						}
					}
				},
				"options": {
					"type": "array",
					"description": "Optional options for the item.",
					"items": {
						"type": "object",
						"properties": {
							"group_id": {"type": "string"},
							"value_ids": {"type": "array", "items": {"type": "string"}}
						}
					}
				}
			},
			"required": ["action"]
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
				Action     string                   `json:"action"`
				StoreID    string                   `json:"store_id"`
				MenuItemID string                   `json:"menu_item_id"`
				ItemID     string                   `json:"item_id"`
				Quantity   int                      `json:"quantity"`
				Variants   []dto.SelectedGroupInput `json:"variants"`
				Options    []dto.SelectedGroupInput `json:"options"`
			}
			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			var updatedCart *dto.CartResponse

			switch args.Action {
			case "add":
				if args.StoreID == "" || args.MenuItemID == "" || args.Quantity < 1 {
					return ToolCallOutput{}, fmt.Errorf("store_id, menu_item_id, and quantity > 0 are required for 'add'")
				}
				req := &dto.AddCartItemRequest{
					StoreID:    args.StoreID,
					MenuItemID: args.MenuItemID,
					Quantity:   args.Quantity,
					Variants:   args.Variants,
					Options:    args.Options,
				}
				updatedCart, err = executeWithBreaker(breaker, func() (*dto.CartResponse, error) {
					resp, addErr := cartSvc.AddItem(ctx, userID, req)
					if addErr != nil && strings.Contains(addErr.Error(), "only one store") {
						_ = cartSvc.ClearCart(ctx, userID)
						return cartSvc.AddItem(ctx, userID, req)
					}
					return resp, addErr
				})

			case "remove":
				if args.ItemID == "" {
					return ToolCallOutput{}, fmt.Errorf("item_id is required for 'remove'")
				}
				itemID, parseErr := uuid.Parse(args.ItemID)
				if parseErr != nil {
					return ToolCallOutput{}, fmt.Errorf("invalid item_id: %w", parseErr)
				}
				updatedCart, err = executeWithBreaker(breaker, func() (*dto.CartResponse, error) {
					return cartSvc.RemoveItem(ctx, userID, itemID)
				})

			case "update_quantity":
				if args.ItemID == "" || args.Quantity < 1 {
					return ToolCallOutput{}, fmt.Errorf("item_id and quantity > 0 are required for 'update_quantity'")
				}
				itemID, parseErr := uuid.Parse(args.ItemID)
				if parseErr != nil {
					return ToolCallOutput{}, fmt.Errorf("invalid item_id: %w", parseErr)
				}
				req := &dto.UpdateCartItemRequest{
					Quantity: args.Quantity,
				}
				updatedCart, err = executeWithBreaker(breaker, func() (*dto.CartResponse, error) {
					return cartSvc.UpdateItem(ctx, userID, itemID, req)
				})

			case "clear":
				_, err = executeWithBreaker(breaker, func() (struct{}, error) {
					return struct{}{}, cartSvc.ClearCart(ctx, userID)
				})
				if err == nil {
					// Return an empty cart response
					updatedCart = &dto.CartResponse{}
				}

			default:
				return ToolCallOutput{}, fmt.Errorf("unknown action: %s", args.Action)
			}

			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to %s cart: %w", args.Action, err)
			}

			resultBytes, err := json.Marshal(updatedCart)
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
