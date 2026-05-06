package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/service"
)

func NewGetStoreOffersTool(offerSvc service.OfferService) *Tool {
	breaker := newToolBreaker("ai.tool.getStoreOffers")
	return &Tool{
		Name:        "getStoreOffers",
		Description: "Get active offers, promotions, and discounts for a specific store. Use this when a user asks for deals, coupons, or offers at a store.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"store_id": {
					"type": "string",
					"description": "UUID of the store to find offers for"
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

			// Extract language from context if available, otherwise default to "en"
			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			req := dto.PublicOfferListRequest{
				StoreID:  &storeID,
				Page:     1,
				PageSize: 20,
			}

			result, err := executeWithBreaker(breaker, func() (struct {
				offers []dto.PublicOfferResponse
				total  int64
			}, error) {
				offers, total, svcErr := offerSvc.ListActivePublicOffers(ctx, req, lang)
				return struct {
					offers []dto.PublicOfferResponse
					total  int64
				}{offers: offers, total: total}, svcErr
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to list offers: %w", err)
			}

			resultPayload := map[string]interface{}{
				"offers": result.offers,
				"total":  result.total,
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
