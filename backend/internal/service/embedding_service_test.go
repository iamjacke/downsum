package service

import (
	"context"
	"testing"

	"github.com/Jacke/downsum/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewEmbeddingService_Validation(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name        string
		config      config.EmbeddingConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "missing API key",
			config: config.EmbeddingConfig{
				Provider: "openai",
				Model:    "text-embedding-3-small",
			},
			expectError: true,
			errorMsg:    "embedding API key is required",
		},
		{
			name: "unsupported provider",
			config: config.EmbeddingConfig{
				Provider: "unsupported",
				APIKey:   "test-key",
			},
			expectError: true,
			errorMsg:    "unsupported embedding provider",
		},
		{
			name: "valid openai config",
			config: config.EmbeddingConfig{
				Provider:   "openai",
				APIKey:     "test-key",
				Model:      "text-embedding-3-small",
				Dimensions: 1536,
			},
			expectError: false,
		},
		{
			name: "valid gemini config",
			config: config.EmbeddingConfig{
				Provider:   "gemini",
				APIKey:     "test-key",
				Model:      "text-embedding-004",
				Dimensions: 768,
			},
			expectError: false,
		},
		{
			name: "defaults applied for openai",
			config: config.EmbeddingConfig{
				Provider: "", // Should default to openai
				APIKey:   "test-key",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := NewEmbeddingService(tt.config, logger)

			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, svc)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, svc)
			}
		})
	}
}

func TestEmbeddingService_GenerateEmbedding_EmptyText(t *testing.T) {
	logger := zap.NewNop()
	cfg := config.EmbeddingConfig{
		Provider: "openai",
		APIKey:   "test-key",
	}

	svc, err := NewEmbeddingService(cfg, logger)
	require.NoError(t, err)

	// Test with empty text
	embedding, err := svc.GenerateEmbedding(context.Background(), "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "text cannot be empty")
	assert.Nil(t, embedding)
}

func TestEmbeddingService_GenerateEmbeddings_EmptySlice(t *testing.T) {
	logger := zap.NewNop()
	cfg := config.EmbeddingConfig{
		Provider: "openai",
		APIKey:   "test-key",
	}

	svc, err := NewEmbeddingService(cfg, logger)
	require.NoError(t, err)

	// Test with empty slice
	embeddings, err := svc.GenerateEmbeddings(context.Background(), []string{})
	require.NoError(t, err)
	assert.Empty(t, embeddings)
}

func TestEmbeddingService_GettersOpenAI(t *testing.T) {
	logger := zap.NewNop()
	cfg := config.EmbeddingConfig{
		Provider:   "openai",
		APIKey:     "test-key",
		Model:      "text-embedding-3-small",
		Dimensions: 1536,
	}

	svc, err := NewEmbeddingService(cfg, logger)
	require.NoError(t, err)

	assert.Equal(t, 1536, svc.GetDimensions())
	assert.Equal(t, "text-embedding-3-small", svc.GetModel())
	assert.Equal(t, "openai", svc.GetProviderName())
}

func TestEmbeddingService_GettersGemini(t *testing.T) {
	logger := zap.NewNop()
	cfg := config.EmbeddingConfig{
		Provider:   "gemini",
		APIKey:     "test-key",
		Model:      "text-embedding-004",
		Dimensions: 768,
	}

	svc, err := NewEmbeddingService(cfg, logger)
	require.NoError(t, err)

	assert.Equal(t, 768, svc.GetDimensions())
	assert.Equal(t, "text-embedding-004", svc.GetModel())
	assert.Equal(t, "gemini", svc.GetProviderName())
}

func TestOpenAIEmbeddingProvider_Defaults(t *testing.T) {
	logger := zap.NewNop()
	cfg := config.EmbeddingConfig{
		APIKey: "test-key",
		// Model and Dimensions not set - should use defaults
	}

	provider, err := NewOpenAIEmbeddingProvider(cfg, logger)
	require.NoError(t, err)

	assert.Equal(t, "text-embedding-3-small", provider.GetModel())
	assert.Equal(t, 1536, provider.GetDimensions())
	assert.Equal(t, "openai", provider.GetProviderName())
}

func TestGeminiEmbeddingProvider_Defaults(t *testing.T) {
	logger := zap.NewNop()
	cfg := config.EmbeddingConfig{
		APIKey: "test-key",
		// Model and Dimensions not set - should use defaults
	}

	provider, err := NewGeminiEmbeddingProvider(cfg, logger)
	require.NoError(t, err)

	assert.Equal(t, "text-embedding-004", provider.GetModel())
	assert.Equal(t, 768, provider.GetDimensions())
	assert.Equal(t, "gemini", provider.GetProviderName())
}

func TestIsVariableDimensionModel(t *testing.T) {
	tests := []struct {
		model    string
		expected bool
	}{
		{"text-embedding-3-small", true},
		{"text-embedding-3-large", true},
		{"text-embedding-ada-002", false},
		{"text-embedding-004", false},
		{"unknown-model", false},
	}

	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			result := isVariableDimensionModel(tt.model)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float32
	}{
		{
			name:     "identical vectors",
			a:        []float32{1, 0, 0},
			b:        []float32{1, 0, 0},
			expected: 1.0,
		},
		{
			name:     "orthogonal vectors",
			a:        []float32{1, 0, 0},
			b:        []float32{0, 1, 0},
			expected: 0.0,
		},
		{
			name:     "opposite vectors",
			a:        []float32{1, 0, 0},
			b:        []float32{-1, 0, 0},
			expected: -1.0,
		},
		{
			name:     "different lengths",
			a:        []float32{1, 2, 3},
			b:        []float32{1, 2},
			expected: 0.0,
		},
		{
			name:     "zero vector a",
			a:        []float32{0, 0, 0},
			b:        []float32{1, 2, 3},
			expected: 0.0,
		},
		{
			name:     "zero vector b",
			a:        []float32{1, 2, 3},
			b:        []float32{0, 0, 0},
			expected: 0.0,
		},
		{
			name:     "similar vectors",
			a:        []float32{1, 2, 3},
			b:        []float32{1, 2, 4},
			expected: 0.9914601, // approximately
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CosineSimilarity(tt.a, tt.b)
			assert.InDelta(t, tt.expected, result, 0.0001)
		})
	}
}

func TestSqrt32(t *testing.T) {
	tests := []struct {
		input    float32
		expected float32
	}{
		{0, 0},
		{1, 1},
		{4, 2},
		{9, 3},
		{16, 4},
	}

	for _, tt := range tests {
		result := sqrt32(tt.input)
		assert.InDelta(t, tt.expected, result, 0.0001)
	}
}
