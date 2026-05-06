package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/menu/dto"
	"github.com/robaa12/goorder-backend/internal/modules/menu/service"
)

func NewSearchItemsTool(menuSvc service.PublicMenuService) *Tool {
	breaker := newToolBreaker("ai.tool.searchItems")
	return &Tool{
		Name:        "searchItems",
		Description: "Search for menu items within a specific store. Use this to find products, prices, and categories in a store.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"store_id": {
					"type": "string",
					"description": "UUID of the store to search within"
				},
				"query": {
					"type": "string",
					"description": "Search keyword for item name or description"
				},
				"category_id": {
					"type": "string",
					"description": "UUID of the category to filter by"
				},
				"max_price": {
					"type": "number",
					"description": "Maximum price of the item"
				},
				"limit": {
					"type": "integer",
					"description": "Maximum number of items to return (default 10)"
				}
			},
			"required": ["store_id"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				StoreID    string  `json:"store_id"`
				Query      string  `json:"query"`
				CategoryID string  `json:"category_id"`
				MaxPrice   float64 `json:"max_price"`
				Limit      int     `json:"limit"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			storeID, err := uuid.Parse(args.StoreID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid store_id: %w", err)
			}

			filter := dto.ListMenuItemsFilter{
				Search: args.Query,
			}

			if args.CategoryID != "" {
				filter.CategoryID = &args.CategoryID
			}
			if args.MaxPrice > 0 {
				filter.MaxPrice = &args.MaxPrice
			}
			if args.Limit > 0 {
				filter.Limit = args.Limit
			} else {
				filter.Limit = 10
			}

			// Extract language from context if available, otherwise default to "en"
			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}


			result, err := executeWithBreaker(breaker, func() (struct {
				items []dto.MenuItemListResponse
				total int64
			}, error) {
				items, total, svcErr := menuSvc.List(ctx, storeID, filter, false, lang)
				return struct {
					items []dto.MenuItemListResponse
					total int64
				}{items: items, total: total}, svcErr
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to list items: %w", err)
			}

			resultPayload := map[string]interface{}{
				"items": result.items,
				"total": result.total,
			}

			resultBytes, err := json.Marshal(resultPayload)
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
