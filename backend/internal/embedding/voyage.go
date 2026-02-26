package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"
)

const voyageEmbeddingURL = "https://api.voyageai.com/v1/embeddings"

// VoyageConfig holds configuration for the Voyage AI embedding provider.
type VoyageConfig struct {
	APIKey     string
	Model      string
	Dimensions int
	BatchSize  int
}

// VoyageProvider implements Provider using the Voyage AI HTTP API directly.
type VoyageProvider struct {
	apiKey     string
	model      string
	dimensions int
	batchSize  int
	httpClient *http.Client
	logger     *zap.Logger
}

// NewVoyageProvider creates a new VoyageProvider from the given config.
func NewVoyageProvider(cfg VoyageConfig, logger *zap.Logger) (*VoyageProvider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("voyage API key is required")
	}
	if cfg.Model == "" {
		cfg.Model = "voyage-3"
	}
	dims := cfg.Dimensions
	if dims <= 0 {
		dims = 1024
	}
	bs := cfg.BatchSize
	if bs <= 0 {
		bs = 128
	}
	return &VoyageProvider{
		apiKey:     cfg.APIKey,
		model:      cfg.Model,
		dimensions: dims,
		batchSize:  bs,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		logger:     logger,
	}, nil
}

type voyageRequest struct {
	Input     []string `json:"input"`
	Model     string   `json:"model"`
	InputType string   `json:"input_type,omitempty"`
}

type voyageResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
}

// GenerateEmbedding generates an embedding for a single text.
func (p *VoyageProvider) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	results, err := p.GenerateEmbeddings(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("voyage returned no embeddings")
	}
	return results[0], nil
}

// GenerateEmbeddings generates embeddings for a batch of texts.
func (p *VoyageProvider) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}

	var all [][]float32
	for i := 0; i < len(texts); i += p.batchSize {
		end := i + p.batchSize
		if end > len(texts) {
			end = len(texts)
		}
		batch, err := p.processBatch(ctx, texts[i:end])
		if err != nil {
			return nil, fmt.Errorf("voyage batch %d-%d: %w", i, end, err)
		}
		all = append(all, batch...)
	}
	return all, nil
}

func (p *VoyageProvider) processBatch(ctx context.Context, texts []string) ([][]float32, error) {
	body, err := json.Marshal(voyageRequest{Input: texts, Model: p.model, InputType: "document"})
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, voyageEmbeddingURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("voyage HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("voyage API error %d: %s", resp.StatusCode, string(errBody))
	}

	var vResp voyageResponse
	if err := json.NewDecoder(resp.Body).Decode(&vResp); err != nil {
		return nil, fmt.Errorf("decode voyage response: %w", err)
	}

	embeddings := make([][]float32, len(texts))
	for _, item := range vResp.Data {
		if item.Index < len(embeddings) {
			embeddings[item.Index] = item.Embedding
		}
	}
	for i, emb := range embeddings {
		if len(emb) == 0 {
			return nil, fmt.Errorf("missing voyage embedding at index %d", i)
		}
	}
	return embeddings, nil
}

func (p *VoyageProvider) GetDimensions() int    { return p.dimensions }
func (p *VoyageProvider) GetModel() string       { return p.model }
func (p *VoyageProvider) GetProviderName() string { return "voyage" }
