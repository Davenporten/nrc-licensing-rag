package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ray-clinton/smc-backend/internal/adapter/llm"
	"github.com/ray-clinton/smc-backend/internal/domain"
)

// AnalysisService orchestrates the gap analysis process
type AnalysisService struct {
	llmClient      llm.Client // primary client (Haiku by default)
	deepDiveClient llm.Client // deep-dive client (Sonnet by default)
	retrieval      *RetrievalService
	ingestion      *IngestionService
	threshold      float64
}

// NewAnalysisService creates a new analysis service.
// Result persistence is handled by the JobProcessor via AnalysisRepository.
func NewAnalysisService(llmClient llm.Client, deepDiveClient llm.Client, retrieval *RetrievalService, ingestion *IngestionService, threshold float64) *AnalysisService {
	return &AnalysisService{
		llmClient:      llmClient,
		deepDiveClient: deepDiveClient,
		retrieval:      retrieval,
		ingestion:      ingestion,
		threshold:      threshold,
	}
}

// Analyze performs gap analysis on the provided content.
// It returns a result; the caller is responsible for persisting it.
func (s *AnalysisService) Analyze(ctx context.Context, req domain.AnalysisRequest) (*domain.AnalysisResult, error) {
	if err := validateAnalysisRequest(req); err != nil {
		return nil, err
	}

	topK := getTopKForDepth(req.Depth)

	// Ingest submission for chunk-based retrieval so the LLM only sees the most
	// relevant portions of a large document, not the entire raw text.
	submissionID := uuid.New().String()
	ingestResult, err := s.ingestion.IngestSubmission(ctx, submissionID, req.Content)
	if err != nil {
		return nil, fmt.Errorf("ingest submission: %w", err)
	}
	defer func() {
		if err := s.ingestion.DeleteSubmission(context.Background(), submissionID); err != nil {
			log.Printf("analyze: cleanup submission %s failed: %v", submissionID, err)
		}
	}()

	regulations, err := s.retrieval.RetrieveRegulationsBySection(ctx, req.Content, req.SRPSections, topK)
	if err != nil {
		return nil, fmt.Errorf("retrieve regulations: %w", err)
	}
	if len(regulations) == 0 {
		return nil, domain.ErrSectionNotFound
	}

	// Use regulation text to retrieve the most relevant submission chunks.
	var regTexts []string
	for _, r := range regulations {
		regTexts = append(regTexts, r.Content)
	}
	regQuery := strings.Join(regTexts[:min(3, len(regTexts))], "\n")
	submissionTopK := topK
	if ingestResult.ChunksCount > 0 {
		submissionTopK = min(topK, ingestResult.ChunksCount)
	}
	submissionChunks, err := s.retrieval.RetrieveSubmissionChunks(ctx, submissionID, regQuery, submissionTopK)
	if err != nil {
		return nil, fmt.Errorf("retrieve submission chunks: %w", err)
	}

	var submissionText strings.Builder
	for _, c := range submissionChunks {
		submissionText.WriteString(c.Content)
		submissionText.WriteString("\n\n")
	}

	requirementsText := buildRequirementsContext(regulations)
	prompt := buildAnalysisPrompt(requirementsText, submissionText.String())

	llmReq := llm.NewCompletionRequest(analysisSystemPrompt, prompt)
	llmReq.MaxTokens = getMaxTokensForDepth(req.Depth)
	llmReq.Tools = []llm.Tool{gapAnalysisTool}
	llmReq.ToolChoice = &llm.ToolChoice{Type: "tool", Name: "record_gap_analysis"}

	llmResp, err := s.llmClient.Complete(ctx, llmReq)
	if err != nil {
		return nil, fmt.Errorf("LLM analysis failed: %w", err)
	}

	result, err := parseAnalysisResponse(llmResp.Content)
	if err != nil {
		return nil, fmt.Errorf("parse LLM response: %w", err)
	}

	result.ID = uuid.New().String()
	result.CreatedAt = time.Now()
	result.SourcesCited = extractSources(regulations)
	result.UserID = req.UserID
	result.OrgID = req.OrgID
	result.JobID = req.JobID
	result.Title = req.Title

	return result, nil
}

// GetAnalysis is kept for direct (non-async) retrieval by ID — not used in the job flow.
// Deprecated in favour of AnalysisRepository.Get but kept for backwards compat.
func (s *AnalysisService) GetAnalysis(_ context.Context, _ string) (*domain.AnalysisResult, error) {
	log.Println("AnalysisService.GetAnalysis: use AnalysisRepository.Get instead")
	return nil, domain.ErrAnalysisNotFound
}

// AnalyzeHolistic vectorizes the submission, auto-detects relevant SRP sections via
// relevance scoring, runs per-section gap analysis, and returns a HolisticAnalysisResult.
// The submission vectors are deleted from ChromaDB after analysis regardless of outcome.
func (s *AnalysisService) AnalyzeHolistic(ctx context.Context, req domain.HolisticAnalysisRequest) (*domain.HolisticAnalysisResult, error) {
	if req.Content == "" {
		return nil, domain.ErrMissingContent
	}
	if req.Depth != "" && req.Depth != "quick" && req.Depth != "standard" && req.Depth != "detailed" {
		return nil, domain.ErrInvalidDepth
	}

	submissionID := uuid.New().String()

	// Ingest submission into ChromaDB
	ingestResult, err := s.ingestion.IngestSubmission(ctx, submissionID, req.Content)
	if err != nil {
		return nil, fmt.Errorf("ingest submission: %w", err)
	}
	submissionChunkCount := ingestResult.ChunksCount
	// Always clean up submission vectors when done
	defer func() {
		if err := s.ingestion.DeleteSubmission(context.Background(), submissionID); err != nil {
			log.Printf("holistic: cleanup submission %s failed: %v", submissionID, err)
		}
	}()

	// If the user specified sections, use only those — skip auto-detection to
	// avoid surfacing unrelated sections alongside explicitly chosen ones.
	sectionScores := make(map[string]float64)
	if len(req.SRPHints) > 0 {
		for _, hint := range req.SRPHints {
			sectionScores[hint] = 0 // score 0 = user-specified
		}
	} else {
		// No hints — auto-detect relevant sections from submission content
		detected, err := s.retrieval.DetectRelevantSections(ctx, req.Content, s.threshold)
		if err != nil {
			return nil, fmt.Errorf("detect relevant sections: %w", err)
		}
		sectionScores = detected
	}

	if len(sectionScores) == 0 {
		return nil, domain.ErrSectionNotFound
	}

	log.Printf("holistic: submission %s matched %d sections (threshold=%.2f)", submissionID, len(sectionScores), s.threshold)

	topK := getTopKForDepth(req.Depth)

	type sectionResult struct {
		analysis domain.SectionAnalysis
		err      error
	}

	resultCh := make(chan sectionResult, len(sectionScores))
	sem := make(chan struct{}, 1) // sequential LLM calls to avoid output-token rate limits

	var wg sync.WaitGroup
	for sec, score := range sectionScores {
		sec, score := sec, score
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			sa, err := s.analyzeSection(ctx, submissionID, sec, score, topK, submissionChunkCount, req.Depth, s.llmClient)
			resultCh <- sectionResult{analysis: sa, err: err}
		}()
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	var sections []domain.SectionAnalysis
	for r := range resultCh {
		if r.err != nil {
			log.Printf("holistic: section analysis failed: %v", r.err)
			continue
		}
		sections = append(sections, r.analysis)
	}

	return &domain.HolisticAnalysisResult{
		ID:        uuid.New().String(),
		CreatedAt: time.Now(),
		Title:     req.Title,
		Sections:  sections,
		UserID:    req.UserID,
		OrgID:     req.OrgID,
		JobID:     req.JobID,
	}, nil
}

// AnalyzeDeepDive runs a thorough single-section analysis using the deep-dive LLM client
// (Sonnet). It re-ingests the submission temporarily to retrieve relevant chunks.
func (s *AnalysisService) AnalyzeDeepDive(ctx context.Context, req domain.DeepDiveRequest) (*domain.AnalysisResult, error) {
	if req.Content == "" {
		return nil, domain.ErrMissingContent
	}
	if req.SRPSection == "" {
		return nil, domain.ErrMissingSections
	}
	if req.Depth == "" {
		req.Depth = "detailed"
	}

	submissionID := uuid.New().String()

	ingestResult, err := s.ingestion.IngestSubmission(ctx, submissionID, req.Content)
	if err != nil {
		return nil, fmt.Errorf("ingest submission: %w", err)
	}
	defer func() {
		if err := s.ingestion.DeleteSubmission(context.Background(), submissionID); err != nil {
			log.Printf("deep-dive: cleanup submission %s failed: %v", submissionID, err)
		}
	}()

	topK := getTopKForDepth(req.Depth)
	sa, err := s.analyzeSection(ctx, submissionID, req.SRPSection, 0, topK, ingestResult.ChunksCount, req.Depth, s.deepDiveClient)
	if err != nil {
		return nil, err
	}

	return &domain.AnalysisResult{
		ID:              uuid.New().String(),
		CreatedAt:       time.Now(),
		OverallScore:    sa.OverallScore,
		Coverage:        sa.Coverage,
		Gaps:            sa.Gaps,
		Recommendations: sa.Recommendations,
		SourcesCited:    sa.SourcesCited,
		UserID:          req.UserID,
		OrgID:           req.OrgID,
		JobID:           req.JobID,
		Title:           fmt.Sprintf("Deep Dive: SRP %s", req.SRPSection),
	}, nil
}

func (s *AnalysisService) analyzeSection(ctx context.Context, submissionID, section string, relevanceScore float64, topK, submissionChunkCount int, depth string, client llm.Client) (domain.SectionAnalysis, error) {
	// Retrieve regulation chunks for this section
	regulations, err := s.retrieval.RetrieveRegulationsBySection(ctx, section, []string{section}, topK)
	if err != nil || len(regulations) == 0 {
		return domain.SectionAnalysis{}, fmt.Errorf("retrieve regulations for %s: %w", section, err)
	}

	// Build a query from regulation text to find matching submission chunks
	var regTexts []string
	for _, r := range regulations {
		regTexts = append(regTexts, r.Content)
	}
	regQuery := strings.Join(regTexts[:min(3, len(regTexts))], "\n")

	// Clamp submission topK to the actual number of chunks stored so ChromaDB
	// doesn't error when n_results > collection size. Fallback: use topK if
	// chunk count is unknown (0).
	submissionTopK := topK
	if submissionChunkCount > 0 {
		submissionTopK = min(topK, submissionChunkCount)
	}
	submissionChunks, err := s.retrieval.RetrieveSubmissionChunks(ctx, submissionID, regQuery, submissionTopK)
	if err != nil {
		return domain.SectionAnalysis{}, fmt.Errorf("retrieve submission chunks for %s: %w", section, err)
	}

	requirementsText := buildRequirementsContext(regulations)

	var submissionText strings.Builder
	for _, c := range submissionChunks {
		submissionText.WriteString(c.Content)
		submissionText.WriteString("\n\n")
	}

	prompt := buildAnalysisPrompt(requirementsText, submissionText.String())
	llmReq := llm.NewCompletionRequest(analysisSystemPrompt, prompt)
	llmReq.MaxTokens = getMaxTokensForDepth(depth)
	llmReq.Tools = []llm.Tool{gapAnalysisTool}
	llmReq.ToolChoice = &llm.ToolChoice{Type: "tool", Name: "record_gap_analysis"}

	llmResp, err := client.Complete(ctx, llmReq)
	if err != nil {
		return domain.SectionAnalysis{}, fmt.Errorf("LLM analysis for %s failed: %w", section, err)
	}

	result, err := parseAnalysisResponse(llmResp.Content)
	if err != nil {
		return domain.SectionAnalysis{}, fmt.Errorf("parse LLM response for %s: %w", section, err)
	}

	return domain.SectionAnalysis{
		SRPSection:      section,
		RelevanceScore:  relevanceScore,
		OverallScore:    result.OverallScore,
		Coverage:        result.Coverage,
		Gaps:            result.Gaps,
		Recommendations: result.Recommendations,
		SourcesCited:    extractSources(regulations),
	}, nil
}

func validateAnalysisRequest(req domain.AnalysisRequest) error {
	if len(req.SRPSections) == 0 {
		return domain.ErrMissingSections
	}
	if req.Content == "" {
		return domain.ErrMissingContent
	}
	if req.Depth != "" && req.Depth != "quick" && req.Depth != "standard" && req.Depth != "detailed" {
		return domain.ErrInvalidDepth
	}
	return nil
}

func getTopKForDepth(depth string) int {
	switch depth {
	case "quick":
		return 5
	case "detailed":
		return 20
	default:
		return 10
	}
}

func getMaxTokensForDepth(depth string) int {
	switch depth {
	case "quick":
		return 4096
	case "detailed":
		return 16384
	default:
		return 8192
	}
}

func buildRequirementsContext(regulations []RetrievalResult) string {
	var sb strings.Builder
	for i, reg := range regulations {
		sb.WriteString(fmt.Sprintf("### Requirement %d", i+1))
		if reg.SectionID != "" {
			sb.WriteString(fmt.Sprintf(" (Section %s)", reg.SectionID))
		}
		sb.WriteString("\n")
		sb.WriteString(reg.Content)
		sb.WriteString("\n\n")
	}
	return sb.String()
}

func buildAnalysisPrompt(requirements, submission string) string {
	return fmt.Sprintf(`## Regulatory Requirements
%s

## Supporting Research Data
%s

Analyze the research data against each requirement and identify what information is present, what is incomplete, and what is missing entirely.`, requirements, submission)
}

func extractSources(regulations []RetrievalResult) []string {
	seen := make(map[string]bool)
	var sources []string
	for _, reg := range regulations {
		src := reg.Source
		if reg.SectionID != "" {
			src = fmt.Sprintf("%s Section %s", reg.Source, reg.SectionID)
		}
		if !seen[src] {
			seen[src] = true
			sources = append(sources, src)
		}
	}
	return sources
}

func parseAnalysisResponse(content string) (*domain.AnalysisResult, error) {
	var result domain.AnalysisResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		log.Printf("LLM response parse failed: %s", content)
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	if result.OverallScore < 1 || result.OverallScore > 10 {
		result.OverallScore = 5
	}
	return &result, nil
}

// gapAnalysisTool is the structured output schema Claude must populate.
// Using tool_use guarantees valid JSON — no free-text parsing needed.
var gapAnalysisTool = llm.Tool{
	Name:        "record_gap_analysis",
	Description: "Record the structured gap analysis results for the COL submission review.",
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"overall_score": map[string]any{
				"type":        "integer",
				"description": "Overall compliance score 1 (critical gaps) to 10 (comprehensive).",
			},
			"coverage": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"requirement": map[string]any{"type": "string"},
						"status":      map[string]any{"type": "string", "enum": []string{"ADDRESSED", "PARTIAL", "MISSING"}},
						"evidence":    map[string]any{"type": "string"},
					},
					"required": []string{"requirement", "status", "evidence"},
				},
			},
			"gaps": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"requirement": map[string]any{"type": "string"},
						"details":     map[string]any{"type": "string"},
						"severity":    map[string]any{"type": "string", "enum": []string{"HIGH", "MEDIUM", "LOW"}},
					},
					"required": []string{"requirement", "details", "severity"},
				},
			},
			"recommendations": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"priority":    map[string]any{"type": "integer"},
						"description": map[string]any{"type": "string"},
						"reference":   map[string]any{"type": "string"},
					},
					"required": []string{"priority", "description", "reference"},
				},
			},
		},
		"required": []string{"overall_score", "coverage", "gaps", "recommendations"},
	},
}

const analysisSystemPrompt = `You are a nuclear regulatory expert helping a COL applicant prepare their FSAR. You are reviewing supporting research data, studies, and site characterization work — not a draft FSAR — against NRC Standard Review Plan requirements.

Your job is to identify whether the underlying data and studies contain the information needed to satisfy each regulatory requirement when the FSAR is eventually written. Gaps here mean the applicant needs more data or analysis before they can write a complete, defensible FSAR section.

Analyze the research data against the provided regulatory requirements and identify:
1. Which requirements are well-supported by the data provided
2. Which requirements are partially supported (data exists but is incomplete or insufficiently detailed)
3. Which requirements have no supporting data or studies at all
4. Specific recommendations for what additional data, analysis, or studies are needed

Guidelines:
- Be specific and cite evidence from the research data
- HIGH severity = missing data that will block FSAR completion or trigger an RAI
- MEDIUM severity = data gaps that will weaken the FSAR section or invite scrutiny
- LOW severity = enhancements that would strengthen the eventual FSAR
- Recommendations should specify what data, study, or analysis is needed and why
- Score 1-3 = significant data gaps, 4-6 = moderate gaps, 7-8 = minor gaps, 9-10 = data is comprehensive`
