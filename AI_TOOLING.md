# AI Tooling Guide

This guide explains how to add a new AI tool and connect it to the AI orchestrator.

## Prerequisites

- AI module lives under `internal/modules/ai/`.
- Tool registry is initialized in `internal/modules/ai/routes.go`.
- Tools must call domain service interfaces only (no repositories or raw DB).

## 1) Create the Tool

Place the tool in a suitable file under `internal/modules/ai/tools/`.
Use existing files by domain (discovery, location, cart, ordering) or create a new file if needed.

Example tool skeleton:

```go
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/robaa12/goorder-backend/internal/modules/some/domain"
)

func NewMyCustomTool(svc domain.SomeService) *Tool {
	breaker := newToolBreaker("ai.tool.myCustomTool")
	return &Tool{
		Name:        "myCustomTool",
		Description: "Describe what this tool does in one sentence.",
		Category:    CategoryDiscovery,
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"query": {"type": "string", "description": "Search query"}
			},
			"required": ["query"]
		}`),
		Timeout: 10 * time.Second,
		Handler: func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) {
			var args struct {
				Query string `json:"query"`
			}
			if err := json.Unmarshal([]byte(input.Arguments), &args); err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to parse arguments: %w", err)
			}

			result, err := executeWithBreaker(breaker, func() (domain.SomeResponse, error) {
				return svc.DoSomething(ctx, args.Query)
			})
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to run tool: %w", err)
			}

			payload, err := json.Marshal(result)
			if err != nil {
				return ToolCallOutput{}, fmt.Errorf("failed to marshal result: %w", err)
			}

			return ToolCallOutput{Data: json.RawMessage(payload), Success: true}, nil
		},
	}
}
```

Notes:

- `Name` must be unique and is what the LLM calls.
- `Parameters` must be valid JSON Schema.
- Use `executeWithBreaker` for domain service calls (circuit breaker standard).
- Respect `ToolCallInput.UserID` and context `lang` when required by services.

## 2) Register the Tool

Register tools in `internal/modules/ai/routes.go` where the registry is initialized:

```go
registry.Register(NewMyCustomTool(someSvc))
```

The orchestrator reads tools from the registry; no orchestrator changes are needed.

## 3) Wire the Dependency

If your tool needs a new service dependency, add it to the `RegisterRoutes` signature
in `internal/modules/ai/routes.go` and pass the concrete service from the module
composition layer (where other services are already wired).

## 4) Validate Behavior

- Ensure schema validation matches your handler arguments.
- Return structured JSON via `ToolCallOutput.Data`.
- Keep errors user-safe; wrap internal errors as needed.

## 5) Test

- Add unit tests next to tool code if applicable.
- Run `go test ./...` or targeted tests.

## Reference Files

- Tool base types: `internal/modules/ai/tools/tool.go`
- Tool registry: `internal/modules/ai/tools/registry.go`
- Orchestrator: `internal/modules/ai/service/orchestrator.go`
- Route setup: `internal/modules/ai/routes.go`
