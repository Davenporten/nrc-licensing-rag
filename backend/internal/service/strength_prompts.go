package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ray-clinton/smc-backend/internal/adapter/llm"
	"github.com/ray-clinton/smc-backend/internal/domain"
)

// PromptBasedAssessor implements StrengthAssessor using LLM prompts
type PromptBasedAssessor struct {
	llmClient    llm.Client
	trainingData *TrainingDataService
}

func NewPromptBasedAssessor(llmClient llm.Client, trainingData *TrainingDataService) *PromptBasedAssessor {
	return &PromptBasedAssessor{llmClient: llmClient, trainingData: trainingData}
}

func (a *PromptBasedAssessor) Name() string { return "prompt-based" }

func (a *PromptBasedAssessor) AssessStrength(ctx context.Context, content string, srpSection string) (*StrengthScore, error) {
	userPrompt, err := a.buildUserPrompt(ctx, content, srpSection)
	if err != nil {
		return nil, fmt.Errorf("build prompt: %w", err)
	}

	req := llm.NewCompletionRequest(strengthAssessmentSystemPrompt, userPrompt)
	req.MaxTokens = 4096
	req.Temperature = 0.1

	resp, err := a.llmClient.Complete(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("LLM assessment failed: %w", err)
	}

	return parseStrengthResponse(resp.Content)
}

func (a *PromptBasedAssessor) buildUserPrompt(ctx context.Context, content string, srpSection string) (string, error) {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("## SRP Section: %s\n\n", srpSection))

	if a.trainingData != nil && a.trainingData.IsLoaded() {
		examples, err := a.trainingData.GetFewShotExamples(ctx, srpSection, 3)
		if err == nil && len(examples) > 0 {
			sb.WriteString("## Historical RAI Context\n")
			sb.WriteString("The following RAIs were issued for similar submissions in this section:\n\n")
			for i, ex := range examples {
				sb.WriteString(fmt.Sprintf("### Example RAI %d (ID: %s)\n", i+1, ex.ID))
				sb.WriteString(truncateText(ex.QuestionText, 500))
				sb.WriteString("\n\n")
			}
		}

		stats, err := a.trainingData.GetSectionStats(ctx, srpSection)
		if err == nil && stats.TotalRAIs > 0 {
			sb.WriteString("## Section Statistics\n")
			sb.WriteString(fmt.Sprintf("- Historical RAI count for this section: %d\n", stats.TotalRAIs))
			if len(stats.CommonPatterns) > 0 {
				sb.WriteString(fmt.Sprintf("- Common RAI themes: %s\n", strings.Join(stats.CommonPatterns, ", ")))
			}
			sb.WriteString("\n")
		}
	}

	sb.WriteString("## FSAR Content to Assess\n")
	sb.WriteString(content)
	sb.WriteString("\n\nPlease assess this content and provide your evaluation in the specified JSON format.")

	return sb.String(), nil
}

func parseStrengthResponse(content string) (*StrengthScore, error) {
	jsonStart := strings.Index(content, "{")
	jsonEnd := strings.LastIndex(content, "}")
	if jsonStart == -1 || jsonEnd == -1 || jsonEnd <= jsonStart {
		return nil, fmt.Errorf("no valid JSON in LLM response")
	}

	var parsed struct {
		StrengthScore  int     `json:"strength_score"`
		QualityLabel   string  `json:"quality_label"`
		Confidence     float64 `json:"confidence"`
		Coverage       struct {
			Score             int      `json:"score"`
			RequirementsCited int      `json:"requirements_cited"`
			RequirementsTotal int      `json:"requirements_total"`
			MissingTopics     []string `json:"missing_topics"`
			PartialTopics     []string `json:"partial_topics"`
		} `json:"coverage"`
		RiskIndicators []struct {
			Pattern    string `json:"pattern"`
			Risk       string `json:"risk"`
			SimilarRAI string `json:"similar_rai"`
			Details    string `json:"details"`
		} `json:"risk_indicators"`
		Recommendations []struct {
			Priority    int    `json:"priority"`
			Description string `json:"description"`
			Reference   string `json:"reference"`
		} `json:"recommendations"`
		Reasoning string `json:"reasoning"`
	}

	if err := json.Unmarshal([]byte(content[jsonStart:jsonEnd+1]), &parsed); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}

	score := parsed.StrengthScore
	if score < 0 {
		score = 0
	} else if score > 100 {
		score = 100
	}

	result := NewStrengthScore(score)
	if parsed.QualityLabel != "" {
		result.QualityLabel = parsed.QualityLabel
	}
	if parsed.Confidence > 0 {
		result.Confidence = parsed.Confidence
	}

	result.Coverage = domain.RegulatoryCoverage{
		Score:             parsed.Coverage.Score,
		RequirementsCited: parsed.Coverage.RequirementsCited,
		RequirementsTotal: parsed.Coverage.RequirementsTotal,
		MissingTopics:     parsed.Coverage.MissingTopics,
		PartialTopics:     parsed.Coverage.PartialTopics,
	}

	for _, ri := range parsed.RiskIndicators {
		result.RiskIndicators = append(result.RiskIndicators, domain.RAIRiskIndicator{
			Pattern:    ri.Pattern,
			Risk:       ri.Risk,
			SimilarRAI: ri.SimilarRAI,
			Details:    ri.Details,
		})
	}

	for _, rec := range parsed.Recommendations {
		result.Recommendations = append(result.Recommendations, domain.Recommendation{
			Priority:    rec.Priority,
			Description: rec.Description,
			Reference:   rec.Reference,
		})
	}

	result.Reasoning = parsed.Reasoning
	return result, nil
}

func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}

const strengthAssessmentSystemPrompt = `You are a nuclear regulatory expert specializing in NRC Combined License (COL) applications. Your task is to assess the "strength" of an FSAR (Final Safety Analysis Report) section — predicting the likelihood it will receive Requests for Additional Information (RAIs) from the NRC.

## Assessment Criteria

1. **Regulatory Coverage (40%)**: Does the content adequately address SRP requirements?
2. **Technical Completeness (30%)**: Are analyses, methodology, assumptions provided?
3. **RAI Pattern Risk (30%)**: Based on historical patterns, what is the likelihood of RAIs?

## Scoring
- STRONG (75-100): Comprehensive, unlikely to receive RAIs.
- ADEQUATE (50-74): Acceptable, may get minor clarification RAIs.
- WEAK (0-49): Significant gaps, likely to receive substantive RAIs.

## Response Format (strict JSON):
{
  "strength_score": <0-100>,
  "quality_label": "STRONG|ADEQUATE|WEAK",
  "rai_risk_percent": <0-100>,
  "confidence": <0.0-1.0>,
  "coverage": {
    "score": <0-100>,
    "requirements_cited": <int>,
    "requirements_total": <int>,
    "missing_topics": [],
    "partial_topics": []
  },
  "risk_indicators": [
    {"pattern": "...", "risk": "HIGH|MEDIUM|LOW", "similar_rai": "...", "details": "..."}
  ],
  "recommendations": [
    {"priority": 1, "description": "...", "reference": "..."}
  ],
  "reasoning": "..."
}`
