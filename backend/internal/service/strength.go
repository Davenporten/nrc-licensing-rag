package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ray-clinton/smc-backend/internal/domain"
)

// StrengthAssessmentService orchestrates FSAR section strength assessment
type StrengthAssessmentService struct {
	assessor     StrengthAssessor
	retrieval    *RetrievalService
	raiPatterns  *RAIPatternService
	trainingData *TrainingDataService
	ingestion    *IngestionService
	threshold    float64
}

// NewStrengthAssessmentService creates a new strength assessment service.
// Result persistence is handled by the JobProcessor via StrengthRepository.
func NewStrengthAssessmentService(
	assessor StrengthAssessor,
	retrieval *RetrievalService,
	raiPatterns *RAIPatternService,
	trainingData *TrainingDataService,
	ingestion *IngestionService,
	threshold float64,
) *StrengthAssessmentService {
	return &StrengthAssessmentService{
		assessor:     assessor,
		retrieval:    retrieval,
		raiPatterns:  raiPatterns,
		trainingData: trainingData,
		ingestion:    ingestion,
		threshold:    threshold,
	}
}

// Assess performs a strength assessment on FSAR content and returns the result
func (s *StrengthAssessmentService) Assess(ctx context.Context, req domain.StrengthAssessmentRequest) (*domain.StrengthAssessmentResult, error) {
	start := time.Now()

	if err := validateStrengthRequest(req); err != nil {
		return nil, err
	}

	topK := topKForStrengthDepth(req.Depth)

	// Step 1: LLM-based strength assessment
	score, err := s.assessor.AssessStrength(ctx, req.Content, req.SRPSection)
	if err != nil {
		return nil, fmt.Errorf("strength assessment: %w", err)
	}

	// Step 2: Retrieve similar precedents
	var precedentMatches int
	if s.retrieval != nil {
		precedents, err := s.retrieval.RetrievePrecedents(ctx, req.Content, topK)
		if err == nil {
			precedentMatches = len(precedents)
		}
	}

	// Step 3: RAI pattern matching
	var similarRAIs []domain.SimilarRAI
	var additionalIndicators []domain.RAIRiskIndicator
	if s.raiPatterns != nil {
		matches, err := s.raiPatterns.FindSimilarRAIs(ctx, req.Content, req.SRPSection, topK)
		if err == nil && len(matches) > 0 {
			similarRAIs = ConvertToSimilarRAIs(matches)
			indicators, err := s.raiPatterns.GetRAIRiskIndicators(ctx, req.Content, req.SRPSection)
			if err == nil {
				additionalIndicators = indicators
			}
		}
	}

	// Step 4: Merge risk indicators (deduplicate by SimilarRAI field)
	riskIndicators := score.RiskIndicators
	for _, ind := range additionalIndicators {
		exists := false
		for _, ex := range riskIndicators {
			if ex.SimilarRAI == ind.SimilarRAI {
				exists = true
				break
			}
		}
		if !exists {
			riskIndicators = append(riskIndicators, ind)
		}
	}

	// Step 5: Calculate composite RAI risk
	raiRisk := calculateRAIRisk(score.Score, len(riskIndicators), len(similarRAIs))

	return &domain.StrengthAssessmentResult{
		ID:                uuid.New().String(),
		CreatedAt:         time.Now(),
		SRPSection:        req.SRPSection,
		StrengthScore:     score.Score,
		QualityLabel:      score.QualityLabel,
		RAIRiskPercent:    raiRisk,
		RAIRiskIndicators: riskIndicators,
		SimilarRAIs:       similarRAIs,
		Recommendations:   score.Recommendations,
		UserID:            req.UserID,
		OrgID:             req.OrgID,
		JobID:             req.JobID,
		Title:             req.Title,
		Metadata: domain.AssessmentMetadata{
			Assessor:           s.assessor.Name(),
			RegulatoryCoverage: score.Coverage,
			PrecedentMatches:   precedentMatches,
			ProcessingTimeMS:   time.Since(start).Milliseconds(),
		},
	}, nil
}

// AssessHolistic auto-detects (or uses provided hints) SRP sections and runs
// Assess() per section, returning a HolisticStrengthResult with per-section tabs.
func (s *StrengthAssessmentService) AssessHolistic(ctx context.Context, req domain.HolisticStrengthRequest) (*domain.HolisticStrengthResult, error) {
	if req.Content == "" {
		return nil, domain.ErrMissingContent
	}
	if req.Depth != "" && req.Depth != "quick" && req.Depth != "standard" && req.Depth != "detailed" {
		return nil, domain.ErrInvalidDepth
	}

	sectionScores := make(map[string]float64)
	if len(req.SRPHints) > 0 {
		for _, hint := range req.SRPHints {
			sectionScores[hint] = 0
		}
	} else {
		detected, err := s.retrieval.DetectRelevantSections(ctx, req.Content, s.threshold)
		if err != nil {
			return nil, fmt.Errorf("detect relevant sections: %w", err)
		}
		sectionScores = detected
	}

	if len(sectionScores) == 0 {
		return nil, domain.ErrSectionNotFound
	}

	// Ingest submission so we can retrieve section-relevant chunks per section,
	// avoiding the token limit when the document is large.
	submissionID := uuid.New().String()
	ingestResult, err := s.ingestion.IngestSubmission(ctx, submissionID, req.Content)
	if err != nil {
		return nil, fmt.Errorf("ingest submission: %w", err)
	}
	submissionChunkCount := ingestResult.ChunksCount
	defer func() {
		if err := s.ingestion.DeleteSubmission(context.Background(), submissionID); err != nil {
			log.Printf("holistic-strength: cleanup submission %s failed: %v", submissionID, err)
		}
	}()

	log.Printf("holistic-strength: %d sections to assess", len(sectionScores))

	topK := topKForStrengthDepth(req.Depth)

	type sectionResult struct {
		result domain.SectionStrengthResult
		err    error
	}

	resultCh := make(chan sectionResult, len(sectionScores))
	sem := make(chan struct{}, 1) // sequential to avoid rate limits

	var wg sync.WaitGroup
	for sec, score := range sectionScores {
		sec, score := sec, score
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// Retrieve regulation chunks for this section to use as query
			regulations, err := s.retrieval.RetrieveRegulationsBySection(ctx, sec, []string{sec}, topK)
			if err != nil || len(regulations) == 0 {
				resultCh <- sectionResult{err: fmt.Errorf("retrieve regulations for %s: %w", sec, err)}
				return
			}
			var regTexts []string
			for _, r := range regulations {
				regTexts = append(regTexts, r.Content)
			}
			regQuery := strings.Join(regTexts[:min(3, len(regTexts))], "\n")

			// Retrieve submission chunks relevant to this section
			submissionTopK := topK
			if submissionChunkCount > 0 {
				submissionTopK = min(topK, submissionChunkCount)
			}
			submissionChunks, err := s.retrieval.RetrieveSubmissionChunks(ctx, submissionID, regQuery, submissionTopK)
			if err != nil {
				resultCh <- sectionResult{err: fmt.Errorf("retrieve submission chunks for %s: %w", sec, err)}
				return
			}
			var chunkText strings.Builder
			for _, c := range submissionChunks {
				chunkText.WriteString(c.Content)
				chunkText.WriteString("\n\n")
			}

			assessReq := domain.StrengthAssessmentRequest{
				SRPSection: sec,
				Content:    chunkText.String(),
				Depth:      req.Depth,
				UserID:     req.UserID,
				OrgID:      req.OrgID,
			}
			res, err := s.Assess(ctx, assessReq)
			if err != nil {
				resultCh <- sectionResult{err: fmt.Errorf("assess %s: %w", sec, err)}
				return
			}
			resultCh <- sectionResult{result: domain.SectionStrengthResult{
				SRPSection:        sec,
				RelevanceScore:    score,
				StrengthScore:     res.StrengthScore,
				QualityLabel:      res.QualityLabel,
				RAIRiskPercent:    res.RAIRiskPercent,
				RAIRiskIndicators: res.RAIRiskIndicators,
				SimilarRAIs:       res.SimilarRAIs,
				Recommendations:   res.Recommendations,
				Metadata:          res.Metadata,
			}}
		}()
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	var sections []domain.SectionStrengthResult
	for r := range resultCh {
		if r.err != nil {
			log.Printf("holistic-strength: %v", r.err)
			continue
		}
		sections = append(sections, r.result)
	}

	return &domain.HolisticStrengthResult{
		ID:        uuid.New().String(),
		CreatedAt: time.Now(),
		Title:     req.Title,
		Sections:  sections,
		UserID:    req.UserID,
		OrgID:     req.OrgID,
		JobID:     req.JobID,
	}, nil
}

func validateStrengthRequest(req domain.StrengthAssessmentRequest) error {
	if req.SRPSection == "" {
		return domain.NewValidationError("srp_section", "SRP section is required")
	}
	if req.Content == "" {
		return domain.ErrMissingContent
	}
	if req.Depth != "" && req.Depth != "quick" && req.Depth != "standard" && req.Depth != "detailed" {
		return domain.ErrInvalidDepth
	}
	return nil
}

func topKForStrengthDepth(depth string) int {
	switch depth {
	case "quick":
		return 3
	case "detailed":
		return 15
	default:
		return 7
	}
}

func calculateRAIRisk(strengthScore, indicatorCount, similarRAICount int) int {
	base := 100 - strengthScore
	base += min(indicatorCount*5, 20)
	base += min(similarRAICount*3, 15)
	if base < 0 {
		return 0
	}
	if base > 100 {
		return 100
	}
	return base
}

