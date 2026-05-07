package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/services"
)

func NewSearchStoresTool(storeSvc services.PublicStoreService) *Tool {
	breaker := newToolBreaker("ai.tool.searchStores")
	return &Tool{
		Name:        "searchStores",
		Description: "Search for stores or restaurants based on name, location, and status. Use this to find stores matching user's criteria or near their location.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"query": {
					"type": "string",
					"description": "Search keyword for store name or description"
				},
				"category_id": {
					"type": "string",
					"description": "UUID of the category to filter by"
				},
				"city_id": {
					"type": "string",
					"description": "UUID of the city to filter by"
				},
				"city_name": {
					"type": "string",
					"description": "Name of the city to filter by"
				},
				"is_open": {
					"type": "boolean",
					"description": "Filter by currently open stores"
				},
				"limit": {
					"type": "integer",
					"description": "Maximum number of stores to return (default 10)"
				}
			},
			"required": []
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				Query      string  `json:"query"`
				CategoryID string  `json:"category_id"`
				CityID     string  `json:"city_id"`
				CityName   string  `json:"city_name"`
				IsOpen     *bool   `json:"is_open"`
				Limit      int     `json:"limit"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			req := &dto.StoreSearchRequest{
				Page:     1,
				PageSize: 10,
				IsOpen:   args.IsOpen,
			}

			if args.Query != "" {
				req.Query = &args.Query
			}
			if args.CategoryID != "" {
				if parsed, err := uuid.Parse(args.CategoryID); err == nil {
					req.CategoryID = &parsed
				}
			}
			if args.CityID != "" {
				if parsed, err := uuid.Parse(args.CityID); err == nil {
					req.CityID = &parsed
				}
			} else if input.CityID != "" {
				// Fallback to app's default city if LLM didn't specify one
				if parsed, err := uuid.Parse(input.CityID); err == nil {
					req.CityID = &parsed
				}
			}

			if args.CityName != "" {
				req.CityName = &args.CityName
			}
			if args.Limit > 0 {
				req.PageSize = args.Limit
			}

			lang := input.Lang
			if lang == "" {
				lang = "en"
			}
			req.Lang = lang

			stores, err := executeWithBreaker(breaker, func() (*dto.StoreListResponse, error) {
				return storeSvc.ListStores(ctx, req)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to list stores: %w", err)
			}

			resultBytes, err := json.Marshal(stores)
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
