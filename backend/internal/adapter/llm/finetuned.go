package llm

import (
	"context"
	"fmt"
)

// FineTunedClient is a stub for a custom fine-tuned model endpoint.
// Load this when LLM_PROVIDER=finetuned.
//
// TODO: implement by pointing at your fine-tuned model's inference API.
// The interface is identical to ClaudeClient / OllamaClient so callers need
// no changes once the implementation is complete.
type FineTunedClient struct {
	endpoint string
	apiKey   string
}

// NewFineTunedClient creates a stub fine-tuned client.
func NewFineTunedClient(endpoint, apiKey string) *FineTunedClient {
	return &FineTunedClient{endpoint: endpoint, apiKey: apiKey}
}

func (c *FineTunedClient) Name() string { return "finetuned" }

// Complete is not yet implemented.
func (c *FineTunedClient) Complete(_ context.Context, _ CompletionRequest) (*CompletionResponse, error) {
	return nil, fmt.Errorf("finetuned LLM client: not implemented (endpoint: %s)", c.endpoint)
}
