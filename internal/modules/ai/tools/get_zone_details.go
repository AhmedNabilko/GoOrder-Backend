package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	zonesdto "github.com/robaa12/goorder-backend/internal/modules/zones/dto"
	zonesvc "github.com/robaa12/goorder-backend/internal/modules/zones/service"
)

func NewGetZoneDetailsTool(zoneSvc zonesvc.ZoneService) *Tool {
	breaker := newToolBreaker("ai.tool.getZoneDetails")
	return &Tool{
		Name:        "getZoneDetails",
		Description: "Get detailed information about a specific delivery zone, including its name, city, store count, and available categories. Use this when user wants more information about a specific zone or neighborhood.",
		Category:    CategoryLocation,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"zone_id": {
					"type": "string",
					"description": "UUID of the zone"
				}
			},
			"required": ["zone_id"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				ZoneID string `json:"zone_id"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			zoneID, err := uuid.Parse(args.ZoneID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid zone_id: %w", err)
			}

			lang := input.Lang
			if lang == "" {
				lang = "en"
			}

			zone, err := executeWithBreaker(breaker, func() (*zonesdto.ZoneResponse, error) {
				return zoneSvc.GetByID(ctx, zoneID, lang)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get zone details: %w", err)
			}

			resultBytes, err := json.Marshal(zone)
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