package chunking

import "fmt"

// New returns the Strategy for the given name.
// Valid names: "fixed_window", "section_aware", "adaptive".
func New(name string, opts Options) (Strategy, error) {
	switch name {
	case "fixed_window", "":
		return NewFixedWindowChunker(opts), nil
	case "section_aware":
		return NewSectionAwareChunker(opts), nil
	case "adaptive":
		return NewAdaptiveChunker(opts), nil
	default:
		return nil, fmt.Errorf("unknown chunking strategy %q", name)
	}
}
