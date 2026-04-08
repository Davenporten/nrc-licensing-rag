package embedding

import "context"

// Client generates embeddings for text
type Client interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	Name() string
}
