package tools

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

const (
	maxToolTimeout = 30 * time.Second
)

// Registry is a thread-safe in-memory store of registered AI tools.
// It is populated at startup and read-only thereafter.
type Registry struct {
	mu    sync.RWMutex
	tools map[string]*Tool
}

// NewRegistry creates an empty tool registry.
func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]*Tool)}
}

// Register validates and adds a tool to the registry.
// Returns an error if the tool is invalid or a tool with the same name already exists.
func (r *Registry) Register(tool *Tool) error {
	if tool == nil {
		return fmt.Errorf("registry: cannot register nil tool")
	}
	if tool.Name == "" {
		return fmt.Errorf("registry: tool name must not be empty")
	}
	if tool.Description == "" {
		return fmt.Errorf("registry: tool %q: description must not be empty (LLM needs it for selection)", tool.Name)
	}
	if len(tool.Parameters) == 0 {
		return fmt.Errorf("registry: tool %q: parameters schema must not be empty", tool.Name)
	}
	// Validate parameters is parseable JSON.
	if !json.Valid(tool.Parameters) {
		return fmt.Errorf("registry: tool %q: parameters is not valid JSON", tool.Name)
	}
	if tool.Handler == nil {
		return fmt.Errorf("registry: tool %q: handler must not be nil", tool.Name)
	}
	if tool.Timeout < 0 || tool.Timeout > maxToolTimeout {
		return fmt.Errorf("registry: tool %q: timeout must be between 0 and %s", tool.Name, maxToolTimeout)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tools[tool.Name]; exists {
		return fmt.Errorf("registry: tool %q is already registered", tool.Name)
	}
	r.tools[tool.Name] = tool
	return nil
}

// Get returns the tool with the given name, or an error if not found.
func (r *Registry) Get(name string) (*Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.tools[name]
	if !ok {
		return nil, fmt.Errorf("registry: tool %q not found", name)
	}
	return t, nil
}

// List returns all registered tools in an unspecified order.
func (r *Registry) List() []*Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*Tool, 0, len(r.tools))
	for _, t := range r.tools {
		result = append(result, t)
	}
	return result
}
