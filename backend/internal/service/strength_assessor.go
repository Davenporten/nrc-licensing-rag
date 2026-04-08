package service

import (
	"context"

	"github.com/ray-clinton/smc-backend/internal/adapter/llm"
	"github.com/ray-clinton/smc-backend/internal/domain"
)

// StrengthAssessor defines the interface for assessing FSAR section strength
type StrengthAssessor interface {
	AssessStrength(ctx context.Context, content string, srpSection string) (*StrengthScore, error)
	Name() string
}

// StrengthScore represents the raw output from a strength assessor
type StrengthScore struct {
	Score           int                        `json:"score"`
	QualityLabel    string                     `json:"quality_label"`
	Confidence      float64                    `json:"confidence"`
	Coverage        domain.RegulatoryCoverage  `json:"coverage"`
	RiskIndicators  []domain.RAIRiskIndicator  `json:"risk_indicators"`
	Recommendations []domain.Recommendation    `json:"recommendations"`
	Reasoning       string                     `json:"reasoning,omitempty"`
}

func NewStrengthScore(score int) *StrengthScore {
	return &StrengthScore{
		Score:        score,
		QualityLabel: domain.GetQualityLabel(score),
		Confidence:   0.8,
	}
}

// ConvertToSimilarRAIs converts RAIMatch slice to domain.SimilarRAI slice
func ConvertToSimilarRAIs(matches []RAIMatch) []domain.SimilarRAI {
	out := make([]domain.SimilarRAI, len(matches))
	for i, m := range matches {
		out[i] = domain.SimilarRAI{
			QuestionID:   m.Question.ID,
			QuestionText: m.Question.QuestionText,
			Similarity:   m.Similarity,
			WasAddressed: m.Question.WasAccepted,
		}
	}
	return out
}

// LLMClient is a minimal interface used by FineTunedAssessor to avoid circular imports
type LLMClient interface {
	Complete(ctx context.Context, req llm.CompletionRequest) (*llm.CompletionResponse, error)
	Name() string
}

// FineTunedAssessor uses an LLM adapter for fine-tuned model assessment
type FineTunedAssessor struct {
	llmClient LLMClient
}

func NewFineTunedAssessor(llmClient LLMClient) *FineTunedAssessor {
	return &FineTunedAssessor{llmClient: llmClient}
}

func (a *FineTunedAssessor) Name() string { return "finetuned" }

func (a *FineTunedAssessor) AssessStrength(ctx context.Context, content string, srpSection string) (*StrengthScore, error) {
	prompt := "Assess the strength of this FSAR section " + srpSection + ":\n\n" + content +
		"\n\nRespond with JSON: {\"score\": 0-100, \"quality_label\": \"STRONG|ADEQUATE|WEAK\", \"reasoning\": \"...\"}"

	req := llm.CompletionRequest{
		SystemPrompt: "You are an FSAR strength assessment model. Respond only with valid JSON.",
		UserPrompt:   prompt,
		MaxTokens:    1024,
		Temperature:  0.1,
	}

	resp, err := a.llmClient.Complete(ctx, req)
	if err != nil {
		return nil, err
	}

	score := NewStrengthScore(50)
	score.Reasoning = resp.Content
	return score, nil
}
