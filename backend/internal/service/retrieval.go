package service

import (
	"context"
	"fmt"
	"log"
	"sort"

	"github.com/ray-clinton/smc-backend/internal/adapter/embedding"
	"github.com/ray-clinton/smc-backend/internal/adapter/vectorstore"
	"github.com/ray-clinton/smc-backend/pkg/chunking"
)

// RetrievalService handles searching the vector store
type RetrievalService struct {
	store    vectorstore.Store
	embedder embedding.Client
}

// NewRetrievalService creates a new retrieval service
func NewRetrievalService(store vectorstore.Store, embedder embedding.Client) *RetrievalService {
	return &RetrievalService{store: store, embedder: embedder}
}

// RetrievalResult represents a retrieved document with relevance info
type RetrievalResult struct {
	Content    string
	Source     string
	SectionID  string
	DocumentID string
	Score      float64
	Metadata   map[string]any
}

// fsarFilter excludes Environmental Standard Review Plan (NUREG-1555) chunks from
// FSAR-focused analysis. ESRP content is for Environmental Reports — a separate COL
// deliverable reviewed against different NRC criteria.
var fsarFilter = map[string]any{
	"document_type": map[string]any{"$ne": "esrp"},
}

// fsarSectionFilter combines the ESRP exclusion with a section_id equality check
// using ChromaDB's $and operator.
func fsarSectionFilter(sectionID string) map[string]any {
	return map[string]any{
		"$and": []map[string]any{
			{"section_id": sectionID},
			{"document_type": map[string]any{"$ne": "esrp"}},
		},
	}
}

// RetrieveRegulations searches for relevant regulations
func (s *RetrievalService) RetrieveRegulations(ctx context.Context, query string, topK int) ([]RetrievalResult, error) {
	return s.retrieve(ctx, vectorstore.CollectionRegulations, query, topK, fsarFilter)
}

// RetrieveRegulationsBySection searches for regulations filtered by SRP section(s)
func (s *RetrievalService) RetrieveRegulationsBySection(ctx context.Context, query string, sectionIDs []string, topK int) ([]RetrievalResult, error) {
	var allResults []RetrievalResult
	seen := make(map[string]bool)

	for _, sid := range sectionIDs {
		results, err := s.retrieve(ctx, vectorstore.CollectionRegulations, query, topK,
			fsarSectionFilter(sid))
		if err != nil {
			return nil, fmt.Errorf("retrieve section %s: %w", sid, err)
		}
		for _, r := range results {
			key := r.DocumentID + r.Content[:min(50, len(r.Content))]
			if !seen[key] {
				seen[key] = true
				allResults = append(allResults, r)
			}
		}
	}

	if len(allResults) > topK {
		allResults = allResults[:topK]
	}
	return allResults, nil
}

// RetrievePrecedents searches for relevant precedent documents
func (s *RetrievalService) RetrievePrecedents(ctx context.Context, query string, topK int) ([]RetrievalResult, error) {
	return s.retrieve(ctx, vectorstore.CollectionPrecedents, query, topK, nil)
}

// queryChunkSize is larger than ingestion chunks — we want meaningful query segments
// without splitting mid-concept. No overlap needed for querying.
var queryChunkOpts = chunking.Options{
	ChunkSize:    4000,
	ChunkOverlap: 0,
	SplitOnWords: true,
}

// queryTokenBudget is the max tokens we'll send in a single Embed() call.
// OpenAI's hard limit is 300K tokens per request; we use 200K to leave headroom.
const queryTokenBudget = 200_000

// chunkQuery splits query content into segments sized for retrieval.
// The number of chunks is dynamic: short documents use fewer chunks, large
// documents use more — up to the token budget ceiling. For documents that
// exceed the budget we sample evenly so every part of the document contributes.
func chunkQuery(query string) []string {
	chunks := chunking.ChunkText(query, queryChunkOpts)
	if len(chunks) == 0 {
		return []string{query}
	}

	// How many chunks fit within the token budget?
	// queryChunkOpts.ChunkSize chars / 4 ≈ tokens per chunk
	tokensPerChunk := queryChunkOpts.ChunkSize / 4
	maxChunks := queryTokenBudget / tokensPerChunk
	if maxChunks < 1 {
		maxChunks = 1
	}

	if len(chunks) <= maxChunks {
		// All chunks fit — use them all
		texts := make([]string, len(chunks))
		for i, c := range chunks {
			texts[i] = c.Content
		}
		return texts
	}

	// Document exceeds budget — sample evenly across it
	selected := make([]chunking.Chunk, maxChunks)
	step := float64(len(chunks)-1) / float64(maxChunks-1)
	for i := 0; i < maxChunks; i++ {
		selected[i] = chunks[int(float64(i)*step)]
	}

	texts := make([]string, len(selected))
	for i, c := range selected {
		texts[i] = c.Content
	}
	return texts
}

func (s *RetrievalService) retrieve(ctx context.Context, collection, query string, topK int, filter map[string]any) ([]RetrievalResult, error) {
	queryChunks := chunkQuery(query)

	embeddings, err := batchEmbed(ctx, s.embedder, queryChunks, 100)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embedding returned for query")
	}

	opts := vectorstore.NewQueryOpts(collection).WithTopK(topK)
	for k, v := range filter {
		opts = opts.WithFilter(k, v)
	}

	// Query ChromaDB once per chunk embedding, deduplicate by content
	seen := make(map[string]bool)
	var allResults []RetrievalResult

	for _, emb := range embeddings {
		results, err := s.store.QueryByEmbedding(ctx, emb, opts)
		if err != nil {
			return nil, fmt.Errorf("vector store query: %w", err)
		}
		for _, r := range results {
			key := r.Document.Content[:min(100, len(r.Document.Content))]
			if seen[key] {
				continue
			}
			seen[key] = true

			rr := RetrievalResult{
				Content:  r.Document.Content,
				Score:    r.Score,
				Metadata: r.Document.Metadata,
			}
			if src, ok := r.Document.Metadata["source"].(string); ok {
				rr.Source = src
			}
			if sid, ok := r.Document.Metadata["section_id"].(string); ok {
				rr.SectionID = sid
			}
			if did, ok := r.Document.Metadata["document_id"].(string); ok {
				rr.DocumentID = did
			}
			allResults = append(allResults, rr)
		}
	}

	// Sort by relevance score descending, return top-K
	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].Score > allResults[j].Score
	})
	if len(allResults) > topK {
		allResults = allResults[:topK]
	}

	return allResults, nil
}

// ListRegulationSections returns the distinct section_id values present in the regulations collection.
func (s *RetrievalService) ListRegulationSections(ctx context.Context) ([]string, error) {
	metas, err := s.store.GetAllMetadata(ctx, vectorstore.CollectionRegulations)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var sections []string
	for _, m := range metas {
		if sid, ok := m["section_id"].(string); ok && sid != "" && !seen[sid] {
			seen[sid] = true
			sections = append(sections, sid)
		}
	}
	return sections, nil
}

// RetrieveSubmissionChunks queries the submissions collection filtered by submission_id.
func (s *RetrievalService) RetrieveSubmissionChunks(ctx context.Context, submissionID, query string, topK int) ([]RetrievalResult, error) {
	return s.retrieve(ctx, vectorstore.CollectionSubmissions, query, topK,
		map[string]any{"submission_id": submissionID})
}

// DetectRelevantSections takes submission content, chunks it, embeds each chunk,
// queries the regulations collection, and tallies the max relevance score per
// section_id. Returns sections whose max score meets or exceeds the threshold.
//
// Querying submission→regulations (not regulations→submission) is the correct
// direction: it asks "which regulation sections does this submission text resemble?"
// rather than "does this submission resemble the regulation?"  Regulatory language
// and applicant language describe the same topics differently, so the submission-first
// direction produces reliably higher scores for genuinely relevant sections.
func (s *RetrievalService) DetectRelevantSections(ctx context.Context, content string, threshold float64) (map[string]float64, error) {
	queryChunks := chunkQuery(content)

	embeddings, err := batchEmbed(ctx, s.embedder, queryChunks, 100)
	if err != nil {
		return nil, fmt.Errorf("embed submission chunks: %w", err)
	}

	opts := vectorstore.NewQueryOpts(vectorstore.CollectionRegulations).WithTopK(25)
	opts.Filter = fsarFilter

	// Track both the sum of scores and the count of appearances per section.
	// Raw sum has a length bias: a regulatory guide with 200 chunks will always
	// outscore a short SRP section with 3 chunks even if the SRP section is more
	// relevant. Average score (sum/count) normalises this out.
	sectionScoreSum := make(map[string]float64)
	sectionHits := make(map[string]int)

	for _, emb := range embeddings {
		results, err := s.store.QueryByEmbedding(ctx, emb, opts)
		if err != nil {
			continue
		}
		for _, r := range results {
			sid, ok := r.Document.Metadata["section_id"].(string)
			if !ok || sid == "" {
				continue
			}
			sectionScoreSum[sid] += r.Score
			sectionHits[sid]++
		}
	}

	// Rank by average score across all appearances.
	const maxSections = 12

	type secScore struct {
		id  string
		avg float64
		hits int
	}
	ranked := make([]secScore, 0, len(sectionScoreSum))
	for sid, sum := range sectionScoreSum {
		hits := sectionHits[sid]
		ranked = append(ranked, secScore{sid, sum / float64(hits), hits})
	}
	sort.Slice(ranked, func(i, j int) bool {
		return ranked[i].avg > ranked[j].avg
	})

	log.Printf("detect: top sections by average score (keeping up to %d):", maxSections)
	relevant := make(map[string]float64)
	for i, s := range ranked {
		log.Printf("  rank=%d section=%s avg=%.4f hits=%d", i+1, s.id, s.avg, s.hits)
		if i < maxSections {
			relevant[s.id] = s.avg
		}
	}
	log.Printf("detect: selected %d sections", len(relevant))
	return relevant, nil
}

// ListCollections returns available collections
func (s *RetrievalService) ListCollections(ctx context.Context) ([]string, error) {
	return s.store.ListCollections(ctx)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
