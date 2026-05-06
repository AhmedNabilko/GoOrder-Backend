package tools

import (
	"context"
	"encoding/json"
	"fmt"

	citydto "github.com/robaa12/goorder-backend/internal/modules/cities/dto"
	"github.com/robaa12/goorder-backend/internal/modules/cities/service"
)

func NewGetAvailableCitiesTool(citySvc service.CityService) *Tool {
	breaker := newToolBreaker("ai.tool.getAvailableCities")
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

			result, err := executeWithBreaker(breaker, func() (struct {
				cities []citydto.CityResponse
				total  int64
			}, error) {
				cities, total, svcErr := citySvc.List(ctx, params, lang)
				return struct {
					cities []citydto.CityResponse
					total  int64
				}{cities: cities, total: total}, svcErr
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get cities: %w", err)
			}

			resultPayload := map[string]interface{}{
				"cities": result.cities,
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
