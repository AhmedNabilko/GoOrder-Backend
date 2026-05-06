# Tasks: AI Tool Orchestration Service

**Input**: Design documents from `/specs/008-ai-orchestration/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/api.md, quickstart.md

**Tests**: Not explicitly requested in the feature specification. Test tasks are omitted.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Module root**: `internal/modules/ai/`
- **Config extension**: `internal/config/config.go`
- **Existing services**: `internal/modules/{module}/service/`
- **Routes registration**: `internal/modules/ai/routes.go`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create the AI module directory structure and install new dependencies

- [X] T001 Create AI module directory structure per plan.md: `internal/modules/ai/dto/`, `internal/modules/ai/handlers/`, `internal/modules/ai/service/`, `internal/modules/ai/tools/`
- [X] T002 Install new Go dependencies: `github.com/openai/openai-go` and `github.com/sony/gobreaker` via `go get`
- [X] T003 [P] Add AI environment variables to `.env.example`: `AI_PROVIDER`, `AI_API_KEY`, `AI_MODEL`, `AI_MAX_TOKENS`, `AI_TEMPERATURE`, `AI_SESSION_TTL`, `AI_MAX_MESSAGES`, `AI_TOOL_TIMEOUT`, `AI_RATE_LIMIT`, `AI_IDEMPOTENCY_TTL`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core types, configuration, interfaces, and infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T004 Add `AIConfig` struct to `internal/config/config.go` with fields: Provider, APIKey, Model, MaxTokens, Temperature, SystemPrompt, SessionTTL, MaxMessages, ToolTimeout, RateLimit, IdempotencyTTL. Parse from environment variables using Viper.
- [X] T005 [P] Create DTO types in `internal/modules/ai/dto/chat_request.go`: `ChatRequest` struct with `conversation_id`, `message`, `idempotency_key` fields and validation tags per data-model.md
- [X] T006 [P] Create DTO types in `internal/modules/ai/dto/chat_response.go`: `ChatResponse`, `ToolCallResult`, `SuggestedAction` structs per data-model.md
- [X] T007 [P] Create tool interface and base types in `internal/modules/ai/tools/tool.go`: `Tool` struct, `ToolHandler` function type, `ToolCategory` constants (discovery, location, cart, ordering), `ToolCallInput`, `ToolCallOutput`, `ToolCallRecord`, `ToolCallStatus`, `RetryPolicy` types per data-model.md
- [X] T008 [P] Create session model types in `internal/modules/ai/service/session_store.go`: `ConversationSession`, `SessionMessage`, `PendingIntent` structs and `SessionStore` interface with `Load`, `Save`, `Delete` methods. Implement Redis-backed `RedisSessionStore` using `ai:session:{userID}:{conversationID}` key pattern with configurable TTL and sliding window (max 20 messages) per data-model.md
- [X] T009 Create tool registry in `internal/modules/ai/tools/registry.go`: `Registry` struct with `Register(tool *Tool) error`, `Get(name string) (*Tool, error)`, `List() []*Tool`, `GetOpenAITools()` (converts registered tools to OpenAI function definitions) methods. Validate uniqueness, non-empty description, valid schema, non-nil handler, and timeout bounds on registration.
- [X] T010 Create LLM client abstraction in `internal/modules/ai/service/llm_client.go`: `LLMClient` interface with `ChatCompletion(ctx, messages, tools) (LLMResponse, error)` method. Implement `OpenAIClient` using `github.com/openai/openai-go` SDK with circuit breaker wrapping (`github.com/sony/gobreaker`). Include tool_choice support and system prompt injection per research.md.
- [X] T011 Create idempotency manager in `internal/modules/ai/service/idempotency.go`: `IdempotencyStore` interface and Redis implementation using `ai:idempotency:{key}` with configurable TTL (default 5m). Methods: `Get(key) (*ChatResponse, error)`, `Set(key, response) error`.
- [X] T012 Create core orchestrator engine in `internal/modules/ai/service/orchestrator.go`: `Orchestrator` struct that wires together `SessionStore`, `LLMClient`, `Registry`, and `IdempotencyStore`. Implement `ProcessMessage(ctx, userID, request) (*ChatResponse, error)` with the tool loop: build messages → send to LLM → if tool_calls, execute each tool via registry → append results → re-send to LLM → return final response. Handle pending intents/slot filling, session creation, and structured error responses per contracts/api.md.
- [X] T013 Create HTTP handler in `internal/modules/ai/handlers/chat_handler.go`: `ChatHandler` struct with `HandleChat(c *fiber.Ctx) error` method. Parse `ChatRequest`, extract userID from JWT context, check idempotency, call `Orchestrator.ProcessMessage`, format `ChatResponse` using standard `responses.OK`/`responses.Error` helpers.
- [X] T014 Create route registration in `internal/modules/ai/routes.go`: `RegisterRoutes` function that sets up `POST /api/v1/ai/chat` with JWT auth middleware and rate limiter (10 req/min). Wire handler with orchestrator, session store, LLM client, registry, and idempotency store. Register the route group in the main application.
- [X] T015 Register AI module routes in the main application entry point (e.g., `main.go` or router setup) by calling `ai.RegisterRoutes` with required dependencies (Redis client, config, domain service interfaces).

**Checkpoint**: Foundation ready — the full request pipeline (handler → orchestrator → LLM → tool execution → response) is wired. User story implementation (adding tools) can now begin.

---

## Phase 3: User Story 1 — Single-Intent Item Discovery (Priority: P1) 🎯 MVP

**Goal**: Customer sends a natural language message like "Show me pizza nearby" and receives structured search results from existing domain services.

**Independent Test**: Send a search message via `POST /api/v1/ai/chat` and verify the response contains structured item/store results with prices and store names.

### Implementation for User Story 1

- [X] T016 [P] [US1] Implement `searchItems` tool in `internal/modules/ai/tools/discovery_tools.go`: Create `NewSearchItemsTool(menuSvc)` that wraps `PublicMenuService.List()` with keyword parameter extraction. Define JSON schema for input parameters (query string, optional category, optional sort_by). Return structured item results (id, name, price, store_name, image_url).
- [X] T017 [P] [US1] Implement `searchStores` tool in `internal/modules/ai/tools/discovery_tools.go`: Create `NewSearchStoresTool(storeSvc)` that wraps `PublicStoreService.ListStores()` with location/category filter parameters. Return structured store results (id, name, rating, delivery_fee, is_open).
- [X] T018 [P] [US1] Implement `getItemDetails` tool in `internal/modules/ai/tools/discovery_tools.go`: Create `NewGetItemDetailsTool(menuSvc)` that wraps `PublicMenuService.GetByID()` with item_id parameter. Return full item details.
- [X] T019 [P] [US1] Implement `getStoreDetails` tool in `internal/modules/ai/tools/discovery_tools.go`: Create `NewGetStoreDetailsTool(storeSvc)` that wraps `PublicStoreService.GetStoreByID()` with store_id parameter. Return full store details.
- [X] T020 [P] [US1] Implement `getStoreByCategory` tool in `internal/modules/ai/tools/discovery_tools.go`: Create `NewGetStoreByCategoryTool(storeSvc)` that wraps `PublicStoreService.ListStores()` with category_id filter.
- [X] T021 [US1] Register all discovery tools in `internal/modules/ai/routes.go`: Add `searchItems`, `searchStores`, `getItemDetails`, `getStoreDetails`, `getStoreByCategory` to the tool registry during route initialization.

**Checkpoint**: At this point, the AI assistant can understand search queries in English and Arabic, execute item/store discovery tools, and return structured results. User Story 1 is fully functional and testable independently.

---

## Phase 4: User Story 2 — Multi-Step Conversation with Slot Filling (Priority: P1)

**Goal**: Customer sends a location-dependent query, system detects missing location, asks for it, remembers the original intent, and chains tools to deliver a complete answer once location is provided.

**Independent Test**: Send a location-dependent query without prior location context, verify the system asks for location (needs_input=true, missing_fields=["location"]), then provide a location and verify the system continues the original flow with chained tool results.

### Implementation for User Story 2

- [X] T022 [P] [US2] Implement `requestLocation` tool in `internal/modules/ai/tools/location_tools.go`: Create `NewRequestLocationTool()` — a special tool that returns a clarification response asking the user for their location. Sets `needs_input: true` and `missing_fields: ["location"]` on the response. No domain service call needed.
- [X] T023 [P] [US2] Implement `getUserAddresses` tool in `internal/modules/ai/tools/location_tools.go`: Create `NewGetUserAddressesTool(userSvc)` that wraps `UserService.GetAddresses()` with user_id parameter. Return list of saved addresses (id, label, city, full_address).
- [X] T024 [P] [US2] Implement `getAvailableCities` tool in `internal/modules/ai/tools/location_tools.go`: Create `NewGetAvailableCitiesTool(citySvc)` that wraps `CityService.ListCities()`. Return list of available cities.
- [X] T025 [P] [US2] Implement `searchCity` tool in `internal/modules/ai/tools/location_tools.go`: Create `NewSearchCityTool(citySvc)` that wraps `CityService.ListCities()` with name filter parameter.
- [X] T026 [P] [US2] Implement `checkLocationAvailability` tool in `internal/modules/ai/tools/location_tools.go`: Create `NewCheckLocationAvailabilityTool(citySvc)` that wraps `CityService.DeliveryCheck()` with city/area parameters. Return availability status.
- [X] T027 [US2] Register all location tools in `internal/modules/ai/routes.go`: Add `requestLocation`, `getUserAddresses`, `getAvailableCities`, `searchCity`, `checkLocationAvailability` to the tool registry.
- [X] T028 [US2] Enhance orchestrator slot-filling logic in `internal/modules/ai/service/orchestrator.go`: Ensure `PendingIntent` is correctly stored/restored when the LLM identifies missing fields (e.g., location). When the user provides the missing field in a follow-up message, the orchestrator must resume the original intent with the newly collected data and chain the subsequent tool calls.

**Checkpoint**: At this point, the AI assistant can handle multi-step conversations that require location context. It asks for missing information, remembers the original intent, and chains tool calls to deliver complete answers. User Stories 1 AND 2 are both functional.

---

## Phase 5: User Story 3 — Cart and Order Operations (Priority: P2)

**Goal**: Customer manages cart and places orders through natural language: add/remove items, check cart total, place orders with address and payment method selection.

**Independent Test**: Add items to cart via natural language, verify cart state, remove items, and place an order — all through the chat interface.

### Implementation for User Story 3

- [X] T029 [P] [US3] Implement `getCart` tool in `internal/modules/ai/tools/cart_tools.go`: Create `NewGetCartTool(cartSvc)` that wraps `CartService.GetCart()` with user_id parameter. Return cart contents (items, quantities, prices, total).
- [X] T030 [P] [US3] Implement `updateCart` tool in `internal/modules/ai/tools/cart_tools.go`: Create `NewUpdateCartTool(cartSvc)` that wraps `CartService.AddItem/RemoveItem/UpdateItem/ClearCart()`. Accept `action` parameter (add, remove, update_quantity, clear) plus item_id, quantity. Validate action type before delegating to the appropriate CartService method.
- [X] T031 [US3] Register cart tools in `internal/modules/ai/routes.go`: Add `getCart`, `updateCart` to the tool registry.
- [X] T032 [P] [US3] Implement `makeOrder` tool in `internal/modules/ai/tools/order_tools.go`: Create `NewMakeOrderTool(orderSvc)` that wraps `OrderService.PlaceOrderFromCart()` with address_id and payment_method parameters. Return order confirmation (order_id, estimated_delivery_time, total).
- [X] T033 [P] [US3] Implement `cancelOrder` tool in `internal/modules/ai/tools/order_tools.go`: Create `NewCancelOrderTool(orderSvc)` that wraps `OrderService.CancelOrder()` with order_id parameter. Check cancellation eligibility (time/status) and return result or reason for denial.
- [X] T034 [US3] Register order tools in `internal/modules/ai/routes.go`: Add `makeOrder`, `cancelOrder` to the tool registry.

**Checkpoint**: At this point, the AI assistant can handle full transactional flows — search, add to cart, and place orders — entirely through natural language. User Stories 1, 2, AND 3 are functional.

---

## Phase 6: User Story 4 — Store and Offer Discovery (Priority: P2)

**Goal**: Customer explores stores and promotions through natural language: find stores by location/category, check current offers, get personalized suggestions.

**Independent Test**: Query stores by location/category and verify structured store information (hours, delivery fee, offers) is returned.

### Implementation for User Story 4

- [ ] T035 [P] [US4] Implement `getStoreOffers` tool in `internal/modules/ai/tools/discovery_tools.go`: Create `NewGetStoreOffersTool(offerSvc)` that wraps `OfferService.ListActivePublicOffers()` with store_id filter. Return active promotions and deals for the specified store.
- [ ] T036 [P] [US4] Implement `suggestOffers` tool in `internal/modules/ai/tools/discovery_tools.go`: Create `NewSuggestOffersTool(offerSvc)` that wraps `OfferService.ListActivePublicOffers()` with user context (preferences, past orders if available). Return personalized offer recommendations.
- [ ] T037 [US4] Register offer discovery tools in `internal/modules/ai/routes.go`: Add `getStoreOffers`, `suggestOffers` to the tool registry.

**Checkpoint**: At this point, the AI assistant can help customers discover stores, browse offers, and get personalized suggestions. User Stories 1–4 are functional.

---

## Phase 7: User Story 5 — Order Status Tracking (Priority: P3)

**Goal**: Customer checks order status through natural language: "Where is my order?", handles single and multiple active orders.

**Independent Test**: Place a test order, then query its status via natural language and verify a human-readable status update is returned.

### Implementation for User Story 5

- [ ] T038 [US5] Implement `getOrderStatus` tool in `internal/modules/ai/tools/order_tools.go`: Create `NewGetOrderStatusTool(orderSvc)` that wraps `OrderService.GetOrderByID()` with order_id parameter. Return current status, estimated delivery time, and human-readable status description. Handle the case where user has multiple active orders by listing them for disambiguation.
- [ ] T039 [US5] Register `getOrderStatus` tool in `internal/modules/ai/routes.go`.

**Checkpoint**: At this point, the AI assistant supports full lifecycle interactions: search → cart → order → track status. User Stories 1–5 are functional.

---

## Phase 8: User Story 6 — Extensible Tool Addition (Priority: P3)

**Goal**: Platform developers can add new tools by defining schema + handler and registering — zero changes to core orchestration code.

**Independent Test**: Add a mock tool to the registry and verify the orchestrator discovers, selects, and executes it without any code changes to the core engine.

### Implementation for User Story 6

- [ ] T040 [US6] Validate extensibility of `internal/modules/ai/tools/registry.go`: Ensure `Register` validates tool schema completeness (name, description, parameters, handler, timeout). Confirm registration rejection with clear error messages for invalid tools (missing fields, duplicate names, nil handler). Verify that `GetOpenAITools()` automatically includes newly registered tools in the LLM function definitions.
- [ ] T041 [US6] Add developer documentation for tool creation in `specs/008-ai-orchestration/quickstart.md`: Update the "Adding a New Tool" section with a complete, working example including JSON schema definition, handler implementation, service injection, and registration — referencing actual code paths.

**Checkpoint**: The tool registry is validated for extensibility. New tools can be added by developers in under 30 minutes with zero changes to orchestration code.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] T042 [P] Add structured logging for all tool invocations in `internal/modules/ai/service/orchestrator.go`: Log user ID, conversation ID, tool name, execution time, success/failure using zerolog per FR-017.
- [ ] T043 [P] Add circuit breaker wrapping for domain service calls in tool handlers across `internal/modules/ai/tools/*.go`: Use `sony/gobreaker` with configurable thresholds (3 failures → open, 10s half-open) per research.md section 4.
- [ ] T044 [P] Implement graceful degradation in `internal/modules/ai/service/orchestrator.go`: When LLM is unavailable (circuit breaker open), return a best-effort fallback response with suggested UI actions (browse stores, try again) per contracts/api.md 503 response.
- [ ] T045 [P] Add AI-specific error codes to `internal/common/errors/`: Define `AI_LLM_UNAVAILABLE`, `AI_TOOL_TIMEOUT`, `AI_SESSION_EXPIRED`, `AI_RATE_LIMITED` error codes per research.md section 7.
- [ ] T046 Review and validate system prompt configuration in `internal/modules/ai/service/llm_client.go`: Ensure the default system prompt from contracts/api.md is used when `AI_SYSTEM_PROMPT` env var is not set. Validate bilingual response behavior (respond in user's language).
- [ ] T047 Run quickstart.md validation: Execute the quick test scenarios from quickstart.md against a running instance to verify end-to-end functionality.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Stories (Phase 3–8)**: All depend on Foundational phase completion
  - US1 (P1) and US2 (P1) can proceed in parallel after Phase 2
  - US3 (P2) and US4 (P2) can proceed in parallel after Phase 2 (or after US1/US2 if sequential)
  - US5 (P3) and US6 (P3) can proceed in parallel after Phase 2
- **Polish (Phase 9)**: Depends on all user stories being complete

### User Story Dependencies

- **US1** (Item Discovery): Can start after Phase 2 — No dependencies on other stories
- **US2** (Multi-Step Conversation): Can start after Phase 2 — Slot-filling logic in orchestrator is independent. May use US1 tools for chaining but US1 tools are registered in the same phase or before.
- **US3** (Cart & Orders): Can start after Phase 2 — Independent of US1/US2, uses different domain services
- **US4** (Store & Offer Discovery): Can start after Phase 2 — Independent, adds tools to same registry
- **US5** (Order Status): Can start after Phase 2 — Independent, adds `getOrderStatus` tool
- **US6** (Extensibility): Can start after Phase 2 — Validates existing registry, no new tools

### Within Each User Story

- Tools (models) can be implemented in parallel ([P] marked)
- Registration task depends on tool implementations
- Core implementation before integration

### Parallel Opportunities

- All Setup tasks T001–T003 can run in parallel
- Foundational tasks T005–T008 can run in parallel (all are type definitions)
- T009–T011 can run in parallel (registry, LLM client, idempotency are independent interfaces)
- T012 depends on T008–T011 (orchestrator wires them together)
- T013–T015 are sequential (handler → routes → main registration)
- Within US1: T016–T020 are all parallel (separate tool implementations)
- Within US2: T022–T026 are all parallel (separate tool implementations)
- Within US3: T029–T030 are parallel; T032–T033 are parallel
- Within US4: T035–T036 are parallel
- All Polish tasks T042–T046 can run in parallel

---

## Parallel Example: User Story 1

```bash
# Launch all discovery tools for User Story 1 together:
Task: T016 "Implement searchItems tool in internal/modules/ai/tools/discovery_tools.go"
Task: T017 "Implement searchStores tool in internal/modules/ai/tools/discovery_tools.go"
Task: T018 "Implement getItemDetails tool in internal/modules/ai/tools/discovery_tools.go"
Task: T019 "Implement getStoreDetails tool in internal/modules/ai/tools/discovery_tools.go"
Task: T020 "Implement getStoreByCategory tool in internal/modules/ai/tools/discovery_tools.go"

# Then register them:
Task: T021 "Register all discovery tools in internal/modules/ai/routes.go"
```

## Parallel Example: User Story 2

```bash
# Launch all location tools for User Story 2 together:
Task: T022 "Implement requestLocation tool in internal/modules/ai/tools/location_tools.go"
Task: T023 "Implement getUserAddresses tool in internal/modules/ai/tools/location_tools.go"
Task: T024 "Implement getAvailableCities tool in internal/modules/ai/tools/location_tools.go"
Task: T025 "Implement searchCity tool in internal/modules/ai/tools/location_tools.go"
Task: T026 "Implement checkLocationAvailability tool in internal/modules/ai/tools/location_tools.go"

# Then register and enhance slot filling:
Task: T027 "Register all location tools in internal/modules/ai/routes.go"
Task: T028 "Enhance orchestrator slot-filling logic in internal/modules/ai/service/orchestrator.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (T001–T003)
2. Complete Phase 2: Foundational (T004–T015) — CRITICAL, blocks all stories
3. Complete Phase 3: User Story 1 (T016–T021)
4. **STOP and VALIDATE**: Test US1 independently — send "Show me pizza nearby" and verify structured results
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add US1 (Item Discovery) → Test independently → Deploy/Demo (MVP!)
3. Add US2 (Multi-Step Conversation) → Test independently → Deploy/Demo
4. Add US3 (Cart & Orders) + US4 (Store & Offer Discovery) → Test → Deploy/Demo
5. Add US5 (Order Status) + US6 (Extensibility) → Test → Deploy/Demo
6. Polish (Phase 9) → Final validation → Production release

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: US1 (Item Discovery) + US4 (Store & Offer Discovery)
   - Developer B: US2 (Multi-Step Conversation) + US5 (Order Status)
   - Developer C: US3 (Cart & Orders) + US6 (Extensibility)
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- AI tools call service interfaces only — never repositories or raw DB
- No new database migrations needed — all state is Redis/in-memory
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
