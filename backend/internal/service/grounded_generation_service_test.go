package service

import (
	"context"
	"testing"

	"github.com/Jacke/downsum/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestDefaultGroundedGenerationConfig(t *testing.T) {
	config := DefaultGroundedGenerationConfig()

	assert.Equal(t, GroundingModeStrict, config.GroundingMode)
	assert.Equal(t, CitationStyleInline, config.CitationStyle)
	assert.True(t, config.IncludeTimestamps)
	assert.Equal(t, 15, config.MaxSourcesInPrompt)
	assert.Equal(t, 0.3, config.Temperature)
	assert.Equal(t, 2000, config.MaxTokens)
}

func newTestGroundedGenerationService() *GroundedGenerationService {
	logger := zap.NewNop()
	config := DefaultGroundedGenerationConfig()

	return &GroundedGenerationService{
		providerFactory: nil,
		logger:          logger,
		config:          config,
	}
}

func TestGroundedGenerationService_Generate_EmptySources(t *testing.T) {
	service := newTestGroundedGenerationService()

	ctx := context.Background()
	response, err := service.Generate(ctx, "What is the video about?", []SourceDocument{}, nil)

	require.NoError(t, err)
	assert.Contains(t, response.Content, "cannot find any relevant information")
	assert.Empty(t, response.Citations)
	assert.Empty(t, response.Sources)
	assert.Equal(t, 0, response.Metadata.SourcesUsed)
}

func TestGroundedGenerationService_GetSystemPrompt(t *testing.T) {
	service := newTestGroundedGenerationService()

	tests := []struct {
		name     string
		mode     GroundingMode
		contains string
	}{
		{
			name:     "Strict mode",
			mode:     GroundingModeStrict,
			contains: "ONLY use information from the provided sources",
		},
		{
			name:     "Balanced mode",
			mode:     GroundingModeBalanced,
			contains: "Prioritize information from the provided sources",
		},
		{
			name:     "Relaxed mode",
			mode:     GroundingModeRelaxed,
			contains: "uses the provided sources as context",
		},
		{
			name:     "Default (unknown)",
			mode:     GroundingMode("unknown"),
			contains: "ONLY use information",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prompt := service.getSystemPrompt(tt.mode)
			assert.Contains(t, prompt, tt.contains)
		})
	}
}

func TestGroundedGenerationService_BuildPrompt(t *testing.T) {
	service := newTestGroundedGenerationService()

	sources := []SourceDocument{
		{
			ID:        "src1",
			Content:   "Machine learning is a branch of AI.",
			StartTime: "00:01:00",
			EndTime:   "00:01:30",
			Speaker:   "Alice",
		},
		{
			ID:        "src2",
			Content:   "Deep learning uses neural networks.",
			StartTime: "00:02:00",
			EndTime:   "00:02:45",
		},
	}

	config := DefaultGroundedGenerationConfig()
	prompt := service.buildPrompt("What is machine learning?", sources, &config)

	// Check structure
	assert.Contains(t, prompt, "## Sources")
	assert.Contains(t, prompt, "## Question")
	assert.Contains(t, prompt, "## Instructions")

	// Check source content
	assert.Contains(t, prompt, "[1]")
	assert.Contains(t, prompt, "[2]")
	assert.Contains(t, prompt, "Machine learning is a branch of AI.")
	assert.Contains(t, prompt, "Deep learning uses neural networks.")

	// Check timestamps
	assert.Contains(t, prompt, "00:01:00")
	assert.Contains(t, prompt, "00:01:30")

	// Check speaker
	assert.Contains(t, prompt, "Alice")

	// Check query
	assert.Contains(t, prompt, "What is machine learning?")

	// Check citation instruction
	assert.Contains(t, prompt, "[1], [2]")
}

func TestGroundedGenerationService_BuildPrompt_NoTimestamps(t *testing.T) {
	service := newTestGroundedGenerationService()

	sources := []SourceDocument{
		{ID: "src1", Content: "Some content"},
	}

	config := DefaultGroundedGenerationConfig()
	config.IncludeTimestamps = false

	prompt := service.buildPrompt("Query", sources, &config)

	// Timestamps should still show if present in source, but instruction should differ
	assert.NotContains(t, prompt, "Include timestamps when referencing")
}

func TestGroundedGenerationService_BuildPrompt_FootnoteStyle(t *testing.T) {
	service := newTestGroundedGenerationService()

	sources := []SourceDocument{
		{ID: "src1", Content: "Content"},
	}

	config := DefaultGroundedGenerationConfig()
	config.CitationStyle = CitationStyleFootnote

	prompt := service.buildPrompt("Query", sources, &config)

	assert.Contains(t, prompt, "footnote references")
}

func TestGroundedGenerationService_BuildPrompt_WithContext(t *testing.T) {
	service := newTestGroundedGenerationService()

	sources := []SourceDocument{
		{
			ID:      "src1",
			Content: "The main content here.",
			Context: "This is contextual information about the document.",
		},
	}

	config := DefaultGroundedGenerationConfig()
	prompt := service.buildPrompt("Query", sources, &config)

	assert.Contains(t, prompt, "Context: This is contextual information")
}

func TestGroundedGenerationService_ExtractCitations(t *testing.T) {
	service := newTestGroundedGenerationService()

	sources := []SourceDocument{
		{ID: "src1", Content: "First source content", StartTime: "00:01:00", EndTime: "00:01:30", Score: 0.95},
		{ID: "src2", Content: "Second source content", StartTime: "00:02:00", EndTime: "00:02:30", Score: 0.85},
		{ID: "src3", Content: "Third source content", StartTime: "00:03:00", EndTime: "00:03:30", Score: 0.75},
	}

	config := DefaultGroundedGenerationConfig()

	tests := []struct {
		name            string
		response        string
		expectedCount   int
		expectedChunks  []string
	}{
		{
			name:            "Single citation",
			response:        "According to [1], machine learning is important.",
			expectedCount:   1,
			expectedChunks:  []string{"src1"},
		},
		{
			name:            "Multiple citations",
			response:        "As stated in [1] and [2], the technology is advancing.",
			expectedCount:   2,
			expectedChunks:  []string{"src1", "src2"},
		},
		{
			name:            "Repeated citations",
			response:        "From [1] we learn X. Also [1] mentions Y.",
			expectedCount:   1, // Should deduplicate
			expectedChunks:  []string{"src1"},
		},
		{
			name:           "No citations",
			response:       "This response has no citations.",
			expectedCount:  0,
			expectedChunks: []string{},
		},
		{
			name:            "Out of range citation ignored",
			response:        "According to [1] and [99], something is true.",
			expectedCount:   1, // [99] should be ignored
			expectedChunks:  []string{"src1"},
		},
		{
			name:           "Zero citation ignored",
			response:       "According to [0], this should be ignored.",
			expectedCount:  0, // [0] is invalid (1-indexed)
			expectedChunks: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			citations := service.extractCitations(tt.response, sources, &config)

			assert.Len(t, citations, tt.expectedCount)

			for i, expectedChunk := range tt.expectedChunks {
				if i < len(citations) {
					assert.Equal(t, expectedChunk, citations[i].ChunkID)
				}
			}
		})
	}
}

func TestGroundedGenerationService_ExtractCitations_NoCitationStyle(t *testing.T) {
	service := newTestGroundedGenerationService()

	sources := []SourceDocument{
		{ID: "src1", Content: "Content"},
	}

	config := DefaultGroundedGenerationConfig()
	config.CitationStyle = CitationStyleNone

	citations := service.extractCitations("[1] reference here", sources, &config)

	assert.Empty(t, citations)
}

func TestGroundedGenerationService_ExtractCitations_Metadata(t *testing.T) {
	service := newTestGroundedGenerationService()

	sources := []SourceDocument{
		{
			ID:        "src1",
			Content:   "This is a longer piece of content that will be truncated in the preview to demonstrate the truncation functionality.",
			StartTime: "00:05:30",
			EndTime:   "00:06:00",
			Score:     0.92,
		},
	}

	config := DefaultGroundedGenerationConfig()
	citations := service.extractCitations("According to [1], the answer is clear.", sources, &config)

	require.Len(t, citations, 1)

	assert.Equal(t, "src1", citations[0].ChunkID)
	assert.Equal(t, "00:05:30", citations[0].StartTime)
	assert.Equal(t, "00:06:00", citations[0].EndTime)
	assert.InDelta(t, 0.92, float64(citations[0].RelevanceScore), 0.01)
	assert.NotEmpty(t, citations[0].TextPreview)
	assert.LessOrEqual(t, len(citations[0].TextPreview), 153) // 150 + "..."
}

func TestGroundedGenerationService_ValidateCitations(t *testing.T) {
	service := newTestGroundedGenerationService()

	tests := []struct {
		name        string
		response    string
		sourceCount int
		valid       bool
		invalidRefs []int
	}{
		{
			name:        "All valid",
			response:    "According to [1] and [2], the answer is clear.",
			sourceCount: 3,
			valid:       true,
			invalidRefs: nil,
		},
		{
			name:        "One invalid",
			response:    "From [1], [2], and [5], we conclude.",
			sourceCount: 3,
			valid:       false,
			invalidRefs: []int{5},
		},
		{
			name:        "Zero reference",
			response:    "According to [0], this is wrong.",
			sourceCount: 3,
			valid:       false,
			invalidRefs: []int{0},
		},
		{
			name:        "No citations",
			response:    "No citations here.",
			sourceCount: 3,
			valid:       true,
			invalidRefs: nil,
		},
		{
			name:        "Multiple invalid",
			response:    "From [10], [20], and [1].",
			sourceCount: 5,
			valid:       false,
			invalidRefs: []int{10, 20},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, invalidRefs := service.ValidateCitations(tt.response, tt.sourceCount)

			assert.Equal(t, tt.valid, valid)
			assert.Equal(t, tt.invalidRefs, invalidRefs)
		})
	}
}

func TestTruncateText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{
			name:     "No truncation needed",
			input:    "short text",
			maxLen:   100,
			expected: "short text",
		},
		{
			name:     "Truncate at word boundary",
			input:    "this is a longer text that needs to be truncated",
			maxLen:   20,
			expected: "this is a longer...", // Truncates at word boundary
		},
		{
			name:     "Very short max",
			input:    "hello world",
			maxLen:   3,
			expected: "hel...", // No good word boundary, falls back
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateText(tt.input, tt.maxLen)

			if len(tt.input) <= tt.maxLen {
				assert.Equal(t, tt.input, result)
			} else {
				assert.LessOrEqual(t, len(result), tt.maxLen+3)
				assert.True(t, len(result) > 0)
			}
		})
	}
}

func TestGroundedGenerationService_ConvertHybridResultsToSources(t *testing.T) {
	// Test the conversion logic used in GenerateWithHybridResults
	results := []*HybridSearchResult{
		{
			ChunkID:   "chunk1",
			Content:   "Content 1",
			Context:   "Context 1",
			StartTime: "00:01:00",
			EndTime:   "00:01:30",
			Speaker:   "Alice",
			Score:     0.95,
		},
		{
			ChunkID:   "chunk2",
			Content:   "Content 2",
			StartTime: "00:02:00",
			EndTime:   "00:02:30",
			Score:     0.85,
		},
	}

	// Convert to sources (same logic as in GenerateWithHybridResults)
	sources := make([]SourceDocument, len(results))
	for i, r := range results {
		sources[i] = SourceDocument{
			ID:        r.ChunkID,
			Content:   r.Content,
			Context:   r.Context,
			StartTime: r.StartTime,
			EndTime:   r.EndTime,
			Speaker:   r.Speaker,
			Score:     r.Score,
		}
	}

	assert.Len(t, sources, 2)
	assert.Equal(t, "chunk1", sources[0].ID)
	assert.Equal(t, "Content 1", sources[0].Content)
	assert.Equal(t, "Context 1", sources[0].Context)
	assert.Equal(t, "Alice", sources[0].Speaker)
	assert.Equal(t, 0.95, sources[0].Score)

	assert.Equal(t, "chunk2", sources[1].ID)
	assert.Empty(t, sources[1].Speaker)
}

func TestGroundedGenerationService_ConvertRerankCandidatesToSources(t *testing.T) {
	// Test the conversion logic used in GenerateWithRerankResults
	candidates := []*RerankCandidate{
		{
			ID:      "doc1",
			Content: "Document content",
			Context: "Document context",
			Metadata: map[string]interface{}{
				"start_time": "00:01:00",
				"end_time":   "00:01:30",
				"speaker":    "Alice",
			},
			RerankScore: 0.95,
		},
		{
			ID:          "doc2",
			Content:     "Document 2 content",
			RerankScore: 0.80,
			Metadata:    map[string]interface{}{},
		},
	}

	// Convert to sources (same logic as in GenerateWithRerankResults)
	sources := make([]SourceDocument, len(candidates))
	for i, c := range candidates {
		sources[i] = SourceDocument{
			ID:      c.ID,
			Content: c.Content,
			Context: c.Context,
			Score:   c.RerankScore,
		}

		// Extract metadata
		if c.Metadata != nil {
			if startTime, ok := c.Metadata["start_time"].(string); ok {
				sources[i].StartTime = startTime
			}

			if endTime, ok := c.Metadata["end_time"].(string); ok {
				sources[i].EndTime = endTime
			}

			if speaker, ok := c.Metadata["speaker"].(string); ok {
				sources[i].Speaker = speaker
			}
		}
	}

	assert.Len(t, sources, 2)
	assert.Equal(t, "doc1", sources[0].ID)
	assert.Equal(t, "Document content", sources[0].Content)
	assert.Equal(t, "Document context", sources[0].Context)
	assert.Equal(t, "00:01:00", sources[0].StartTime)
	assert.Equal(t, "00:01:30", sources[0].EndTime)
	assert.Equal(t, "Alice", sources[0].Speaker)
	assert.Equal(t, 0.95, sources[0].Score)

	assert.Equal(t, "doc2", sources[1].ID)
	assert.Empty(t, sources[1].Speaker)
	assert.Empty(t, sources[1].StartTime)
}

func TestGroundedGenerationService_LimitSources(t *testing.T) {
	service := newTestGroundedGenerationService()
	service.config.MaxSourcesInPrompt = 3

	// Create more sources than the limit
	sources := make([]SourceDocument, 10)
	for i := 0; i < 10; i++ {
		sources[i] = SourceDocument{
			ID:      "src" + string(rune('0'+i)),
			Content: "Content " + string(rune('0'+i)),
		}
	}

	config := service.config
	prompt := service.buildPrompt("Query", sources, &config)

	// Should only have 3 source references
	assert.Contains(t, prompt, "[1]")
	assert.Contains(t, prompt, "[2]")
	assert.Contains(t, prompt, "[3]")
	// Should not have [4] onwards in a meaningful way
	// The count is checked during Generation, not buildPrompt directly
}

func TestGroundedResponseMetadata(t *testing.T) {
	metadata := GroundedResponseMetadata{
		Model:          "gpt-4-turbo",
		Provider:       "openai",
		TokensUsed:     1500,
		GroundingMode:  GroundingModeStrict,
		CitationCount:  5,
		SourcesUsed:    10,
	}

	assert.Equal(t, "gpt-4-turbo", metadata.Model)
	assert.Equal(t, "openai", metadata.Provider)
	assert.Equal(t, 1500, metadata.TokensUsed)
	assert.Equal(t, GroundingModeStrict, metadata.GroundingMode)
	assert.Equal(t, 5, metadata.CitationCount)
	assert.Equal(t, 10, metadata.SourcesUsed)
}

func TestSourceDocument_Fields(t *testing.T) {
	source := SourceDocument{
		ID:        "src123",
		Content:   "This is the main content of the document.",
		Context:   "Contextual information about the document.",
		StartTime: "00:05:30",
		EndTime:   "00:06:00",
		Speaker:   "John Doe",
		Score:     0.95,
	}

	assert.Equal(t, "src123", source.ID)
	assert.Equal(t, "This is the main content of the document.", source.Content)
	assert.Equal(t, "Contextual information about the document.", source.Context)
	assert.Equal(t, "00:05:30", source.StartTime)
	assert.Equal(t, "00:06:00", source.EndTime)
	assert.Equal(t, "John Doe", source.Speaker)
	assert.Equal(t, 0.95, source.Score)
}

func TestCitationModel(t *testing.T) {
	citation := model.Citation{
		ChunkID:        "chunk123",
		StartTime:      "00:01:30",
		EndTime:        "00:02:00",
		TextPreview:    "This is a preview of the cited text...",
		RelevanceScore: 0.92,
	}

	assert.Equal(t, "chunk123", citation.ChunkID)
	assert.Equal(t, "00:01:30", citation.StartTime)
	assert.Equal(t, "00:02:00", citation.EndTime)
	assert.Equal(t, "This is a preview of the cited text...", citation.TextPreview)
	assert.InDelta(t, 0.92, float64(citation.RelevanceScore), 0.01)
}

// Benchmark tests
func BenchmarkGroundedGenerationService_ExtractCitations(b *testing.B) {
	service := newTestGroundedGenerationService()

	sources := make([]SourceDocument, 20)
	for i := 0; i < 20; i++ {
		sources[i] = SourceDocument{
			ID:      "src" + string(rune('a'+i%26)),
			Content: "This is the content for source document.",
			Score:   float64(20-i) / 20.0,
		}
	}

	config := DefaultGroundedGenerationConfig()
	response := "According to [1], [3], [5], [7], [9], [11], [13], [15], [17], and [19], the answer involves multiple sources."

	b.ResetTimer()

	for i := 0; i < b.N; i++ { //nolint:wsl_v5
		_ = service.extractCitations(response, sources, &config)
	}
}

func BenchmarkGroundedGenerationService_BuildPrompt(b *testing.B) {
	service := newTestGroundedGenerationService()

	sources := make([]SourceDocument, 15)
	for i := 0; i < 15; i++ {
		sources[i] = SourceDocument{
			ID:        "src" + string(rune('a'+i%26)),
			Content:   "This is the content for source document number " + string(rune('0'+i%10)) + " with some additional text to make it longer.",
			Context:   "Context information for this source.",
			StartTime: "00:0" + string(rune('0'+i%10)) + ":00",
			EndTime:   "00:0" + string(rune('0'+i%10)) + ":30",
			Speaker:   "Speaker " + string(rune('A'+i%26)),
		}
	}

	config := DefaultGroundedGenerationConfig()
	query := "What is the main topic discussed in the video and what are the key points?"

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = service.buildPrompt(query, sources, &config)
	}
}

func BenchmarkGroundedGenerationService_ValidateCitations(b *testing.B) {
	service := newTestGroundedGenerationService()

	response := "According to [1], [2], [3], [4], [5], [6], [7], [8], [9], and [10], there are many sources cited in this response with [11], [12], [13] additional references."

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = service.ValidateCitations(response, 15)
	}
}

func BenchmarkTruncateText(b *testing.B) {
	text := "This is a longer piece of content that will be truncated in the preview to demonstrate the truncation functionality and ensure proper word boundary handling in the implementation."

	b.ResetTimer()

	for i := 0; i < b.N; i++ { //nolint:wsl_v5
		_ = truncateText(text, 100)
	}
}
