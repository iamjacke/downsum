package service

import (
	"context"
	"regexp"
	"strings"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// RAGChunkingService handles chunking subtitles for RAG processing
type RAGChunkingService struct {
	tokenCounter      *TokenCounter
	chunkRepo         repository.ChunkRepository
	embeddingService  *EmbeddingService
	languageDetector  *LanguageDetector
	semanticThreshold float32 // Similarity threshold for semantic chunking
	logger            *zap.Logger
}

// NewRAGChunkingService creates a new RAG chunking service
func NewRAGChunkingService(
	tokenCounter *TokenCounter,
	chunkRepo repository.ChunkRepository,
	logger *zap.Logger,
) *RAGChunkingService {
	return &RAGChunkingService{
		tokenCounter:      tokenCounter,
		chunkRepo:         chunkRepo,
		languageDetector:  NewLanguageDetector(),
		semanticThreshold: 0.75, // Default threshold
		logger:            logger,
	}
}

// SetEmbeddingService sets the embedding service for semantic chunking
func (s *RAGChunkingService) SetEmbeddingService(embeddingSvc *EmbeddingService) {
	s.embeddingService = embeddingSvc
}

// SetSemanticThreshold sets the similarity threshold for semantic chunking
func (s *RAGChunkingService) SetSemanticThreshold(threshold float32) {
	if threshold > 0 && threshold < 1 {
		s.semanticThreshold = threshold
	}
}

// SubtitleLine represents a parsed subtitle line with timestamp
type SubtitleLine struct {
	Index     int
	StartTime string
	EndTime   string
	Speaker   string
	Text      string
}

// ChunkSubtitle splits subtitle content into chunks and stores them in the database
func (s *RAGChunkingService) ChunkSubtitle(
	ctx context.Context,
	subtitleID int64,
	content string,
	opts model.ChunkOptions,
) ([]*model.SubtitleChunk, error) {
	// Set defaults
	if opts.ChunkSize <= 0 {
		opts.ChunkSize = 500
	}

	if opts.ChunkOverlap < 0 {
		opts.ChunkOverlap = 100
	}

	if opts.Strategy == "" {
		opts.Strategy = "sliding_window"
	}

	s.logger.Info("chunking subtitle for RAG",
		zap.Int64("subtitle_id", subtitleID),
		zap.String("strategy", opts.Strategy),
		zap.Int("chunk_size", opts.ChunkSize),
		zap.Int("chunk_overlap", opts.ChunkOverlap),
	)

	// Delete existing chunks for this subtitle (for re-processing)
	if err := s.chunkRepo.DeleteBySubtitle(ctx, subtitleID); err != nil {
		s.logger.Warn("failed to delete existing chunks", zap.Error(err))
	}

	// Parse subtitle content to extract timestamps if present
	lines := s.parseSubtitleContent(content, opts.PreserveTimestamps)

	// Create chunks based on strategy
	var chunks []*model.SubtitleChunk

	var err error

	switch opts.Strategy {
	case "semantic":
		chunks, err = s.chunkSemantic(ctx, subtitleID, lines, opts)
	case "sentence":
		chunks, err = s.chunkBySentence(ctx, subtitleID, lines, opts)
	default: // sliding_window
		chunks, err = s.chunkSlidingWindow(ctx, subtitleID, lines, opts)
	}

	if err != nil {
		return nil, err
	}

	// Detect language from content and assign to chunks
	if len(chunks) > 0 {
		detectedLang := s.detectContentLanguage(content, chunks)
		for _, chunk := range chunks {
			chunk.Language = string(detectedLang)
		}

		s.logger.Info("language detected for chunks",
			zap.String("language", string(detectedLang)),
			zap.String("language_name", GetLanguageName(detectedLang)),
		)
	}

	// Store chunks in database
	if len(chunks) > 0 {
		if err := s.chunkRepo.CreateBatch(ctx, chunks); err != nil {
			s.logger.Error("failed to store chunks", zap.Error(err))
			return nil, err
		}
	}

	s.logger.Info("chunking completed",
		zap.Int64("subtitle_id", subtitleID),
		zap.Int("chunks_created", len(chunks)),
	)

	return chunks, nil
}

// detectContentLanguage detects the language of the subtitle content
func (s *RAGChunkingService) detectContentLanguage(_ string, chunks []*model.SubtitleChunk) LanguageCode {
	if s.languageDetector == nil {
		return LangEnglish
	}

	// Use first few chunks for detection (more representative sample)
	var sampleText strings.Builder

	maxSamples := 5
	if len(chunks) < maxSamples {
		maxSamples = len(chunks)
	}

	for i := 0; i < maxSamples; i++ {
		sampleText.WriteString(chunks[i].Content)
		sampleText.WriteString(" ")
	}

	return s.languageDetector.DetectLanguage(sampleText.String())
}

// GetChunks retrieves chunks for a subtitle from the database
func (s *RAGChunkingService) GetChunks(ctx context.Context, subtitleID int64) ([]*model.SubtitleChunk, error) {
	return s.chunkRepo.GetBySubtitle(ctx, subtitleID)
}

// GetChunksByIDs retrieves specific chunks by their IDs
func (s *RAGChunkingService) GetChunksByIDs(ctx context.Context, ids []string) ([]*model.SubtitleChunk, error) {
	return s.chunkRepo.GetByIDs(ctx, ids)
}

// parseSubtitleContent parses subtitle text and extracts timestamps if present
func (s *RAGChunkingService) parseSubtitleContent(content string, preserveTimestamps bool) []SubtitleLine {
	lines := strings.Split(content, "\n")

	var result []SubtitleLine

	// SRT timestamp pattern: 00:00:00,000 --> 00:00:05,000
	srtPattern := regexp.MustCompile(`^(\d{2}:\d{2}:\d{2}[,\.]\d{3})\s*-->\s*(\d{2}:\d{2}:\d{2}[,\.]\d{3})$`)

	// VTT timestamp pattern: 00:00:00.000 --> 00:00:05.000
	vttPattern := regexp.MustCompile(`^(\d{2}:\d{2}:\d{2}\.\d{3})\s*-->\s*(\d{2}:\d{2}:\d{2}\.\d{3})`)

	// Speaker pattern: [Speaker Name] or SPEAKER:
	speakerPattern := regexp.MustCompile(`^\[([^\]]+)\]|^([A-Z][A-Za-z\s]+):`)

	// SRT index number pattern
	srtIndexPattern := regexp.MustCompile(`^\d+$`)

	var (
		currentLine SubtitleLine
		textBuilder strings.Builder
	)

	index := 0

	flushLine := func() {
		if textBuilder.Len() > 0 {
			currentLine.Index = index

			currentLine.Text = strings.TrimSpace(textBuilder.String())
			if currentLine.Text != "" {
				result = append(result, currentLine)
				index++
			}

			textBuilder.Reset()

			currentLine = SubtitleLine{}
		}
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			flushLine()
			continue
		}

		// Skip SRT index numbers
		if srtIndexPattern.MatchString(line) {
			continue
		}

		// Check for SRT timestamp
		if matches := srtPattern.FindStringSubmatch(line); len(matches) > 0 && preserveTimestamps {
			flushLine()

			currentLine.StartTime = matches[1]
			currentLine.EndTime = matches[2]

			continue
		}

		// Check for VTT timestamp
		if matches := vttPattern.FindStringSubmatch(line); len(matches) > 0 && preserveTimestamps {
			flushLine()

			currentLine.StartTime = matches[1]
			currentLine.EndTime = matches[2]

			continue
		}

		// Skip VTT header
		if line == "WEBVTT" || strings.HasPrefix(line, "Kind:") || strings.HasPrefix(line, "Language:") {
			continue
		}

		// Check for speaker
		if matches := speakerPattern.FindStringSubmatch(line); len(matches) > 0 {
			speaker := matches[1]
			if speaker == "" {
				speaker = strings.TrimSuffix(matches[2], ":")
			}

			currentLine.Speaker = speaker
			// Remove speaker prefix from line
			line = speakerPattern.ReplaceAllString(line, "")
			line = strings.TrimSpace(line)
		}

		// Add text
		if line != "" {
			if textBuilder.Len() > 0 {
				textBuilder.WriteString(" ")
			}

			textBuilder.WriteString(line)
		}
	}

	flushLine()

	// If no timestamps were found, treat the entire content as plain text
	if len(result) == 0 && strings.TrimSpace(content) != "" {
		result = append(result, SubtitleLine{
			Index: 0,
			Text:  strings.TrimSpace(content),
		})
	}

	return result
}

// chunkSlidingWindow creates chunks using sliding window strategy
func (s *RAGChunkingService) chunkSlidingWindow(
	_ context.Context,
	subtitleID int64,
	lines []SubtitleLine,
	opts model.ChunkOptions,
) ([]*model.SubtitleChunk, error) {
	if len(lines) == 0 {
		return []*model.SubtitleChunk{}, nil
	}

	// Combine all text first
	var fullText strings.Builder
	for _, line := range lines {
		if fullText.Len() > 0 {
			fullText.WriteString(" ")
		}

		fullText.WriteString(line.Text)
	}

	// Use token counter to split into chunks
	textChunks, err := s.tokenCounter.SplitIntoChunks(fullText.String(), opts.ChunkSize, opts.ChunkOverlap)
	if err != nil {
		return nil, err
	}

	chunks := make([]*model.SubtitleChunk, len(textChunks))
	for i, text := range textChunks {
		tokenCount, _ := s.tokenCounter.CountTokens(text)

		// Find approximate timestamps for this chunk
		startTime, endTime := s.findTimestampsForChunk(lines, text, opts.PreserveTimestamps)

		chunks[i] = &model.SubtitleChunk{
			ID:         uuid.NewString(),
			SubtitleID: subtitleID,
			ChunkIndex: i,
			Content:    text,
			TokenCount: tokenCount,
			StartTime:  startTime,
			EndTime:    endTime,
		}
	}

	return chunks, nil
}

// chunkSemantic creates chunks based on semantic boundaries using embedding similarity
func (s *RAGChunkingService) chunkSemantic(
	ctx context.Context,
	subtitleID int64,
	lines []SubtitleLine,
	opts model.ChunkOptions,
) ([]*model.SubtitleChunk, error) {
	// Check if embedding service is available
	if s.embeddingService == nil {
		s.logger.Warn("embedding service not available, falling back to sliding window")
		return s.chunkSlidingWindow(ctx, subtitleID, lines, opts)
	}

	// Extract sentences from lines
	sentences := s.extractSentences(lines)
	if len(sentences) <= 1 {
		// Not enough content for semantic analysis
		return s.chunkSlidingWindow(ctx, subtitleID, lines, opts)
	}

	s.logger.Debug("performing semantic chunking",
		zap.Int("sentence_count", len(sentences)),
		zap.Float32("threshold", s.semanticThreshold),
	)

	// Generate embeddings for all sentences
	sentenceTexts := make([]string, len(sentences))
	for i, sent := range sentences {
		sentenceTexts[i] = sent.Text
	}

	embeddings, err := s.embeddingService.GenerateEmbeddings(ctx, sentenceTexts)
	if err != nil {
		s.logger.Warn("failed to generate embeddings, falling back to sliding window",
			zap.Error(err))

		return s.chunkSlidingWindow(ctx, subtitleID, lines, opts)
	}

	// Find semantic boundaries using cosine similarity
	boundaries := s.findSemanticBoundaries(embeddings)

	s.logger.Debug("found semantic boundaries",
		zap.Int("boundary_count", len(boundaries)),
		zap.Ints("boundaries", boundaries),
	)

	// Create chunks based on boundaries
	return s.createChunksFromBoundaries(subtitleID, sentences, boundaries, opts)
}

// extractSentences splits subtitle lines into sentences
func (s *RAGChunkingService) extractSentences(lines []SubtitleLine) []SubtitleLine {
	var sentences []SubtitleLine

	sentenceEnders := regexp.MustCompile(`[.!?]+\s*`)

	for _, line := range lines {
		// Split line into sentences
		parts := sentenceEnders.Split(line.Text, -1)
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}

			sentences = append(sentences, SubtitleLine{
				Index:     len(sentences),
				StartTime: line.StartTime,
				EndTime:   line.EndTime,
				Speaker:   line.Speaker,
				Text:      part,
			})
		}
	}

	return sentences
}

// findSemanticBoundaries identifies boundaries where semantic similarity drops
func (s *RAGChunkingService) findSemanticBoundaries(embeddings [][]float32) []int {
	var boundaries []int

	boundaries = append(boundaries, 0) // Start boundary

	for i := 1; i < len(embeddings); i++ {
		similarity := CosineSimilarity(embeddings[i-1], embeddings[i])

		// If similarity drops below threshold, mark as boundary
		if similarity < s.semanticThreshold {
			boundaries = append(boundaries, i)
		}
	}

	boundaries = append(boundaries, len(embeddings)) // End boundary

	return boundaries
}

// createChunksFromBoundaries creates chunks based on detected boundaries
func (s *RAGChunkingService) createChunksFromBoundaries(
	subtitleID int64,
	sentences []SubtitleLine,
	boundaries []int,
	opts model.ChunkOptions,
) ([]*model.SubtitleChunk, error) {
	var chunks []*model.SubtitleChunk

	for i := 0; i < len(boundaries)-1; i++ {
		start := boundaries[i]
		end := boundaries[i+1]

		if start >= end || start >= len(sentences) {
			continue
		}

		if end > len(sentences) {
			end = len(sentences)
		}

		// Combine sentences in this chunk
		var textBuilder strings.Builder

		var startTime, endTime string

		var speaker string

		for j := start; j < end; j++ {
			if j > start {
				textBuilder.WriteString(" ")
			}

			textBuilder.WriteString(sentences[j].Text)

			// Track first start time and last end time
			if startTime == "" && sentences[j].StartTime != "" {
				startTime = sentences[j].StartTime
			}

			if sentences[j].EndTime != "" {
				endTime = sentences[j].EndTime
			}

			if speaker == "" && sentences[j].Speaker != "" {
				speaker = sentences[j].Speaker
			}
		}

		text := textBuilder.String()
		tokenCount, _ := s.tokenCounter.CountTokens(text)

		chunk := &model.SubtitleChunk{
			ID:         uuid.NewString(),
			SubtitleID: subtitleID,
			ChunkIndex: i,
			Content:    text,
			TokenCount: tokenCount,
			StartTime:  startTime,
			EndTime:    endTime,
			Speaker:    speaker,
		}

		chunks = append(chunks, chunk)
	}

	// Post-process: split any chunks that exceed max size
	return s.splitOversizedChunks(subtitleID, chunks, opts)
}

// splitOversizedChunks splits chunks that exceed the max token size
func (s *RAGChunkingService) splitOversizedChunks(
	subtitleID int64,
	chunks []*model.SubtitleChunk,
	opts model.ChunkOptions,
) ([]*model.SubtitleChunk, error) {
	maxSize := opts.ChunkSize
	if maxSize <= 0 {
		maxSize = 500
	}

	var result []*model.SubtitleChunk

	newIndex := 0

	for _, chunk := range chunks {
		if chunk.TokenCount <= maxSize {
			chunk.ChunkIndex = newIndex
			result = append(result, chunk)
			newIndex++

			continue
		}

		// Split oversized chunk using sliding window
		words := strings.Fields(chunk.Content)
		wordsPerChunk := int(float64(maxSize) * 1.33) // ~0.75 tokens per word
		overlapWords := int(float64(opts.ChunkOverlap) * 1.33)

		for i := 0; i < len(words); {
			end := i + wordsPerChunk
			if end > len(words) {
				end = len(words)
			}

			text := strings.Join(words[i:end], " ")
			tokenCount, _ := s.tokenCounter.CountTokens(text)

			newChunk := &model.SubtitleChunk{
				ID:         uuid.NewString(),
				SubtitleID: subtitleID,
				ChunkIndex: newIndex,
				Content:    text,
				TokenCount: tokenCount,
				Speaker:    chunk.Speaker,
				StartTime:  chunk.StartTime,
				EndTime:    chunk.EndTime,
			}
			result = append(result, newChunk)
			newIndex++

			// Move forward with overlap
			i = end - overlapWords
			if i <= 0 || end >= len(words) {
				break
			}
		}
	}

	return result, nil
}

// chunkBySentence creates chunks based on sentence boundaries
func (s *RAGChunkingService) chunkBySentence(
	_ context.Context,
	subtitleID int64,
	lines []SubtitleLine,
	opts model.ChunkOptions, //nolint:unparam
) ([]*model.SubtitleChunk, error) { //nolint:unparam
	if len(lines) == 0 {
		return []*model.SubtitleChunk{}, nil
	}

	var (
		chunks                         []*model.SubtitleChunk
		currentChunk                   strings.Builder
		currentTokens                  int
		chunkStartTime, chunkEndTime   string
		chunkIndex                     int
	)

	flushChunk := func(endTime string) {
		if currentChunk.Len() > 0 {
			text := strings.TrimSpace(currentChunk.String())
			tokenCount, _ := s.tokenCounter.CountTokens(text)

			chunks = append(chunks, &model.SubtitleChunk{
				ID:         uuid.NewString(),
				SubtitleID: subtitleID,
				ChunkIndex: chunkIndex,
				Content:    text,
				TokenCount: tokenCount,
				StartTime:  chunkStartTime,
				EndTime:    endTime,
			})

			chunkIndex++

			currentChunk.Reset()

			currentTokens = 0
			chunkStartTime = ""
			chunkEndTime = ""
		}
	}

	for _, line := range lines {
		lineTokens, _ := s.tokenCounter.CountTokens(line.Text)

		// Check if we need to start a new chunk
		if currentTokens+lineTokens > opts.ChunkSize && currentChunk.Len() > 0 {
			flushChunk(chunkEndTime)
		}

		// Track timestamps
		if chunkStartTime == "" && line.StartTime != "" {
			chunkStartTime = line.StartTime
		}

		if line.EndTime != "" {
			chunkEndTime = line.EndTime
		}

		// Add line to current chunk
		if currentChunk.Len() > 0 {
			currentChunk.WriteString(" ")
		}

		currentChunk.WriteString(line.Text)

		currentTokens += lineTokens
	}

	// Flush remaining content
	flushChunk(chunkEndTime)

	return chunks, nil
}

// findTimestampsForChunk finds approximate start/end timestamps for a chunk
func (s *RAGChunkingService) findTimestampsForChunk(lines []SubtitleLine, chunkText string, preserveTimestamps bool) (string, string) {
	if !preserveTimestamps || len(lines) == 0 {
		return "", ""
	}

	var startTime, endTime string

	chunkLower := strings.ToLower(chunkText)

	// Find first line that matches the beginning of the chunk
	for _, line := range lines {
		if line.StartTime != "" && strings.Contains(chunkLower, strings.ToLower(line.Text[:min(len(line.Text), 50)])) {
			if startTime == "" {
				startTime = line.StartTime
			}

			endTime = line.EndTime
		}
	}

	return startTime, endTime
}

