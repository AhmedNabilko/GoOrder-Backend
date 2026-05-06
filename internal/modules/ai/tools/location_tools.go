package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	citydto "github.com/robaa12/goorder-backend/internal/modules/cities/dto"
	"github.com/robaa12/goorder-backend/internal/modules/cities/service"
	userdto "github.com/robaa12/goorder-backend/internal/modules/user/dto"
	userService "github.com/robaa12/goorder-backend/internal/modules/user/service"
)

func NewRequestLocationTool() *Tool {
	return &Tool{
		Name:        "requestLocation",
		Description: "Call this tool when you need the user's location to proceed (e.g., to search for nearby stores or check delivery availability). It will prompt the user to share their location.",
		Category:    CategoryLocation,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"reason": {
					"type": "string",
					"description": "The reason why location is needed"
				}
			},
			"required": []
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			result := map[string]interface{}{
				"needs_input":    true,
				"missing_fields": []string{"location"},
				"message":        "Please provide your location.",
			}
			resultBytes, _ := json.Marshal(result)
			return ToolCallOutput{
				Data:    json.RawMessage(resultBytes),
				Success: true,
			}, nil
		},
	}
}

func NewGetUserAddressesTool(userSvc *userService.UserService) *Tool {
	breaker := newToolBreaker("ai.tool.getUserAddresses")
	return &Tool{
		Name:        "getUserAddresses",
		Description: "Get the authenticated user's saved delivery addresses.",
		Category:    CategoryLocation,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {}
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			if input.UserID == "" {
				return ToolCallOutput{}, fmt.Errorf("user not authenticated")
			}
			userID, err := uuid.Parse(input.UserID)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("invalid user id: %w", err)
			}

			addresses, err := executeWithBreaker(breaker, func() ([]*userdto.AddressResponse, error) {
				return userSvc.GetAddresses(userID)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get addresses: %w", err)
			}

			resultBytes, err := json.Marshal(addresses)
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

func NewSearchCityTool(citySvc service.CityService) *Tool {
	breaker := newToolBreaker("ai.tool.searchCity")
	return &Tool{
		Name:        "searchCity",
		Description: "Search for a city by name to get its ID.",
		Category:    CategoryLocation,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"name": {
					"type": "string",
					"description": "Name of the city to search for"
				}
			},
			"required": ["name"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				Name string `json:"name"`
			}
			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			params := service.ListParams{
				Query: args.Name,
				Page:  1,
				Limit: 10,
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
				return ToolCallOutput{}, fmt.Errorf("failed to search cities: %w", err)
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

func NewCheckLocationAvailabilityTool(citySvc service.CityService) *Tool {
	breaker := newToolBreaker("ai.tool.checkLocationAvailability")
	return &Tool{
		Name:        "checkLocationAvailability",
		Description: "Check if delivery is available at a specific latitude and longitude.",
		Category:    CategoryLocation,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"latitude": {
					"type": "number",
					"description": "Latitude of the location"
				},
				"longitude": {
					"type": "number",
					"description": "Longitude of the location"
				}
			},
			"required": ["latitude", "longitude"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				Latitude  float64 `json:"latitude"`
				Longitude float64 `json:"longitude"`
			}
			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			lang := "en"
			if l, ok := ctx.Value("lang").(string); ok && l != "" {
				lang = l
			}

			availability, err := executeWithBreaker(breaker, func() (*citydto.DeliveryCheckResponse, error) {
				return citySvc.CheckDelivery(ctx, args.Latitude, args.Longitude, lang)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to check availability: %w", err)
			}

			resultBytes, err := json.Marshal(availability)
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
