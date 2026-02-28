package service

import (
	"context"
	"testing"

	"github.com/Jacke/downsum/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestRAGChunkingService_ParseSubtitleContent_SRT(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	// SRT format content
	srtContent := `1
00:00:01,000 --> 00:00:05,000
Hello, this is the first subtitle.

2
00:00:06,000 --> 00:00:10,000
And this is the second subtitle.

3
00:00:11,000 --> 00:00:15,000
Finally, the third subtitle.`

	lines := svc.parseSubtitleContent(srtContent, true)

	assert.Len(t, lines, 3)
	assert.Equal(t, "Hello, this is the first subtitle.", lines[0].Text)
	assert.Equal(t, "00:00:01,000", lines[0].StartTime)
	assert.Equal(t, "00:00:05,000", lines[0].EndTime)
	assert.Equal(t, "And this is the second subtitle.", lines[1].Text)
	assert.Equal(t, "Finally, the third subtitle.", lines[2].Text)
}

func TestRAGChunkingService_ParseSubtitleContent_VTT(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	// VTT format content
	vttContent := `WEBVTT
Kind: captions
Language: en

00:00:01.000 --> 00:00:05.000
Hello from VTT format.

00:00:06.000 --> 00:00:10.000
This is the second cue.`

	lines := svc.parseSubtitleContent(vttContent, true)

	assert.Len(t, lines, 2)
	assert.Equal(t, "Hello from VTT format.", lines[0].Text)
	assert.Equal(t, "00:00:01.000", lines[0].StartTime)
	assert.Equal(t, "00:00:05.000", lines[0].EndTime)
	assert.Equal(t, "This is the second cue.", lines[1].Text)
}

func TestRAGChunkingService_ParseSubtitleContent_WithSpeakers(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	// Content with speakers
	content := `1
00:00:01,000 --> 00:00:05,000
[John] Hello everyone, welcome to the show.

2
00:00:06,000 --> 00:00:10,000
[Mary] Thank you John, glad to be here.

3
00:00:11,000 --> 00:00:15,000
HOST: Now let's get started.`

	lines := svc.parseSubtitleContent(content, true)

	assert.Len(t, lines, 3)
	assert.Equal(t, "John", lines[0].Speaker)
	assert.Equal(t, "Hello everyone, welcome to the show.", lines[0].Text)
	assert.Equal(t, "Mary", lines[1].Speaker)
	assert.Equal(t, "HOST", lines[2].Speaker)
}

func TestRAGChunkingService_ParseSubtitleContent_PlainText(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	// Plain text without timestamps
	content := `This is just plain text content.
It doesn't have any timestamps.
Just multiple lines of text.`

	lines := svc.parseSubtitleContent(content, true)

	// Plain text should be parsed as separate lines
	assert.True(t, len(lines) >= 1)
}

func TestRAGChunkingService_ParseSubtitleContent_NoTimestamps(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	// SRT content but preserveTimestamps = false
	srtContent := `1
00:00:01,000 --> 00:00:05,000
Hello world.

2
00:00:06,000 --> 00:00:10,000
Goodbye world.`

	lines := svc.parseSubtitleContent(srtContent, false)

	// When preserveTimestamps is false, we don't parse timestamps
	for _, line := range lines {
		assert.Empty(t, line.StartTime)
		assert.Empty(t, line.EndTime)
	}
}

func TestRAGChunkingService_ChunkSubtitle_SlidingWindow(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	// Create test content
	content := "This is a test sentence. " +
		"Another sentence here. " +
		"Yet another sentence. " +
		"More content follows. " +
		"And even more content. " +
		"Final sentence of the test."

	// Setup mock expectations
	mockRepo.On("DeleteBySubtitle", mock.Anything, int64(123)).Return(nil)
	mockRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	opts := model.ChunkOptions{
		Strategy:           "sliding_window",
		ChunkSize:          20, // Small chunk size for testing
		ChunkOverlap:       5,
		PreserveTimestamps: false,
	}

	chunks, err := svc.ChunkSubtitle(context.Background(), 123, content, opts)

	require.NoError(t, err)
	assert.NotEmpty(t, chunks)

	// Verify chunks have proper structure
	for i, chunk := range chunks {
		assert.NotEmpty(t, chunk.ID)
		assert.Equal(t, int64(123), chunk.SubtitleID)
		assert.Equal(t, i, chunk.ChunkIndex)
		assert.NotEmpty(t, chunk.Content)
		assert.True(t, chunk.TokenCount > 0)
	}

	mockRepo.AssertExpectations(t)
}

func TestRAGChunkingService_ChunkSubtitle_DefaultOptions(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	content := "Test content for chunking."

	// Setup mock expectations
	mockRepo.On("DeleteBySubtitle", mock.Anything, int64(456)).Return(nil)
	mockRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	// Empty options - should use defaults
	opts := model.ChunkOptions{}

	chunks, err := svc.ChunkSubtitle(context.Background(), 456, content, opts)

	require.NoError(t, err)
	assert.NotEmpty(t, chunks)

	mockRepo.AssertExpectations(t)
}

func TestRAGChunkingService_ChunkSubtitle_EmptyContent(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	// Setup mock expectations
	mockRepo.On("DeleteBySubtitle", mock.Anything, int64(789)).Return(nil)

	opts := model.DefaultChunkOptions()

	chunks, err := svc.ChunkSubtitle(context.Background(), 789, "", opts)

	require.NoError(t, err)
	assert.Empty(t, chunks)

	mockRepo.AssertExpectations(t)
}

func TestRAGChunkingService_GetChunks(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	expectedChunks := []*model.SubtitleChunk{
		{ID: "chunk-1", SubtitleID: 123, ChunkIndex: 0, Content: "First chunk"},
		{ID: "chunk-2", SubtitleID: 123, ChunkIndex: 1, Content: "Second chunk"},
	}

	mockRepo.On("GetBySubtitle", mock.Anything, int64(123)).Return(expectedChunks, nil)

	chunks, err := svc.GetChunks(context.Background(), 123)

	require.NoError(t, err)
	assert.Len(t, chunks, 2)
	assert.Equal(t, "chunk-1", chunks[0].ID)
	assert.Equal(t, "chunk-2", chunks[1].ID)

	mockRepo.AssertExpectations(t)
}

func TestRAGChunkingService_GetChunksByIDs(t *testing.T) {
	logger := zap.NewNop()
	tokenCounter, err := NewTokenCounter()
	require.NoError(t, err)

	mockRepo := new(MockChunkRepository)

	svc := NewRAGChunkingService(tokenCounter, mockRepo, logger)

	expectedChunks := []*model.SubtitleChunk{
		{ID: "chunk-1", Content: "First chunk"},
		{ID: "chunk-3", Content: "Third chunk"},
	}

	ids := []string{"chunk-1", "chunk-3"}
	mockRepo.On("GetByIDs", mock.Anything, ids).Return(expectedChunks, nil)

	chunks, err := svc.GetChunksByIDs(context.Background(), ids)

	require.NoError(t, err)
	assert.Len(t, chunks, 2)

	mockRepo.AssertExpectations(t)
}

func TestDefaultChunkOptions(t *testing.T) {
	opts := model.DefaultChunkOptions()

	assert.Equal(t, "sliding_window", opts.Strategy)
	assert.Equal(t, 500, opts.ChunkSize)
	assert.Equal(t, 100, opts.ChunkOverlap)
	assert.True(t, opts.PreserveTimestamps)
	assert.True(t, opts.PreserveSpeakers)
}

func TestMin(t *testing.T) {
	tests := []struct {
		a        int
		b        int
		expected int
	}{
		{1, 2, 1},
		{2, 1, 1},
		{5, 5, 5},
		{0, 10, 0},
		{-1, 1, -1},
	}

	for _, tt := range tests {
		result := min(tt.a, tt.b)
		assert.Equal(t, tt.expected, result)
	}
}
