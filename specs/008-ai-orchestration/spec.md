# Feature Specification: AI Tool Orchestration Service

**Feature Branch**: `008-ai-orchestration`  
**Created**: 2026-05-06  
**Status**: Draft  
**Input**: User description: "Create a production-ready AI orchestration module that allows clients to send natural language messages, understand user intent, select the correct internal tool(s), execute them, and return structured responses."

## Clarifications

### Session 2026-05-06

- Q: Need to lock session storage for conversation context. → B: Redis-backed shared store.
- Q: Auth between orchestrator and internal tool services. → B: API key/secret per service.
- Q: Error response format for tool failures and orchestration errors. → B: Structured error envelope with codes and message.
- Q: LLM unavailable handling strategy. → B: Best-effort fallback response.
- Q: Idempotency handling for message retries. → B: Idempotency key per message.
- Q: Tool-selection confidence handling. → B: Fixed threshold; ask user below threshold.

## User Scenarios & Testing _(mandatory)_

### User Story 1 - Single-Intent Item Discovery (Priority: P1)

A customer using the mobile app sends a natural language message such as "Show me pizza nearby" or "عاوز شاورما". The system understands the intent (search for food items), extracts relevant parameters (item type, implicit location requirement), selects the appropriate tool(s), executes them against existing domain services, and returns a structured response containing matching items/stores.

**Why this priority**: Item and store discovery is the most common use case for the AI layer. If users cannot find what they want through natural language, the entire feature has no value.

**Independent Test**: Can be fully tested by sending a search message and verifying the response contains structured item/store results from the underlying search services.

**Acceptance Scenarios**:

1. **Given** a customer sends the message "I want burgers", **When** the system processes the message, **Then** it selects the `searchItems` tool, extracts "burgers" as the search keyword, executes the search, and returns a structured response containing matching burger items with prices and store names.
2. **Given** a customer sends the message "أرخص بيتزا", **When** the system processes the message, **Then** it understands the Arabic intent (cheapest pizza), selects the `searchItems` tool with a price-sorting parameter, and returns results sorted by price ascending.
3. **Given** a customer sends a message with no recognizable intent (e.g., "asdfghjkl"), **When** the system processes the message, **Then** it returns a friendly clarification response asking the user to rephrase their request.

---

### User Story 2 - Multi-Step Conversation with Slot Filling (Priority: P1)

A customer sends a message that requires multiple pieces of information to fulfill. For example, "عاوز برجر قريب مني" (I want a burger near me) but the system doesn't have the user's location. The system identifies the missing information (location), asks the user for it, remembers the original intent, and once the location is provided, chains the necessary tools (check location availability → search stores → search items) to deliver a complete answer.

**Why this priority**: Most real-world queries require context that isn't provided upfront. Without slot filling and multi-step conversations, the system can only handle trivially simple requests.

**Independent Test**: Can be tested by sending a location-dependent query without prior location context, verifying the system asks for location, then providing a location and verifying the system continues the original flow.

**Acceptance Scenarios**:

1. **Given** a customer sends "I want burger near me" and their location is unknown, **When** the system processes the message, **Then** it identifies that location is missing, responds asking for the user's location, and stores the pending intent in session context.
2. **Given** the system has asked for the user's location and the user replies with a city name or address, **When** the system processes the reply, **Then** it checks delivery availability for that location, searches for stores and items matching the original query, and returns combined results.
3. **Given** a customer sends "What's in my cart?" followed by "Add another one of the first item", **When** the system processes the second message, **Then** it retrieves the cart context from the session, identifies the first item from the previous result, and adds one more of that item to the cart.

---

### User Story 3 - Cart and Order Operations via Natural Language (Priority: P2)

A customer manages their cart and places orders through natural language instead of traditional UI interactions. They can say "Add 2 large shawarma to my cart", "Remove the pizza from my cart", "What's my cart total?", or "Place my order to my home address using cash".

**Why this priority**: Cart and ordering are the core transactional flows. Supporting them through natural language elevates the AI layer from a search assistant to a full-service interface.

**Independent Test**: Can be tested by adding items to cart via natural language, verifying cart state, and placing an order — all through the chat interface.

**Acceptance Scenarios**:

1. **Given** a customer sends "Add 2 chicken shawarma to my cart", **When** the system processes the message, **Then** it selects the `updateCart` tool with action "add", searches for matching items, confirms the selection if ambiguous, and adds the items to the cart.
2. **Given** a customer sends "Place my order to home using cash", **When** the system processes the message, **Then** it retrieves the user's saved addresses, identifies the "home" address, selects "cash" as payment method, calls the `makeOrder` tool, and returns an order confirmation with order ID and estimated delivery time.
3. **Given** a customer sends "Cancel my last order", **When** the system processes the message, **Then** it retrieves the user's most recent order, checks if cancellation is allowed (time/status constraints), and either cancels the order or explains why it cannot be cancelled.

---

### User Story 4 - Store and Offer Discovery (Priority: P2)

A customer explores stores and their current promotions through natural language. They can ask "What stores deliver to Maadi?", "What offers does McDonald's have?", or "Show me restaurants open now".

**Why this priority**: Store and offer discovery drives user engagement and order volume. It's a high-value use case that complements item search.

**Independent Test**: Can be tested by querying stores by location/category and verifying structured store information (hours, delivery fee, offers) is returned.

**Acceptance Scenarios**:

1. **Given** a customer sends "What restaurants are open near me?", **When** the system processes the message and the user's location is known, **Then** it selects the `searchStores` tool filtered by the user's location and current availability, and returns a list of open stores with delivery fees and ratings.
2. **Given** a customer sends "Show me McDonald's offers", **When** the system processes the message, **Then** it identifies "McDonald's" as a store name, calls `getStoreOffers` for that store, and returns active promotions and deals.
3. **Given** a customer sends "Suggest something good for me", **When** the system processes the message, **Then** it calls the `suggestOffers` tool with the user's context (past orders, preferences), and returns personalized recommendations.

---

### User Story 5 - Order Status Tracking (Priority: P3)

A customer checks the status of their existing orders through natural language. They can ask "Where is my order?", "Is my order ready?", or "How long until delivery?".

**Why this priority**: Order tracking reduces customer anxiety and support tickets. It is a common post-order interaction that adds significant value.

**Independent Test**: Can be tested by placing a test order and then querying its status via natural language messages.

**Acceptance Scenarios**:

1. **Given** a customer sends "Where is my order?" and has one active order, **When** the system processes the message, **Then** it selects the `getOrderStatus` tool, retrieves the current status, and returns a human-readable status update (e.g., "Your order is being prepared and will be ready in approximately 15 minutes").
2. **Given** a customer sends "Where is my order?" and has multiple active orders, **When** the system processes the message, **Then** it lists the active orders with brief descriptions and asks the customer to specify which order they're asking about.

---

### User Story 6 - Extensible Tool Addition (Priority: P3)

A platform developer needs to add a new tool (e.g., "rateOrder" or "contactSupport") to the AI orchestration system. They define the tool's schema, implement the handler that calls the appropriate domain service, and register it — all without modifying any core orchestration code.

**Why this priority**: Extensibility is essential for long-term viability but is not user-facing. It ensures the system grows with the platform.

**Independent Test**: Can be tested by adding a new mock tool to the registry and verifying the orchestrator can discover, select, and execute it without code changes to the core engine.

**Acceptance Scenarios**:

1. **Given** a developer creates a new tool with a name, description, input/output schema, and handler function, **When** they register it with the tool registry, **Then** the AI orchestrator can select and invoke it when user intent matches the tool's description, without any changes to the orchestration logic.
2. **Given** a developer registers a tool with invalid schema (missing required fields), **When** they attempt to register it, **Then** the system rejects the registration with a clear validation error specifying what is missing.

---

### Edge Cases

- What happens when the AI provider (LLM service) is temporarily unavailable? The system must return a graceful degradation response rather than an error.
- LLM unavailability MUST trigger a best-effort fallback response to preserve user experience.
- What happens when a tool execution times out? The system must enforce per-tool timeouts and return a user-friendly timeout message.
- What happens when a user sends rapid successive messages? The system must handle concurrent requests for the same session safely without race conditions.
- What happens when a tool returns an unexpected error? The system must catch the error, log it with full context, and return a helpful fallback message to the user.
- What happens when a session expires or is not found? The system must create a new session transparently and inform the user that prior context may be unavailable.
- What happens when a user's message is ambiguous and matches multiple tools? The system must either chain them logically or ask the user to clarify.
- What happens when required domain services (store, cart, order) are down? The system must use a circuit breaker pattern to detect failures early and provide informative responses.

## Requirements _(mandatory)_

### Functional Requirements

- **FR-001**: System MUST receive natural language messages from authenticated users via a dedicated chat endpoint.
- **FR-002**: System MUST understand user intent from natural language in both English and Arabic.
- **FR-003**: System MUST extract structured parameters (item names, quantities, locations, store names, order IDs) from free-text messages.
- **FR-004**: System MUST maintain a registry of available tools with their names, descriptions, input schemas, output schemas, validation rules, timeouts, and retry policies.
- **FR-005**: System MUST select the appropriate tool(s) based on the parsed intent and extracted entities.
- **FR-006**: System MUST validate tool arguments against the tool's defined input schema before execution.
- **FR-007**: System MUST execute tools by calling existing domain services only — the AI layer MUST NOT access the database directly.
- **FR-008**: System MUST support sequential multi-tool chaining where the output of one tool feeds into the input of the next.
- **FR-009**: System MUST maintain session context per user conversation, including previous messages, tool outputs, and pending slot-filling state.
- **FR-010**: System MUST detect when required information is missing and ask the user for clarification before proceeding.
- **FR-010a**: System MUST use a fixed tool-selection confidence threshold and ask the user to clarify when confidence is below threshold.
- **FR-011**: System MUST return structured JSON responses containing the AI's message, tool call results, suggested actions, and whether additional user input is required.
- **FR-011a**: Error responses MUST use a structured envelope with machine-readable error codes and human-readable messages.
- **FR-012**: System MUST support adding new tools without modifying core orchestration logic (plugin architecture).
- **FR-013**: System MUST enforce per-tool timeout limits and retry policies.
- **FR-014**: System MUST handle tool execution failures gracefully, returning user-friendly error messages and logging full error details.
- **FR-015**: System MUST support the following tool categories:
  - **Discovery**: searchItems, getItemDetails, searchStores, getStoreDetails, getStoreByCategory, getStoreOffers, suggestOffers
  - **Location**: requestLocation, getUserAddresses, getAvailableCities, searchCity, checkLocationAvailability
  - **Cart**: getCart, updateCart (add, remove, update quantity, clear)
  - **Ordering**: makeOrder, getOrderStatus, cancelOrder
- **FR-016**: System MUST rate-limit requests per user to prevent abuse.
- **FR-016a**: System MUST accept a client-provided idempotency key per message and deduplicate retries.
- **FR-017**: System MUST log all tool invocations with structured context (user ID, conversation ID, tool name, execution time, success/failure).
- **FR-018**: System MUST support circuit breaker patterns for downstream service calls to prevent cascading failures.
- **FR-019**: System MUST recover gracefully from session loss — starting a new context without crashing.

### Key Entities

- **Conversation Session**: Represents an ongoing conversation between a user and the AI. Contains user ID, conversation ID, message history, pending intent state, slot-filling context, and timestamps.
- **Tool**: A registered capability that the AI can invoke. Defined by name, description, input schema, output schema, validation rules, timeout, retry policy, and handler function.
- **Tool Registry**: The central catalog of all available tools. Supports dynamic registration and lookup by name or capability.
- **Tool Call**: A single invocation of a tool, recording the tool name, input arguments, output result, execution duration, and status (success/failure/timeout).
- **Agent Request**: An incoming user message with user ID, conversation ID, and message text.
- **Agent Response**: The structured output containing the AI's textual response, tool call results, suggested user actions, missing field indicators, and context metadata.
- **Execution Plan**: An ordered sequence of tool calls that the agent determines are necessary to fulfill a user's request. May include conditional branches (e.g., "if location missing, request location first").

## Success Criteria _(mandatory)_

### Measurable Outcomes

- **SC-001**: Users receive a meaningful response to natural language queries within 5 seconds, including tool execution time, for 95% of requests.
- **SC-002**: The system correctly identifies user intent and selects the appropriate tool(s) for at least 90% of test scenario messages across both English and Arabic.
- **SC-003**: Multi-step conversations (requiring slot filling) complete successfully within 3 conversational turns for 85% of common workflows (search with location, cart operations, order placement).
- **SC-004**: New tools can be added to the system by a developer in under 30 minutes, requiring changes only to the new tool's definition file and registration — zero changes to core orchestration code.
- **SC-005**: The system maintains 99.5% availability when downstream services are healthy, and degrades gracefully (returning informative messages) when any single downstream service is unavailable.
- **SC-006**: Automated test coverage reaches 80% or higher across the AI orchestration module, with dedicated tests for each tool, conversation flow, and error handling path.
- **SC-007**: Session context is preserved correctly across at least 20 consecutive messages within the same conversation without data loss or corruption.
- **SC-008**: The system handles at least 100 concurrent user conversations without performance degradation or session cross-contamination.

## Assumptions

- The LLM provider (e.g., OpenAI, Google Gemini, or similar) is available as an external service and will be called via API. The specific provider will be configurable.
- All existing domain services (store, cart, order, user, etc.) expose service-layer interfaces that the AI tools can call. No new database tables are needed for the domain data — only session/conversation storage.
- Authentication is handled by the existing auth middleware. The AI endpoint receives an authenticated user context.
- Arabic language support is handled by the LLM's native multilingual capabilities. No separate translation layer is needed for intent parsing.
- Session storage will use a Redis-backed shared store for conversation context. Sessions have a configurable TTL.
- Internal tool service calls are authenticated using API key/secret per service.
- Rate limiting for the AI endpoint will be stricter than standard API rate limits due to the higher computational cost of LLM calls.
- The system is designed for customer-facing use cases. Store owner and admin AI interactions are out of scope for this initial version.
