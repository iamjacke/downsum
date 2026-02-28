package service

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// SmartChunkingStrategy defines the smart chunking approach
type SmartChunkingStrategy string

const (
	// StrategySemanticChunking splits based on semantic boundaries using embeddings
	StrategySemanticChunking SmartChunkingStrategy = "semantic"
	// StrategySpeakerChunking groups content by speaker
	StrategySpeakerChunking SmartChunkingStrategy = "speaker"
	// StrategyTimestampChunking splits based on timestamp gaps
	StrategyTimestampChunking SmartChunkingStrategy = "timestamp"
	// StrategyHybridChunking combines all strategies
	StrategyHybridChunking SmartChunkingStrategy = "hybrid"
	// StrategySlidingWindow is the basic sliding window approach
	StrategySlidingWindow SmartChunkingStrategy = "sliding_window"
)

// SmartChunkingConfig holds configuration for smart chunking
type SmartChunkingConfig struct {
	Strategy            SmartChunkingStrategy
	SemanticThreshold   float32       // Similarity threshold for semantic chunking (0.0-1.0)
	MinChunkSize        int           // Minimum tokens per chunk
	MaxChunkSize        int           // Maximum tokens per chunk
	ChunkOverlap        int           // Overlap tokens for sliding window fallback
	TimestampGap        time.Duration // Gap threshold for timestamp-based splitting
	PreserveTimestamps  bool
	PreserveSpeakers    bool
	EnableSpeakerSplit  bool
	EnableTimestampSplit bool
}

// DefaultSmartChunkingConfig returns sensible defaults
func DefaultSmartChunkingConfig() SmartChunkingConfig {
	return SmartChunkingConfig{
		Strategy:            StrategyHybridChunking,
		SemanticThreshold:   0.75,
		MinChunkSize:        100,
		MaxChunkSize:        1000,
		ChunkOverlap:        100,
		TimestampGap:        3 * time.Second,
		PreserveTimestamps:  true,
		PreserveSpeakers:    true,
		EnableSpeakerSplit:  true,
		EnableTimestampSplit: true,
	}
}

// SmartChunkingService provides advanced chunking strategies
type SmartChunkingService struct {
	embeddingService *EmbeddingService
	tokenCounter     *TokenCounter
	chunkRepo        repository.ChunkRepository
	logger           *zap.Logger
	config           SmartChunkingConfig
}

// NewSmartChunkingService creates a new smart chunking service
func NewSmartChunkingService(
	embeddingService *EmbeddingService,
	tokenCounter *TokenCounter,
	chunkRepo repository.ChunkRepository,
	logger *zap.Logger,
	cfg SmartChunkingConfig,
) *SmartChunkingService {
	return &SmartChunkingService{
		embeddingService: embeddingService,
		tokenCounter:     tokenCounter,
		chunkRepo:        chunkRepo,
		logger:           logger,
		config:           cfg,
	}
}

// ParsedLine represents a parsed subtitle line with metadata
type ParsedLine struct {
	Index     int
	StartTime time.Duration
	EndTime   time.Duration
	Speaker   string
	Text      string
	Raw       string
}

// ChunkSubtitle chunks subtitle content using the configured strategy
func (s *SmartChunkingService) ChunkSubtitle(
	ctx context.Context,
	subtitleID int64,
	content string,
	_ model.ChunkOptions,
) ([]*model.SubtitleChunk, error) {
	s.logger.Info("smart chunking subtitle",
		zap.Int64("subtitle_id", subtitleID),
		zap.String("strategy", string(s.config.Strategy)),
	)

	// Delete existing chunks for re-processing
	if err := s.chunkRepo.DeleteBySubtitle(ctx, subtitleID); err != nil {
		s.logger.Warn("failed to delete existing chunks", zap.Error(err))
	}

	// Parse subtitle content
	lines := s.parseSubtitleContent(content)

	if len(lines) == 0 {
		s.logger.Warn("no content to chunk")
		return []*model.SubtitleChunk{}, nil
	}

	// Choose chunking strategy
	var chunks []*model.SubtitleChunk

	var err error

	switch s.config.Strategy {
	case StrategySemanticChunking:
		chunks, err = s.semanticChunk(ctx, subtitleID, lines)
	case StrategySpeakerChunking:
		chunks, err = s.speakerChunk(ctx, subtitleID, lines)
	case StrategyTimestampChunking:
		chunks, err = s.timestampChunk(ctx, subtitleID, lines)
	case StrategyHybridChunking:
		chunks, err = s.hybridChunk(ctx, subtitleID, lines)
	default:
		chunks, err = s.slidingWindowChunk(ctx, subtitleID, lines)
	}

	if err != nil {
		return nil, err
	}

	// Store chunks in database
	if err := s.chunkRepo.CreateBatch(ctx, chunks); err != nil {
		return nil, err
	}

	s.logger.Info("chunking completed",
		zap.Int64("subtitle_id", subtitleID),
		zap.Int("chunk_count", len(chunks)),
	)

	return chunks, nil
}

// semanticChunk splits based on semantic boundaries using embeddings
func (s *SmartChunkingService) semanticChunk(
	ctx context.Context,
	subtitleID int64,
	lines []ParsedLine,
) ([]*model.SubtitleChunk, error) {
	s.logger.Debug("using semantic chunking strategy")

	if s.embeddingService == nil {
		s.logger.Warn("embedding service not available, falling back to sliding window")
		return s.slidingWindowChunk(ctx, subtitleID, lines)
	}

	// Split into sentences
	sentences := s.extractSentences(lines)
	if len(sentences) <= 1 {
		return s.createSingleChunk(subtitleID, lines)
	}

	// Generate embeddings for all sentences
	sentenceTexts := make([]string, len(sentences))
	for i, sent := range sentences {
		sentenceTexts[i] = sent.Text
	}

	embeddings, err := s.embeddingService.GenerateEmbeddings(ctx, sentenceTexts)
	if err != nil {
		s.logger.Warn("failed to generate embeddings, falling back to sliding window", zap.Error(err))
		return s.slidingWindowChunk(ctx, subtitleID, lines)
	}

	// Find semantic boundaries
	boundaries := s.findSemanticBoundaries(embeddings, s.config.SemanticThreshold)

	// Create chunks based on boundaries
	return s.createChunksFromBoundaries(subtitleID, sentences, boundaries)
}

// speakerChunk groups content by speaker
func (s *SmartChunkingService) speakerChunk(
	_ context.Context,
	subtitleID int64,
	lines []ParsedLine,
) ([]*model.SubtitleChunk, error) {
	s.logger.Debug("using speaker-based chunking strategy")

	var chunks []*model.SubtitleChunk

	currentLines := make([]ParsedLine, 0, len(lines))

	var currentSpeaker string

	chunkIndex := 0

	for _, line := range lines {
		// Speaker change detected
		if line.Speaker != "" && line.Speaker != currentSpeaker && len(currentLines) > 0 {
			chunk := s.createChunkFromLines(subtitleID, chunkIndex, currentLines, currentSpeaker)
			chunks = append(chunks, chunk)
			chunkIndex++
			currentLines = []ParsedLine{}
		}

		if line.Speaker != "" {
			currentSpeaker = line.Speaker
		}

		currentLines = append(currentLines, line)
	}

	// Don't forget the last chunk
	if len(currentLines) > 0 {
		chunk := s.createChunkFromLines(subtitleID, chunkIndex, currentLines, currentSpeaker)
		chunks = append(chunks, chunk)
	}

	// Post-process: split oversized chunks
	return s.splitOversizedChunks(subtitleID, chunks)
}

// timestampChunk splits based on natural pauses (timestamp gaps)
func (s *SmartChunkingService) timestampChunk(
	_ context.Context,
	subtitleID int64,
	lines []ParsedLine,
) ([]*model.SubtitleChunk, error) {
	s.logger.Debug("using timestamp-based chunking strategy")

	var chunks []*model.SubtitleChunk

	currentLines := make([]ParsedLine, 0, len(lines))
	chunkIndex := 0

	for i, line := range lines {
		currentLines = append(currentLines, line)

		// Check for timestamp gap with next line
		if i < len(lines)-1 {
			gap := lines[i+1].StartTime - line.EndTime
			if gap >= s.config.TimestampGap && len(currentLines) > 0 {
				chunk := s.createChunkFromLines(subtitleID, chunkIndex, currentLines, "")
				chunks = append(chunks, chunk)
				chunkIndex++
				currentLines = []ParsedLine{}
			}
		}
	}

	// Don't forget the last chunk
	if len(currentLines) > 0 {
		chunk := s.createChunkFromLines(subtitleID, chunkIndex, currentLines, "")
		chunks = append(chunks, chunk)
	}

	// Post-process: split oversized chunks
	return s.splitOversizedChunks(subtitleID, chunks)
}

// hybridChunk combines semantic, speaker, and timestamp strategies
func (s *SmartChunkingService) hybridChunk(
	ctx context.Context,
	subtitleID int64,
	lines []ParsedLine,
) ([]*model.SubtitleChunk, error) {
	s.logger.Debug("using hybrid chunking strategy")

	// Step 1: Group by speaker first (if enabled and speakers exist)
	hasSpeakers := s.hasSpeakerInfo(lines)

	var speakerGroups [][]ParsedLine
	if s.config.EnableSpeakerSplit && hasSpeakers {
		speakerGroups = s.groupBySpeaker(lines)
	} else {
		speakerGroups = [][]ParsedLine{lines}
	}

	var allChunks []*model.SubtitleChunk

	chunkIndex := 0

	for _, group := range speakerGroups {
		speaker := ""
		if len(group) > 0 && group[0].Speaker != "" {
			speaker = group[0].Speaker
		}

		// Step 2: Within each speaker group, apply timestamp chunking
		var timestampGroups [][]ParsedLine
		if s.config.EnableTimestampSplit {
			timestampGroups = s.groupByTimestampGaps(group)
		} else {
			timestampGroups = [][]ParsedLine{group}
		}

		for _, tGroup := range timestampGroups {
			// Step 3: Within each timestamp group, apply semantic chunking
			if s.embeddingService != nil && len(tGroup) > 3 {
				sentences := s.linesToSentences(tGroup)
				if len(sentences) > 1 {
					semanticChunks, err := s.applySemanticChunking(ctx, subtitleID, sentences, &chunkIndex, speaker)
					if err != nil {
						s.logger.Warn("semantic chunking failed, using group as single chunk", zap.Error(err))
						chunk := s.createChunkFromLines(subtitleID, chunkIndex, tGroup, speaker)
						allChunks = append(allChunks, chunk)
						chunkIndex++
					} else {
						allChunks = append(allChunks, semanticChunks...)
					}

					continue
				}
			}

			// Fallback: create chunk from the group
			chunk := s.createChunkFromLines(subtitleID, chunkIndex, tGroup, speaker)
			allChunks = append(allChunks, chunk)
			chunkIndex++
		}
	}

	// Step 4: Split any remaining oversized chunks
	return s.splitOversizedChunks(subtitleID, allChunks)
}

// slidingWindowChunk is the basic fallback strategy
func (s *SmartChunkingService) slidingWindowChunk(
	_ context.Context,
	subtitleID int64,
	lines []ParsedLine,
) ([]*model.SubtitleChunk, error) {
	s.logger.Debug("using sliding window chunking strategy")

	// Combine all text
	var allText strings.Builder
	for _, line := range lines {
		allText.WriteString(line.Text)
		allText.WriteString(" ")
	}

	text := strings.TrimSpace(allText.String())
	tokens, _ := s.tokenCounter.CountTokens(text)

	if tokens <= s.config.MaxChunkSize {
		return s.createSingleChunk(subtitleID, lines)
	}

	// Split by token count with overlap
	var chunks []*model.SubtitleChunk

	words := strings.Fields(text)
	chunkIndex := 0

	wordsPerChunk := s.estimateWordsPerTokens(s.config.MaxChunkSize)
	overlapWords := s.estimateWordsPerTokens(s.config.ChunkOverlap)

	for i := 0; i < len(words); {
		end := i + wordsPerChunk
		if end > len(words) {
			end = len(words)
		}

		chunkText := strings.Join(words[i:end], " ")
		tokenCount, _ := s.tokenCounter.CountTokens(chunkText)
		chunk := &model.SubtitleChunk{
			ID:         uuid.NewString(),
			SubtitleID: subtitleID,
			ChunkIndex: chunkIndex,
			Content:    chunkText,
			TokenCount: tokenCount,
		}

		// Find timestamps for this chunk if possible
		s.assignTimestampsToChunk(chunk, lines, chunkText)

		chunks = append(chunks, chunk)
		chunkIndex++

		// Move forward with overlap
		i = end - overlapWords
		if i <= 0 || end >= len(words) {
			break
		}
	}

	return chunks, nil
}

// Helper methods

func (s *SmartChunkingService) parseSubtitleContent(content string) []ParsedLine {
	var lines []ParsedLine

	// Try to parse as SRT/VTT format
	srtPattern := regexp.MustCompile(`(?m)^\d+\s*\n(\d{2}:\d{2}:\d{2}[,\.]\d{3})\s*-->\s*(\d{2}:\d{2}:\d{2}[,\.]\d{3})\s*\n(.+?)(?:\n\n|\z)`)
	vttPattern := regexp.MustCompile(`(?m)(\d{2}:\d{2}:\d{2}\.\d{3})\s*-->\s*(\d{2}:\d{2}:\d{2}\.\d{3})\s*\n(.+?)(?:\n\n|\z)`)
	speakerPattern := regexp.MustCompile(`^(?:\[([^\]]+)\]|([A-Z][a-zA-Z\s]+):)\s*(.+)`)

	// Try SRT format first
	matches := srtPattern.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		matches = vttPattern.FindAllStringSubmatch(content, -1)
	}

	if len(matches) > 0 {
		for i, match := range matches {
			startTime := s.parseTimestamp(match[1])
			endTime := s.parseTimestamp(match[2])
			text := strings.TrimSpace(match[3])

			// Check for speaker in text
			speaker := ""

			if speakerMatch := speakerPattern.FindStringSubmatch(text); speakerMatch != nil {
				if speakerMatch[1] != "" {
					speaker = speakerMatch[1]
				} else if speakerMatch[2] != "" {
					speaker = speakerMatch[2]
				}

				text = strings.TrimSpace(speakerMatch[3])
			}

			lines = append(lines, ParsedLine{
				Index:     i,
				StartTime: startTime,
				EndTime:   endTime,
				Speaker:   speaker,
				Text:      text,
				Raw:       match[0],
			})
		}
	} else {
		// Plain text - split by lines
		for i, line := range strings.Split(content, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}

			speaker := ""

			if speakerMatch := speakerPattern.FindStringSubmatch(line); speakerMatch != nil {
				if speakerMatch[1] != "" {
					speaker = speakerMatch[1]
				} else if speakerMatch[2] != "" {
					speaker = speakerMatch[2]
				}

				line = strings.TrimSpace(speakerMatch[3])
			}

			lines = append(lines, ParsedLine{
				Index:   i,
				Speaker: speaker,
				Text:    line,
				Raw:     line,
			})
		}
	}

	return lines
}

func (s *SmartChunkingService) parseTimestamp(ts string) time.Duration {
	ts = strings.Replace(ts, ",", ".", 1)

	var (
		hours, minutes, seconds int
		millis                  int
	)

	n, _ := strings.CutSuffix(ts, "")
	parts := strings.Split(n, ":")

	if len(parts) == 3 {
		fmt := strings.Split(parts[2], ".")
		if len(fmt) == 2 {
			seconds = s.atoi(fmt[0])
			millis = s.atoi(fmt[1])
		} else {
			seconds = s.atoi(parts[2])
		}

		minutes = s.atoi(parts[1])
		hours = s.atoi(parts[0])
	}

	return time.Duration(hours)*time.Hour +
		time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second +
		time.Duration(millis)*time.Millisecond
}

func (s *SmartChunkingService) atoi(str string) int {
	var result int

	for _, c := range str {
		if c >= '0' && c <= '9' {
			result = result*10 + int(c-'0')
		}
	}

	return result
}

func (s *SmartChunkingService) extractSentences(lines []ParsedLine) []ParsedLine {
	var sentences []ParsedLine

	sentenceEnders := regexp.MustCompile(`[.!?]+\s*`)

	for _, line := range lines {
		// Split line into sentences
		parts := sentenceEnders.Split(line.Text, -1)
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}

			sentences = append(sentences, ParsedLine{
				StartTime: line.StartTime,
				EndTime:   line.EndTime,
				Speaker:   line.Speaker,
				Text:      part,
			})
		}
	}

	return sentences
}

func (s *SmartChunkingService) findSemanticBoundaries(embeddings [][]float32, threshold float32) []int {
	var boundaries []int

	boundaries = append(boundaries, 0) // Start boundary

	for i := 1; i < len(embeddings); i++ {
		similarity := CosineSimilarity(embeddings[i-1], embeddings[i])
		if similarity < threshold {
			boundaries = append(boundaries, i)
		}
	}

	boundaries = append(boundaries, len(embeddings)) // End boundary

	return boundaries
}

func (s *SmartChunkingService) createChunksFromBoundaries(
	subtitleID int64,
	sentences []ParsedLine,
	boundaries []int,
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

		chunkSentences := sentences[start:end]
		chunk := s.createChunkFromSentences(subtitleID, i, chunkSentences)
		chunks = append(chunks, chunk)
	}

	return s.splitOversizedChunks(subtitleID, chunks)
}

func (s *SmartChunkingService) createChunkFromLines(
	subtitleID int64,
	index int,
	lines []ParsedLine,
	speaker string,
) *model.SubtitleChunk {
	var (
		textBuilder        strings.Builder
		startTime, endTime time.Duration
	)

	hasTimestamp := false

	for i, line := range lines {
		if i > 0 {
			textBuilder.WriteString(" ")
		}

		textBuilder.WriteString(line.Text)

		if line.StartTime > 0 || line.EndTime > 0 {
			if !hasTimestamp {
				startTime = line.StartTime
				hasTimestamp = true
			}

			endTime = line.EndTime
		}
	}

	text := textBuilder.String()
	tokenCount, _ := s.tokenCounter.CountTokens(text)

	chunk := &model.SubtitleChunk{
		ID:         uuid.NewString(),
		SubtitleID: subtitleID,
		ChunkIndex: index,
		Content:    text,
		TokenCount: tokenCount,
		Speaker:    speaker,
	}

	if hasTimestamp {
		chunk.StartTime = s.formatDuration(startTime)
		chunk.EndTime = s.formatDuration(endTime)
	}

	return chunk
}

func (s *SmartChunkingService) createChunkFromSentences(
	subtitleID int64,
	index int,
	sentences []ParsedLine,
) *model.SubtitleChunk {
	return s.createChunkFromLines(subtitleID, index, sentences, "")
}

func (s *SmartChunkingService) createSingleChunk(
	subtitleID int64,
	lines []ParsedLine,
) ([]*model.SubtitleChunk, error) {
	chunk := s.createChunkFromLines(subtitleID, 0, lines, "")
	return []*model.SubtitleChunk{chunk}, nil
}

func (s *SmartChunkingService) splitOversizedChunks(
	subtitleID int64,
	chunks []*model.SubtitleChunk,
) ([]*model.SubtitleChunk, error) {
	var result []*model.SubtitleChunk

	newIndex := 0

	for _, chunk := range chunks {
		if chunk.TokenCount <= s.config.MaxChunkSize {
			chunk.ChunkIndex = newIndex
			result = append(result, chunk)
			newIndex++

			continue
		}

		// Split oversized chunk
		words := strings.Fields(chunk.Content)
		wordsPerChunk := s.estimateWordsPerTokens(s.config.MaxChunkSize)

		for i := 0; i < len(words); i += wordsPerChunk {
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
		}
	}

	return result, nil
}

func (s *SmartChunkingService) hasSpeakerInfo(lines []ParsedLine) bool {
	for _, line := range lines {
		if line.Speaker != "" {
			return true
		}
	}

	return false
}

func (s *SmartChunkingService) groupBySpeaker(lines []ParsedLine) [][]ParsedLine {
	var groups [][]ParsedLine

	current := make([]ParsedLine, 0, len(lines))

	var currentSpeaker string

	for _, line := range lines {
		if line.Speaker != "" && line.Speaker != currentSpeaker && len(current) > 0 {
			groups = append(groups, current)
			current = []ParsedLine{}
		}

		if line.Speaker != "" {
			currentSpeaker = line.Speaker
		}

		current = append(current, line)
	}

	if len(current) > 0 {
		groups = append(groups, current)
	}

	return groups
}

func (s *SmartChunkingService) groupByTimestampGaps(lines []ParsedLine) [][]ParsedLine {
	var groups [][]ParsedLine

	current := make([]ParsedLine, 0, len(lines))

	for i, line := range lines {
		current = append(current, line)

		if i < len(lines)-1 {
			gap := lines[i+1].StartTime - line.EndTime
			if gap >= s.config.TimestampGap && len(current) > 0 {
				groups = append(groups, current)
				current = []ParsedLine{}
			}
		}
	}

	if len(current) > 0 {
		groups = append(groups, current)
	}

	return groups
}

func (s *SmartChunkingService) linesToSentences(lines []ParsedLine) []ParsedLine {
	return s.extractSentences(lines)
}

func (s *SmartChunkingService) applySemanticChunking(
	ctx context.Context,
	subtitleID int64,
	sentences []ParsedLine,
	chunkIndex *int,
	speaker string,
) ([]*model.SubtitleChunk, error) {
	// Generate embeddings
	texts := make([]string, len(sentences))
	for i, s := range sentences {
		texts[i] = s.Text
	}

	embeddings, err := s.embeddingService.GenerateEmbeddings(ctx, texts)
	if err != nil {
		return nil, err
	}

	// Find boundaries
	boundaries := s.findSemanticBoundaries(embeddings, s.config.SemanticThreshold)

	// Create chunks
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

		chunkSentences := sentences[start:end]
		chunk := s.createChunkFromLines(subtitleID, *chunkIndex, chunkSentences, speaker)
		chunks = append(chunks, chunk)
		*chunkIndex++
	}

	return chunks, nil
}

func (s *SmartChunkingService) estimateWordsPerTokens(tokens int) int {
	// Rough estimate: ~0.75 tokens per word for English
	return int(float64(tokens) * 1.33)
}

func (s *SmartChunkingService) formatDuration(d time.Duration) string {
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	sec := d / time.Second
	d -= sec * time.Second
	ms := d / time.Millisecond

	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}

		return r
	}, formatTimeComponent(int(h), int(m), int(sec), int(ms))))
}

func formatTimeComponent(h, m, s, ms int) string {
	return strings.Join([]string{
		padZero(h, 2),
		":",
		padZero(m, 2),
		":",
		padZero(s, 2),
		",",
		padZero(ms, 3),
	}, "")
}

func padZero(n, width int) string {
	s := strings.Builder{}
	ns := ""

	if n == 0 {
		ns = "0"
	} else {
		for n > 0 {
			ns = string(rune('0'+n%10)) + ns
			n /= 10
		}
	}

	for i := len(ns); i < width; i++ {
		s.WriteString("0")
	}

	s.WriteString(ns)

	return s.String()
}

func (s *SmartChunkingService) assignTimestampsToChunk(chunk *model.SubtitleChunk, lines []ParsedLine, chunkText string) {
	// Simple heuristic: find first line that contains part of the chunk text
	chunkWords := strings.Fields(strings.ToLower(chunkText))
	if len(chunkWords) < 3 {
		return
	}

	searchPhrase := strings.Join(chunkWords[:3], " ")

	for _, line := range lines {
		if strings.Contains(strings.ToLower(line.Text), searchPhrase) {
			if line.StartTime > 0 {
				chunk.StartTime = s.formatDuration(line.StartTime)
			}

			if line.EndTime > 0 {
				chunk.EndTime = s.formatDuration(line.EndTime)
			}

			if line.Speaker != "" {
				chunk.Speaker = line.Speaker
			}

			break
		}
	}
}

// GetChunks retrieves chunks for a subtitle
func (s *SmartChunkingService) GetChunks(ctx context.Context, subtitleID int64) ([]*model.SubtitleChunk, error) {
	return s.chunkRepo.GetBySubtitle(ctx, subtitleID)
}

// GetChunksByIDs retrieves specific chunks by their IDs
func (s *SmartChunkingService) GetChunksByIDs(ctx context.Context, ids []string) ([]*model.SubtitleChunk, error) {
	return s.chunkRepo.GetByIDs(ctx, ids)
}
