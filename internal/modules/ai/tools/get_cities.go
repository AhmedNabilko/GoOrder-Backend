package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/robaa12/goorder-backend/internal/modules/cities/service"
)

func NewGetAvailableCitiesTool(citySvc service.CityService) *Tool {
	return &Tool{
		Name:        "getAvailableCities",
		Description: "Get a list of all cities where the service operates.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {}
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			params := service.ListParams{
				Page:  1,
				Limit: 100, // Reasonable limit for cities
			}

			cities, total, err := citySvc.List(ctx, params, lang)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get cities: %w", err)
			}

			result := map[string]interface{}{
				"cities": cities,
				"total":  total,
			}

			resultBytes, err := json.Marshal(result)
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
