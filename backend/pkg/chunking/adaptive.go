package chunking

import "errors"

// AdaptiveChunker is a stub that will estimate document density and
// automatically select the best strategy. Not yet implemented.
type AdaptiveChunker struct {
	opts Options
}

// NewAdaptiveChunker creates an adaptive chunker stub.
func NewAdaptiveChunker(opts Options) *AdaptiveChunker {
	return &AdaptiveChunker{opts: opts}
}

func (c *AdaptiveChunker) Name() string { return "adaptive" }

// Chunk is not yet implemented.
// TODO: estimate token density, detect document structure, then delegate
// to either FixedWindowChunker or SectionAwareChunker accordingly.
func (c *AdaptiveChunker) Chunk(_ string) ([]Chunk, error) {
	return nil, errors.New("adaptive chunker: not implemented")
}
