package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	malldto "github.com/robaa12/goorder-backend/internal/modules/malls/dto"
	mallsvc "github.com/robaa12/goorder-backend/internal/modules/malls/service"
)

type mallSearchResult struct {
	Malls []malldto.MallResponse `json:"malls"`
	Total int64                  `json:"total"`
}

func NewSearchMallsTool(mallSvc *mallsvc.MallService) *Tool {
	breaker := newToolBreaker("ai.tool.searchMalls")
	return &Tool{
		Name:        "searchMalls",
		Description: "Search for shopping malls based on name, city, or category. Use this when user is looking for malls or shopping centers in a specific area.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"query": {
					"type": "string",
					"description": "Search keyword for mall name or description"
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
				"limit": {
					"type": "integer",
					"description": "Maximum number of malls to return (default 10)"
				}
			},
			"required": []
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				Query      string `json:"query"`
				CategoryID string `json:"category_id"`
				CityID     string `json:"city_id"`
				CityName   string `json:"city_name"`
				Limit      int    `json:"limit"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			req := &malldto.MallListRequest{
				Page:  1,
				Limit: 10,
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
				if parsed, err := uuid.Parse(input.CityID); err == nil {
					req.CityID = &parsed
				}
			}

			if args.Limit > 0 {
				req.Limit = args.Limit
			}

			lang := input.Lang
			if lang == "" {
				lang = "en"
			}

			result, err := executeWithBreaker(breaker, func() (*mallSearchResult, error) {
				malls, total, err := mallSvc.List(ctx, lang, req, uuid.Nil)
				if err != nil {
					return nil, err
				}
				return &mallSearchResult{Malls: malls, Total: total}, nil
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to search malls: %w", err)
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