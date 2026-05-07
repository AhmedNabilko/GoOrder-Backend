package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	malldto "github.com/robaa12/goorder-backend/internal/modules/malls/dto"
	mallsvc "github.com/robaa12/goorder-backend/internal/modules/malls/service"
)

func NewGetMallDetailsTool(mallSvc *mallsvc.MallService) *Tool {
	breaker := newToolBreaker("ai.tool.getMallDetails")
	return &Tool{
		Name:        "getMallDetails",
		Description: "Get detailed information about a specific shopping mall, including its address, opening hours, stores, images, and contact information.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"mall_id": {
					"type": "string",
					"description": "UUID of the mall"
				}
			},
			"required": ["mall_id"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				MallID string `json:"mall_id"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			mallID, err := uuid.Parse(args.MallID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid mall_id: %w", err)
			}

			lang := input.Lang
			if lang == "" {
				lang = "en"
			}

			mall, err := executeWithBreaker(breaker, func() (*malldto.MallResponse, error) {
				return mallSvc.GetByID(ctx, mallID, lang, uuid.Nil)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get mall details: %w", err)
			}

			resultBytes, err := json.Marshal(mall)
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