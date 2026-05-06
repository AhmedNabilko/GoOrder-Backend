package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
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
	ChatCompletion(ctx context.Context, messages []LLMMessage, availableTools []tools.Tool) (LLMResponse, error)
}

// defaultSystemPrompt is used when AI_SYSTEM_PROMPT is not configured.
const defaultSystemPrompt = `You are GoOrder's AI assistant helping customers find food, manage their cart, and place orders.

Rules:
1. Respond in the same language the user writes in (English or Arabic).
2. When you need information that isn't provided (like location), ask politely.
3. Use the available tools to search for items, stores, manage the cart, and handle orders.
4. Never make up item names, prices, or store information — always use tool results.
5. Be concise and helpful. Suggest relevant follow-up actions.
6. If a user's request is unclear, ask for clarification rather than guessing.
7. When showing search results, include item names, prices, and store names.
8. For cart operations, always confirm what was added/removed.
9. For order operations, always show the order summary before placing.`

// OpenAIClient implements LLMClient using the official openai-go SDK,
// wrapped in a sony/gobreaker circuit breaker for resilience.
type OpenAIClient struct {
	client       openai.Client
	cfg          *config.AIConfig
	circBreaker  *gobreaker.CircuitBreaker
	systemPrompt string
}

// NewOpenAIClient creates an OpenAIClient with a circuit breaker.
// The breaker opens after 5 consecutive failures and enters half-open after 30s.
func NewOpenAIClient(cfg *config.AIConfig) *OpenAIClient {
	client := openai.NewClient(option.WithAPIKey(cfg.APIKey))

	systemPrompt := cfg.SystemPrompt
	if systemPrompt == "" {
		systemPrompt = defaultSystemPrompt
	}

	cbSettings := gobreaker.Settings{
		Name:        "openai-llm",
		MaxRequests: 1,
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= 5
		},
	}

	return &OpenAIClient{
		client:       client,
		cfg:          cfg,
		circBreaker:  gobreaker.NewCircuitBreaker(cbSettings),
		systemPrompt: systemPrompt,
	}
}

// ChatCompletion sends a conversation to the OpenAI API and returns the model's response.
// It injects the system prompt, converts our types to the SDK types, and unwraps the response.
func (c *OpenAIClient) ChatCompletion(ctx context.Context, messages []LLMMessage, availableTools []tools.Tool) (LLMResponse, error) {
	raw, err := c.circBreaker.Execute(func() (interface{}, error) {
		return c.chatCompletion(ctx, messages, availableTools)
	})
	if err != nil {
		return LLMResponse{}, err
	}
	return raw.(LLMResponse), nil
}

func (c *OpenAIClient) chatCompletion(ctx context.Context, messages []LLMMessage, availableTools []tools.Tool) (LLMResponse, error) {
	// Build the SDK message list, prepending the system prompt.
	params := openai.ChatCompletionNewParams{
		Model:       c.cfg.Model,
		MaxTokens:   openai.Int(int64(c.cfg.MaxTokens)),
		Temperature: openai.Float(c.cfg.Temperature),
	}

	// System message first.
	sdkMessages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(c.systemPrompt),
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

	resp, err := c.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return LLMResponse{}, fmt.Errorf("openai chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return LLMResponse{}, fmt.Errorf("openai returned no choices")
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
