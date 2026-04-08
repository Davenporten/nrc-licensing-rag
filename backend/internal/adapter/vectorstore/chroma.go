package vectorstore

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const chromaAPIBase = "/api/v2/tenants/default_tenant/databases/default_database"

// ChromaStore implements the Store interface for ChromaDB
type ChromaStore struct {
	baseURL    string
	httpClient *http.Client
}

// NewChromaStore creates a new ChromaDB store
func NewChromaStore(baseURL string) *ChromaStore {
	return &ChromaStore{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *ChromaStore) Name() string               { return "chroma" }
func (c *ChromaStore) apiURL(path string) string  { return c.baseURL + chromaAPIBase + path }

// CreateCollection ensures a collection exists (409 conflict is OK)
func (c *ChromaStore) CreateCollection(ctx context.Context, name string) error {
	body, _ := json.Marshal(map[string]string{"name": name})
	req, err := http.NewRequestWithContext(ctx, "POST", c.apiURL("/collections"), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to create collection: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("create collection failed (%d): %s", resp.StatusCode, b)
	}
	return nil
}

// ListCollections returns all collection names
func (c *ChromaStore) ListCollections(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.apiURL("/collections"), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list collections failed (%d): %s", resp.StatusCode, b)
	}

	var cols []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&cols); err != nil {
		return nil, err
	}
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = c.Name
	}
	return names, nil
}

// Store adds documents (with pre-computed embeddings) to a collection
func (c *ChromaStore) Store(ctx context.Context, collection string, docs []Document) error {
	if len(docs) == 0 {
		return nil
	}
	colID, err := c.getCollectionID(ctx, collection)
	if err != nil {
		return err
	}

	ids := make([]string, len(docs))
	documents := make([]string, len(docs))
	metadatas := make([]map[string]any, len(docs))
	embeddings := make([][]float32, len(docs))

	for i, d := range docs {
		ids[i] = d.ID
		documents[i] = d.Content
		metadatas[i] = d.Metadata
		if metadatas[i] == nil {
			metadatas[i] = map[string]any{}
		}
		embeddings[i] = d.Embedding
	}

	body, err := json.Marshal(map[string]any{
		"ids":        ids,
		"documents":  documents,
		"metadatas":  metadatas,
		"embeddings": embeddings,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		c.apiURL(fmt.Sprintf("/collections/%s/add", colID)), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("store failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("store failed (%d): %s", resp.StatusCode, b)
	}
	return nil
}

// QueryByEmbedding searches for similar documents
func (c *ChromaStore) QueryByEmbedding(ctx context.Context, embedding []float32, opts QueryOpts) ([]QueryResult, error) {
	colID, err := c.getCollectionID(ctx, opts.Collection)
	if err != nil {
		return nil, err
	}

	payload := map[string]any{
		"query_embeddings": [][]float32{embedding},
		"n_results":        opts.TopK,
		"include":          []string{"documents", "metadatas", "distances"},
	}
	if len(opts.Filter) > 0 {
		payload["where"] = opts.Filter
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST",
		c.apiURL(fmt.Sprintf("/collections/%s/query", colID)), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("query failed (%d): %s", resp.StatusCode, b)
	}

	var qr struct {
		IDs       [][]string         `json:"ids"`
		Documents [][]string         `json:"documents"`
		Metadatas [][]map[string]any `json:"metadatas"`
		Distances [][]float64        `json:"distances"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&qr); err != nil {
		return nil, err
	}

	var results []QueryResult
	if len(qr.IDs) > 0 {
		for i, id := range qr.IDs[0] {
			doc := Document{ID: id}
			if len(qr.Documents[0]) > i {
				doc.Content = qr.Documents[0][i]
			}
			if len(qr.Metadatas[0]) > i {
				doc.Metadata = qr.Metadatas[0][i]
			}
			score := 0.0
			if len(qr.Distances) > 0 && len(qr.Distances[0]) > i {
				score = 1.0 / (1.0 + qr.Distances[0][i])
			}
			results = append(results, QueryResult{Document: doc, Score: score})
		}
	}
	return results, nil
}

// DeleteByFilter removes all documents matching a metadata filter
func (c *ChromaStore) DeleteByFilter(ctx context.Context, collection string, filter map[string]any) error {
	colID, err := c.getCollectionID(ctx, collection)
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]any{"where": filter})
	req, err := http.NewRequestWithContext(ctx, "POST",
		c.apiURL(fmt.Sprintf("/collections/%s/delete", colID)), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete by filter failed (%d): %s", resp.StatusCode, b)
	}
	return nil
}

// GetAllMetadata returns metadata for all documents in a collection
func (c *ChromaStore) GetAllMetadata(ctx context.Context, collection string) ([]map[string]any, error) {
	colID, err := c.getCollectionID(ctx, collection)
	if err != nil {
		return nil, err
	}
	body, _ := json.Marshal(map[string]any{"include": []string{"metadatas"}, "limit": 10000})
	req, err := http.NewRequestWithContext(ctx, "POST",
		c.apiURL(fmt.Sprintf("/collections/%s/get", colID)), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get all metadata failed (%d): %s", resp.StatusCode, b)
	}
	var result struct {
		Metadatas []map[string]any `json:"metadatas"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Metadatas, nil
}

// Delete removes documents by ID
func (c *ChromaStore) Delete(ctx context.Context, collection string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	colID, err := c.getCollectionID(ctx, collection)
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string][]string{"ids": ids})
	req, err := http.NewRequestWithContext(ctx, "POST",
		c.apiURL(fmt.Sprintf("/collections/%s/delete", colID)), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete failed (%d): %s", resp.StatusCode, b)
	}
	return nil
}

func (c *ChromaStore) getCollectionID(ctx context.Context, name string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.apiURL("/collections/"+name), nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", fmt.Errorf("collection %q not found", name)
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("get collection failed (%d): %s", resp.StatusCode, b)
	}

	var col struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&col); err != nil {
		return "", err
	}
	return col.ID, nil
}
