package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/modules/ai/dto"
	"github.com/robaa12/goorder-backend/internal/modules/ai/tools"
)

// Orchestrator is the core engine that wires together the session store,
// LLM client, tool registry, and idempotency store.
// It is the single entry-point for processing an AI chat message.
type Orchestrator struct {
	sessions    SessionStore
	llm         LLMClient
	registry    *tools.Registry
	idempotency IdempotencyStore
	cfg         *config.AIConfig
}

// NewOrchestrator creates an Orchestrator with all required dependencies.
func NewOrchestrator(
	sessions SessionStore,
	llm LLMClient,
	registry *tools.Registry,
	idempotency IdempotencyStore,
	cfg *config.AIConfig,
) *Orchestrator {
	return &Orchestrator{
		sessions:    sessions,
		llm:         llm,
		registry:    registry,
		idempotency: idempotency,
		cfg:         cfg,
	}
}

// ProcessMessage is the main entry-point: it orchestrates the full tool-call loop
// for a single user message and returns a structured ChatResponse.
//
// Flow:
//  1. Check idempotency cache (if key provided).
//  2. Load or create the conversation session.
//  3. Build LLM messages (session history + new user message).
//  4. Call the LLM; if tool_calls returned → execute each tool → feed results back.
//  5. Return the final LLM text response as a ChatResponse.
//  6. Persist updated session and idempotency entry.
func (o *Orchestrator) ProcessMessage(ctx context.Context, userID, lang, cityID string, req *dto.ChatRequest) (*dto.ChatResponse, error) {
	// --- Idempotency check ---
	if req.IdempotencyKey != "" {
		if cached, err := o.idempotency.Get(ctx, req.IdempotencyKey); err == nil && cached != nil {
			log.Ctx(ctx).Debug().Str("idempotency_key", req.IdempotencyKey).Msg("ai: idempotency cache hit")
			return cached, nil
		}
	}

	// --- Session load/create ---
	conversationID := req.ConversationID
	if conversationID == "" {
		conversationID = uuid.New().String()
	}

	session, err := o.sessions.Load(ctx, userID, conversationID)
	if err != nil {
		return o.fallbackResponse(conversationID, lang, fmt.Errorf("session load: %w", err)), nil
	}
	if session == nil {
		now := time.Now().UTC()
		session = &ConversationSession{
			ConversationID: conversationID,
			UserID:         userID,
			Messages:       []SessionMessage{},
			CreatedAt:      now,
			UpdatedAt:      now,
		}
	}

	// --- Build LLM message list ---
	llmMessages := sessionToLLMMessages(session.Messages)

	// Inject pending intent contextualization
	if session.PendingIntent != nil {
		req.Message = fmt.Sprintf("Context: We were trying to %s (%s). The user just provided: %s. Please resume the operation with this new information.",
			session.PendingIntent.IntentName,
			session.PendingIntent.OriginalQuery,
			req.Message)
		// Clear pending intent since we've now received the follow-up
		session.PendingIntent = nil
	}

	llmMessages = append(llmMessages, LLMMessage{
		Role:    "user",
		Content: req.Message,
	})

	// --- Tool-call loop ---
	registeredTools := o.registry.List()
	toolSlice := make([]tools.Tool, 0, len(registeredTools))
	for _, t := range registeredTools {
		toolSlice = append(toolSlice, *t)
	}

	var toolCallResults []dto.ToolCallResult
	var finalContent string
	var needsInput bool
	var missingFields []string

	const maxIterations = 5 // safety cap on tool-call loops
	for i := 0; i < maxIterations; i++ {
		log.Ctx(ctx).Debug().Str("conversation_id", conversationID).Int("iteration", i+1).Msg("ai: tool-call loop iteration")

		llmResp, err := o.llm.ChatCompletion(ctx, llmMessages, toolSlice, lang, req.CityID)
		if err != nil {
			log.Ctx(ctx).Error().Err(err).Str("conversation_id", conversationID).Msg("ai: LLM call failed")
			return o.fallbackResponse(conversationID, lang, fmt.Errorf("llm completion: %w", err)), nil
		}

		// No tool calls → plain text response, exit loop.
		if len(llmResp.ToolCalls) == 0 {
			finalContent = llmResp.Content
			// Append assistant turn to history.
			llmMessages = append(llmMessages, LLMMessage{
				Role:    "assistant",
				Content: finalContent,
			})
			break
		}

		// Append assistant tool-call message to the thread.
		assistantMsg := LLMMessage{
			Role:      "assistant",
			ToolCalls: llmResp.ToolCalls,
		}
		llmMessages = append(llmMessages, assistantMsg)

		// Execute each tool and append results.
		for _, tc := range llmResp.ToolCalls {
			result := o.executeTool(ctx, userID, lang, cityID, conversationID, tc)
			toolCallResults = append(toolCallResults, result)

			// Detect if the tool explicitly requested missing input (e.g. requestLocation)
			var toolData struct {
				NeedsInput    bool     `json:"needs_input"`
				MissingFields []string `json:"missing_fields"`
			}
			if err := json.Unmarshal(result.Data, &toolData); err == nil && toolData.NeedsInput {
				needsInput = true
				missingFields = toolData.MissingFields
				session.PendingIntent = &PendingIntent{
					OriginalQuery: req.Message,
					IntentName:    tc.Function.Name,
					MissingFields: missingFields,
				}
			}

			// Encode the tool result as a JSON string for the LLM.
			resultContent := ""
			if result.Success {
				resultContent = string(result.Data)
			} else {
				resultContent = fmt.Sprintf(`{"error":%q}`, result.Error)
			}

			llmMessages = append(llmMessages, LLMMessage{
				Role:       "tool",
				Content:    resultContent,
				ToolCallID: tc.ID,
				Name:       tc.Function.Name,
			})
		}
	}

	if finalContent == "" {
		if len(toolCallResults) > 0 {
			if lang == "ar" {
				finalContent = "لقد قمت بتنفيذ طلبك. هل هناك أي شيء آخر تحتاجه؟"
			} else {
				finalContent = "I've processed your request. Is there anything else you need?"
			}
		} else {
			if lang == "ar" {
				finalContent = "واجهت مشكلة في معالجة طلبك."
			} else {
				finalContent = "I encountered an issue processing your request."
			}
		}
	}

	// --- Build ChatResponse ---
	resp := &dto.ChatResponse{
		ConversationID:   conversationID,
		Message:          finalContent,
		ToolCalls:        toolCallResults,
		NeedsInput:       needsInput,
		MissingFields:    missingFields,
		SuggestedActions: buildSuggestedActions(toolCallResults, needsInput, lang, cityID),
	}

	// --- Persist session ---
	session.Messages = llmMessagesToSession(llmMessages)
	if err := o.sessions.Save(ctx, session, o.cfg.SessionTTL); err != nil {
		log.Ctx(ctx).Warn().Err(err).Str("conversation_id", conversationID).Msg("ai: failed to save session (non-fatal)")
	}

	// --- Cache for idempotency ---
	if req.IdempotencyKey != "" {
		if err := o.idempotency.Set(ctx, req.IdempotencyKey, resp); err != nil {
			log.Ctx(ctx).Warn().Err(err).Msg("ai: failed to cache idempotency response (non-fatal)")
		}
	}

	return resp, nil
}

// executeTool runs a single tool call with timeout enforcement and structured error handling.
func (o *Orchestrator) executeTool(ctx context.Context, userID, lang, cityID, conversationID string, tc LLMToolCall) dto.ToolCallResult {
	start := time.Now()
	logger := log.Ctx(ctx).With().
		Str("conversation_id", conversationID).
		Str("tool_call_id", tc.ID).
		Str("tool", tc.Function.Name).
		Str("user_id", userID).
		Logger()

	tool, err := o.registry.Get(tc.Function.Name)
	if err != nil {
		logger.Error().Err(err).Msg("ai: tool lookup failed")
		return dto.ToolCallResult{
			ToolName: tc.Function.Name,
			Success:  false,
			Error:    fmt.Sprintf("tool not found: %s", tc.Function.Name),
		}
	}

	// Resolve timeout: use tool-specific if set, else global.
	timeout := tool.Timeout
	if timeout <= 0 {
		timeout = o.cfg.ToolTimeout
	}

	toolCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	input := tools.ToolCallInput{
		ToolCallID: tc.ID,
		Arguments:  json.RawMessage(tc.Function.Arguments),
		UserID:     userID,
		Lang:       lang,
		CityID:     cityID,
	}

	output, err := tool.Handler(toolCtx, input)
	duration := time.Since(start)

	if err != nil {
		logger.Error().
			Err(err).
			Dur("duration", duration).
			Msg("ai: tool execution failed")

		errMsg := err.Error()
		if toolCtx.Err() == context.DeadlineExceeded {
			errMsg = fmt.Sprintf("tool %s timed out after %s", tc.Function.Name, timeout)
		}
		return dto.ToolCallResult{
			ToolName: tc.Function.Name,
			Success:  false,
			Error:    errMsg,
		}
	}

	logger.Info().
		Dur("duration", duration).
		Msg("ai: tool executed successfully")

	return dto.ToolCallResult{
		ToolName: tc.Function.Name,
		Success:  output.Success,
		Data:     output.Data,
		Error:    output.Error,
	}
}

// fallbackResponse returns a structured error response when session infrastructure or LLM fails.
func (o *Orchestrator) fallbackResponse(conversationID string, lang string, err error) *dto.ChatResponse {
	log.Error().Err(err).Msg("ai: orchestrator infrastructure error, returning fallback")
	
	msg := "I'm having trouble processing your request right now. You can try browsing stores and items directly from the app. Please try again in a few moments."
	actions := []dto.SuggestedAction{
		{Label: "Browse stores", Action: "browse_stores"},
		{Label: "Try again", Action: "retry"},
	}

	if lang == "ar" {
		msg = "أواجه مشكلة في معالجة طلبك الآن. يمكنك محاولة تصفح المتاجر والعناصر مباشرة من التطبيق. يرجى المحاولة مرة أخرى بعد قليل."
		actions = []dto.SuggestedAction{
			{Label: "تصفح المتاجر", Action: "browse_stores"},
			{Label: "حاول مرة أخرى", Action: "retry"},
		}
	}

	return &dto.ChatResponse{
		ConversationID:   conversationID,
		Message:          msg,
		NeedsInput:       false,
		SuggestedActions: actions,
	}
}

// buildSuggestedActions generates simple UI hints based on what tools ran.
func buildSuggestedActions(results []dto.ToolCallResult, needsInput bool, lang string, cityID string) []dto.SuggestedAction {
	if needsInput {
		if lang == "ar" {
			return []dto.SuggestedAction{
				{Label: "مشاركة الموقع", Action: "share_location"},
			}
		}
		return []dto.SuggestedAction{
			{Label: "Share location", Action: "share_location"},
		}
	}
	if len(results) == 0 && cityID == "" {
		if lang == "ar" {
			return []dto.SuggestedAction{
				{Label: "اختر المدينة", Action: "choose_city"},
			}
		}
		return []dto.SuggestedAction{
			{Label: "Choose city", Action: "choose_city"},
		}
	}
	for _, r := range results {
		// If cities were fetched, provide them as options
		if r.ToolName == "getAvailableCities" && r.Success {
			var parsed struct {
				Cities []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"cities"`
			}
			if err := json.Unmarshal(r.Data, &parsed); err == nil && len(parsed.Cities) > 0 {
				actions := make([]dto.SuggestedAction, 0, len(parsed.Cities))
				for _, c := range parsed.Cities {
					actions = append(actions, dto.SuggestedAction{
						Label:  c.Name,
						Action: fmt.Sprintf("select_city_%s", c.ID),
					})
				}
				return actions
			}
		}
		// If cart update failed with variants missing, we could suggest viewing item
		if (r.ToolName == "updateCart" || r.ToolName == "getCart") && !r.Success {
			if strings.Contains(r.Error, "Missing required") {
				if lang == "ar" {
					return []dto.SuggestedAction{
						{Label: "اختر الإضافات", Action: "choose_options"},
					}
				}
				return []dto.SuggestedAction{
					{Label: "Choose options", Action: "choose_options"},
				}
			}
		}

		if strings.Contains(r.ToolName, "search") || strings.Contains(r.ToolName, "get") {
			if lang == "ar" {
				return []dto.SuggestedAction{
					{Label: "أضف للسلة", Action: "add_to_cart"},
					{Label: "عرض المزيد", Action: "see_more"},
				}
			}
			return []dto.SuggestedAction{
				{Label: "Add to cart", Action: "add_to_cart"},
				{Label: "See more results", Action: "see_more"},
			}
		}
		if strings.Contains(r.ToolName, "cart") || strings.Contains(r.ToolName, "Cart") {
			if lang == "ar" {
				return []dto.SuggestedAction{
					{Label: "إتمام الطلب", Action: "place_order"},
					{Label: "عرض السلة", Action: "view_cart"},
				}
			}
			return []dto.SuggestedAction{
				{Label: "Place order", Action: "place_order"},
				{Label: "View cart", Action: "view_cart"},
			}
		}
	}
	return nil
}

// --- Session ↔ LLMMessage conversion helpers ---

func sessionToLLMMessages(msgs []SessionMessage) []LLMMessage {
	out := make([]LLMMessage, 0, len(msgs))
	for _, m := range msgs {
		lm := LLMMessage{
			Role:       m.Role,
			Content:    m.Content,
			ToolCallID: m.ToolCallID,
			Name:       m.ToolName,
		}
		for _, tc := range m.ToolCalls {
			lm.ToolCalls = append(lm.ToolCalls, LLMToolCall{
				ID:   tc.ID,
				Type: tc.Type,
				Function: struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				}{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			})
		}
		out = append(out, lm)
	}
	return out
}

func llmMessagesToSession(msgs []LLMMessage) []SessionMessage {
	out := make([]SessionMessage, 0, len(msgs))
	for _, m := range msgs {
		sm := SessionMessage{
			Role:       m.Role,
			Content:    m.Content,
			ToolCallID: m.ToolCallID,
			ToolName:   m.Name,
		}
		for _, tc := range m.ToolCalls {
			sm.ToolCalls = append(sm.ToolCalls, ToolCallEntry{
				ID:   tc.ID,
				Type: tc.Type,
				Function: struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				}{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			})
		}
		out = append(out, sm)
	}
	return out
}
