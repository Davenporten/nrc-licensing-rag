package service

import (
	"context"
	"fmt"
	"sort"

	"github.com/ray-clinton/smc-backend/internal/adapter/embedding"
	"github.com/ray-clinton/smc-backend/internal/adapter/vectorstore"
	"github.com/ray-clinton/smc-backend/internal/domain"
)

const CollectionRAIPatterns = "rai_patterns"

// RAIPatternService handles RAI pattern matching using vector similarity
type RAIPatternService struct {
	store        vectorstore.Store
	embedder     embedding.Client
	trainingData *TrainingDataService
}

// RAIMatch represents a matched RAI pattern with similarity score
type RAIMatch struct {
	Question   domain.RAIQuestion
	Similarity float64
}

func NewRAIPatternService(store vectorstore.Store, embedder embedding.Client, trainingData *TrainingDataService) *RAIPatternService {
	return &RAIPatternService{store: store, embedder: embedder, trainingData: trainingData}
}

// IngestRAIPatterns ingests RAI questions into the vector store
func (s *RAIPatternService) IngestRAIPatterns(ctx context.Context) error {
	if !s.trainingData.IsLoaded() {
		if err := s.trainingData.Load(ctx); err != nil {
			return fmt.Errorf("load training data: %w", err)
		}
	}

	rais, err := s.trainingData.GetAllRAIs(ctx)
	if err != nil {
		return fmt.Errorf("get RAIs: %w", err)
	}
	if len(rais) == 0 {
		return nil
	}

	_ = s.store.CreateCollection(ctx, CollectionRAIPatterns) // ignore "already exists"

	const batchSize = 50
	var documents []vectorstore.Document

	for i := 0; i < len(rais); i += batchSize {
		end := i + batchSize
		if end > len(rais) {
			end = len(rais)
		}

		texts := make([]string, end-i)
		for j, rai := range rais[i:end] {
			texts[j] = rai.QuestionText
		}

		embeddings, err := s.embedder.Embed(ctx, texts)
		if err != nil {
			return fmt.Errorf("embed RAI batch: %w", err)
		}

		for j, emb := range embeddings {
			rai := rais[i+j]
			documents = append(documents, vectorstore.Document{
				ID:        rai.ID,
				Content:   rai.QuestionText,
				Embedding: emb,
				Metadata: map[string]any{
					"question_id":  rai.ID,
					"srp_section":  rai.SRPSection,
					"source":       rai.Source,
					"was_accepted": rai.WasAccepted,
				},
			})
		}
	}

	if err := s.store.Store(ctx, CollectionRAIPatterns, documents); err != nil {
		return fmt.Errorf("store RAI patterns: %w", err)
	}
	return nil
}

// FindSimilarRAIs finds RAI patterns similar to the given content
func (s *RAIPatternService) FindSimilarRAIs(ctx context.Context, content, srpSection string, topK int) ([]RAIMatch, error) {
	embeddings, err := s.embedder.Embed(ctx, []string{content})
	if err != nil {
		return nil, fmt.Errorf("%w: embed content: %v", domain.ErrRAIPatternError, err)
	}
	if len(embeddings) == 0 {
		return nil, fmt.Errorf("%w: no embedding returned", domain.ErrRAIPatternError)
	}

	opts := vectorstore.NewQueryOpts(CollectionRAIPatterns).WithTopK(topK * 2)
	if srpSection != "" {
		opts = opts.WithFilter("srp_section", normalizeSection(srpSection))
	}

	results, err := s.store.QueryByEmbedding(ctx, embeddings[0], opts)
	if err != nil {
		return s.findSimilarFromTrainingData(ctx, srpSection, topK)
	}

	var matches []RAIMatch
	for _, r := range results {
		if len(matches) >= topK {
			break
		}
		qid, _ := r.Document.Metadata["question_id"].(string)
		sec, _ := r.Document.Metadata["srp_section"].(string)
		src, _ := r.Document.Metadata["source"].(string)

		matches = append(matches, RAIMatch{
			Question: domain.RAIQuestion{
				ID:           qid,
				SRPSection:   sec,
				QuestionText: r.Document.Content,
				Source:       src,
			},
			Similarity: r.Score,
		})
	}
	return matches, nil
}

func (s *RAIPatternService) findSimilarFromTrainingData(ctx context.Context, srpSection string, topK int) ([]RAIMatch, error) {
	questions, err := s.trainingData.GetRAIsBySection(ctx, srpSection)
	if err != nil {
		return nil, err
	}

	var matches []RAIMatch
	for i, q := range questions {
		if i >= topK {
			break
		}
		matches = append(matches, RAIMatch{Question: q, Similarity: 0.5})
	}
	return matches, nil
}

// GetRAIRiskIndicators converts similar RAI matches into risk indicators
func (s *RAIPatternService) GetRAIRiskIndicators(ctx context.Context, content, srpSection string) ([]domain.RAIRiskIndicator, error) {
	matches, err := s.FindSimilarRAIs(ctx, content, srpSection, 10)
	if err != nil {
		return nil, err
	}

	var indicators []domain.RAIRiskIndicator
	for _, m := range matches {
		if m.Similarity < 0.3 {
			continue
		}

		risk := domain.RiskLow
		if m.Similarity >= 0.7 {
			risk = domain.RiskHigh
		} else if m.Similarity >= 0.5 {
			risk = domain.RiskMedium
		}

		indicators = append(indicators, domain.RAIRiskIndicator{
			Pattern:    extractPattern(m.Question.QuestionText),
			Risk:       risk,
			SimilarRAI: m.Question.ID,
			Details:    fmt.Sprintf("Similar to historical RAI with %.0f%% similarity", m.Similarity*100),
		})
	}

	sort.Slice(indicators, func(i, j int) bool {
		order := map[string]int{domain.RiskHigh: 0, domain.RiskMedium: 1, domain.RiskLow: 2}
		return order[indicators[i].Risk] < order[indicators[j].Risk]
	})
	return indicators, nil
}

func extractPattern(text string) string {
	if len(text) <= 100 {
		return text
	}
	short := text[:100]
	for i := len(short) - 1; i > 50; i-- {
		if short[i] == ' ' {
			return short[:i] + "..."
		}
	}
	return short + "..."
}
