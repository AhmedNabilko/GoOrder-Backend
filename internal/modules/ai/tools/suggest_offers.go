package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/robaa12/goorder-backend/internal/modules/offers/dto"
	"github.com/robaa12/goorder-backend/internal/modules/offers/service"
)

func NewSuggestOffersTool(offerSvc service.OfferService) *Tool {
	breaker := newToolBreaker("ai.tool.suggestOffers")
	return &Tool{
		Name:        "suggestOffers",
		Description: "Suggest personalized offers and promotions to the user. Use this when a user asks for general deals, 'what's on sale', or 'show me offers'.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {}
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			// Extract language from context if available, otherwise default to "en"
			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			// For suggestions, we get a general list of active offers without store filter
			req := dto.PublicOfferListRequest{
				Page:     1,
				PageSize: 10,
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
