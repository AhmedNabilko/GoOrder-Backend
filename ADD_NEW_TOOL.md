# How to Add a New AI Tool

This guide explains how to add a new tool to the AI Chat system. Tools are functions the AI can call to perform actions like searching stores, managing cart, getting order status, etc.

---

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Files Structure](#files-structure)
3. [Step-by-Step Guide](#step-by-step-guide)
4. [Tool File Structure Explained](#tool-file-structure-explained)
5. [Tool Categories](#tool-categories)
6. [Parameters JSON Schema](#parameters-json-schema)
7. [Complete Example](#complete-example)
8. [Testing Your Tool](#testing-your-tool)

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                      User Request                               │
│              POST /api/v1/ai/chat                               │
└─────────────────────────────────────────────────────────────────┘
                                 │
                                 ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Chat Handler                               │
│            internal/modules/ai/handlers/chat_handler.go         │
└─────────────────────────────────────────────────────────────────┘
                                 │
                                 ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Orchestrator                               │
│            internal/modules/ai/service/orchestrator.go         │
│                                                                 │
│  1. Load conversation history                                  │
│  2. Send to LLM with tool definitions                          │
│  3. Execute tools if LLM requests them                         │
│  4. Continue conversation with results                          │
└─────────────────────────────────────────────────────────────────┘
                                 │
                                 ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Tool Registry                              │
│            internal/modules/ai/tools/registry.go                 │
│                                                                 │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │ Tools registered here:                                   │  │
│  │ - searchStores                                           │  │
│  │ - searchItems                                            │  │
│  │ - addToCart                                              │  │
│  │ - getCart                                                │  │
│  │ - ...                                                    │  │
│  └──────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Files Structure

| File | Purpose |
|------|---------|
| `internal/modules/ai/tools/tool.go` | Defines `Tool` struct, `ToolHandler` type |
| `internal/modules/ai/tools/registry.go` | Tool registration and lookup |
| `internal/modules/ai/tools/breaker.go` | Circuit breaker for resilience |
| `internal/modules/ai/service/orchestrator.go` | Registers all tools at startup |
| `internal/modules/ai/tools/your_tool.go` | **Your new tool file** |

---

## Step-by-Step Guide

### Step 1: Create Tool File

Create a new file in `internal/modules/ai/tools/`. Example: `get_order_status.go`

### Step 2: Implement Tool

Follow the pattern of existing tools. Here's a template:

```go
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/robaa12/goorder-backend/internal/modules/order/dto"
	"github.com/robaa12/goorder-backend/internal/modules/order/services"
)

func NewGetOrderStatusTool(orderSvc services.OrderService) *Tool {
	breaker := newToolBreaker("ai.tool.getOrderStatus")

	return &Tool{
		Name:        "getOrderStatus",
		Description: "Get the current status and details of an active order. Use this when user asks about their order progress, delivery time, or order details.",
		Category:    CategoryOrdering,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"order_id": {
					"type": "string",
					"description": "UUID of the order to check status"
				}
			},
			"required": ["order_id"]
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				OrderID string `json:"order_id"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			if args.OrderID == "" {
				return ToolCallOutput{}, fmt.Errorf("order_id is required")
			}

			result, err := executeWithBreaker(breaker, func() (*dto.OrderResponse, error) {
				return orderSvc.GetByID(ctx, args.OrderID)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get order: %w", err)
			}

			resultBytes, _ := json.Marshal(result)
			return ToolCallOutput{
				Data:    json.RawMessage(resultBytes),
				Success: true,
			}, nil
		},
	}
}
```

### Step 3: Register Tool in Orchestrator

In `internal/modules/ai/service/orchestrator.go`, find where tools are registered and add yours:

```go
// In the NewOrchestrator function or initialization:
registry.Register(tools.NewSearchStoresTool(storeSvc))
registry.Register(tools.NewSearchItemsTool(productSvc))
// ... existing tools ...

// Add your new tool:
registry.Register(tools.NewGetOrderStatusTool(orderSvc))
```

### Step 4: Rebuild and Test

```bash
make build
# or
go build -o goorder-backend
```

---

## Tool File Structure Explained

### Tool struct fields:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `Name` | string | Yes | Unique camelCase identifier (e.g., `searchStores`) |
| `Description` | string | Yes | Natural language description - **LLM uses this to decide when to call the tool** |
| `Category` | ToolCategory | Yes | Grouping: `discovery`, `location`, `cart`, `ordering` |
| `Parameters` | json.RawMessage | Yes | JSON Schema describing input parameters |
| `Handler` | ToolHandler | Yes | The actual function that executes |
| `Timeout` | time.Duration | No | Custom timeout for this tool (max 30s) |
| `RetryPolicy` | RetryPolicy | No | Custom retry configuration |

### ToolHandler signature:

```go
type ToolHandler func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error)
```

### ToolCallInput fields available to your handler:

| Field | Type | Description |
|-------|------|-------------|
| `ToolCallID` | string | Unique ID for this tool call |
| `Arguments` | json.RawMessage | Raw JSON from LLM with parameters |
| `UserID` | string | Authenticated user making the request |
| `Lang` | string | Language code (`en`, `ar`, etc.) |
| `CityID` | string | Default city from the app |

### ToolCallOutput structure:

```go
type ToolCallOutput struct {
	Data    json.RawMessage  // The result data (JSON)
	Error  string           // Error message if failed
	Success bool            // true if succeeded
}
```

---

## Tool Categories

Defined in `internal/modules/ai/tools/tool.go`:

```go
const (
	CategoryDiscovery ToolCategory = "discovery"  // Search/find
	CategoryLocation  ToolCategory = "location"  // Cities, addresses
	CategoryCart      ToolCategory = "cart"        // Cart operations
	CategoryOrdering  ToolCategory = "ordering"   // Orders, checkout
)
```

| Category | Use For |
|----------|----------|
| `discovery` | Searching stores, products, offers |
| `location` | Cities, addresses, delivery areas |
| `cart` | Add/remove items, view cart, apply coupons |
| `ordering` | Create order, check status, cancel |

---

## Parameters JSON Schema

The `Parameters` field must be a valid JSON Schema (Draft 2020-12). This is used by the LLM to understand what arguments to send.

### Basic Example

```json
{
	"type": "object",
	"properties": {
		"query": {
			"type": "string",
			"description": "Search keyword"
		}
	},
	"required": []
}
```

### Complex Example with Multiple Fields

```json
{
	"type": "object",
	"properties": {
		"store_id": {
			"type": "string",
			"description": "UUID of the store"
		},
		"product_id": {
			"type": "string",
			"description": "UUID of the product"
		},
		"quantity": {
			"type": "integer",
			"description": "Number of items to add",
			"minimum": 1,
			"maximum": 99
		},
		"notes": {
			"type": "string",
			"description": "Special instructions for this item"
		}
	},
	"required": ["store_id", "product_id", "quantity"]
}
```

### Schema Properties Guide

| Property | Type | Description |
|----------|------|-------------|
| `type` | string | Must be `"object"` for tool parameters |
| `properties` | object | Define each parameter |
| `properties[].type` | string | `string`, `integer`, `boolean`, `array`, `object` |
| `properties[].description` | string | **Critical** - LLM uses this to understand what the parameter means |
| `properties[].enum` | array | Allowed values (e.g., `["pending", "completed"]`) |
| `properties[].minimum` | number | Minimum for integers |
| `properties[].maximum` | number | Maximum for integers |
| `required` | array | List of required parameter names |

---

## Complete Example

Here's a full example of adding a "getCities" tool that lists available cities:

### File: `internal/modules/ai/tools/get_cities.go`

```go
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/robaa12/goorder-backend/internal/modules/location/dto"
	"github.com/robaa12/goorder-backend/internal/modules/location/services"
)

func NewGetCitiesTool(locationSvc services.LocationService) *Tool {
	breaker := newToolBreaker("ai.tool.getCities")

	return &Tool{
		Name:        "getCities",
		Description: "Get a list of cities where the app operates. Use this when user asks about delivery locations or wants to change their city.",
		Category:    CategoryLocation,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"country_id": {
					"type": "string",
					"description": "UUID of the country to filter cities (optional)"
				},
				"search": {
					"type": "string",
					"description": "Search keyword to filter cities by name (optional)"
				},
				"limit": {
					"type": "integer",
					"description": "Maximum number of cities to return (default 20)"
				}
			},
			"required": []
		}`),
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				CountryID string `json:"country_id"`
				Search    string `json:"search"`
				Limit     int    `json:"limit"`
			}

			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			// Build request
			req := &dto.CityListRequest{
				Page:     1,
				PageSize: 20,
			}

			if args.Limit > 0 {
				req.PageSize = args.Limit
			}

			if args.Search != "" {
				req.Search = &args.Search
			}

			if args.CountryID != "" {
				req.CountryID = &args.CountryID
			}

			// Use language from input
			if input.Lang == "" {
				input.Lang = "en"
			}
			req.Lang = input.Lang

			// Execute with circuit breaker
			result, err := executeWithBreaker(breaker, func() (*dto.CityListResponse, error) {
				return locationSvc.ListCities(ctx, req)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to get cities: %w", err)
			}

			resultBytes, _ := json.Marshal(result)
			return ToolCallOutput{
				Data:    json.RawMessage(resultBytes),
				Success: true,
			}, nil
		},
	}
}
```

### Register in orchestrator

```go
// In orchestrator.go
registry.Register(tools.NewGetCitiesTool(locationSvc))
```

---

## Testing Your Tool

### 1. Build the project

```bash
make build
```

### 2. Test via API

```bash
curl -X POST http://localhost:8080/api/v1/ai/chat \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "message": "What cities are available?",
    "city_id": "your-city-uuid"
  }'
```

Expected response should include `tool_calls` with your tool executed:

```json
{
  "status": "success",
  "data": {
    "conversation_id": "...",
    "message": "Here are the available cities...",
    "tool_calls": [
      {
        "tool_name": "getCities",
        "success": true,
        "data": { ... },
        "error": ""
      }
    ],
    "suggested_actions": [...]
  }
}
```

### 3. Check logs

The tool execution is logged. Look for:
- Tool name
- Execution time
- Success/failure status
- Any errors

---

## Best Practices

### 1. Description is Critical

Write clear descriptions so the LLM knows when to use your tool:

```go
// ❌ Bad
Description: "Get data"

// ✅ Good
Description: "Get the current status and estimated delivery time of an active order. Use this when user asks 'where is my order?' or wants delivery updates."
```

### 2. Parameter Descriptions

```go
// ❌ Bad
"order_id": { "type": "string" }

// ✅ Good
"order_id": {
  "type": "string",
  "description": "UUID of the order to check status. Can be obtained from user's recent orders."
}
```

### 3. Use Circuit Breaker

Always wrap your service call with `executeWithBreaker`:

```go
result, err := executeWithBreaker(breaker, func() (*dto.Response, error) {
	return service.YourMethod(ctx, args)
})
```

This prevents cascade failures when your backend service has issues.

### 4. Handle Errors Gracefully

```go
if err != nil {
	return ToolCallOutput{}, fmt.Errorf("failed to get order: %w", err)
}
```

The orchestrator will catch this and return it in the `tool_calls[x].error` field.

### 5. Use Input Context

Leverage `input.UserID`, `input.Lang`, `input.CityID`:

```go
// Use user's preferred language
lang := input.Lang
if lang == "" {
	lang = "en"
}

// Use user's ID for personalized results
req.UserID = input.UserID
```

### 6. Set Appropriate Timeout

Default is 30s. For fast operations, you can set shorter:

```go
Timeout: 5 * time.Second,
```

---

## Troubleshooting

### Tool not being called?

- Check `Description` is clear and distinct from other tools
- Check `Parameters` schema is valid JSON
- Test that LLM is receiving the tool definition

### Tool called but returns error?

- Check your service is properly injected
- Verify parameter names in JSON schema match your struct
- Check logs for the actual error message

### Tool times out?

- Add circuit breaker logs to see what's happening
- Consider increasing timeout for slow operations
- Check if your backend service is responding

---

## File Checklist

When adding a new tool, you complete these steps:

- [ ] Create `internal/modules/ai/tools/your_tool.go`
- [ ] Implement `NewYourTool()` function
- [ ] Define `Parameters` JSON schema
- [ ] Implement `Handler` function
- [ ] Use `executeWithBreaker()` wrapper
- [ ] Register in `internal/modules/ai/service/orchestrator.go`
- [ ] Build and test
- [ ] Verify tool appears in API response

---

## See Also

- [AI Chat API Responses Documentation](./api-docs/ai-chat-responses.md)
- [Tool Implementation](./internal/modules/ai/tools/)
- [Orchestrator Service](./internal/modules/ai/service/orchestrator.go)