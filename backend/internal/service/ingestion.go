package service

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"
	"github.com/ray-clinton/smc-backend/internal/adapter/embedding"
	"github.com/ray-clinton/smc-backend/internal/adapter/vectorstore"
	"github.com/ray-clinton/smc-backend/internal/domain"
	"github.com/ray-clinton/smc-backend/pkg/chunking"
	"github.com/ray-clinton/smc-backend/pkg/pdfextract"
)

// batchEmbed embeds texts in batches of batchSize to avoid hitting API limits.
// All chunks are embedded; no data is dropped or truncated.
func batchEmbed(ctx context.Context, embedder embedding.Client, texts []string, batchSize int) ([][]float32, error) {
	if batchSize <= 0 {
		batchSize = 100
	}
	all := make([][]float32, 0, len(texts))
	for i := 0; i < len(texts); i += batchSize {
		end := i + batchSize
		if end > len(texts) {
			end = len(texts)
		}
		batch, err := embedder.Embed(ctx, texts[i:end])
		if err != nil {
			return nil, fmt.Errorf("batch %d-%d: %w", i, end, err)
		}
		all = append(all, batch...)
	}
	return all, nil
}

// IngestionService handles document ingestion into the vector store
type IngestionService struct {
	store     vectorstore.Store
	embedder  embedding.Client
	chunker   chunking.Strategy
	extractor pdfextract.Extractor
}

// NewIngestionService creates a new ingestion service with the given chunking strategy
func NewIngestionService(
	store vectorstore.Store,
	embedder embedding.Client,
	chunker chunking.Strategy,
	extractor pdfextract.Extractor,
) *IngestionService {
	return &IngestionService{
		store:     store,
		embedder:  embedder,
		chunker:   chunker,
		extractor: extractor,
	}
}

// IngestRegulation ingests a regulation document
func (s *IngestionService) IngestRegulation(ctx context.Context, req domain.IngestRequest) (*domain.IngestResult, error) {
	return s.ingest(ctx, vectorstore.CollectionRegulations, req)
}

// IngestPrecedent ingests a precedent document
func (s *IngestionService) IngestPrecedent(ctx context.Context, req domain.IngestRequest) (*domain.IngestResult, error) {
	return s.ingest(ctx, vectorstore.CollectionPrecedents, req)
}

// IngestSubmission chunks and embeds submission content into the submissions collection.
// All chunks carry submission_id in metadata so they can be deleted together after analysis.
func (s *IngestionService) IngestSubmission(ctx context.Context, submissionID, content string) (*domain.IngestResult, error) {
	return s.ingest(ctx, vectorstore.CollectionSubmissions, domain.IngestRequest{
		Source:    domain.SourceFSAR,
		SectionID: submissionID,
		Content:   content,
		Metadata:  map[string]any{"submission_id": submissionID},
	})
}

// DeleteSubmission removes all chunks for a submission from the submissions collection.
func (s *IngestionService) DeleteSubmission(ctx context.Context, submissionID string) error {
	return s.store.DeleteByFilter(ctx, vectorstore.CollectionSubmissions,
		map[string]any{"submission_id": submissionID})
}

// ExtractText extracts plain text from a PDF reader without ingesting it.
func (s *IngestionService) ExtractText(ctx context.Context, r io.Reader) (string, error) {
	if s.extractor == nil {
		return "", fmt.Errorf("PDF extractor not configured")
	}
	result, err := s.extractor.Extract(ctx, r)
	if err != nil {
		return "", fmt.Errorf("%w: %v", domain.ErrPDFExtractionFailed, err)
	}
	return result.Text, nil
}

// IngestPDF extracts text from a PDF reader and ingests it
func (s *IngestionService) IngestPDF(ctx context.Context, collection string, r io.Reader, req domain.IngestRequest) (*domain.IngestResult, error) {
	if s.extractor == nil {
		return nil, fmt.Errorf("PDF extractor not configured")
	}

	result, err := s.extractor.Extract(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrPDFExtractionFailed, err)
	}

	req.Content = result.Text
	if req.Metadata == nil {
		req.Metadata = map[string]any{}
	}
	req.Metadata["page_count"] = result.PageCount
	req.Metadata["extraction_method"] = "pdfcpu"

	return s.ingest(ctx, collection, req)
}

func (s *IngestionService) ingest(ctx context.Context, collection string, req domain.IngestRequest) (*domain.IngestResult, error) {
	if req.Content == "" {
		return nil, domain.ErrMissingContent
	}
	if req.Source == "" {
		return nil, domain.ErrInvalidSource
	}

	if err := s.store.CreateCollection(ctx, collection); err != nil {
		return nil, fmt.Errorf("ensure collection: %w", err)
	}

	docID := uuid.New().String()

	chunks, err := s.chunker.Chunk(req.Content)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrChunkingFailed, err)
	}
	if len(chunks) == 0 {
		return nil, domain.ErrChunkingFailed
	}

	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Content
	}

	embeddings, err := batchEmbed(ctx, s.embedder, texts, 100)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrEmbeddingError, err)
	}

	docs := make([]vectorstore.Document, len(chunks))
	for i, chunk := range chunks {
		metadata := map[string]any{
			"document_id": docID,
			"source":      req.Source,
			"section_id":  req.SectionID,
			"chunk_index": chunk.Index,
		}
		for k, v := range req.Metadata {
			metadata[k] = v
		}
		if req.Title != "" {
			metadata["title"] = req.Title
		}

		docs[i] = vectorstore.Document{
			ID:        fmt.Sprintf("%s-chunk-%d", docID, i),
			Content:   chunk.Content,
			Metadata:  metadata,
			Embedding: embeddings[i],
		}
	}

	if err := s.store.Store(ctx, collection, docs); err != nil {
		return nil, fmt.Errorf("store documents: %w", err)
	}

	return &domain.IngestResult{
		DocumentID:  docID,
		ChunksCount: len(chunks),
		Message:     fmt.Sprintf("ingested %d chunks into %s", len(chunks), collection),
	}, nil
}
