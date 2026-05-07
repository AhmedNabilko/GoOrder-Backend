package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	zonesdto "github.com/robaa12/goorder-backend/internal/modules/zones/dto"
	zonesvc "github.com/robaa12/goorder-backend/internal/modules/zones/service"
)

type zoneSearchResult struct {
	Zones []zonesdto.ZoneListItem `json:"zones"`
	Total int64                   `json:"total"`
}

func NewSearchZonesTool(zoneSvc zonesvc.ZoneService) *Tool {
	breaker := newToolBreaker("ai.tool.searchZones")
	return &Tool{
		Name:        "searchZones",
		Description: "Search for delivery zones or neighborhoods based on name or city. Use this when user is looking for areas to order from or wants to know about specific zones.",
		Category:    CategoryLocation,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"query": {
					"type": "string",
					"description": "Search keyword for zone or neighborhood name"
				},
				"city_id": {
					"type": "string",
					"description": "UUID of the city to filter zones by"
				},
				"limit": {
					"type": "integer",
					"description": "Maximum number of zones to return (default 10)"
				}
			},
			"required": []
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				Query  string `json:"query"`
				CityID string `json:"city_id"`
				Limit  int    `json:"limit"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			lang := input.Lang
			if lang == "" {
				lang = "en"
			}

			var cityIDPtr *uuid.UUID
			if args.CityID != "" {
				if parsed, err := uuid.Parse(args.CityID); err == nil {
					cityIDPtr = &parsed
				}
			} else if input.CityID != "" {
				if parsed, err := uuid.Parse(input.CityID); err == nil {
					cityIDPtr = &parsed
				}
			}

			limit := 10
			if args.Limit > 0 && args.Limit <= 50 {
				limit = args.Limit
			}

			params := zonesvc.ListParams{
				Search: args.Query,
				CityID: cityIDPtr,
				Page:   1,
				Limit:  limit,
			}

			var result *zoneSearchResult
			_, err := executeWithBreaker(breaker, func() (any, error) {
				zones, total, listErr := zoneSvc.List(ctx, params, lang)
				if listErr != nil {
					return nil, listErr
				}
				result = &zoneSearchResult{Zones: zones, Total: total}
				return result, nil
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to search zones: %w", err)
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