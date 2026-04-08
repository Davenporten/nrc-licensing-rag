package chunking

import (
	"strings"
	"unicode"
)

// FixedWindowChunker splits text into overlapping windows of a fixed character size.
// This is the strategy used by the POC, now wrapped behind the Strategy interface.
type FixedWindowChunker struct {
	opts Options
}

// NewFixedWindowChunker creates a chunker with the given options.
func NewFixedWindowChunker(opts Options) *FixedWindowChunker {
	if opts.ChunkSize <= 0 {
		opts = DefaultOptions()
	}
	return &FixedWindowChunker{opts: opts}
}

func (c *FixedWindowChunker) Name() string { return "fixed_window" }

// Chunk splits content into overlapping windows.
func (c *FixedWindowChunker) Chunk(content string) ([]Chunk, error) {
	content = normalizeWhitespace(content)
	if len(content) == 0 {
		return nil, nil
	}

	if len(content) <= c.opts.ChunkSize {
		return []Chunk{{Content: content, Index: 0, StartChar: 0, EndChar: len(content)}}, nil
	}

	var chunks []Chunk
	start := 0

	for start < len(content) {
		end := start + c.opts.ChunkSize
		if end > len(content) {
			end = len(content)
		}
		if c.opts.SplitOnWords && end < len(content) {
			end = findWordBoundary(content, end)
		}

		chunk := Chunk{
			Content:   strings.TrimSpace(content[start:end]),
			Index:     len(chunks),
			StartChar: start,
			EndChar:   end,
		}
		if len(chunk.Content) > 0 {
			chunks = append(chunks, chunk)
		}

		next := end - c.opts.ChunkOverlap
		if len(chunks) > 0 && next <= chunks[len(chunks)-1].StartChar {
			next = end // prevent infinite loop on excessive overlap
		}
		start = next
	}

	return chunks, nil
}

// ChunkText is a convenience wrapper for callers that don't need the interface.
func ChunkText(text string, opts Options) []Chunk {
	chunks, _ := NewFixedWindowChunker(opts).Chunk(text)
	return chunks
}

// EstimateTokens gives a rough token-count estimate (1 token ≈ 4 chars)
func EstimateTokens(text string) int { return len(text) / 4 }

func findWordBoundary(text string, pos int) int {
	for i := pos; i > pos-100 && i > 0; i-- {
		if unicode.IsSpace(rune(text[i])) {
			return i
		}
	}
	return pos
}

func normalizeWhitespace(text string) string {
	var b strings.Builder
	lastSpace := false
	for _, r := range text {
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteRune(' ')
				lastSpace = true
			}
		} else {
			b.WriteRune(r)
			lastSpace = false
		}
	}
	return strings.TrimSpace(b.String())
}
