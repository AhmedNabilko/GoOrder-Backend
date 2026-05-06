package dto

import "encoding/json"

// ChatResponse is the structured payload returned inside responses.OK for the AI chat endpoint.
type ChatResponse struct {
	ConversationID   string            `json:"conversation_id"`
	Message          string            `json:"message"`
	ToolCalls        []ToolCallResult  `json:"tool_calls,omitempty"`
	SuggestedActions []SuggestedAction `json:"suggested_actions,omitempty"`
	NeedsInput       bool              `json:"needs_input"`
	MissingFields    []string          `json:"missing_fields,omitempty"`
}

// ToolCallResult summarises a single tool invocation included in a ChatResponse.
type ToolCallResult struct {
	ToolName string          `json:"tool_name"`
	Success  bool            `json:"success"`
	Data     json.RawMessage `json:"data,omitempty"`
	Error    string          `json:"error,omitempty"`
}

// SuggestedAction is a UI hint returned alongside the AI message.
type SuggestedAction struct {
	Label  string `json:"label"`
	Action string `json:"action"`
}
