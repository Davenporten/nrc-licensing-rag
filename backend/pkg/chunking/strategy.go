// Package chunking provides text chunking strategies for document ingestion.
package chunking

// Chunk is a segment of text produced by a Strategy
type Chunk struct {
	Content   string
	Index     int
	StartChar int
	EndChar   int
}

// Strategy splits document text into chunks suitable for embedding
type Strategy interface {
	Chunk(content string) ([]Chunk, error)
	Name() string
}

// Options configures chunking behaviour
type Options struct {
	ChunkSize    int  // target size in characters
	ChunkOverlap int  // overlap between consecutive chunks
	SplitOnWords bool // respect word boundaries
}

// DefaultOptions returns sensible defaults (~500 tokens ≈ ~2000 chars)
func DefaultOptions() Options {
	return Options{
		ChunkSize:    2000,
		ChunkOverlap: 200,
		SplitOnWords: true,
	}
}
