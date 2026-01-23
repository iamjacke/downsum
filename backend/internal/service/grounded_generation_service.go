package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"go.uber.org/zap"
)

// GroundingMode defines how strictly the LLM should adhere to sources
type GroundingMode string

const (
	// GroundingModeStrict only allows information from sources
	GroundingModeStrict GroundingMode = "strict"
	// GroundingModeBalanced allows some inference from sources
	GroundingModeBalanced GroundingMode = "balanced"
	// GroundingModeRelaxed uses sources as context but allows external knowledge
	GroundingModeRelaxed GroundingMode = "relaxed"
)

// CitationStyle defines how citations are formatted
type CitationStyle string

const (
	// CitationStyleInline uses [1], [2] inline
	CitationStyleInline CitationStyle = "inline"
	// CitationStyleFootnote uses footnote-style references
	CitationStyleFootnote CitationStyle = "footnote"
	// CitationStyleNone disables citations
	CitationStyleNone CitationStyle = "none"
)

// GroundedGenerationConfig holds configuration for grounded generation
type GroundedGenerationConfig struct {
	GroundingMode      GroundingMode
	CitationStyle      CitationStyle
	IncludeTimestamps  bool
	MaxSourcesInPrompt int
	Temperature        float64
	MaxTokens          int
}

// DefaultGroundedGenerationConfig returns sensible defaults
func DefaultGroundedGenerationConfig() GroundedGenerationConfig {
	return GroundedGenerationConfig{
		GroundingMode:      GroundingModeStrict,
		CitationStyle:      CitationStyleInline,
		IncludeTimestamps:  true,
		MaxSourcesInPrompt: 15,
		Temperature:        0.3,
		MaxTokens:          2000,
	}
}

// SourceDocument represents a source document for grounded generation
type SourceDocument struct {
	ID        string
	Content   string
	Context   string // Contextual enrichment
	StartTime string
	EndTime   string
	Speaker   string
	Score     float64
}

// GroundedResponse represents a response with citations
type GroundedResponse struct {
	Content    string
	Citations  []model.Citation
	Sources    []SourceDocument
	Metadata   GroundedResponseMetadata
}

// GroundedResponseMetadata holds metadata about the generation
type GroundedResponseMetadata struct {
	Model          string
	Provider       string
	TokensUsed     int
	ProcessingTime time.Duration
	GroundingMode  GroundingMode
	CitationCount  int
	SourcesUsed    int
}

// GroundedGenerationService generates responses grounded in source documents
type GroundedGenerationService struct {
	providerFactory *ProviderFactory
	logger          *zap.Logger
	config          GroundedGenerationConfig
}

// NewGroundedGenerationService creates a new grounded generation service
func NewGroundedGenerationService(
	providerFactory *ProviderFactory,
	logger *zap.Logger,
	config GroundedGenerationConfig,
) *GroundedGenerationService {
	return &GroundedGenerationService{
		providerFactory: providerFactory,
		logger:          logger,
		config:          config,
	}
}

// SystemPromptStrict is the system prompt for strict grounding mode
const SystemPromptStrict = `You are an AI assistant that answers questions using ONLY the provided sources.
Follow these rules STRICTLY:

1. ONLY use information from the provided sources - do not use any external knowledge
2. ALWAYS cite your sources using [1], [2], etc. when referencing information
3. If the answer cannot be found in the sources, respond with: "I cannot find this information in the provided sources."
4. Never make up information or hallucinate facts
5. If asked about something not in the sources, be honest and say you don't have that information
6. Include timestamps when referencing specific moments if available
7. Quote directly from sources when appropriate

Remember: Your knowledge is LIMITED to the provided sources only.`

// SystemPromptBalanced is the system prompt for balanced grounding mode
const SystemPromptBalanced = `You are an AI assistant that answers questions based on the provided sources.
Follow these guidelines:

1. Prioritize information from the provided sources
2. Cite sources using [1], [2], etc. when referencing specific information
3. You may make reasonable inferences based on the source content
4. If the sources don't fully answer the question, indicate what's missing
5. Include timestamps when available
6. Be helpful while remaining accurate to the sources`

// SystemPromptRelaxed is the system prompt for relaxed grounding mode
const SystemPromptRelaxed = `You are an AI assistant that uses the provided sources as context.
Guidelines:

1. Use the sources as primary context for your answer
2. Cite sources using [1], [2] where directly applicable
3. You may supplement with general knowledge when helpful
4. Clearly distinguish between source information and additional context
5. Include timestamps when referencing specific source content`

// Generate generates a grounded response based on sources
func (s *GroundedGenerationService) Generate(
	ctx context.Context,
	query string,
	sources []SourceDocument,
	opts *GroundedGenerationConfig,
) (*GroundedResponse, error) {
	startTime := time.Now()

	if opts == nil {
		opts = &s.config
	}

	if len(sources) == 0 {
		return &GroundedResponse{
			Content:   "I cannot find any relevant information in the provided sources to answer this question.",
			Citations: []model.Citation{},
			Sources:   sources,
			Metadata: GroundedResponseMetadata{
				ProcessingTime: time.Since(startTime),
				GroundingMode:  opts.GroundingMode,
				SourcesUsed:    0,
			},
		}, nil
	}

	// Limit sources if needed
	if len(sources) > opts.MaxSourcesInPrompt {
		sources = sources[:opts.MaxSourcesInPrompt]
	}

	// Build the prompt
	prompt := s.buildPrompt(query, sources, opts)

	// Get system prompt based on grounding mode
	systemPrompt := s.getSystemPrompt(opts.GroundingMode)

	// Get AI provider
	provider, err := s.providerFactory.GetDefaultProvider()
	if err != nil {
		return nil, fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Generate response
	resp, err := provider.GenerateCompletion(ctx, &CompletionRequest{
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: prompt},
		},
		Temperature: opts.Temperature,
		MaxTokens:   opts.MaxTokens,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate response: %w", err)
	}

	// Extract citations from response
	citations := s.extractCitations(resp.Content, sources, opts)

	return &GroundedResponse{
		Content:   resp.Content,
		Citations: citations,
		Sources:   sources,
		Metadata: GroundedResponseMetadata{
			Model:          resp.Model,
			Provider:       resp.Provider,
			TokensUsed:     resp.TotalTokens,
			ProcessingTime: time.Since(startTime),
			GroundingMode:  opts.GroundingMode,
			CitationCount:  len(citations),
			SourcesUsed:    len(sources),
		},
	}, nil
}

// buildPrompt constructs the user prompt with sources
func (s *GroundedGenerationService) buildPrompt(
	query string,
	sources []SourceDocument,
	opts *GroundedGenerationConfig,
) string {
	var sb strings.Builder

	sb.WriteString("## Sources\n\n")

	for i, source := range sources {
		sb.WriteString(fmt.Sprintf("[%d]", i+1))

		if opts.IncludeTimestamps && (source.StartTime != "" || source.EndTime != "") {
			sb.WriteString(fmt.Sprintf(" [%s", source.StartTime))
			if source.EndTime != "" && source.EndTime != source.StartTime {
				sb.WriteString(fmt.Sprintf(" - %s", source.EndTime))
			}
			sb.WriteString("]")
		}

		if source.Speaker != "" {
			sb.WriteString(fmt.Sprintf(" (%s)", source.Speaker))
		}

		sb.WriteString("\n")

		// Include context if available
		if source.Context != "" {
			sb.WriteString(fmt.Sprintf("Context: %s\n", source.Context))
		}

		sb.WriteString(fmt.Sprintf("Content: %s\n\n", source.Content))
	}

	sb.WriteString("---\n\n")
	sb.WriteString(fmt.Sprintf("## Question\n%s\n\n", query))
	sb.WriteString("## Instructions\n")
	sb.WriteString("Answer the question based on the sources above. ")

	switch opts.CitationStyle {
	case CitationStyleInline:
		sb.WriteString("Use [1], [2], etc. to cite your sources inline. ")
	case CitationStyleFootnote:
		sb.WriteString("Include footnote references at the end. ")
	}

	if opts.IncludeTimestamps {
		sb.WriteString("Include timestamps when referencing specific moments. ")
	}

	return sb.String()
}

// getSystemPrompt returns the appropriate system prompt
func (s *GroundedGenerationService) getSystemPrompt(mode GroundingMode) string {
	switch mode {
	case GroundingModeStrict:
		return SystemPromptStrict
	case GroundingModeBalanced:
		return SystemPromptBalanced
	case GroundingModeRelaxed:
		return SystemPromptRelaxed
	default:
		return SystemPromptStrict
	}
}

// extractCitations extracts citation information from the response
func (s *GroundedGenerationService) extractCitations(
	response string,
	sources []SourceDocument,
	opts *GroundedGenerationConfig,
) []model.Citation {
	if opts.CitationStyle == CitationStyleNone {
		return []model.Citation{}
	}

	// Find all citation references [1], [2], etc.
	citationPattern := regexp.MustCompile(`\[(\d+)\]`)
	matches := citationPattern.FindAllStringSubmatch(response, -1)

	// Track unique citations
	seen := make(map[int]bool)
	var citations []model.Citation

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}

		// Parse citation number
		var num int
		fmt.Sscanf(match[1], "%d", &num)

		// Convert to 0-indexed
		idx := num - 1

		// Skip if out of range or already seen
		if idx < 0 || idx >= len(sources) || seen[idx] {
			continue
		}
		seen[idx] = true

		source := sources[idx]
		citations = append(citations, model.Citation{
			ChunkID:        source.ID,
			StartTime:      source.StartTime,
			EndTime:        source.EndTime,
			TextPreview:    truncateText(source.Content, 150),
			RelevanceScore: float32(source.Score),
		})
	}

	return citations
}

// truncateText truncates text to a maximum length
func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}

	// Try to truncate at a word boundary
	truncated := text[:maxLen]
	lastSpace := strings.LastIndex(truncated, " ")
	if lastSpace > maxLen/2 {
		truncated = truncated[:lastSpace]
	}

	return truncated + "..."
}

// GenerateWithHybridResults is a convenience method that converts hybrid results to sources
func (s *GroundedGenerationService) GenerateWithHybridResults(
	ctx context.Context,
	query string,
	results []*HybridSearchResult,
	opts *GroundedGenerationConfig,
) (*GroundedResponse, error) {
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

	return s.Generate(ctx, query, sources, opts)
}

// GenerateWithRerankResults is a convenience method that converts rerank results to sources
func (s *GroundedGenerationService) GenerateWithRerankResults(
	ctx context.Context,
	query string,
	candidates []*RerankCandidate,
	opts *GroundedGenerationConfig,
) (*GroundedResponse, error) {
	sources := make([]SourceDocument, len(candidates))
	for i, c := range candidates {
		startTime := ""
		endTime := ""
		speaker := ""

		if c.Metadata != nil {
			if st, ok := c.Metadata["start_time"].(string); ok {
				startTime = st
			}
			if et, ok := c.Metadata["end_time"].(string); ok {
				endTime = et
			}
			if sp, ok := c.Metadata["speaker"].(string); ok {
				speaker = sp
			}
		}

		sources[i] = SourceDocument{
			ID:        c.ID,
			Content:   c.Content,
			Context:   c.Context,
			StartTime: startTime,
			EndTime:   endTime,
			Speaker:   speaker,
			Score:     c.RerankScore,
		}
	}

	return s.Generate(ctx, query, sources, opts)
}

// ValidateCitations checks if all citations in the response are valid
func (s *GroundedGenerationService) ValidateCitations(
	response string,
	sourceCount int,
) (valid bool, invalidRefs []int) {
	citationPattern := regexp.MustCompile(`\[(\d+)\]`)
	matches := citationPattern.FindAllStringSubmatch(response, -1)

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}

		var num int
		fmt.Sscanf(match[1], "%d", &num)

		if num < 1 || num > sourceCount {
			invalidRefs = append(invalidRefs, num)
		}
	}

	return len(invalidRefs) == 0, invalidRefs
}
