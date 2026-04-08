package chunking

import (
	"regexp"
	"strings"
)

// sectionHeaderRe matches common regulatory-document section headers:
//   1.2, 1.2.3, Chapter 4, Section 5, APPENDIX A
var sectionHeaderRe = regexp.MustCompile(
	`(?m)^\s*(?:\d+\.\d+(?:\.\d+)*|Chapter\s+\d+|Section\s+\d+|Appendix\s+[A-Z])\b`,
)

// SectionAwareChunker splits on detected section headers, then applies
// FixedWindowChunker to each section so that sections never span chunks.
type SectionAwareChunker struct {
	opts Options
}

// NewSectionAwareChunker creates a section-aware chunker.
func NewSectionAwareChunker(opts Options) *SectionAwareChunker {
	if opts.ChunkSize <= 0 {
		opts = DefaultOptions()
	}
	return &SectionAwareChunker{opts: opts}
}

func (c *SectionAwareChunker) Name() string { return "section_aware" }

// Chunk splits content by section headers, then windows each section.
func (c *SectionAwareChunker) Chunk(content string) ([]Chunk, error) {
	indices := sectionHeaderRe.FindAllStringIndex(content, -1)

	// If no headers found, fall back to fixed-window
	if len(indices) == 0 {
		return NewFixedWindowChunker(c.opts).Chunk(content)
	}

	// Collect section boundaries
	starts := make([]int, len(indices))
	for i, idx := range indices {
		starts[i] = idx[0]
	}

	var sections []string
	for i, start := range starts {
		var end int
		if i+1 < len(starts) {
			end = starts[i+1]
		} else {
			end = len(content)
		}
		sec := strings.TrimSpace(content[start:end])
		if sec != "" {
			sections = append(sections, sec)
		}
	}

	// If content before first header, prepend it
	if starts[0] > 0 {
		pre := strings.TrimSpace(content[:starts[0]])
		if pre != "" {
			sections = append([]string{pre}, sections...)
		}
	}

	// Window each section and collect all chunks
	var all []Chunk
	subChunker := NewFixedWindowChunker(c.opts)
	for _, sec := range sections {
		sub, err := subChunker.Chunk(sec)
		if err != nil {
			return nil, err
		}
		for _, ch := range sub {
			ch.Index = len(all)
			all = append(all, ch)
		}
	}

	return all, nil
}
