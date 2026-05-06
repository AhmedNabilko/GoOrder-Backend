# Data Model: AI Tool Orchestration Service

**Feature**: 008-ai-orchestration
**Date**: 2026-05-06

---

## Overview

The AI orchestration module is **stateless at the database level** — it does NOT create new PostgreSQL tables for domain data. All persistent state is managed via Redis (conversation sessions, idempotency). The "entities" below are in-memory Go structs and Redis-serialized data structures.

---

## 1. Conversation Session (Redis)

Represents an active conversation between a user and the AI assistant.

**Redis Key**: `ai:session:{userID}:{conversationID}`
**TTL**: 30 minutes (configurable, refreshed on activity)

```go
type ConversationSession struct {
    ConversationID string          `json:"conversation_id"`
    UserID         string          `json:"user_id"`
    Messages       []SessionMessage `json:"messages"`
    PendingIntent  *PendingIntent  `json:"pending_intent,omitempty"`
    CreatedAt      time.Time       `json:"created_at"`
    UpdatedAt      time.Time       `json:"updated_at"`
}
```

### Fields

| Field | Type | Description | Constraints |
|-------|------|-------------|-------------|
| `conversation_id` | string (UUID) | Unique ID for the conversation | Generated on first message if not provided |
| `user_id` | string (UUID) | Authenticated user ID | From JWT middleware |
| `messages` | []SessionMessage | Ordered message history | Sliding window: max 20 entries |
| `pending_intent` | *PendingIntent | Pending slot-filling state | Nil when no pending action |
| `created_at` | time.Time | Session creation timestamp | Set once |
| `updated_at` | time.Time | Last activity timestamp | Updated each interaction |

### SessionMessage

```go
type SessionMessage struct {
    Role      string          `json:"role"`       // "user", "assistant", "tool"
    Content   string          `json:"content"`
    ToolCalls []ToolCallEntry `json:"tool_calls,omitempty"`
    ToolName  string          `json:"tool_name,omitempty"`   // for role="tool"
    ToolCallID string         `json:"tool_call_id,omitempty"` // for role="tool"
}
```

### PendingIntent

```go
type PendingIntent struct {
    OriginalQuery string            `json:"original_query"`
    IntentName    string            `json:"intent_name"`
    MissingFields []string          `json:"missing_fields"`
    CollectedData map[string]string `json:"collected_data"`
}
```

**State Transitions**:
```
[Empty] → [Active] (first message) → [PendingSlotFill] (missing info) → [Active] (info provided) → [Expired] (TTL)
```

---

## 2. Tool Definition (In-Memory Registry)

Represents a registered tool capability that the AI orchestrator can invoke.

```go
type Tool struct {
    Name        string            `json:"name"`
    Description string            `json:"description"`
    Category    ToolCategory      `json:"category"`
    Parameters  json.RawMessage   `json:"parameters"` // JSON Schema
    Handler     ToolHandler       `json:"-"`
    Timeout     time.Duration     `json:"-"`
    RetryPolicy RetryPolicy       `json:"-"`
}
```

### Fields

| Field | Type | Description | Constraints |
|-------|------|-------------|-------------|
| `name` | string | Unique tool identifier | lowercase_snake, e.g., "search_items" |
| `description` | string | Natural language description for LLM | Used in tool selection prompt |
| `category` | ToolCategory | Tool grouping | "discovery", "location", "cart", "ordering" |
| `parameters` | json.RawMessage | JSON Schema for input validation | Must be valid JSON Schema Draft 2020-12 |
| `handler` | ToolHandler | Execution function | `func(ctx, ToolCallInput) (ToolCallOutput, error)` |
| `timeout` | time.Duration | Per-tool execution timeout | Default: 10s, max: 30s |
| `retry_policy` | RetryPolicy | Retry configuration | max_retries, backoff |

### ToolCategory

```go
type ToolCategory string

const (
    CategoryDiscovery ToolCategory = "discovery"
    CategoryLocation  ToolCategory = "location"
    CategoryCart      ToolCategory = "cart"
    CategoryOrdering  ToolCategory = "ordering"
)
```

### RetryPolicy

```go
type RetryPolicy struct {
    MaxRetries     int           `json:"max_retries"`
    InitialBackoff time.Duration `json:"initial_backoff"`
}
```

**Validation Rules**:
- `name` must be unique within the registry
- `description` must not be empty (LLM needs it for selection)
- `parameters` must be valid JSON Schema
- `handler` must not be nil
- `timeout` must be > 0 and ≤ 30s

---

## 3. Tool Call Record (In-Memory / Logging)

Represents a single invocation of a tool during request processing.

```go
type ToolCallRecord struct {
    ID            string        `json:"id"`
    ToolName      string        `json:"tool_name"`
    Arguments     json.RawMessage `json:"arguments"`
    Result        json.RawMessage `json:"result,omitempty"`
    Error         string        `json:"error,omitempty"`
    Status        ToolCallStatus `json:"status"`
    Duration      time.Duration `json:"duration"`
    Timestamp     time.Time     `json:"timestamp"`
}
```

### ToolCallStatus

```go
type ToolCallStatus string

const (
    ToolCallSuccess ToolCallStatus = "success"
    ToolCallFailure ToolCallStatus = "failure"
    ToolCallTimeout ToolCallStatus = "timeout"
)
```

---

## 4. Agent Request (DTO — Handler Layer)

```go
type ChatRequest struct {
    ConversationID string `json:"conversation_id,omitempty" validate:"omitempty,uuid"`
    Message        string `json:"message" validate:"required,min=1,max=2000"`
    IdempotencyKey string `json:"idempotency_key,omitempty" validate:"omitempty,max=128"`
}
```

---

## 5. Agent Response (DTO — Handler Layer)

```go
type ChatResponse struct {
    ConversationID string             `json:"conversation_id"`
    Message        string             `json:"message"`
    ToolCalls      []ToolCallResult   `json:"tool_calls,omitempty"`
    SuggestedActions []SuggestedAction `json:"suggested_actions,omitempty"`
    NeedsInput     bool               `json:"needs_input"`
    MissingFields  []string           `json:"missing_fields,omitempty"`
}

type ToolCallResult struct {
    ToolName string          `json:"tool_name"`
    Success  bool            `json:"success"`
    Data     json.RawMessage `json:"data,omitempty"`
    Error    string          `json:"error,omitempty"`
}

type SuggestedAction struct {
    Label  string `json:"label"`
    Action string `json:"action"`
}
```

---

## 6. Idempotency Record (Redis)

**Redis Key**: `ai:idempotency:{idempotencyKey}`
**TTL**: 5 minutes
**Value**: JSON-serialized `ChatResponse`

---

## 7. AI Configuration (Config Extension)

```go
type AIConfig struct {
    Provider       string        // "openai" (extensible)
    APIKey         string        // LLM provider API key
    Model          string        // e.g., "gpt-4o"
    MaxTokens      int           // Max response tokens (default: 1024)
    Temperature    float64       // 0.0–2.0 (default: 0.3)
    SystemPrompt   string        // Base system prompt
    SessionTTL     time.Duration // Redis session TTL (default: 30m)
    MaxMessages    int           // Sliding window size (default: 20)
    ToolTimeout    time.Duration // Default per-tool timeout (default: 10s)
    RateLimit      int           // Requests per minute per user (default: 10)
    IdempotencyTTL time.Duration // Idempotency key TTL (default: 5m)
}
```

---

## Entity Relationship Diagram

```mermaid
erDiagram
    USER ||--o{ CONVERSATION_SESSION : "has active"
    CONVERSATION_SESSION ||--o{ SESSION_MESSAGE : "contains"
    CONVERSATION_SESSION ||--o| PENDING_INTENT : "may have"
    
    TOOL_REGISTRY ||--|{ TOOL : "registers"
    TOOL ||--o{ TOOL_CALL_RECORD : "produces"
    
    CHAT_REQUEST ||--|| CONVERSATION_SESSION : "targets"
    CHAT_REQUEST ||--|| CHAT_RESPONSE : "produces"
    CHAT_RESPONSE ||--o{ TOOL_CALL_RESULT : "includes"
    CHAT_RESPONSE ||--o{ SUGGESTED_ACTION : "includes"
```

All entities are ephemeral (Redis/in-memory). No new database migrations required.
