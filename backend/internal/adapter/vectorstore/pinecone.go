package vectorstore

import (
	"context"
	"fmt"
)

// PineconeStore is a stub for Pinecone vector storage.
// Load this when VECTOR_STORE_TYPE=pinecone.
//
// TODO: implement using the Pinecone REST API (https://docs.pinecone.io).
type PineconeStore struct {
	apiKey    string
	indexName string
}

func NewPineconeStore(apiKey, indexName string) *PineconeStore {
	return &PineconeStore{apiKey: apiKey, indexName: indexName}
}

func (s *PineconeStore) Name() string { return "pinecone" }

func (s *PineconeStore) notImpl(op string) error {
	return fmt.Errorf("pinecone store %s: not implemented", op)
}

func (s *PineconeStore) Store(_ context.Context, _ string, _ []Document) error {
	panic(s.notImpl("Store"))
}
func (s *PineconeStore) QueryByEmbedding(_ context.Context, _ []float32, _ QueryOpts) ([]QueryResult, error) {
	panic(s.notImpl("QueryByEmbedding"))
}
func (s *PineconeStore) Delete(_ context.Context, _ string, _ []string) error {
	panic(s.notImpl("Delete"))
}
func (s *PineconeStore) DeleteByFilter(_ context.Context, _ string, _ map[string]any) error {
	panic(s.notImpl("DeleteByFilter"))
}
func (s *PineconeStore) GetAllMetadata(_ context.Context, _ string) ([]map[string]any, error) {
	panic(s.notImpl("GetAllMetadata"))
}
func (s *PineconeStore) CreateCollection(_ context.Context, _ string) error {
	panic(s.notImpl("CreateCollection"))
}
func (s *PineconeStore) ListCollections(_ context.Context) ([]string, error) {
	panic(s.notImpl("ListCollections"))
}
