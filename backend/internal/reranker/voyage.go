package reranker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const voyageRerankURL = "https://api.voyageai.com/v1/rerank"

// VoyageRerankerConfig holds configuration for the Voyage AI reranker.
type VoyageRerankerConfig struct {
	// APIKey is the Voyage AI API key.
	APIKey string
	// Model is the reranking model to use (e.g., "rerank-2.5").
	Model string
}

type voyageRerankRequest struct {
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
	Model     string   `json:"model"`
	TopK      int      `json:"top_k"`
}

type voyageRerankResponse struct {
	Data []struct {
		Index          int     `json:"index"`
		RelevanceScore float64 `json:"relevance_score"`
	} `json:"data"`
}

// VoyageReranker implements Reranker using the Voyage AI rerank REST endpoint.
type VoyageReranker struct {
	client *http.Client
	apiKey string
	model  string
}

// NewVoyageReranker constructs a VoyageReranker from the given config.
func NewVoyageReranker(cfg VoyageRerankerConfig) *VoyageReranker {
	model := cfg.Model
	if model == "" {
		model = "rerank-2.5"
	}
	return &VoyageReranker{
		client: &http.Client{Timeout: 15 * time.Second},
		apiKey: cfg.APIKey,
		model:  model,
	}
}

// Rerank sends docs to the Voyage reranker and returns the top topK results
// ordered by descending relevance score.
//
// If docs is empty, nil is returned without making a network call.
func (r *VoyageReranker) Rerank(ctx context.Context, query string, docs []Document, topK int) ([]RankedDocument, error) {
	if len(docs) == 0 {
		return nil, nil
	}

	texts := make([]string, len(docs))
	for i, d := range docs {
		texts[i] = d.Content
	}

	payload, err := json.Marshal(voyageRerankRequest{
		Query:     query,
		Documents: texts,
		Model:     r.model,
		TopK:      topK,
	})
	if err != nil {
		return nil, fmt.Errorf("voyage.Rerank: marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, voyageRerankURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("voyage.Rerank: new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.apiKey)

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("voyage.Rerank: http: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("voyage.Rerank: read body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("voyage.Rerank: API error %d: %s", resp.StatusCode, body)
	}

	var vResp voyageRerankResponse
	if err := json.Unmarshal(body, &vResp); err != nil {
		return nil, fmt.Errorf("voyage.Rerank: unmarshal: %w", err)
	}

	// Voyage returns results already ordered by relevance (highest first).
	// d.Index refers to the position of the document in the original docs slice.
	ranked := make([]RankedDocument, len(vResp.Data))
	for i, d := range vResp.Data {
		ranked[i] = RankedDocument{
			Document:    docs[d.Index],
			RerankScore: d.RelevanceScore,
			Rank:        i + 1,
		}
	}
	return ranked, nil
}
