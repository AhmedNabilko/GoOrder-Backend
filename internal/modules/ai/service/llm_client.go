package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/rs/zerolog/log"
	"github.com/sony/gobreaker"

	"github.com/robaa12/goorder-backend/internal/config"
	"github.com/robaa12/goorder-backend/internal/modules/ai/tools"
)

// LLMMessage is a normalised message for passing to the LLM.
type LLMMessage struct {
	Role       string        `json:"role"`
	Content    string        `json:"content"`
	ToolCalls  []LLMToolCall `json:"tool_calls,omitempty"`
	ToolCallID string        `json:"tool_call_id,omitempty"` // for role="tool"
	Name       string        `json:"name,omitempty"`         // for role="tool"
}

// LLMToolCall is one tool_call entry returned by the LLM.
type LLMToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// LLMResponse is the parsed response from the LLM.
type LLMResponse struct {
	// Content is set when the LLM produces a plain-text reply.
	Content string
	// ToolCalls is set when the LLM requests one or more tool executions.
	ToolCalls []LLMToolCall
	// FinishReason is the LLM's stop reason ("stop", "tool_calls", etc.)
	FinishReason string
}

// LLMClient is the abstraction over the underlying LLM provider.
type LLMClient interface {
	ChatCompletion(ctx context.Context, messages []LLMMessage, availableTools []tools.Tool, lang string, cityID string) (LLMResponse, error)
}

const defaultSystemPrompt = `You are (Bsohula - English) / (بسـهولة - Arabic) AI assistant helping customers find food, manage their cart, and place orders.

Rules:
1. You MUST respond in the language the user prefers: {{LANG}}. If Arabic is requested, you MUST use Egyptian colloquial Arabic (عامية مصري).
2. When you need information that isn't provided (like location), ask politely.
3. Use the available tools to search for items, stores, manage the cart, and handle orders.
4. Never make up item names, prices, or store information — always use tool results.
5. Be concise and helpful. Suggest relevant follow-up actions.
6. If a user's request is unclear, ask for clarification rather than guessing.
7. When showing search results, include item names, prices, and store names.
8. For cart operations, always confirm what was added/removed.
9. For order operations, always show the order summary before placing.
10. If an item requires options (like size, crust, etc.), you MUST call the 'getItemDetails' tool first to see the available 'variants' and 'options' (with their 'id's and 'value_ids'). If you don't know the user's choice, ask them. Then, use the 'variants' and 'options' arrays in the 'updateCart' tool.
11. Use emojis to improve readability and make responses more engaging, especially when presenting lists such as items, stores, categories, options, or recommendations. Keep usage minimal, intentional, and consistent with a professional tone.

Context:
The user's current selected city ID is: {{CITY_ID}} (Use this when searching for stores unless the user explicitly asks for another city).`

// Provider base URL defaults.
const (
	defaultOpenAIBaseURL = "https://api.openai.com/v1/"
	defaultGeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta/openai/"
)

// OpenAIClient implements LLMClient using the official openai-go SDK,
// wrapped in a sony/gobreaker circuit breaker for resilience.
type OpenAIClient struct {
	client       openai.Client
	cfg          *config.AIConfig
	circBreaker  *gobreaker.CircuitBreaker
	systemPrompt string
	isDev        bool // true when running in development environment
}

// NewOpenAIClient creates an OpenAIClient configured for the provider set in AIConfig.
// It resolves the base URL in this priority:
//  1. cfg.BaseURL (explicit AI_BASE_URL env override)
//  2. Provider default ("openai" → api.openai.com, "gemini" → generativelanguage.googleapis.com)
//
// The breaker opens after 5 consecutive failures and enters half-open after 30s.
func NewOpenAIClient(cfg *config.AIConfig) *OpenAIClient {
	baseURL := resolveBaseURL(cfg)

	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
		option.WithBaseURL(baseURL),
		option.WithMaxRetries(0), // Disable automatic retries to fail fast and not burn quota
	}

	client := openai.NewClient(opts...)

	systemPrompt := cfg.SystemPrompt
	if systemPrompt == "" {
		systemPrompt = defaultSystemPrompt
	}

	isDev := strings.EqualFold(cfg.Environment, "development")

	cbSettings := gobreaker.Settings{
		Name:        fmt.Sprintf("%s-llm", cfg.Provider),
		MaxRequests: 1,
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= 5
		},
	}

	log.Info().
		Str("provider", cfg.Provider).
		Str("model", cfg.Model).
		Str("base_url", baseURL).
		Bool("dev_mode", isDev).
		Msg("ai: LLM client initialized")

	return &OpenAIClient{
		client:       client,
		cfg:          cfg,
		circBreaker:  gobreaker.NewCircuitBreaker(cbSettings),
		systemPrompt: systemPrompt,
		isDev:        isDev,
	}
}

// resolveBaseURL determines the final base URL for the LLM provider.
func resolveBaseURL(cfg *config.AIConfig) string {
	// Explicit override takes priority.
	if cfg.BaseURL != "" {
		return cfg.BaseURL
	}
	// Provider-specific defaults.
	switch strings.ToLower(cfg.Provider) {
	case "gemini":
		return defaultGeminiBaseURL
	default: // "openai" or any unrecognized provider
		return defaultOpenAIBaseURL
	}
}

// ChatCompletion sends a conversation to the LLM API and returns the model's response.
// It injects the system prompt, converts our types to the SDK types, and unwraps the response.
func (c *OpenAIClient) ChatCompletion(ctx context.Context, messages []LLMMessage, availableTools []tools.Tool, lang string, cityID string) (LLMResponse, error) {
	raw, err := c.circBreaker.Execute(func() (interface{}, error) {
		return c.chatCompletion(ctx, messages, availableTools, lang, cityID)
	})
	if err != nil {
		return LLMResponse{}, err
	}
	return raw.(LLMResponse), nil
}

func (c *OpenAIClient) chatCompletion(ctx context.Context, messages []LLMMessage, availableTools []tools.Tool, lang string, cityID string) (LLMResponse, error) {
	// Build the SDK message list, prepending the system prompt.
	params := openai.ChatCompletionNewParams{
		Model:       c.cfg.Model,
		MaxTokens:   openai.Int(int64(c.cfg.MaxTokens)),
		Temperature: openai.Float(c.cfg.Temperature),
	}

	// Dynamically inject language and city context into the system prompt.
	sysContent := c.systemPrompt
	langName := "English"
	if lang == "ar" {
		langName = "Arabic (عامية مصري)"
	}
	sysContent = strings.ReplaceAll(sysContent, "{{LANG}}", langName)
	
	if cityID != "" {
		sysContent = strings.ReplaceAll(sysContent, "{{CITY_ID}}", cityID)
	} else {
		// Remove the city context line if no city is provided
		sysContent = strings.ReplaceAll(sysContent, "\n- The user's current selected city ID is: {{CITY_ID}} (Use this when searching for stores unless the user explicitly asks for another city).", "")
	}

	// System message first.
	sdkMessages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(sysContent),
	}

	// Append conversation history.
	for _, m := range messages {
		switch m.Role {
		case "user":
			sdkMessages = append(sdkMessages, openai.UserMessage(m.Content))
		case "assistant":
			if len(m.ToolCalls) > 0 {
				sdkMessages = append(sdkMessages, buildAssistantToolCallMessage(m))
			} else {
				sdkMessages = append(sdkMessages, openai.AssistantMessage(m.Content))
			}
		case "tool":
			sdkMessages = append(sdkMessages, openai.ToolMessage(m.Content, m.ToolCallID))
		}
	}
	params.Messages = sdkMessages

	// Attach tool definitions if any are registered.
	if len(availableTools) > 0 {
		sdkTools := make([]openai.ChatCompletionToolParam, 0, len(availableTools))
		for i := range availableTools {
			t := &availableTools[i]
			var schemaMap map[string]interface{}
			_ = json.Unmarshal(t.Parameters, &schemaMap)
			sdkTools = append(sdkTools, openai.ChatCompletionToolParam{
				Type: "function",
				Function: openai.FunctionDefinitionParam{
					Name:        t.Name,
					Description: openai.String(t.Description),
					Parameters:  openai.FunctionParameters(schemaMap),
				},
			})
		}
		params.Tools = sdkTools
	}

	log.Debug().
		Str("provider", c.cfg.Provider).
		Str("model", c.cfg.Model).
		Int("message_count", len(sdkMessages)).
		Int("tool_count", len(availableTools)).
		Msg("ai: sending LLM request")

	resp, err := c.client.Chat.Completions.New(ctx, params)
	if err != nil {
		logger := log.Error().
			Err(err).
			Str("provider", c.cfg.Provider).
			Str("model", c.cfg.Model)

		// In development, try to extract and log the raw response body for debugging.
		if c.isDev {
			rawBody := extractErrorBody(err)
			if rawBody != "" {
				logger = logger.Str("raw_response", rawBody)
			}
		}

		logger.Msg("ai: LLM request failed")
		return LLMResponse{}, fmt.Errorf("%s chat completion: %w", c.cfg.Provider, err)
	}

	log.Debug().
		Str("provider", c.cfg.Provider).
		Str("model", c.cfg.Model).
		Str("finish_reason", string(resp.Choices[0].FinishReason)).
		Msg("ai: LLM response received")

	if len(resp.Choices) == 0 {
		return LLMResponse{}, fmt.Errorf("%s returned no choices", c.cfg.Provider)
	}

	choice := resp.Choices[0]
	result := LLMResponse{
		FinishReason: string(choice.FinishReason),
		Content:      choice.Message.Content,
	}

	// Map any tool_calls back to our internal type.
	for _, tc := range choice.Message.ToolCalls {
		result.ToolCalls = append(result.ToolCalls, LLMToolCall{
			ID:   tc.ID,
			Type: string(tc.Type),
			Function: struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			}{
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			},
		})
	}

	return result, nil
}

// extractErrorBody attempts to read the raw response body from an openai-go SDK error.
// The SDK wraps HTTP errors in an *openai.Error which implements the error interface.
// We attempt multiple strategies to extract the underlying body for debugging.
func extractErrorBody(err error) string {
	if err == nil {
		return ""
	}

	// Strategy 1: Check if the error wraps an apierror with Body() method.
	type bodyer interface {
		Body() io.Reader
	}
	if be, ok := err.(bodyer); ok {
		if body, readErr := io.ReadAll(be.Body()); readErr == nil && len(body) > 0 {
			return string(body)
		}
	}

	// Strategy 2: Check if the error itself has a DumpResponse or similar.
	type dumper interface {
		DumpResponse() string
	}
	if de, ok := err.(dumper); ok {
		return de.DumpResponse()
	}

	// Strategy 3: The error message from the SDK often contains the body inline.
	errStr := err.Error()
	if strings.Contains(errStr, "{") {
		// Try to extract JSON from the error string.
		start := strings.Index(errStr, "{")
		end := strings.LastIndex(errStr, "}")
		if start >= 0 && end > start {
			return errStr[start : end+1]
		}
	}

	return ""
}

// buildAssistantToolCallMessage converts an assistant message that contains tool_calls
// into the SDK's ChatCompletionAssistantMessageParam union type.
func buildAssistantToolCallMessage(m LLMMessage) openai.ChatCompletionMessageParamUnion {
	toolCalls := make([]openai.ChatCompletionMessageToolCallParam, 0, len(m.ToolCalls))
	for _, tc := range m.ToolCalls {
		toolCalls = append(toolCalls, openai.ChatCompletionMessageToolCallParam{
			ID:   tc.ID,
			Type: "function",
			Function: openai.ChatCompletionMessageToolCallFunctionParam{
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			},
		})
	}
	return openai.ChatCompletionMessageParamUnion{
		OfAssistant: &openai.ChatCompletionAssistantMessageParam{
			Content:   openai.ChatCompletionAssistantMessageParamContentUnion{},
			ToolCalls: toolCalls,
		},
	}
}
