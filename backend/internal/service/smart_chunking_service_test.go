package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// ChunkRepoMock is a mock implementation of ChunkRepository for smart chunking tests
type ChunkRepoMock struct {
	mock.Mock
}

func (m *ChunkRepoMock) Create(ctx context.Context, chunk *model.SubtitleChunk) error {
	args := m.Called(ctx, chunk)
	return args.Error(0)
}

func (m *ChunkRepoMock) CreateBatch(ctx context.Context, chunks []*model.SubtitleChunk) error {
	args := m.Called(ctx, chunks)
	return args.Error(0)
}

func (m *ChunkRepoMock) Get(ctx context.Context, id string) (*model.SubtitleChunk, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.SubtitleChunk), args.Error(1)
}

func (m *ChunkRepoMock) GetByIDs(ctx context.Context, ids []string) ([]*model.SubtitleChunk, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*model.SubtitleChunk), args.Error(1)
}

func (m *ChunkRepoMock) GetBySubtitle(ctx context.Context, subtitleID int64) ([]*model.SubtitleChunk, error) {
	args := m.Called(ctx, subtitleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*model.SubtitleChunk), args.Error(1)
}

func (m *ChunkRepoMock) GetBySubtitleAndIndex(ctx context.Context, subtitleID int64, chunkIndex int) (*model.SubtitleChunk, error) {
	args := m.Called(ctx, subtitleID, chunkIndex)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.SubtitleChunk), args.Error(1)
}

func (m *ChunkRepoMock) Update(ctx context.Context, chunk *model.SubtitleChunk) error {
	args := m.Called(ctx, chunk)
	return args.Error(0)
}

func (m *ChunkRepoMock) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *ChunkRepoMock) DeleteBySubtitle(ctx context.Context, subtitleID int64) error {
	args := m.Called(ctx, subtitleID)
	return args.Error(0)
}

func (m *ChunkRepoMock) CountBySubtitle(ctx context.Context, subtitleID int64) (int64, error) {
	args := m.Called(ctx, subtitleID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *ChunkRepoMock) UpdateChunkSummary(ctx context.Context, chunkID string, summary string) error {
	args := m.Called(ctx, chunkID, summary)
	return args.Error(0)
}

func (m *ChunkRepoMock) UpdateEmbeddingID(ctx context.Context, chunkID string, embeddingID string) error {
	args := m.Called(ctx, chunkID, embeddingID)
	return args.Error(0)
}

// SimpleTokenCounter for testing
type SimpleTokenCounter struct{}

func (s *SimpleTokenCounter) CountTokens(text string) (int, error) {
	// Simple word-based estimation
	words := len(text) / 5
	if words == 0 && len(text) > 0 {
		words = 1
	}

	return words, nil
}

func newTestSmartChunkingService(strategy SmartChunkingStrategy) (*SmartChunkingService, *ChunkRepoMock) {
	logger := zap.NewNop()
	mockRepo := new(ChunkRepoMock)

	config := DefaultSmartChunkingConfig()
	config.Strategy = strategy
	config.MinChunkSize = 10
	config.MaxChunkSize = 100
	config.ChunkOverlap = 10

	// Use real TokenCounter - it's needed for proper chunking tests
	tokenCounter, err := NewTokenCounter()
	if err != nil {
		// Fallback for tests that don't need actual token counting
		return &SmartChunkingService{
			embeddingService: nil,
			tokenCounter:     nil,
			chunkRepo:        mockRepo,
			logger:           logger,
			config:           config,
		}, mockRepo
	}

	return &SmartChunkingService{
		embeddingService: nil,
		tokenCounter:     tokenCounter,
		chunkRepo:        mockRepo,
		logger:           logger,
		config:           config,
	}, mockRepo
}

func TestDefaultSmartChunkingConfig(t *testing.T) {
	config := DefaultSmartChunkingConfig()

	assert.Equal(t, StrategyHybridChunking, config.Strategy)
	assert.Equal(t, float32(0.75), config.SemanticThreshold)
	assert.Equal(t, 100, config.MinChunkSize)
	assert.Equal(t, 1000, config.MaxChunkSize)
	assert.Equal(t, 100, config.ChunkOverlap)
	assert.Equal(t, 3*time.Second, config.TimestampGap)
	assert.True(t, config.PreserveTimestamps)
	assert.True(t, config.PreserveSpeakers)
}

func TestSmartChunkingService_ParseSubtitleContent_SRT(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySlidingWindow)

	// SRT format requires blank lines between entries and after last entry
	srtContent := `1
00:00:01,000 --> 00:00:05,000
Hello, this is the first line.

2
00:00:06,000 --> 00:00:10,000
This is the second line with more content.

3
00:00:11,500 --> 00:00:15,000
And this is the third line.

`

	lines := service.parseSubtitleContent(srtContent)

	assert.Len(t, lines, 3)
	assert.Equal(t, "Hello, this is the first line.", lines[0].Text)
	assert.Equal(t, time.Second, lines[0].StartTime)
	assert.Equal(t, 5*time.Second, lines[0].EndTime)

	assert.Equal(t, "This is the second line with more content.", lines[1].Text)
	assert.Equal(t, 6*time.Second, lines[1].StartTime)
}

func TestSmartChunkingService_ParseSubtitleContent_WithSpeaker(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySlidingWindow)

	// SRT format requires blank lines between entries and after last entry
	content := `1
00:00:01,000 --> 00:00:05,000
[Host] Welcome to the show today.

2
00:00:06,000 --> 00:00:10,000
[Guest] Thank you for having me.

3
00:00:11,000 --> 00:00:15,000
Host: Let's dive into the topic.

`

	lines := service.parseSubtitleContent(content)

	assert.Len(t, lines, 3)
	assert.Equal(t, "Host", lines[0].Speaker)
	assert.Equal(t, "Welcome to the show today.", lines[0].Text)

	assert.Equal(t, "Guest", lines[1].Speaker)
	assert.Equal(t, "Thank you for having me.", lines[1].Text)

	assert.Equal(t, "Host", lines[2].Speaker)
}

func TestSmartChunkingService_ParseSubtitleContent_PlainText(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySlidingWindow)

	content := `This is the first line.
This is the second line.
[Speaker] This has a speaker.
`

	lines := service.parseSubtitleContent(content)

	assert.GreaterOrEqual(t, len(lines), 3)
	assert.Equal(t, "This is the first line.", lines[0].Text)
	assert.Equal(t, "Speaker", lines[2].Speaker)
}

func TestSmartChunkingService_ParseTimestamp(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySlidingWindow)

	tests := []struct {
		name     string
		input    string
		expected time.Duration
	}{
		{
			name:     "SRT format with comma",
			input:    "00:01:30,500",
			expected: time.Minute + 30*time.Second + 500*time.Millisecond,
		},
		{
			name:     "VTT format with dot",
			input:    "00:01:30.500",
			expected: time.Minute + 30*time.Second + 500*time.Millisecond,
		},
		{
			name:     "Hours included",
			input:    "01:30:45,123",
			expected: time.Hour + 30*time.Minute + 45*time.Second + 123*time.Millisecond,
		},
		{
			name:     "Zero timestamp",
			input:    "00:00:00,000",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.parseTimestamp(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSmartChunkingService_SlidingWindowChunk(t *testing.T) {
	service, mockRepo := newTestSmartChunkingService(StrategySlidingWindow)

	mockRepo.On("DeleteBySubtitle", mock.Anything, int64(123)).Return(nil)
	mockRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	content := `This is a test content that should be chunked using the sliding window approach.
It contains multiple sentences that will be split into smaller chunks based on the token count.
The chunking algorithm should preserve the meaning while creating reasonable chunk sizes.
Each chunk should have some overlap with the previous one to maintain context.`

	ctx := context.Background()
	chunks, err := service.ChunkSubtitle(ctx, 123, content, model.ChunkOptions{})

	require.NoError(t, err)
	assert.NotEmpty(t, chunks)

	// Verify chunks are properly indexed
	for i, chunk := range chunks {
		assert.Equal(t, i, chunk.ChunkIndex)
		assert.NotEmpty(t, chunk.ID)
		assert.Equal(t, int64(123), chunk.SubtitleID)
	}
}

func TestSmartChunkingService_SpeakerChunk(t *testing.T) {
	service, mockRepo := newTestSmartChunkingService(StrategySpeakerChunking)

	mockRepo.On("DeleteBySubtitle", mock.Anything, int64(123)).Return(nil)
	mockRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	content := `1
00:00:01,000 --> 00:00:05,000
[Alice] Hello everyone, welcome to the podcast.

2
00:00:06,000 --> 00:00:10,000
[Alice] Today we have a special guest.

3
00:00:11,000 --> 00:00:15,000
[Bob] Thanks for having me, Alice.

4
00:00:16,000 --> 00:00:20,000
[Bob] I'm excited to be here.

5
00:00:21,000 --> 00:00:25,000
[Alice] Let's start with the first question.
`

	ctx := context.Background()
	chunks, err := service.ChunkSubtitle(ctx, 123, content, model.ChunkOptions{})

	require.NoError(t, err)
	assert.NotEmpty(t, chunks)

	// Verify speaker grouping
	foundAlice := false
	foundBob := false

	for _, chunk := range chunks {
		if chunk.Speaker == "Alice" {
			foundAlice = true
		}

		if chunk.Speaker == "Bob" {
			foundBob = true
		}
	}

	assert.True(t, foundAlice, "Should have chunks with Alice as speaker")
	assert.True(t, foundBob, "Should have chunks with Bob as speaker")
}

func TestSmartChunkingService_TimestampChunk(t *testing.T) {
	service, mockRepo := newTestSmartChunkingService(StrategyTimestampChunking)
	service.config.TimestampGap = 5 * time.Second

	mockRepo.On("DeleteBySubtitle", mock.Anything, int64(123)).Return(nil)
	mockRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	content := `1
00:00:01,000 --> 00:00:03,000
First segment of the video.

2
00:00:03,500 --> 00:00:05,000
Still in the first segment.

3
00:00:15,000 --> 00:00:18,000
This should be in a new chunk after the gap.

4
00:00:18,500 --> 00:00:20,000
Still in the second segment.
`

	ctx := context.Background()
	chunks, err := service.ChunkSubtitle(ctx, 123, content, model.ChunkOptions{})

	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(chunks), 2, "Should have at least 2 chunks due to timestamp gap")
}

func TestSmartChunkingService_HybridChunk(t *testing.T) {
	service, mockRepo := newTestSmartChunkingService(StrategyHybridChunking)
	service.config.EnableSpeakerSplit = true
	service.config.EnableTimestampSplit = true
	service.config.TimestampGap = 10 * time.Second

	mockRepo.On("DeleteBySubtitle", mock.Anything, int64(123)).Return(nil)
	mockRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	content := `1
00:00:01,000 --> 00:00:05,000
[Host] Welcome to the show.

2
00:00:06,000 --> 00:00:10,000
[Host] Today we discuss AI.

3
00:00:25,000 --> 00:00:30,000
[Guest] Thanks for having me.

4
00:00:31,000 --> 00:00:35,000
[Guest] I'm excited to share my insights.
`

	ctx := context.Background()
	chunks, err := service.ChunkSubtitle(ctx, 123, content, model.ChunkOptions{})

	require.NoError(t, err)
	assert.NotEmpty(t, chunks)
}

func TestSmartChunkingService_EmptyContent(t *testing.T) {
	service, mockRepo := newTestSmartChunkingService(StrategySlidingWindow)

	mockRepo.On("DeleteBySubtitle", mock.Anything, int64(123)).Return(nil)

	ctx := context.Background()
	chunks, err := service.ChunkSubtitle(ctx, 123, "", model.ChunkOptions{})

	require.NoError(t, err)
	assert.Empty(t, chunks)
}

func TestSmartChunkingService_SingleLineContent(t *testing.T) {
	service, mockRepo := newTestSmartChunkingService(StrategySlidingWindow)

	mockRepo.On("DeleteBySubtitle", mock.Anything, int64(123)).Return(nil)
	mockRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	content := "This is a single line of content."

	ctx := context.Background()
	chunks, err := service.ChunkSubtitle(ctx, 123, content, model.ChunkOptions{})

	require.NoError(t, err)
	assert.Len(t, chunks, 1)
	assert.Contains(t, chunks[0].Content, "single line")
}

func TestSmartChunkingService_GroupBySpeaker(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySpeakerChunking)

	lines := []ParsedLine{
		{Index: 0, Speaker: "Alice", Text: "Hello"},
		{Index: 1, Speaker: "Alice", Text: "World"},
		{Index: 2, Speaker: "Bob", Text: "Hi there"},
		{Index: 3, Speaker: "Bob", Text: "How are you"},
		{Index: 4, Speaker: "Alice", Text: "Back to Alice"},
	}

	groups := service.groupBySpeaker(lines)

	assert.Len(t, groups, 3)
	assert.Len(t, groups[0], 2) // Alice's first group
	assert.Len(t, groups[1], 2) // Bob's group
	assert.Len(t, groups[2], 1) // Alice's second group
}

func TestSmartChunkingService_GroupByTimestampGaps(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategyTimestampChunking)
	service.config.TimestampGap = 5 * time.Second

	lines := []ParsedLine{
		{Index: 0, StartTime: 1 * time.Second, EndTime: 3 * time.Second, Text: "First"},
		{Index: 1, StartTime: 3 * time.Second, EndTime: 5 * time.Second, Text: "Second"},
		{Index: 2, StartTime: 15 * time.Second, EndTime: 18 * time.Second, Text: "Third"}, // 10s gap
		{Index: 3, StartTime: 18 * time.Second, EndTime: 20 * time.Second, Text: "Fourth"},
	}

	groups := service.groupByTimestampGaps(lines)

	assert.Len(t, groups, 2)
	assert.Len(t, groups[0], 2) // First two lines
	assert.Len(t, groups[1], 2) // Last two lines
}

func TestSmartChunkingService_HasSpeakerInfo(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySpeakerChunking)

	linesWithSpeaker := []ParsedLine{
		{Speaker: "", Text: "First"},
		{Speaker: "Alice", Text: "Second"},
	}
	assert.True(t, service.hasSpeakerInfo(linesWithSpeaker))

	linesWithoutSpeaker := []ParsedLine{
		{Speaker: "", Text: "First"},
		{Speaker: "", Text: "Second"},
	}
	assert.False(t, service.hasSpeakerInfo(linesWithoutSpeaker))
}

func TestSmartChunkingService_ExtractSentences(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySlidingWindow)

	lines := []ParsedLine{
		{Text: "This is sentence one. This is sentence two."},
		{Text: "Another sentence here! And one more?"},
	}

	sentences := service.extractSentences(lines)

	assert.GreaterOrEqual(t, len(sentences), 4)
}

func TestSmartChunkingService_FormatDuration(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySlidingWindow)

	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{
			name:     "One minute thirty seconds",
			duration: time.Minute + 30*time.Second + 500*time.Millisecond,
			expected: "00:01:30,500",
		},
		{
			name:     "One hour",
			duration: time.Hour + 15*time.Minute + 30*time.Second,
			expected: "01:15:30,000",
		},
		{
			name:     "Zero",
			duration: 0,
			expected: "00:00:00,000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.formatDuration(tt.duration)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSmartChunkingService_EstimateWordsPerTokens(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySlidingWindow)

	// 100 tokens should estimate to ~133 words (1.33 ratio)
	words := service.estimateWordsPerTokens(100)
	assert.Equal(t, 133, words)

	words = service.estimateWordsPerTokens(500)
	assert.Equal(t, 665, words)
}

func TestSmartChunkingService_FindSemanticBoundaries(t *testing.T) {
	service, _ := newTestSmartChunkingService(StrategySemanticChunking)

	// Simulate embeddings with clear boundary (low similarity at index 2)
	embeddings := [][]float32{
		{1.0, 0.0, 0.0},
		{0.9, 0.1, 0.0}, // Similar to first
		{0.0, 1.0, 0.0}, // Very different - should be boundary
		{0.1, 0.9, 0.0}, // Similar to third
		{0.0, 0.0, 1.0}, // Very different again
	}

	boundaries := service.findSemanticBoundaries(embeddings, 0.5)

	assert.Contains(t, boundaries, 0)              // Start
	assert.Contains(t, boundaries, len(embeddings)) // End
	assert.Greater(t, len(boundaries), 2)          // Should have intermediate boundaries
}

// Benchmark tests
func BenchmarkSmartChunkingService_ParseSubtitleContent(b *testing.B) {
	service, _ := newTestSmartChunkingService(StrategySlidingWindow)

	content := generateLargeSRTContent(100)

	b.ResetTimer()

	for i := 0; i < b.N; i++ { //nolint:wsl_v5
		_ = service.parseSubtitleContent(content)
	}
}

func BenchmarkSmartChunkingService_SlidingWindowChunk(b *testing.B) {
	service, mockRepo := newTestSmartChunkingService(StrategySlidingWindow)

	mockRepo.On("DeleteBySubtitle", mock.Anything, mock.Anything).Return(nil)
	mockRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	content := generateLargeSRTContent(100)
	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ { //nolint:wsl_v5
		_, _ = service.ChunkSubtitle(ctx, int64(i), content, model.ChunkOptions{})
	}
}

func BenchmarkSmartChunkingService_SpeakerChunk(b *testing.B) {
	service, mockRepo := newTestSmartChunkingService(StrategySpeakerChunking)

	mockRepo.On("DeleteBySubtitle", mock.Anything, mock.Anything).Return(nil)
	mockRepo.On("CreateBatch", mock.Anything, mock.Anything).Return(nil)

	content := generateSRTWithSpeakers(100)
	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ { //nolint:wsl_v5
		_, _ = service.ChunkSubtitle(ctx, int64(i), content, model.ChunkOptions{})
	}
}

// Helper functions for benchmarks
func generateLargeSRTContent(lines int) string {
	var sb strings.Builder

	for i := 0; i < lines; i++ {
		startSec := i * 3
		endSec := startSec + 3
		sb.WriteString(strings.Join([]string{
			string(rune('0' + i%10)),
			"\n",
			formatTime(startSec), " --> ", formatTime(endSec), "\n",
			"This is line number ", string(rune('0'+i%10)), " with some content for testing.\n\n",
		}, ""))
	}

	return sb.String()
}

func generateSRTWithSpeakers(lines int) string {
	speakers := []string{"Alice", "Bob", "Charlie"}

	var sb strings.Builder

	for i := 0; i < lines; i++ {
		startSec := i * 3
		endSec := startSec + 3
		speaker := speakers[i%len(speakers)]
		sb.WriteString(strings.Join([]string{
			string(rune('0' + i%10)),
			"\n",
			formatTime(startSec), " --> ", formatTime(endSec), "\n",
			"[", speaker, "] This is line number ", string(rune('0'+i%10)), " with content.\n\n",
		}, ""))
	}

	return sb.String()
}

func formatTime(seconds int) string {
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60

	return strings.Join([]string{
		padZero(h, 2), ":", padZero(m, 2), ":", padZero(s, 2), ",000",
	}, "")
}
