package tools

import (
	"context"
	"encoding/json"
	"testing"
)

func TestRegistryValidation(t *testing.T) {
	r := NewRegistry()

	// 1. Missing name
	err := r.Register(&Tool{
		Description: "Desc",
		Parameters:  json.RawMessage(`{}`),
		Handler:     func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) { return ToolCallOutput{}, nil },
	})
	if err == nil || err.Error() != "registry: tool name must not be empty" {
		t.Errorf("expected error about missing name, got %v", err)
	}

	// 2. Missing description
	err = r.Register(&Tool{
		Name:       "tool1",
		Parameters: json.RawMessage(`{}`),
		Handler:    func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) { return ToolCallOutput{}, nil },
	})
	if err == nil || err.Error() != `registry: tool "tool1": description must not be empty (LLM needs it for selection)` {
		t.Errorf("expected error about missing description, got %v", err)
	}

	// 3. Missing parameters
	err = r.Register(&Tool{
		Name:        "tool1",
		Description: "Desc",
		Handler:     func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) { return ToolCallOutput{}, nil },
	})
	if err == nil || err.Error() != `registry: tool "tool1": parameters schema must not be empty` {
		t.Errorf("expected error about missing parameters, got %v", err)
	}

	// 4. Missing handler
	err = r.Register(&Tool{
		Name:        "tool1",
		Description: "Desc",
		Parameters:  json.RawMessage(`{}`),
	})
	if err == nil || err.Error() != `registry: tool "tool1": handler must not be nil` {
		t.Errorf("expected error about missing handler, got %v", err)
	}

	// 5. Valid tool
	validTool := &Tool{
		Name:        "tool1",
		Description: "Desc",
		Parameters:  json.RawMessage(`{"type":"object","properties":{}}`),
		Handler:     func(ctx context.Context, input ToolCallInput) (ToolCallOutput, error) { return ToolCallOutput{}, nil },
	}
	err = r.Register(validTool)
	if err != nil {
		t.Errorf("expected no error for valid tool, got %v", err)
	}

	// 6. Duplicate tool
	err = r.Register(validTool)
	if err == nil || err.Error() != `registry: tool "tool1" is already registered` {
		t.Errorf("expected error about duplicate tool, got %v", err)
	}

	// 7. Verify GetOpenAITools includes the valid tool
	openaiTools := r.GetOpenAITools()
	if len(openaiTools) != 1 {
		t.Errorf("expected 1 tool in GetOpenAITools, got %d", len(openaiTools))
	}
	if openaiTools[0].Function.Name != "tool1" {
		t.Errorf("expected tool name tool1, got %s", openaiTools[0].Function.Name)
	}
}
