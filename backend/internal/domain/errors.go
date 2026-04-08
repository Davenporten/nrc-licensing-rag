package domain

import "errors"

// Validation errors
var (
	ErrInvalidRequest  = errors.New("invalid request")
	ErrMissingSections = errors.New("at least one SRP section is required")
	ErrMissingContent  = errors.New("content is required")
	ErrInvalidDepth    = errors.New("depth must be 'quick', 'standard', or 'detailed'")
	ErrInvalidSource   = errors.New("invalid document source")
)

// Not-found errors
var (
	ErrAnalysisNotFound         = errors.New("analysis not found")
	ErrHolisticAnalysisNotFound = errors.New("holistic analysis not found")
	ErrDocumentNotFound         = errors.New("document not found")
	ErrSectionNotFound          = errors.New("SRP section not found")
	ErrAssessmentNotFound              = errors.New("strength assessment not found")
	ErrHolisticAssessmentNotFound      = errors.New("holistic strength assessment not found")
)

// External service errors
var (
	ErrLLMUnavailable   = errors.New("LLM service unavailable")
	ErrLLMRateLimited   = errors.New("LLM rate limited")
	ErrVectorStoreError = errors.New("vector store error")
	ErrEmbeddingError   = errors.New("embedding service error")
)

// Internal errors
var (
	ErrInternal            = errors.New("internal error")
	ErrChunkingFailed      = errors.New("document chunking failed")
	ErrPDFExtractionFailed = errors.New("PDF extraction failed")
	ErrTrainingDataInvalid = errors.New("training data invalid or missing")
	ErrRAIPatternError     = errors.New("RAI pattern matching error")
)

// ValidationError wraps a validation error with field context
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// NewValidationError creates a new ValidationError
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{Field: field, Message: message}
}
