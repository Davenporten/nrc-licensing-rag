package dto

import "time"

// AnalyzeRequest is the HTTP request body for POST /api/v1/analyze.
// srp_sections is optional: omit it for holistic auto-detect mode.
// srp_hints only applies in holistic mode (forces those sections regardless of threshold).
type AnalyzeRequest struct {
	SRPSections []string `json:"srp_sections,omitempty"`
	SRPHints    []string `json:"srp_hints,omitempty"`
	Content     string   `json:"content"`
	Depth       string   `json:"depth"`  // "quick", "standard", "detailed"
	Title       string   `json:"title,omitempty"`
}

// AnalyzeResponse is the 202 response for POST /api/v1/analyze
type AnalyzeResponse struct {
	JobID     string    `json:"job_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// IngestRequest is the HTTP request body for regulation/precedent ingestion
type IngestRequest struct {
	Source    string         `json:"source"`
	SectionID string         `json:"section_id"`
	Title     string         `json:"title,omitempty"`
	Content   string         `json:"content"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// SearchRequest is the body for POST /api/v1/requirements/search
type SearchRequest struct {
	Query string `json:"query"`
	TopK  int    `json:"top_k"`
}
