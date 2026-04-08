package domain

import "time"

// AnalysisRequest represents a request to analyze submission content
type AnalysisRequest struct {
	SRPSections []string `json:"srp_sections"`
	Content     string   `json:"content"`
	Depth       string   `json:"depth"` // "quick", "standard", "detailed"
	Title       string   `json:"title,omitempty"`
	// populated by the job processor after auth
	UserID string `json:"user_id,omitempty"`
	OrgID  string `json:"org_id,omitempty"`
	JobID  string `json:"job_id,omitempty"`
}

// DeepDiveRequest triggers a single-section Sonnet analysis using content from a
// previously completed holistic job.
type DeepDiveRequest struct {
	HolisticJobID string `json:"holistic_job_id"`
	SRPSection    string `json:"srp_section"`
	Content       string `json:"content"` // populated by handler from holistic job input
	Depth         string `json:"depth,omitempty"`
	Title         string `json:"title,omitempty"`
	UserID        string `json:"user_id,omitempty"`
	OrgID         string `json:"org_id,omitempty"`
	JobID         string `json:"job_id,omitempty"`
}

// HolisticAnalysisRequest represents a request to analyze a submission holistically
// (auto-detect relevant SRP sections via relevance scoring, then run per-section analysis).
// SRPHints optionally constrains which sections are analysed; empty means auto-detect only.
type HolisticAnalysisRequest struct {
	Content  string   `json:"content"`
	SRPHints []string `json:"srp_hints,omitempty"` // optional forced sections
	Depth    string   `json:"depth,omitempty"`
	Title    string   `json:"title,omitempty"`
	UserID   string   `json:"user_id,omitempty"`
	OrgID    string   `json:"org_id,omitempty"`
	JobID    string   `json:"job_id,omitempty"`
}

// HolisticAnalysisResult aggregates per-section analysis results
type HolisticAnalysisResult struct {
	ID        string            `json:"id"`
	CreatedAt time.Time         `json:"created_at"`
	Title     string            `json:"title,omitempty"`
	Sections  []SectionAnalysis `json:"sections"`
	UserID    string            `json:"user_id,omitempty"`
	OrgID     string            `json:"org_id,omitempty"`
	JobID     string            `json:"job_id,omitempty"`
}

// SectionAnalysis holds the gap-analysis result for a single SRP section
type SectionAnalysis struct {
	SRPSection      string           `json:"srp_section"`
	RelevanceScore  float64          `json:"relevance_score"`
	OverallScore    int              `json:"overall_score"`
	Coverage        []CoverageItem   `json:"coverage"`
	Gaps            []GapItem        `json:"gaps"`
	Recommendations []Recommendation `json:"recommendations"`
	SourcesCited    []string         `json:"sources_cited"`
}

// AnalysisResult represents the output of a gap analysis
type AnalysisResult struct {
	ID              string           `json:"id"`
	CreatedAt       time.Time        `json:"created_at"`
	OverallScore    int              `json:"overall_score"` // 1-10
	Coverage        []CoverageItem   `json:"coverage"`
	Gaps            []GapItem        `json:"gaps"`
	Recommendations []Recommendation `json:"recommendations"`
	SourcesCited    []string         `json:"sources_cited"`
	// Production additions
	UserID string `json:"user_id,omitempty"`
	OrgID  string `json:"org_id,omitempty"`
	JobID  string `json:"job_id,omitempty"`
	Title  string `json:"title,omitempty"`
}

// CoverageItem represents the coverage status of a single requirement
type CoverageItem struct {
	Requirement string `json:"requirement"`
	Status      string `json:"status"` // ADDRESSED, PARTIAL, MISSING
	Evidence    string `json:"evidence,omitempty"`
}

// Coverage status constants
const (
	StatusAddressed = "ADDRESSED"
	StatusPartial   = "PARTIAL"
	StatusMissing   = "MISSING"
)

// GapItem represents a gap identified in the submission
type GapItem struct {
	Requirement string `json:"requirement"`
	Details     string `json:"details"`
	Severity    string `json:"severity"` // HIGH, MEDIUM, LOW
}

// Severity constants
const (
	SeverityHigh   = "HIGH"
	SeverityMedium = "MEDIUM"
	SeverityLow    = "LOW"
)

// Recommendation represents a suggested improvement
type Recommendation struct {
	Priority    int    `json:"priority"`
	Description string `json:"description"`
	Reference   string `json:"reference"` // regulatory citation
}

// HolisticStrengthRequest represents a request to assess an FSAR document holistically
type HolisticStrengthRequest struct {
	Content   string   `json:"content"`
	SRPHints  []string `json:"srp_hints,omitempty"`
	Depth     string   `json:"depth,omitempty"`
	Title     string   `json:"title,omitempty"`
	UserID    string   `json:"user_id,omitempty"`
	OrgID     string   `json:"org_id,omitempty"`
	JobID     string   `json:"job_id,omitempty"`
}

// HolisticStrengthResult aggregates per-section strength assessment results
type HolisticStrengthResult struct {
	ID        string                  `json:"id"`
	CreatedAt time.Time               `json:"created_at"`
	Title     string                  `json:"title,omitempty"`
	Sections  []SectionStrengthResult `json:"sections"`
	UserID    string                  `json:"user_id,omitempty"`
	OrgID     string                  `json:"org_id,omitempty"`
	JobID     string                  `json:"job_id,omitempty"`
}

// SectionStrengthResult holds the strength assessment for a single SRP section
type SectionStrengthResult struct {
	SRPSection        string              `json:"srp_section"`
	RelevanceScore    float64             `json:"relevance_score"`
	StrengthScore     int                 `json:"strength_score"`
	QualityLabel      string              `json:"quality_label"`
	RAIRiskPercent    int                 `json:"rai_risk_percent"`
	RAIRiskIndicators []RAIRiskIndicator  `json:"rai_risk_indicators"`
	SimilarRAIs       []SimilarRAI        `json:"similar_rais"`
	Recommendations   []Recommendation    `json:"recommendations"`
	Metadata          AssessmentMetadata  `json:"metadata,omitempty"`
}

// RegulationDocument represents an ingested regulation document
type RegulationDocument struct {
	ID        string         `json:"id"`
	Source    string         `json:"source"`    // "srp", "cfr", "nureg", "reg_guide"
	SectionID string         `json:"section_id"`
	Title     string         `json:"title"`
	Content   string         `json:"content"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// Document source constants
const (
	SourceSRP      = "srp"
	SourceCFR      = "cfr"
	SourceNUREG    = "nureg"
	SourceRegGuide = "reg_guide"
	SourceFSAR     = "fsar"
	SourceER       = "er"
)

// IngestRequest represents a request to ingest a regulation document
type IngestRequest struct {
	Source    string         `json:"source"`
	SectionID string         `json:"section_id"`
	Title     string         `json:"title,omitempty"`
	Content   string         `json:"content"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// IngestResult represents the result of an ingestion operation
type IngestResult struct {
	DocumentID  string `json:"document_id"`
	ChunksCount int    `json:"chunks_count"`
	Message     string `json:"message"`
}

// Chunk represents a text chunk for vector storage
type Chunk struct {
	ID         string         `json:"id"`
	DocumentID string         `json:"document_id"`
	Content    string         `json:"content"`
	Index      int            `json:"index"` // position in document
	Metadata   map[string]any `json:"metadata,omitempty"`
}
