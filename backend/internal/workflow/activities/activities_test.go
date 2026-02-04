package activities

import (
	"context"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewActivities(t *testing.T) {
	logger := zap.NewNop()
	registry := source.NewRegistry()

	activities := NewActivities(logger, registry, nil, nil, nil, nil, nil)

	assert.NotNil(t, activities)
	assert.NotNil(t, activities.logger)
	assert.NotNil(t, activities.sourceRegistry)

	// Check global was set
	global := getGlobalActivities()
	assert.Equal(t, activities, global)
}

func TestGetGlobalActivities_NotInitialized(t *testing.T) {
	// Reset global
	globalMu.Lock()
	oldGlobal := globalActivities
	globalActivities = nil
	globalMu.Unlock()

	defer func() {
		globalMu.Lock()
		globalActivities = oldGlobal
		globalMu.Unlock()
	}()

	global := getGlobalActivities()
	assert.Nil(t, global)
}

func TestFetchContent_NotInitialized(t *testing.T) {
	// Reset global
	globalMu.Lock()
	oldGlobal := globalActivities
	globalActivities = nil
	globalMu.Unlock()

	defer func() {
		globalMu.Lock()
		globalActivities = oldGlobal
		globalMu.Unlock()
	}()

	ctx := context.Background()
	_, err := FetchContent(ctx, FetchInput{
		SourceType: source.SourceTypeYouTube,
		Input:      "test",
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "activities not initialized")
}

func TestChunkContent_NotInitialized(t *testing.T) {
	globalMu.Lock()
	oldGlobal := globalActivities
	globalActivities = nil
	globalMu.Unlock()

	defer func() {
		globalMu.Lock()
		globalActivities = oldGlobal
		globalMu.Unlock()
	}()

	ctx := context.Background()
	_, err := ChunkContent(ctx, ChunkInput{
		ContentID: "test",
		Text:      "some text",
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "activities not initialized")
}

func TestEmbedChunks_NotInitialized(t *testing.T) {
	globalMu.Lock()
	oldGlobal := globalActivities
	globalActivities = nil
	globalMu.Unlock()

	defer func() {
		globalMu.Lock()
		globalActivities = oldGlobal
		globalMu.Unlock()
	}()

	ctx := context.Background()
	_, err := EmbedChunks(ctx, EmbedInput{
		ContentID: "test",
		Texts:     []string{"text1", "text2"},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "activities not initialized")
}

func TestSummarize_NotInitialized(t *testing.T) {
	globalMu.Lock()
	oldGlobal := globalActivities
	globalActivities = nil
	globalMu.Unlock()

	defer func() {
		globalMu.Lock()
		globalActivities = oldGlobal
		globalMu.Unlock()
	}()

	ctx := context.Background()
	_, err := Summarize(ctx, SummarizeInput{
		ContentID: "test",
		Text:      "some text to summarize",
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "activities not initialized")
}

func TestCheckSourceAvailability_NotInitialized(t *testing.T) {
	globalMu.Lock()
	oldGlobal := globalActivities
	globalActivities = nil
	globalMu.Unlock()

	defer func() {
		globalMu.Lock()
		globalActivities = oldGlobal
		globalMu.Unlock()
	}()

	ctx := context.Background()
	_, err := CheckSourceAvailability(ctx, CheckSourceInput{
		SourceType: source.SourceTypeYouTube,
		Input:      "test",
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "activities not initialized")
}

func TestBuildSummaryPrompt(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		language string
		style    string
		contains []string
	}{
		{
			name:     "default style",
			text:     "Test content",
			language: "en",
			style:    "",
			contains: []string{"clear and concise summary", "Language: en", "Test content"},
		},
		{
			name:     "brief style",
			text:     "Test content",
			language: "ru",
			style:    "brief",
			contains: []string{"very brief summary", "2-3 sentences", "Language: ru"},
		},
		{
			name:     "detailed style",
			text:     "Test content",
			language: "en",
			style:    "detailed",
			contains: []string{"detailed, comprehensive summary", "all key points"},
		},
		{
			name:     "technical style",
			text:     "Test content",
			language: "en",
			style:    "technical",
			contains: []string{"technical summary", "specifics and details"},
		},
		{
			name:     "empty language defaults to en",
			text:     "Test content",
			language: "",
			style:    "",
			contains: []string{"Language: en"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildSummaryPrompt(tt.text, tt.language, tt.style)
			for _, expected := range tt.contains {
				assert.Contains(t, result, expected)
			}
		})
	}
}

func TestChunkContent_WithFallback(t *testing.T) {
	logger := zap.NewNop()
	registry := source.NewRegistry()

	// Initialize activities without chunking service (will use fallback)
	activities := NewActivities(logger, registry, nil, nil, nil, nil, nil)
	require.NotNil(t, activities)

	ctx := context.Background()
	input := ChunkInput{
		ContentID: "test-content-id",
		Text:      "This is a test text that should be chunked. It contains multiple sentences. Each sentence adds more content to test the chunking functionality.",
		Strategy:  "sliding_window",
		ChunkSize: 50,
		Overlap:   10,
	}

	output, err := ChunkContent(ctx, input)

	require.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, "test-content-id", output.ContentID)
	assert.Greater(t, output.ChunkCount, 0)
	assert.Len(t, output.Chunks, output.ChunkCount)
}

func TestChunkContent_DefaultOptions(t *testing.T) {
	logger := zap.NewNop()
	registry := source.NewRegistry()

	activities := NewActivities(logger, registry, nil, nil, nil, nil, nil)
	require.NotNil(t, activities)

	ctx := context.Background()
	input := ChunkInput{
		ContentID: "test-content-id",
		Text:      "Short text for chunking test.",
		// No strategy, chunk size, or overlap specified - should use defaults
	}

	output, err := ChunkContent(ctx, input)

	require.NoError(t, err)
	assert.NotNil(t, output)
	assert.Greater(t, output.ChunkCount, 0)
}

func TestEmbedChunks_NoEmbeddingService(t *testing.T) {
	logger := zap.NewNop()
	registry := source.NewRegistry()

	// Initialize without embedding service
	activities := NewActivities(logger, registry, nil, nil, nil, nil, nil)
	require.NotNil(t, activities)

	ctx := context.Background()
	input := EmbedInput{
		ContentID: "test-content-id",
		Texts:     []string{"text1", "text2"},
	}

	_, err := EmbedChunks(ctx, input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "embedding service not available")
}

func TestSummarize_NoProviderFactory(t *testing.T) {
	logger := zap.NewNop()
	registry := source.NewRegistry()

	// Initialize without provider factory
	activities := NewActivities(logger, registry, nil, nil, nil, nil, nil)
	require.NotNil(t, activities)

	ctx := context.Background()
	input := SummarizeInput{
		ContentID: "test-content-id",
		Text:      "Some text to summarize",
	}

	_, err := Summarize(ctx, input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "provider factory not available")
}

// Input/Output type tests

func TestFetchInput_Validation(t *testing.T) {
	input := FetchInput{
		SourceType: source.SourceTypeYouTube,
		Input:      "https://youtube.com/watch?v=abc123",
		Language:   "en",
		Options:    map[string]any{"format": "srt"},
	}

	assert.Equal(t, source.SourceTypeYouTube, input.SourceType)
	assert.Equal(t, "https://youtube.com/watch?v=abc123", input.Input)
	assert.Equal(t, "en", input.Language)
	assert.Equal(t, "srt", input.Options["format"])
}

func TestFetchOutput_Fields(t *testing.T) {
	now := time.Now()
	output := FetchOutput{
		ContentID:   "content-123",
		Title:       "Test Video",
		SourceType:  source.SourceTypeYouTube,
		ContentType: source.ContentTypeSubtitle,
		CharCount:   1000,
		Language:    "en",
		FetchedAt:   now,
	}

	assert.Equal(t, "content-123", output.ContentID)
	assert.Equal(t, "Test Video", output.Title)
	assert.Equal(t, source.SourceTypeYouTube, output.SourceType)
	assert.Equal(t, source.ContentTypeSubtitle, output.ContentType)
	assert.Equal(t, 1000, output.CharCount)
	assert.Equal(t, "en", output.Language)
	assert.Equal(t, now, output.FetchedAt)
}

func TestChunkInput_Defaults(t *testing.T) {
	input := ChunkInput{
		ContentID: "content-123",
		Text:      "Some text",
	}

	// These should use defaults when processing
	assert.Equal(t, "", input.Strategy)
	assert.Equal(t, 0, input.ChunkSize)
	assert.Equal(t, 0, input.Overlap)
}

func TestSummarizeInput_ProviderChain(t *testing.T) {
	input := SummarizeInput{
		ContentID:  "content-123",
		NotebookID: "notebook-456",
		Text:       "Text to summarize",
		Language:   "en",
		Style:      "detailed",
		Providers:  []string{"claude", "openai", "openrouter"},
		Model:      "gpt-4",
	}

	assert.Len(t, input.Providers, 3)
	assert.Equal(t, "claude", input.Providers[0])
	assert.Equal(t, "gpt-4", input.Model)
}

func TestCheckSourceOutput_Available(t *testing.T) {
	output := CheckSourceOutput{
		Available: true,
		Error:     "",
	}

	assert.True(t, output.Available)
	assert.Empty(t, output.Error)
}

func TestCheckSourceOutput_Unavailable(t *testing.T) {
	output := CheckSourceOutput{
		Available: false,
		Error:     "video not found",
	}

	assert.False(t, output.Available)
	assert.Equal(t, "video not found", output.Error)
}
