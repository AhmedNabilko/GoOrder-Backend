# Research: AI Tool Orchestration Service

**Feature**: 008-ai-orchestration
**Date**: 2026-05-06

---

## 1. LLM Provider & Go SDK

### Decision: Use OpenAI API via `github.com/openai/openai-go` (official Go SDK)

**Rationale**:
- OpenAI's function calling / tool_choice API is the most mature and battle-tested mechanism for structured tool orchestration.
- The official Go SDK (`openai-go`) provides typed structs for tool definitions, function calls, and structured outputs — eliminating manual JSON parsing.
- The `tool_choice` parameter allows precise control: `auto` (let model decide), `required` (force a tool call), or specific tool forcing.
- Strict mode (`json_schema` with `strict: true`) ensures schema-valid responses.

**Alternatives Considered**:
- **LangChainGo**: Provides higher-level abstractions but adds framework lock-in and complexity. The project's philosophy favors thin, explicit code over framework magic. Rejected.
- **Eino (ByteDance)**: Excellent for complex multi-agent systems but overkill for a single orchestrator with a flat tool registry. Rejected.
- **Google Genkit Go**: Deep Google Cloud integration but less mature for OpenAI-compatible tool calling. Rejected.
- **Direct HTTP calls**: Too low-level; would require reimplementing tool call parsing, streaming, etc. Rejected.

**Configuration**:
- LLM provider configurable via `AI_PROVIDER` env var (initially `openai`).
- Model configurable via `AI_MODEL` env var (default: `gpt-4o`).
- API key via `AI_API_KEY` env var.
- Temperature, max tokens, and system prompt configurable per environment.

---

## 2. Tool Calling Architecture

### Decision: Native OpenAI Function Calling with a Go Tool Registry

**Rationale**:
- OpenAI's function calling sends tool definitions (name, description, JSON schema for parameters) to the model alongside the conversation.
- The model returns structured `tool_calls` with name + arguments when it identifies an actionable intent.
- The Go backend executes the tool, sends the result back, and the model formulates a natural language response.
- This is the standard "tool loop" pattern: `user → model → tool_call → execute → tool_result → model → response`.

**Implementation Pattern**:
```
1. User sends message
2. Build messages array (system prompt + session history + new message)
3. Send to LLM with tool definitions
4. If response contains tool_calls:
   a. For each tool_call: validate args, execute tool handler, collect result
   b. Append tool results to messages
   c. Send back to LLM for final response
5. If response is plain text: return directly
6. Store exchange in session
```

**Tool Definition Format** (Go struct → OpenAI JSON schema):
```go
type ToolDefinition struct {
    Name        string                 // e.g., "searchItems"
    Description string                 // Natural language description for LLM
    Parameters  map[string]interface{} // JSON Schema for input
    Handler     ToolHandler            // func(ctx, args) → (result, error)
    Timeout     time.Duration          // Per-tool timeout
    RetryPolicy RetryPolicy            // Retry configuration
}
```

**Alternatives Considered**:
- **Custom intent classification (regex/keyword)**: Brittle, doesn't handle multilingual or ambiguous inputs. Rejected.
- **Separate NLU service**: Adds network hop and operational complexity for minimal benefit when LLM function calling handles this natively. Rejected.

---

## 3. Session & Conversation Management

### Decision: Redis-backed session store with JSON-serialized message history

**Rationale**:
- Redis provides sub-millisecond reads/writes for session data.
- The project already uses `go-redis/v9` with an established `RedisClient` wrapper in `internal/pkg/cache`.
- Sessions stored as JSON-serialized conversation history under key `ai:session:{userID}:{conversationID}`.
- TTL of 30 minutes (configurable) for automatic cleanup of idle sessions.
- Sliding window: keep last N messages (configurable, default 20) to stay within LLM context limits.

**Key Design**:
```
Redis Key:  ai:session:{userID}:{conversationID}
Value:      JSON { messages: [...], pending_intent: {...}, created_at, updated_at }
TTL:        30 minutes (refreshed on each interaction)
```

**Idempotency**:
- Redis key `ai:idempotency:{idempotencyKey}` with short TTL (5 minutes).
- On duplicate key: return cached response without re-executing.

**Alternatives Considered**:
- **PostgreSQL table for sessions**: Adds write latency and schema migration for ephemeral data. Redis is the natural choice for short-lived session state. Rejected.
- **In-memory map**: Not shared across instances, lost on restart. Rejected.

---

## 4. Circuit Breaker Pattern

### Decision: Use `github.com/sony/gobreaker` for downstream service resilience

**Rationale**:
- `sony/gobreaker` is the de facto standard Go circuit breaker library — well-maintained, minimal API, battle-tested.
- Applied to: (a) LLM API calls, (b) domain service calls from tools.
- States: Closed → Open (after N failures) → Half-Open (probe) → Closed.
- Configurable thresholds per downstream service.

**Configuration**:
- LLM circuit breaker: open after 5 consecutive failures, half-open after 30s.
- Domain service circuit breaker: open after 3 consecutive failures, half-open after 10s.

**Alternatives Considered**:
- **Custom implementation**: Reinventing tested patterns increases bug risk. Rejected.
- **resilience4go / go-resiliency**: Less community adoption than gobreaker. Rejected.

---

## 5. Rate Limiting

### Decision: Reuse existing `middleware.RateLimiter` with stricter limits for AI endpoint

**Rationale**:
- The project already has a `RateLimiter` middleware in `internal/middleware/ratelimit.go`.
- AI endpoints get a stricter limit (e.g., 10 requests/minute per user) vs. standard API (20 req/min).
- This is consistent with the spec's requirement (FR-016) and avoids adding a new rate limiting mechanism.

---

## 6. Confidence Threshold & Clarification

### Decision: Fixed threshold (0.7) — below which the system asks user to clarify

**Rationale**:
- OpenAI function calling doesn't expose a confidence score directly.
- Proxy: if the model returns a text response instead of a tool call, treat it as "below threshold" — the model is asking for clarification or responding conversationally.
- If the model calls a tool with parameters that fail validation, treat as ambiguous and ask user to refine.
- For multi-tool ambiguity: if the system prompt instructs the model to ask when uncertain, the model will naturally do so.

---

## 7. Error Response Format

### Decision: Structured error envelope using existing `AppError` pattern

**Rationale**:
- Consistent with FR-011a and the project's existing `internal/common/errors` package.
- AI-specific errors get distinct error codes (e.g., `AI_LLM_UNAVAILABLE`, `AI_TOOL_TIMEOUT`, `AI_SESSION_EXPIRED`).
- All errors flow through `responses.Error()` for consistent HTTP response shape.

---

## 8. Multi-Language Support

### Decision: Rely on LLM's native multilingual capabilities

**Rationale**:
- The spec explicitly states: "Arabic language support is handled by the LLM's native multilingual capabilities."
- GPT-4o handles Arabic natively — no separate translation layer needed.
- System prompt instructs the model to respond in the same language as the user's message.
- Tool results (item names, store names) already have translations via the existing i18n system — pass the appropriate `lang` parameter.

---

## 9. Tool Categories & Mapping to Existing Services

### Decision: Map all FR-015 tools to existing service interfaces

| Tool | Domain Service Interface | Module |
|------|--------------------------|--------|
| `searchItems` | `PublicMenuService.List()` | menu |
| `getItemDetails` | `PublicMenuService.GetByID()` | menu |
| `searchStores` | `PublicStoreService.ListStores()` | store |
| `getStoreDetails` | `PublicStoreService.GetStoreByID()` | store |
| `getStoreByCategory` | `PublicStoreService.ListStores()` (filter) | store |
| `getStoreOffers` | `OfferService.ListActivePublicOffers()` | offers |
| `suggestOffers` | `OfferService.ListActivePublicOffers()` (personalized) | offers |
| `requestLocation` | Returns clarification (no service call) | ai |
| `getUserAddresses` | `UserService.GetAddresses()` | user |
| `getAvailableCities` | `CityService.ListCities()` | cities |
| `searchCity` | `CityService.ListCities()` (filter) | cities |
| `checkLocationAvailability` | `CityService.DeliveryCheck()` | cities |
| `getCart` | `CartService.GetCart()` | cart |
| `updateCart` | `CartService.AddItem/RemoveItem/UpdateItem/ClearCart()` | cart |
| `makeOrder` | `OrderService.PlaceOrderFromCart()` | order |
| `getOrderStatus` | `OrderService.GetOrderByID()` | order |
| `cancelOrder` | `OrderService.CancelOrder()` | order |

**Key Constraint**: AI tools call service interfaces only — never repositories or raw DB.
