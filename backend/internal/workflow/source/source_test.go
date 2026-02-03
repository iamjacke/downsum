package source

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRegistry(t *testing.T) {
	registry := NewRegistry()

	assert.NotNil(t, registry)
	assert.NotNil(t, registry.sources)
}

func TestRegistry_Register(t *testing.T) {
	registry := NewRegistry()

	// Create a mock source
	mockSource := &MockSource{
		sourceType: SourceTypeTXT,
	}

	registry.Register(mockSource)

	// Verify it was registered
	source, exists := registry.sources[SourceTypeTXT]
	assert.True(t, exists)
	assert.Equal(t, mockSource, source)
}

func TestRegistry_Get(t *testing.T) {
	registry := NewRegistry()

	mockSource := &MockSource{
		sourceType: SourceTypePDF,
	}
	registry.Register(mockSource)

	// Get existing source
	source, err := registry.Get(SourceTypePDF)
	assert.NoError(t, err)
	assert.Equal(t, mockSource, source)

	// Get non-existing source
	_, err = registry.Get(SourceTypeYouTube)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not registered")
}

func TestRegistry_Fetch(t *testing.T) {
	registry := NewRegistry()

	mockSource := &MockSource{
		sourceType: SourceTypeTXT,
		fetchResult: &RawContent{
			ID:         "test-id",
			Title:      "Test Title",
			SourceType: SourceTypeTXT,
			Data:       []byte("test content"),
		},
	}
	registry.Register(mockSource)

	ctx := context.Background()
	result, err := registry.Fetch(ctx, SourceTypeTXT, "test-input", FetchOptions{})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test-id", result.ID)
	assert.Equal(t, "Test Title", result.Title)
}

func TestRegistry_Fetch_SourceNotFound(t *testing.T) {
	registry := NewRegistry()

	ctx := context.Background()
	_, err := registry.Fetch(ctx, SourceTypeYouTube, "test-input", FetchOptions{})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not registered")
}

func TestRegistry_IsAvailable(t *testing.T) {
	registry := NewRegistry()

	mockSource := &MockSource{
		sourceType:  SourceTypeTXT,
		isAvailable: true,
	}
	registry.Register(mockSource)

	ctx := context.Background()
	available, err := registry.IsAvailable(ctx, SourceTypeTXT, "test-input")

	assert.NoError(t, err)
	assert.True(t, available)
}

func TestRegistry_IsAvailable_SourceNotFound(t *testing.T) {
	registry := NewRegistry()

	ctx := context.Background()
	available, err := registry.IsAvailable(ctx, SourceTypeYouTube, "test-input")

	assert.Error(t, err)
	assert.False(t, available)
}

func TestRegistry_GetAll(t *testing.T) {
	registry := NewRegistry()

	mock1 := &MockSource{sourceType: SourceTypeTXT}
	mock2 := &MockSource{sourceType: SourceTypePDF}

	registry.Register(mock1)
	registry.Register(mock2)

	all := registry.GetAll()
	assert.Len(t, all, 2)
}

func TestSourceType_String(t *testing.T) {
	tests := []struct {
		sourceType SourceType
		expected   string
	}{
		{SourceTypeYouTube, "youtube"},
		{SourceTypePDF, "pdf"},
		{SourceTypeTXT, "txt"},
		{SourceTypeURL, "url"},
		{SourceTypeDOCX, "docx"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, string(tt.sourceType))
		})
	}
}

func TestContentType_String(t *testing.T) {
	tests := []struct {
		contentType ContentType
		expected    string
	}{
		{ContentTypeSubtitle, "subtitle"},
		{ContentTypeText, "text"},
		{ContentTypeMarkdown, "markdown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, string(tt.contentType))
		})
	}
}

func TestFetchOptions(t *testing.T) {
	opts := FetchOptions{
		Language:     "en",
		Quality:      "high",
		ForceRefresh: true,
	}

	assert.Equal(t, "en", opts.Language)
	assert.Equal(t, "high", opts.Quality)
	assert.True(t, opts.ForceRefresh)
}

func TestRawContent_Fields(t *testing.T) {
	content := RawContent{
		ID:          "raw-123",
		Title:       "Test Content",
		SourceType:  SourceTypeYouTube,
		ContentType: ContentTypeSubtitle,
		Data:        []byte("raw data here"),
		MimeType:    "text/plain",
		Language:    "en",
		Metadata: map[string]any{
			"duration": 300,
		},
	}

	assert.Equal(t, "raw-123", content.ID)
	assert.Equal(t, "Test Content", content.Title)
	assert.Equal(t, SourceTypeYouTube, content.SourceType)
	assert.Equal(t, ContentTypeSubtitle, content.ContentType)
	assert.Equal(t, []byte("raw data here"), content.Data)
	assert.Equal(t, "text/plain", content.MimeType)
	assert.Equal(t, "en", content.Language)
	assert.Equal(t, 300, content.Metadata["duration"])
}

func TestExtractedContent_Fields(t *testing.T) {
	chunks := []Chunk{
		{ID: "chunk-1", Content: "First chunk", Index: 0},
		{ID: "chunk-2", Content: "Second chunk", Index: 1},
	}

	extracted := ExtractedContent{
		Text:      "Full extracted text",
		Chunks:    chunks,
		WordCount: 100,
		CharCount: 500,
		Language:  "en",
	}

	assert.Equal(t, "Full extracted text", extracted.Text)
	assert.Len(t, extracted.Chunks, 2)
	assert.Equal(t, 100, extracted.WordCount)
	assert.Equal(t, 500, extracted.CharCount)
	assert.Equal(t, "en", extracted.Language)
}

func TestChunk_Fields(t *testing.T) {
	chunk := Chunk{
		ID:        "chunk-123",
		Content:   "Chunk content here",
		Index:     5,
		StartTime: "00:01:00",
		EndTime:   "00:02:00",
		Speaker:   "John",
	}

	assert.Equal(t, "chunk-123", chunk.ID)
	assert.Equal(t, "Chunk content here", chunk.Content)
	assert.Equal(t, 5, chunk.Index)
	assert.Equal(t, "00:01:00", chunk.StartTime)
	assert.Equal(t, "00:02:00", chunk.EndTime)
	assert.Equal(t, "John", chunk.Speaker)
}

func TestSplitTextIntoChunks(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		chunkSize int
		overlap   int
		minChunks int
	}{
		{
			name:      "short text",
			text:      "Hello world",
			chunkSize: 100,
			overlap:   10,
			minChunks: 1,
		},
		{
			name:      "long text with overlap",
			text:      "This is a longer text that should be split into multiple chunks with some overlap between them.",
			chunkSize: 30,
			overlap:   5,
			minChunks: 2,
		},
		{
			name:      "empty text",
			text:      "",
			chunkSize: 100,
			overlap:   10,
			minChunks: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chunks := SplitTextIntoChunks(tt.text, tt.chunkSize, tt.overlap)
			assert.GreaterOrEqual(t, len(chunks), tt.minChunks)

			// Verify each chunk has required fields
			for i, chunk := range chunks {
				assert.NotEmpty(t, chunk.ID)
				assert.Equal(t, i, chunk.Index)
				if tt.text != "" {
					assert.NotEmpty(t, chunk.Content)
				}
			}
		})
	}
}

func TestSplitTextIntoChunks_ChunkContent(t *testing.T) {
	text := "AAAAAAAAAA BBBBBBBBBB CCCCCCCCCC DDDDDDDDDD"
	chunks := SplitTextIntoChunks(text, 15, 3)

	require.Greater(t, len(chunks), 1)

	// First chunk should start from beginning
	assert.True(t, len(chunks[0].Content) > 0)

	// Verify chunks have indices
	for i, chunk := range chunks {
		assert.Equal(t, i, chunk.Index)
	}
}

// MockSource implements Source interface for testing
type MockSource struct {
	sourceType    SourceType
	fetchResult   *RawContent
	fetchError    error
	extractResult *ExtractedContent
	extractError  error
	isAvailable   bool
	availError    error
	validateError error
}

func (m *MockSource) Type() SourceType {
	return m.sourceType
}

func (m *MockSource) Fetch(ctx context.Context, input string, opts FetchOptions) (*RawContent, error) {
	if m.fetchError != nil {
		return nil, m.fetchError
	}
	return m.fetchResult, nil
}

func (m *MockSource) IsAvailable(ctx context.Context, input string) (bool, error) {
	if m.availError != nil {
		return false, m.availError
	}
	return m.isAvailable, nil
}

func (m *MockSource) Validate(input string) error {
	return m.validateError
}

func (m *MockSource) Extract(ctx context.Context, raw *RawContent) (*ExtractedContent, error) {
	if m.extractError != nil {
		return nil, m.extractError
	}
	return m.extractResult, nil
}
