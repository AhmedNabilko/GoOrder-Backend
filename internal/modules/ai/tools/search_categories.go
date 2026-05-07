package tools

import (
	"context"
	"encoding/json"
	"fmt"

	catDto "github.com/robaa12/goorder-backend/internal/modules/categories/dto"
	catService "github.com/robaa12/goorder-backend/internal/modules/categories/service"
)

func NewSearchCategoriesTool(categorySvc catService.CategoryService) *Tool {
	breaker := newToolBreaker("ai.tool.searchCategories")

	return &Tool{
		Name:        "searchCategories",
		Description: "Search for store categories or browse available categories. Use this when user wants to see what types of stores or food categories are available (e.g., pizza, burgers, sushi, etc.).",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"query": {
					"type": "string",
					"description": "Search keyword to filter categories by name"
				},
				"is_active_only": {
					"type": "boolean",
					"description": "Whether to return only active categories (default true)"
				},
				"limit": {
					"type": "integer",
					"description": "Maximum number of categories to return (default 20)"
				}
			},
			"required": []
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				Query        string `json:"query"`
				IsActiveOnly *bool  `json:"is_active_only"`
				Limit        int    `json:"limit"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			publishedOnly := true
			if args.IsActiveOnly != nil && !*args.IsActiveOnly {
				publishedOnly = false
			}

			limit := 20
			if args.Limit > 0 {
				limit = args.Limit
			}

			lang := input.Lang
			if lang == "" {
				lang = "en"
			}

			params := catService.ListParams{
				Page:         1,
				Limit:        100,
				PublishedAll: !publishedOnly,
			}

			var categories []catDto.CategoryResponse
			var listErr error

			_, err := executeWithBreaker(breaker, func() (struct{}, error) {
				categories, _, listErr = categorySvc.List(ctx, params, lang)
				return struct{}{}, listErr
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to list categories: %w", err)
			}

			if args.Query != "" && len(categories) > 0 {
				filtered := []catDto.CategoryResponse{}
				queryLower := toLower(args.Query)
				for _, cat := range categories {
					if containsIgnoreCase(cat.Name, queryLower) {
						filtered = append(filtered, cat)
					}
				}
				categories = filtered
			}

			if limit > 0 && len(categories) > limit {
				categories = categories[:limit]
			}

			resultBytes, _ := json.Marshal(categories)
			return ToolCallOutput{
				Data:    json.RawMessage(resultBytes),
				Success: true,
			}, nil
		},
	}
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			result[i] = c + 32
		} else {
			result[i] = c
		}
	}
	return string(result)
}

func containsIgnoreCase(s, substr string) bool {
	if len(s) == 0 || len(substr) == 0 {
		return false
	}
	sLower := toLower(s)
	substrLower := toLower(substr)
	return len(sLower) >= len(substrLower) && (sLower == substrLower || containsSubstring(sLower, substrLower))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}