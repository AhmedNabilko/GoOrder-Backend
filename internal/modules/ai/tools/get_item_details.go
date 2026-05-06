package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
	"github.com/robaa12/goorder-backend/internal/modules/menu/service"
)

func NewGetItemDetailsTool(menuSvc service.PublicMenuService) *Tool {
	breaker := newToolBreaker("ai.tool.getItemDetails")
	return &Tool{
		Name:        "getItemDetails",
		Description: "Get detailed information about a specific menu item including its variants, options, and full description.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"item_id": {
					"type": "string",
					"description": "UUID of the menu item"
				},
				"store_id": {
					"type": "string",
					"description": "UUID of the store the item belongs to"
				}
			},
			"required": ["item_id", "store_id"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				ItemID  string `json:"item_id"`
				StoreID string `json:"store_id"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			itemID, err := uuid.Parse(args.ItemID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid item_id: %w", err)
			}
			storeID, err := uuid.Parse(args.StoreID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid store_id: %w", err)
			}

			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			item, err := executeWithBreaker(breaker, func() (*dto.MenuItemResponse, error) {
				return menuSvc.GetByID(ctx, itemID, storeID, lang)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get item details: %w", err)
			}

			resultBytes, err := json.Marshal(item)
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
