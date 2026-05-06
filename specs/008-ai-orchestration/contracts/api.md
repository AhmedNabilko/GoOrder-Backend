# API Contract: AI Tool Orchestration Service

**Feature**: 008-ai-orchestration
**Base Path**: `/api/v1/ai`
**Date**: 2026-05-06

---

## POST `/api/v1/ai/chat`

Send a natural language message to the AI assistant. The system processes the message, selects and executes appropriate tools, and returns a structured response.

### Authentication

- **Required**: Yes (JWT Bearer token)
- **Allowed Roles**: `customer`
- **Rate Limit**: 10 requests/minute per user

### Request Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | Yes | `Bearer {jwt_token}` |
| `Content-Type` | Yes | `application/json` |
| `X-Idempotency-Key` | No | Client-provided idempotency key (max 128 chars) |
| `Accept-Language` | No | Language preference (`en`, `ar`). Falls back to user preference. |

### Request Body

```json
{
  "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
  "message": "I want pizza near me"
}
```

| Field | Type | Required | Constraints | Description |
|-------|------|----------|-------------|-------------|
| `conversation_id` | string (UUID) | No | Valid UUID | Existing conversation to continue. Omit to start new. |
| `message` | string | Yes | 1–2000 chars | Natural language message from the user |

### Success Response — `200 OK`

```json
{
  "success": true,
  "message": "Chat response",
  "data": {
    "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
    "message": "I found several pizza places near you! Here are the top results:",
    "tool_calls": [
      {
        "tool_name": "search_items",
        "success": true,
        "data": {
          "items": [
            {
              "id": "item-uuid-1",
              "name": "Margherita Pizza",
              "price": 120.00,
              "store_name": "Pizza Hut",
              "store_id": "store-uuid-1",
              "image_url": "https://cdn.example.com/pizza.jpg"
            }
          ],
          "total": 15
        }
      }
    ],
    "suggested_actions": [
      {
        "label": "Add to cart",
        "action": "add_to_cart"
      },
      {
        "label": "See more results",
        "action": "see_more"
      }
    ],
    "needs_input": false,
    "missing_fields": []
  }
}
```

### Clarification Response — `200 OK`

When the system needs additional information from the user:

```json
{
  "success": true,
  "message": "Chat response",
  "data": {
    "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
    "message": "I'd love to help you find pizza! Could you tell me your location or city so I can search for nearby restaurants?",
    "tool_calls": [],
    "suggested_actions": [
      {
        "label": "Share location",
        "action": "share_location"
      }
    ],
    "needs_input": true,
    "missing_fields": ["location"]
  }
}
```

### Error Responses

#### `400 Bad Request` — Invalid input

```json
{
  "success": false,
  "message": "Invalid request",
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Message is required",
    "details": {
      "field": "message",
      "tag": "required"
    }
  }
}
```

#### `401 Unauthorized` — Missing or invalid JWT

```json
{
  "success": false,
  "message": "Unauthorized",
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid or expired token"
  }
}
```

#### `429 Too Many Requests` — Rate limited

```json
{
  "success": false,
  "message": "Rate limit exceeded",
  "error": {
    "code": "RATE_LIMITED",
    "message": "You have exceeded the AI chat rate limit. Please wait before sending another message."
  }
}
```

#### `503 Service Unavailable` — LLM provider down (graceful degradation)

```json
{
  "success": true,
  "message": "Chat response",
  "data": {
    "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
    "message": "I'm having trouble processing your request right now. You can try browsing stores and items directly from the app. Please try again in a few moments.",
    "tool_calls": [],
    "suggested_actions": [
      {
        "label": "Browse stores",
        "action": "browse_stores"
      },
      {
        "label": "Try again",
        "action": "retry"
      }
    ],
    "needs_input": false,
    "missing_fields": []
  }
}
```

#### `500 Internal Server Error` — Tool execution failure

```json
{
  "success": true,
  "message": "Chat response",
  "data": {
    "conversation_id": "550e8400-e29b-41d4-a716-446655440000",
    "message": "I was able to find some results, but I encountered an issue while processing part of your request. Here's what I found so far:",
    "tool_calls": [
      {
        "tool_name": "search_items",
        "success": true,
        "data": { "items": [], "total": 0 }
      },
      {
        "tool_name": "get_store_offers",
        "success": false,
        "error": "Unable to retrieve store offers at this time"
      }
    ],
    "suggested_actions": [],
    "needs_input": false,
    "missing_fields": []
  }
}
```

---

## Idempotency Behavior

When `X-Idempotency-Key` header is provided:

1. If the key has been seen within the last 5 minutes → return cached response (no re-execution).
2. If the key is new → process normally and cache the response.
3. If no key is provided → process normally (no deduplication).

---

## Conversation Lifecycle

```mermaid
sequenceDiagram
    participant C as Client
    participant H as Chat Handler
    participant O as Orchestrator
    participant S as Session Store (Redis)
    participant L as LLM Client
    participant T as Tool Registry
    participant D as Domain Services

    C->>H: POST /ai/chat {message, conversation_id?}
    H->>H: Validate request (auth, rate limit)
    H->>O: ProcessMessage(ctx, userID, request)
    O->>S: LoadOrCreate session
    S-->>O: ConversationSession
    O->>O: Build messages (system + history + new)
    O->>L: ChatCompletion(messages, tools)
    L-->>O: Response with tool_calls
    
    loop For each tool_call
        O->>T: GetTool(name)
        T-->>O: Tool handler
        O->>D: Execute tool (via service interface)
        D-->>O: Tool result
        O->>O: Append tool result to messages
    end
    
    O->>L: ChatCompletion(messages + tool results)
    L-->>O: Final text response
    O->>S: Save updated session
    O-->>H: ChatResponse
    H-->>C: 200 OK {data: ChatResponse}
```

---

## System Prompt Template

The system prompt is configured via `AI_SYSTEM_PROMPT` environment variable or defaults to:

```
You are GoOrder's AI assistant helping customers find food, manage their cart, and place orders.

Rules:
1. Respond in the same language the user writes in (English or Arabic).
2. When you need information that isn't provided (like location), ask politely.
3. Use the available tools to search for items, stores, manage the cart, and handle orders.
4. Never make up item names, prices, or store information — always use tool results.
5. Be concise and helpful. Suggest relevant follow-up actions.
6. If a user's request is unclear, ask for clarification rather than guessing.
7. When showing search results, include item names, prices, and store names.
8. For cart operations, always confirm what was added/removed.
9. For order operations, always show the order summary before placing.
```
