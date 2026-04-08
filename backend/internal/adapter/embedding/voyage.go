package embedding

import (
	"context"
	"fmt"
)

// VoyageClient is a stub for Voyage AI embeddings.
// Load this when EMBEDDING_PROVIDER=voyage.
//
// TODO: implement using the Voyage AI REST API (https://docs.voyageai.com).
type VoyageClient struct {
	apiKey string
	model  string
}

func NewVoyageClient(apiKey, model string) *VoyageClient {
	return &VoyageClient{apiKey: apiKey, model: model}
}

func (c *VoyageClient) Name() string { return "voyage" }

// Embed is not yet implemented.
func (c *VoyageClient) Embed(_ context.Context, _ []string) ([][]float32, error) {
	return nil, fmt.Errorf("voyage embedding client: not implemented")
}
