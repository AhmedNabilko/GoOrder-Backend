package tools

import (
	"context"
	"encoding/json"
	"time"
)

// ToolCategory groups tools by the domain they operate on.
type ToolCategory string

const (
	CategoryDiscovery ToolCategory = "discovery"
	CategoryLocation  ToolCategory = "location"
	CategoryCart      ToolCategory = "cart"
	CategoryOrdering  ToolCategory = "ordering"
)

// ToolCallInput carries the raw JSON arguments from the LLM for a single tool invocation.
type ToolCallInput struct {
	// ToolCallID is the LLM-assigned identifier for correlation in the message thread.
	ToolCallID string
	// Arguments is the raw JSON object of tool parameters as determined by the LLM.
	Arguments json.RawMessage
	// UserID is the authenticated user making the request (injected by the orchestrator).
	UserID string
	// Lang is the resolved Accept-Language value (e.g. "en", "ar").
	Lang string
	// CityID is the default city context provided by the app, if any.
	CityID string
}

// ToolCallOutput is the result of a successful or failed tool execution.
type ToolCallOutput struct {
	// Data is any JSON-serialisable result payload (nil on error).
	Data json.RawMessage
	// Error is a human-readable error description (empty on success).
	Error string
	// Success indicates whether the tool executed without error.
	Success bool
}

// ToolCallStatus describes the outcome of a single tool invocation.
type ToolCallStatus string

const (
	ToolCallSuccess ToolCallStatus = "success"
	ToolCallFailure ToolCallStatus = "failure"
	ToolCallTimeout ToolCallStatus = "timeout"
)

// ToolCallRecord is an audit / logging record for one tool invocation.
type ToolCallRecord struct {
	ID        string          `json:"id"`
	ToolName  string          `json:"tool_name"`
	Arguments json.RawMessage `json:"arguments"`
	Result    json.RawMessage `json:"result,omitempty"`
	Error     string          `json:"error,omitempty"`
	Status    ToolCallStatus  `json:"status"`
	Duration  time.Duration   `json:"duration"`
	Timestamp time.Time       `json:"timestamp"`
}

// RetryPolicy controls how the orchestrator retries a failed tool invocation.
type RetryPolicy struct {
	MaxRetries     int           `json:"max_retries"`
	InitialBackoff time.Duration `json:"initial_backoff"`
}

// ToolHandler is the function signature for all tool implementations.
// It receives a context (with timeout already applied by the orchestrator),
// the parsed input, and returns a result or an error.
type ToolHandler func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error)

// Tool is a registered capability that the AI orchestrator can invoke.
// Tools are registered at startup and looked up by the orchestrator when the
// LLM returns a tool_call.
type Tool struct {
	// Name is the unique camelCase/snake_case identifier sent to the LLM.
	Name string `json:"name"`
	// Description is the natural-language description used by the LLM for tool selection.
	Description string `json:"description"`
	// Category groups the tool for observability and future routing.
	Category ToolCategory `json:"category"`
	// Parameters is a JSON Schema Draft 2020-12 object describing the tool's inputs.
	Parameters json.RawMessage `json:"parameters"`
	// Handler is the Go function executed when the LLM selects this tool.
	Handler ToolHandler `json:"-"`
	// Timeout overrides the global tool timeout for this specific tool.
	// Must be > 0 and ≤ 30s; defaults to AIConfig.ToolTimeout when zero.
	Timeout time.Duration `json:"-"`
	// RetryPolicy configures automatic retry on transient failures.
	RetryPolicy RetryPolicy `json:"-"`
}
