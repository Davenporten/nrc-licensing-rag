package domain

import "time"

// StrengthAssessmentRequest represents a request to assess FSAR section strength
type StrengthAssessmentRequest struct {
	SRPSection string `json:"srp_section"` // e.g., "4.2"
	Content    string `json:"content"`     // FSAR section text
	Depth      string `json:"depth"`       // "quick", "standard", "detailed"
	Title      string `json:"title,omitempty"`
	// populated by the job processor after auth
	UserID string `json:"user_id,omitempty"`
	OrgID  string `json:"org_id,omitempty"`
	JobID  string `json:"job_id,omitempty"`
}

// StrengthAssessmentResult represents the output of a strength assessment
type StrengthAssessmentResult struct {
	ID                string             `json:"id"`
	CreatedAt         time.Time          `json:"created_at"`
	SRPSection        string             `json:"srp_section"`
	StrengthScore     int                `json:"strength_score"`   // 0-100
	QualityLabel      string             `json:"quality_label"`    // STRONG, ADEQUATE, WEAK
	RAIRiskPercent    int                `json:"rai_risk_percent"` // 0-100
	RAIRiskIndicators []RAIRiskIndicator `json:"rai_risk_indicators"`
	SimilarRAIs       []SimilarRAI       `json:"similar_rais"`
	Recommendations   []Recommendation   `json:"recommendations"`
	Metadata          AssessmentMetadata `json:"metadata,omitempty"`
	// Production additions
	UserID string `json:"user_id,omitempty"`
	OrgID  string `json:"org_id,omitempty"`
	JobID  string `json:"job_id,omitempty"`
	Title  string `json:"title,omitempty"`
}

// RAIRiskIndicator represents a pattern that increases RAI likelihood
type RAIRiskIndicator struct {
	Pattern    string `json:"pattern"`
	Risk       string `json:"risk"` // HIGH, MEDIUM, LOW
	SimilarRAI string `json:"similar_rai"`
	Details    string `json:"details,omitempty"`
}

// SimilarRAI represents a historical RAI that may apply
type SimilarRAI struct {
	QuestionID   string  `json:"question_id"`
	QuestionText string  `json:"question_text"`
	Similarity   float64 `json:"similarity"`    // 0.0-1.0
	WasAddressed bool    `json:"was_addressed"` // Whether this was previously resolved
	Resolution   string  `json:"resolution,omitempty"`
}

// AssessmentMetadata contains additional assessment context
type AssessmentMetadata struct {
	Assessor           string             `json:"assessor,omitempty"`
	RegulatoryCoverage RegulatoryCoverage `json:"regulatory_coverage,omitempty"`
	PrecedentMatches   int                `json:"precedent_matches,omitempty"`
	ProcessingTimeMS   int64              `json:"processing_time_ms,omitempty"`
}

// RegulatoryCoverage represents how well content covers SRP requirements
type RegulatoryCoverage struct {
	Score             int      `json:"score"` // 0-100
	RequirementsCited int      `json:"requirements_cited"`
	RequirementsTotal int      `json:"requirements_total"`
	MissingTopics     []string `json:"missing_topics,omitempty"`
	PartialTopics     []string `json:"partial_topics,omitempty"`
}

// Quality label constants
const (
	QualityStrong   = "STRONG"
	QualityAdequate = "ADEQUATE"
	QualityWeak     = "WEAK"
)

// Risk level constants
const (
	RiskHigh   = SeverityHigh
	RiskMedium = SeverityMedium
	RiskLow    = SeverityLow
)

// RAIQuestion represents a historical RAI question for pattern matching
type RAIQuestion struct {
	ID           string         `json:"id"`
	SRPSection   string         `json:"srp_section"`
	QuestionText string         `json:"question_text"`
	ResponseText string         `json:"response_text,omitempty"`
	WasAccepted  bool           `json:"was_accepted"`
	Source       string         `json:"source"` // e.g., "Vogtle"
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// TrainingDataExport represents data formatted for fine-tuning
type TrainingDataExport struct {
	Input    string         `json:"input"`
	Output   string         `json:"output"` // STRONG|ADEQUATE|WEAK
	Metadata map[string]any `json:"metadata"`
}

// PrecedentSection represents an approved FSAR section for comparison
type PrecedentSection struct {
	ID         string         `json:"id"`
	Source     string         `json:"source"` // e.g., "Vogtle Units 3&4"
	SRPSection string         `json:"srp_section"`
	Title      string         `json:"title"`
	Content    string         `json:"content"`
	RAICount   int            `json:"rai_count"`
	Approved   bool           `json:"approved"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// PDFExtractionResult represents the output of PDF extraction
type PDFExtractionResult struct {
	FilePath  string             `json:"file_path"`
	PageCount int                `json:"page_count"`
	Sections  []ExtractedSection `json:"sections"`
	RawText   string             `json:"raw_text,omitempty"`
	Metadata  map[string]any     `json:"metadata,omitempty"`
}

// ExtractedSection represents a section extracted from a PDF
type ExtractedSection struct {
	SectionID string `json:"section_id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	StartPage int    `json:"start_page"`
	EndPage   int    `json:"end_page"`
}

// GetQualityLabel converts a strength score to a quality label
func GetQualityLabel(score int) string {
	switch {
	case score >= 75:
		return QualityStrong
	case score >= 50:
		return QualityAdequate
	default:
		return QualityWeak
	}
}

// GetRiskLevel converts an RAI risk percentage to a risk level
func GetRiskLevel(percent int) string {
	switch {
	case percent >= 60:
		return RiskHigh
	case percent >= 30:
		return RiskMedium
	default:
		return RiskLow
	}
}
