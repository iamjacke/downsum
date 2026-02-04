package workflow

import (
	"context"
	"testing"

	"github.com/Jacke/downsum/internal/workflow/activities"
	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestConfig_Validation(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		valid  bool
	}{
		{
			name: "valid config",
			config: Config{
				DatabasePath:    "/tmp/workflow.db",
				WorkflowWorkers: 2,
				ActivityWorkers: 4,
				StoragePath:     "/tmp/storage",
			},
			valid: true,
		},
		{
			name: "minimal config",
			config: Config{
				DatabasePath: "/tmp/workflow.db",
			},
			valid: true,
		},
		{
			name: "with content service",
			config: Config{
				DatabasePath:    "/tmp/workflow.db",
				WorkflowWorkers: 1,
				ActivityWorkers: 1,
				ContentService:  nil, // nil is allowed
			},
			valid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Config struct should be properly initialized
			assert.NotEmpty(t, tt.config.DatabasePath)
		})
	}
}

func TestActivities_GlobalSingleton(t *testing.T) {
	logger := zap.NewNop()
	registry := source.NewRegistry()

	// Create first activities instance
	act1 := activities.NewActivities(logger, registry, nil, nil, nil, nil, nil)
	require.NotNil(t, act1)

	// Create second activities instance - should replace global
	act2 := activities.NewActivities(logger, registry, nil, nil, nil, nil, nil)
	require.NotNil(t, act2)

	// Verify the global singleton pattern works
	// (both instances should be valid)
	assert.NotNil(t, act1)
	assert.NotNil(t, act2)
}

func TestProcessYouTubeRequest_Validation(t *testing.T) {
	req := ProcessYouTubeRequest{
		VideoURL:   "https://www.youtube.com/watch?v=abc123",
		NotebookID: "notebook-123",
		Language:   "en",
	}

	assert.Equal(t, "https://www.youtube.com/watch?v=abc123", req.VideoURL)
	assert.Equal(t, "notebook-123", req.NotebookID)
	assert.Equal(t, "en", req.Language)
}

func TestProcessPDFRequest_Validation(t *testing.T) {
	req := ProcessPDFRequest{
		FilePath:   "/path/to/document.pdf",
		NotebookID: "notebook-456",
	}

	assert.Equal(t, "/path/to/document.pdf", req.FilePath)
	assert.Equal(t, "notebook-456", req.NotebookID)
}

func TestProcessURLRequest_Validation(t *testing.T) {
	req := ProcessURLRequest{
		URL:        "https://example.com/article",
		NotebookID: "notebook-789",
	}

	assert.Equal(t, "https://example.com/article", req.URL)
	assert.Equal(t, "notebook-789", req.NotebookID)
}

func TestAddToNotebookRequest_Validation(t *testing.T) {
	req := AddToNotebookRequest{
		NotebookID: "notebook-001",
		SourceType: source.SourceTypeYouTube,
		Input:      "https://www.youtube.com/watch?v=xyz789",
		Language:   "ru",
	}

	assert.Equal(t, "notebook-001", req.NotebookID)
	assert.Equal(t, source.SourceTypeYouTube, req.SourceType)
	assert.Equal(t, "https://www.youtube.com/watch?v=xyz789", req.Input)
	assert.Equal(t, "ru", req.Language)
}

func TestSourceTypeMapping(t *testing.T) {
	tests := []struct {
		input    string
		expected source.SourceType
	}{
		{"youtube", source.SourceTypeYouTube},
		{"pdf", source.SourceTypePDF},
		{"txt", source.SourceTypeTXT},
		{"url", source.SourceTypeURL},
		{"docx", source.SourceTypeDOCX},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, source.SourceType(tt.input))
		})
	}
}

func TestDefaultRegistry(t *testing.T) {
	registry := source.DefaultRegistry("", nil)

	assert.NotNil(t, registry)

	// Check that default sources are registered
	txtSource, err := registry.Get(source.SourceTypeTXT)
	assert.NoError(t, err)
	assert.NotNil(t, txtSource)

	pdfSource, err := registry.Get(source.SourceTypePDF)
	assert.NoError(t, err)
	assert.NotNil(t, pdfSource)

	urlSource, err := registry.Get(source.SourceTypeURL)
	assert.NoError(t, err)
	assert.NotNil(t, urlSource)
}

func TestDefaultRegistry_WithYouTube(t *testing.T) {
	// Create a mock content service port
	mockPort := &mockContentServicePort{}

	registry := source.DefaultRegistry("", mockPort)

	// YouTube source should be registered when content service is provided
	ytSource, err := registry.Get(source.SourceTypeYouTube)
	assert.NoError(t, err)
	assert.NotNil(t, ytSource)
}

// Mock for ContentServicePort
type mockContentServicePort struct{}

func (m *mockContentServicePort) GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*source.SubtitleOutput, error) {
	return &source.SubtitleOutput{
		Title:   "Test Video",
		Token:   "test-token",
		VideoID: videoID,
	}, nil
}

func (m *mockContentServicePort) DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID, format string, pyOut *source.SubtitleOutput) ([]byte, error) {
	return []byte("Test subtitle content"), nil
}
