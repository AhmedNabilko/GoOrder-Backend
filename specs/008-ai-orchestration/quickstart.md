# Quickstart: AI Tool Orchestration Service

**Feature**: 008-ai-orchestration
**Date**: 2026-05-06

---

## Prerequisites

1. **GoOrder Backend** running with all existing modules (store, menu, cart, order, offers, etc.)
2. **Redis** running and accessible
3. **OpenAI API key** (or compatible provider)

## Environment Variables

Add the following to your `.env` file:

```env
# AI Orchestration
AI_PROVIDER=openai
AI_API_KEY=sk-your-openai-api-key-here
AI_MODEL=gpt-4o
AI_MAX_TOKENS=1024
AI_TEMPERATURE=0.3
AI_SESSION_TTL=30m
AI_MAX_MESSAGES=20
AI_TOOL_TIMEOUT=10s
AI_RATE_LIMIT=10
AI_IDEMPOTENCY_TTL=5m
```

## New Dependencies

```bash
go get github.com/openai/openai-go
go get github.com/sony/gobreaker
```

## Module Structure

```
internal/modules/ai/
├── dto/                    # Request/response DTOs
├── handlers/               # HTTP handler (chat endpoint)
├── service/                # Orchestrator, session store, LLM client
├── tools/                  # Tool registry + individual tool implementations
└── routes.go               # Route registration
```

## Quick Test

Once the server is running, test the AI chat endpoint:

```bash
# Get a JWT token first (login as customer)
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@test.com","password":"password123"}' \
  | jq -r '.data.access_token')

# Send a chat message
curl -X POST http://localhost:8080/api/v1/ai/chat \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Show me pizza nearby"
  }'
```

Expected response:
```json
{
  "success": true,
  "message": "Chat response",
  "data": {
    "conversation_id": "generated-uuid",
    "message": "Here are some pizza options I found for you:",
    "tool_calls": [...],
    "needs_input": false
  }
}
```

## Adding a New Tool

To add a new tool without modifying core orchestration code:

1. **Define the tool** in the appropriate `tools/*_tools.go` file:

```go
func NewMyCustomTool(someSvc SomeService) *Tool {
    return &Tool{
        Name:        "my_custom_tool",
        Description: "Does something useful for the customer",
        Category:    CategoryDiscovery,
        Parameters:  json.RawMessage(`{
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

            // Call domain service
            result, err := someSvc.DoSomething(ctx, args.Query)
            if err != nil {
                return ToolCallOutput{}, err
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
```

2. **Register it** in `routes.go` where the tool registry is initialized:

```go
registry.Register(NewMyCustomTool(someSvc))
```

No changes to the orchestrator, handler, or any core code required.

## Development Workflow

```bash
make dev                    # Start with hot reload
make test                   # Run all tests including AI module
make lint                   # Check code quality
```

## Key Design Decisions

- **No new database tables** — sessions live in Redis, tools are in-memory
- **AI never touches the DB** — all data flows through existing service interfaces
- **Plugin architecture** — add tools without touching orchestration code
- **Graceful degradation** — if LLM is down, return helpful fallback messages
- **Bilingual** — responds in user's language (English/Arabic) automatically
