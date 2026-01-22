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
	tokenCounter *TokenCounter
	chunkRepo    repository.ChunkRepository
	logger       *zap.Logger
}

// NewRAGChunkingService creates a new RAG chunking service
func NewRAGChunkingService(
	tokenCounter *TokenCounter,
	chunkRepo repository.ChunkRepository,
	logger *zap.Logger,
) *RAGChunkingService {
	return &RAGChunkingService{
		tokenCounter: tokenCounter,
		chunkRepo:    chunkRepo,
		logger:       logger,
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

	var currentLine SubtitleLine
	var textBuilder strings.Builder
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
		if _, err := regexp.MatchString(`^\d+$`, line); err == nil && regexp.MustCompile(`^\d+$`).MatchString(line) {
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
	ctx context.Context,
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

// chunkSemantic creates chunks based on semantic boundaries (paragraphs, topics)
func (s *RAGChunkingService) chunkSemantic(
	ctx context.Context,
	subtitleID int64,
	lines []SubtitleLine,
	opts model.ChunkOptions,
) ([]*model.SubtitleChunk, error) {
	// For now, fall back to sliding window
	// TODO: Implement semantic chunking using embeddings similarity
	return s.chunkSlidingWindow(ctx, subtitleID, lines, opts)
}

// chunkBySentence creates chunks based on sentence boundaries
func (s *RAGChunkingService) chunkBySentence(
	ctx context.Context,
	subtitleID int64,
	lines []SubtitleLine,
	opts model.ChunkOptions,
) ([]*model.SubtitleChunk, error) {
	if len(lines) == 0 {
		return []*model.SubtitleChunk{}, nil
	}

	var chunks []*model.SubtitleChunk
	var currentChunk strings.Builder
	var currentTokens int
	var chunkStartTime, chunkEndTime string
	var chunkIndex int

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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
