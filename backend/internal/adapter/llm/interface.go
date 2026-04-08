package llm

import "context"

// Tool defines a structured output tool the LLM must call
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

// ToolChoice forces the LLM to call a specific tool
type ToolChoice struct {
	Type string `json:"type"` // always "tool" for forced use
	Name string `json:"name"`
}

// CompletionRequest represents a request to the LLM
type CompletionRequest struct {
	SystemPrompt string
	UserPrompt   string
	MaxTokens    int
	Temperature  float64
	Tools        []Tool
	ToolChoice   *ToolChoice
}

// CompletionResponse represents the LLM's response
type CompletionResponse struct {
	Content string
	Usage   TokenUsage
	Model   string
}

// TokenUsage tracks token consumption
type TokenUsage struct {
	InputTokens  int
	OutputTokens int
	TotalTokens  int
}

// Client is the interface for LLM interactions
type Client interface {
	Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)
	Name() string
}

// Default values
const (
	DefaultMaxTokens   = 8192
	DefaultTemperature = 0.0
)

// NewCompletionRequest creates a request with defaults
func NewCompletionRequest(systemPrompt, userPrompt string) CompletionRequest {
	return CompletionRequest{
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
		MaxTokens:    DefaultMaxTokens,
		Temperature:  DefaultTemperature,
	}
}
