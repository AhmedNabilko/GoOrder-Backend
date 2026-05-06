package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/store/dto"
	"github.com/robaa12/goorder-backend/internal/modules/store/services"
)

func NewGetStoreDetailsTool(storeSvc services.PublicStoreService) *Tool {
	breaker := newToolBreaker("ai.tool.getStoreDetails")
	return &Tool{
		Name:        "getStoreDetails",
		Description: "Get detailed information about a specific store, including its categories, contact info, and delivery info.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"store_id": {
					"type": "string",
					"description": "UUID of the store"
				}
			},
			"required": ["store_id"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				StoreID string `json:"store_id"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			storeID, err := uuid.Parse(args.StoreID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid store_id: %w", err)
			}

			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			// We don't have user coordinates or userID natively in AI context yet.
			// Passing nil and Nil UUID.
			store, err := executeWithBreaker(breaker, func() (*dto.StoreResponse, error) {
				return storeSvc.GetStoreByID(ctx, storeID, lang, nil, nil, uuid.Nil)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get store details: %w", err)
			}

			resultBytes, err := json.Marshal(store)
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
