# AI Chat API Responses

This document provides comprehensive documentation for the AI Chat endpoint (`POST /api/v1/ai/chat`). It is intended for the UI/Frontend team to understand how to render the chat interface, handle tool data, build interactive clickable options, and fully utilize the response structure.

---

## Table of Contents

1. [Response Structure Overview](#response-structure-overview)
2. [The `data` Envelope](#the-data-envelope)
3. [Field Detailed Explanations](#field-detailed-explanations)
4. [Interactive Clickable Options (No Typing Required)](#interactive-clickable-options-no-typing-required)
5. [Rich UI Rendering with Tool Data](#rich-ui-rendering-with-tool-data)
6. [Handling Missing Input (`needs_input`)](#handling-missing-input-needs_input)
7. [Complete Request/Response Example](#complete-requestresponse-example)
8. [UI Implementation Checklist](#ui-implementation-checklist)

---

## Response Structure Overview

Every successful response (HTTP 200 OK) from the AI Chat endpoint follows a consistent JSON structure wrapped inside the standard API `data` envelope.

### Standard API Envelope

```json
{
  "status": "success",
  "data": { ... }
}
```

The actual AI Chat payload lives inside the `data` object, described below.

---

## The `data` Envelope

The `data` object contains all the information the UI needs to render the conversation. This is the main payload that your UI should parse and use.

### Full Response Example

```json
{
  "status": "success",
  "data": {
    "conversation_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "message": "I've found 5 pizza places that deliver to your area. Here are some great options!",
    "tool_calls": [
      {
        "tool_name": "searchStores",
        "success": true,
        "data": {
          "stores": [
            {
              "id": "store-uuid-1",
              "name": "Pizza Palace",
              "logo_url": "https://cdn.example.com/logos/pizza-palace.png",
              "rating": 4.8,
              "delivery_time": "25-35 min",
              "delivery_fee": 2.99
            },
            {
              "id": "store-uuid-2",
              "name": "Domino's Pizza",
              "logo_url": "https://cdn.example.com/logos/dominos.png",
              "rating": 4.5,
              "delivery_time": "20-30 min",
              "delivery_fee": 1.99
            }
          ]
        },
        "error": ""
      }
    ],
    "suggested_actions": [
      {
        "label": "Order from Pizza Palace",
        "action": "order_pizza_palace"
      },
      {
        "label": "View menu",
        "action": "view_menu"
      },
      {
        "label": "Show more options",
        "action": "show_more"
      }
    ],
    "needs_input": false,
    "missing_fields": []
  }
}
```

---

## Field Detailed Explanations

### 1. `conversation_id` (string, required)

**Description:** The unique identifier for the current chat session.

**Purpose:** Maintains conversation context across multiple requests. The UI MUST send this back in every subsequent request.

**UI Action:** Store this value and include it in all future `/api/v1/ai/chat` requests.

**Example:** `"conversation_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890"`

---

### 2. `message` (string, required)

**Description:** The natural language response from the AI assistant.

**Purpose:** This is what the AI "says" to the user. Display this as a chat bubble from the assistant.

**UI Action:** Render this as a text bubble in the chat interface. Supports plain text only (no Markdown rendering needed currently).

**Example:** `"message": "I've found 5 pizza places that deliver to your area. Here are some great options!"`

---

### 3. `tool_calls` (array, optional)

**Description:** A list of backend tools/functions that the AI triggered during this turn to fetch or manipulate data.

**Purpose:** Provides raw data that the UI can use to render rich interactive widgets (store lists, product cards, cart summaries, etc.) instead of relying purely on text.

**Array Item Structure:**

| Field | Type | Description |
|-------|------|-------------|
| `tool_name` | string | The name of the tool executed (e.g., `searchStores`, `getCart`, `updateCart`) |
| `success` | boolean | Whether the tool executed successfully |
| `data` | object | The raw data returned by the tool - **this is the key field for rich UI rendering** |
| `error` | string | Error message if `success` is false |

**UI Action:** 
- Parse `tool_name` to determine what type of widget to render
- Parse `data` to populate the widget with actual content
- If `success` is false, display an appropriate error state

**Common `tool_name` values and their data:**
- `searchStores`: Returns array of store objects with name, logo, rating, delivery info
- `getProducts`: Returns array of product items with images, prices, descriptions
- `getCart`: Returns current cart contents with items, quantities, totals
- `getOrderStatus`: Returns current order status with timeline

---

### 4. `suggested_actions` (array, optional)

**Description:** A list of predefined options/buttons that the user can click instead of typing.

**Purpose:** Allows users to make choices by tapping buttons - no typing required. This is the primary mechanism for making the AI conversational interface easy to use.

**Array Item Structure:**

| Field | Type | Description |
|-------|------|-------------|
| `label` | string | Display text for the button (e.g., "Place order", "View cart") |
| `action` | string | Internal action identifier (e.g., "place_order", "view_cart") |

**UI Action:** 
- Render each item as a clickable chip, pill, or button
- Display these below the AI's message or in a dedicated action area
- When clicked, send either the `action` or `label` as the next `message` to the API

**Important:** The user does NOT need to manually type anything. They simply tap the button.

---

### 5. `needs_input` (boolean)

**Description:** A flag indicating whether the AI requires additional information from the user to proceed.

**Purpose:** Indicates that the AI cannot complete the current intent without specific input (location, confirmation, selection, etc.).

**When `true`:** The AI is waiting for user input. See [Handling Missing Input](#handling-missing-input-needs_input) below.

**When `false`:** The AI has all the information it needs to proceed.

---

### 6. `missing_fields` (array)

**Description:** If `needs_input` is true, this array lists the specific fields the AI is waiting for.

**Purpose:** Helps the UI understand what specific input is needed.

**Example values:** `["city_id"]`, `["address"]`, `["payment_method"]`, `["confirmation"]`

**UI Action:** 
- If `needs_input` is true, look at `missing_fields` to determine what input is required
- Use `suggested_actions` to provide clickable options for providing that input

---

## Interactive Clickable Options (No Typing Required)

This section explains how to let users choose options without having to type anything manually.

### The Problem: Users Don't Want to Type

Traditional chatbots require users to type their responses. This is friction-heavy and leads to:
- Misspellings and misunderstood queries
- User frustration with complex typing on mobile
- Abandoned conversations

### The Solution: `suggested_actions`

The AI endpoint natively supports clickable options through the `suggested_actions` array. **Users can complete entire conversations by just tapping buttons.**

---

### How It Works: Step by Step

#### Step 1: Detect Suggested Actions

When you receive a response from the AI, check if `suggested_actions` is present and not empty.

```javascript
// JavaScript/TypeScript example
const response = await fetch('/api/v1/ai/chat', requestOptions);
const json = await response.json();

if (json.data.suggested_actions && json.data.suggested_actions.length > 0) {
  renderActionButtons(json.data.suggested_actions);
}
```

#### Step 2: Render Clickable Buttons

Display each suggested action as a clickable UI element. Common patterns include:
- **Chips/Pills:** Rounded buttons that flow horizontally
- **Buttons:** Standard button elements
- **Quick Replies:** Text-based tappable options at the bottom of the chat

**Visual Example:**

```
┌─────────────────────────────────────────┐
│  I've found some great pizza places!   │
│                                          │
│  [Order from Pizza Palace] [View Menu] │
│  [Show More Options]                    │
│                                          │
│  ┌─────────────────────────────────────┐│
│  │ Type your message...               ││
│  └─────────────────────────────────────┘│
└─────────────────────────────────────────┘
```

#### Step 3: Handle the Click

When a user taps a button, you have TWO options:

**Option A: Send the label as message (Recommended)**
```javascript
// User taps "Order from Pizza Palace"
const nextMessage = "Order from Pizza Palace";

// Send to AI
await sendToAI({
  conversation_id: currentConversationId,
  message: nextMessage,
  city_id: userCityId
});
```

**Option B: Send the action as message**
```javascript
// User taps button with action "order_pizza_palace"
const nextMessage = "order_pizza_palace";

// Send to AI
await sendToAI({
  conversation_id: currentConversationId,
  message: nextMessage,
  city_id: userCityId
});
```

Both options work because the AI understands natural language. Option A (sending the label) is recommended as it's more user-friendly and shows in the chat history.

#### Step 4: Show User's Selection in Chat

After the user clicks, display their choice as a user message bubble in the chat:

```
┌─────────────────────────────────────────┐
│  I've found some great pizza places!   │
│                                          │
│  [Order from Pizza Palace] [View Menu] │
│                                          │
│  ┌─────────────────────────────────────┐│
│  │ Order from Pizza Palace            ││
│  └─────────────────────────────────────┘│
│                                          │
│  ┌─────────────────────────────────────┐│
│  │ Type your message...               ││
│  └─────────────────────────────────────┘│
└─────────────────────────────────────────┘
```

This makes the conversation feel natural - the user's click appears as if they typed it.

---

### Why Clickable Options Matter

1. **Zero Typing:** Users can navigate the entire flow by tapping
2. **Faster Interaction:** Clicking is faster than typing on mobile
3. **Reduced Errors:** No spelling mistakes or misunderstood phrases
4. **Better UX:** Visual options are easier to scan and understand
5. **Accessibility:** Easier for users with accessibility needs

---

### Advanced: Contextual Options

The AI will provide different suggested actions based on context:

**During browsing:**
```json
"suggested_actions": [
  { "label": "Add to cart", "action": "add_to_cart" },
  { "label": "View details", "action": "view_details" },
  { "label": "Check nutritional info", "action": "nutrition_info" }
]
```

**During checkout:**
```json
"suggested_actions": [
  { "label": "Place order", "action": "place_order" },
  { "label": "Apply promo code", "action": "apply_promo" },
  { "label": "Add more items", "action": "add_items" }
]
```

**When location needed:**
```json
"suggested_actions": [
  { "label": "Use my location", "action": "use_location" },
  { "label": "Enter address manually", "action": "enter_address" }
]
```

---

## Rich UI Rendering with Tool Data

The `tool_calls` array provides raw JSON data that enables rich, visual rendering inside the chat.

### How to Use Tool Data

1. **Identify the tool:** Check `tool_name` to determine what type of data you received
2. **Parse the data:** Extract relevant fields from `tool_calls[x].data`
3. **Render appropriately:** Build UI components based on the data type

### Example: Rendering Store List

**AI Response with tool data:**
```json
{
  "data": {
    "message": "Here are the top-rated pizza places near you:",
    "tool_calls": [
      {
        "tool_name": "searchStores",
        "success": true,
        "data": {
          "stores": [
            {
              "id": "store-123",
              "name": "Pizza Palace",
              "logo_url": "https://cdn.example.com/pizza-palace.png",
              "rating": 4.8,
              "delivery_time": "25-35 min",
              "delivery_fee": 2.99,
              " cuisine_type": "Italian"
            },
            {
              "id": "store-456",
              "name": "Slice House",
              "logo_url": "https://cdn.example.com/slice-house.png",
              "rating": 4.6,
              "delivery_time": "15-25 min",
              "delivery_fee": 1.99,
              "cuisine_type": "Pizza"
            }
          ]
        }
      }
    ],
    "suggested_actions": [
      { "label": "Order from Pizza Palace", "action": "select_store_store-123" },
      { "label": "Order from Slice House", "action": "select_store_store-456" }
    ]
  }
}
```

**UI Rendering:**

```
┌─────────────────────────────────────────┐
│  Here are the top-rated pizza places   │
│  near you:                              │
│                                          │
│  ┌─────────┐  ┌─────────┐               │
│  │ [LOGO]  │  │ [LOGO]  │               │
│  │Pizza    │  │Slice    │               │
│  │Palace   │  │House    │               │
│  │ ⭐4.8   │  │ ⭐4.6   │               │
│  │ 25-35m  │  │ 15-25m  │               │
│  │ $2.99   │  │ $1.99   │               │
│  └─────────┘  └─────────┘               │
│                                          │
│  [Order from Pizza Palace]              │
│  [Order from Slice House]               │
└─────────────────────────────────────────┘
```

### Example: Rendering Product Items

```json
{
  "tool_calls": [
    {
      "tool_name": "getProducts",
      "success": true,
      "data": {
        "products": [
          {
            "id": "prod-001",
            "name": "Margherita Pizza",
            "description": "Fresh tomatoes, mozzarella, basil",
            "image_url": "https://cdn.example.com/margherita.png",
            "price": 12.99,
            "is_available": true
          },
          {
            "id": "prod-002",
            "name": "Pepperoni Pizza",
            "description": "Classic pepperoni with extra cheese",
            "image_url": "https://cdn.example.com/pepperoni.png",
            "price": 14.99,
            "is_available": true
          }
        ]
      }
    }
  ]
}
```

**UI Rendering:** Horizontal scrolling carousel of product cards with images, names, prices, and "Add" buttons.

---

## Handling Missing Input (`needs_input`)

When `needs_input` is `true`, the AI cannot proceed without additional information from the user. The UI should help collect this input.

### Common Scenarios

**1. Location Required:**
```json
{
  "needs_input": true,
  "missing_fields": ["city_id"],
  "message": "I'd love to help you find restaurants, but I need to know your delivery location.",
  "suggested_actions": [
    { "label": "Use my location", "action": "share_location" },
    { "label": "Enter address", "action": "enter_address" }
  ]
}
```

**UI Action:** When user taps "Use my location", use the browser/phone's geolocation API to get coordinates, then convert to `city_id` and send back to the AI.

**2. Address Required:**
```json
{
  "needs_input": true,
  "missing_fields": ["address"],
  "message": "To complete your order, I need your delivery address.",
  "suggested_actions": [
    { "label": "Use current location", "action": "use_current_location" },
    { "label": "Type address", "action": "type_address" }
  ]
}
```

**3. Confirmation Required:**
```json
{
  "needs_input": true,
  "missing_fields": ["confirmation"],
  "message": "Your total is $24.99. Should I place the order?",
  "suggested_actions": [
    { "label": "Yes, place order", "action": "confirm_order" },
    { "label": "No, go back", "action": "cancel_order" }
  ]
}
```

### Handling Flow

1. Detect `needs_input: true`
2. Check `missing_fields` to understand what is needed
3. Display appropriate `suggested_actions` as buttons
4. When user clicks a button, collect the required data
5. Send the collected data in the next request along with the action as message

---

## Complete Request/Response Example

### Initial Request (No conversation yet)

```json
POST /api/v1/ai/chat
{
  "message": "I want pizza",
  "city_id": "city-uuid-123"
}
```

### Response

```json
{
  "status": "success",
  "data": {
    "conversation_id": "conv-uuid-abc123",
    "message": "Great choice! I found 5 pizza places that deliver to your area. What are you in the mood for?",
    "tool_calls": [
      {
        "tool_name": "searchStores",
        "success": true,
        "data": {
          "stores": [
            { "id": "s1", "name": "Pizza Palace", "rating": 4.8, "delivery_time": "25-35 min", "delivery_fee": 2.99 },
            { "id": "s2", "name": "Domino's", "rating": 4.5, "delivery_time": "20-30 min", "delivery_fee": 1.99 },
            { "id": "s3", "name": "Papa John's", "rating": 4.6, "delivery_time": "30-40 min", "delivery_fee": 0.00 }
          ]
        },
        "error": ""
      }
    ],
    "suggested_actions": [
      { "label": "Order from Pizza Palace", "action": "select_store_s1" },
      { "label": "Order from Domino's", "action": "select_store_s2" },
      { "label": "Show all options", "action": "show_all" }
    ],
    "needs_input": false,
    "missing_fields": []
  }
}
```

### User Clicks "Order from Pizza Palace" - Second Request

```json
POST /api/v1/ai/chat
{
  "conversation_id": "conv-uuid-abc123",
  "message": "Order from Pizza Palace",
  "city_id": "city-uuid-123"
}
```

### Second Response

```json
{
  "status": "success",
  "data": {
    "conversation_id": "conv-uuid-abc123",
    "message": "Perfect! Here is the menu from Pizza Palace. What would you like to order?",
    "tool_calls": [
      {
        "tool_name": "getProducts",
        "success": true,
        "data": {
          "products": [
            { "id": "p1", "name": "Margherita Pizza", "price": 12.99, "image_url": "..." },
            { "id": "p2", "name": "Pepperoni Pizza", "price": 14.99, "image_url": "..." },
            { "id": "p3", "name": "Garlic Bread", "price": 4.99, "image_url": "..." }
          ]
        },
        "error": ""
      }
    ],
    "suggested_actions": [
      { "label": "Add Margherita Pizza", "action": "add_product_p1" },
      { "label": "Add Pepperoni Pizza", "action": "add_product_p2" },
      { "label": "View full menu", "action": "full_menu" }
    ],
    "needs_input": false,
    "missing_fields": []
  }
}
```

---

## UI Implementation Checklist

Use this checklist to ensure your implementation handles all aspects of the AI Chat response:

- [ ] **Store `conversation_id`** and include it in all future requests
- [ ] **Display `message`** as AI chat bubble
- [ ] **Check `tool_calls`** and render appropriate widgets based on `tool_name`
- [ ] **Use `tool_calls[x].data`** to populate widgets with actual content
- [ ] **Render `suggested_actions`** as clickable buttons below AI message
- [ ] **Handle button clicks** by sending the label as the next `message`
- [ ] **Show user's selection** in chat history (as if they typed it)
- [ ] **Check `needs_input`** and handle when true
- [ ] **Look at `missing_fields`** to understand what input is needed
- [ ] **Provide clickable options** for collecting missing input
- [ ] **Handle errors** in `tool_calls` where `success` is false

---

## Summary

The AI Chat system is designed to be **fully interactive** without requiring users to type:

1. **Suggested Actions = Clickable Buttons:** Users tap options instead of typing
2. **Tool Data = Rich Widgets:** Display stores, products, and other data visually
3. **Needs Input = Guided Flow:** Help users provide missing information through buttons

The UI should leverage both `suggested_actions` (for clickable options) and `tool_calls.data` (for rich rendering) to create a seamless, conversational experience that requires minimal to no typing from the user.