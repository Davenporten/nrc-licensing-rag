package vectorstore

import "context"

// Document represents a document to store or retrieve
type Document struct {
	ID        string
	Content   string
	Metadata  map[string]any
	Embedding []float32 // optional — may be pre-computed by caller
}

// QueryOpts configures a vector search query
type QueryOpts struct {
	TopK       int
	Collection string
	Filter     map[string]any
}

// QueryResult represents a single search result
type QueryResult struct {
	Document Document
	Score    float64 // similarity score (higher = more similar)
}

// Store is the interface for vector storage operations
type Store interface {
	Store(ctx context.Context, collection string, docs []Document) error
	QueryByEmbedding(ctx context.Context, embedding []float32, opts QueryOpts) ([]QueryResult, error)
	Delete(ctx context.Context, collection string, ids []string) error
	DeleteByFilter(ctx context.Context, collection string, filter map[string]any) error
	GetAllMetadata(ctx context.Context, collection string) ([]map[string]any, error)
	CreateCollection(ctx context.Context, name string) error
	ListCollections(ctx context.Context) ([]string, error)
	Name() string
}

// Collection names
const (
	CollectionRegulations = "regulations"
	CollectionPrecedents  = "precedents"
	CollectionSubmissions = "submissions"
)

// NewQueryOpts creates query options with defaults
func NewQueryOpts(collection string) QueryOpts {
	return QueryOpts{
		TopK:       10,
		Collection: collection,
		Filter:     make(map[string]any),
	}
}

func (o QueryOpts) WithTopK(k int) QueryOpts    { o.TopK = k; return o }
func (o QueryOpts) WithFilter(k string, v any) QueryOpts {
	if o.Filter == nil {
		o.Filter = make(map[string]any)
	}
	o.Filter[k] = v
	return o
}
