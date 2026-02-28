package source

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ContentServicePort is the interface for subtitle content service.
// This allows using the existing SubtitleContentService with retry logic.
type ContentServicePort interface {
	GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*SubtitleOutput, error)
	DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID string, format string, pyOut *SubtitleOutput) ([]byte, error)
}

// SubtitleOutput represents the output from subtitle fetch operation.
// Mirrors the PyOutput structure from the service package.
type SubtitleOutput struct {
	Title    string `json:"title"`
	Token    string `json:"token"`
	VideoID  string `json:"video_id"`
	Duration int    `json:"duration,omitempty"`
}

// YouTubeSource handles fetching content from YouTube videos.
type YouTubeSource struct {
	contentService ContentServicePort
	maxRetries     int
}

// NewYouTubeSource creates a new YouTube source.
// If contentService is nil, a basic implementation without retry will be used.
func NewYouTubeSource(contentService ContentServicePort) *YouTubeSource {
	return &YouTubeSource{
		contentService: contentService,
		maxRetries:     3,
	}
}

// Type returns the source type.
func (s *YouTubeSource) Type() SourceType {
	return SourceTypeYouTube
}

// Validate validates the YouTube URL/video ID.
func (s *YouTubeSource) Validate(input string) error {
	videoID := s.extractVideoID(input)
	if videoID == "" {
		return NonRetryableError(SourceTypeYouTube, input, ErrCodeInvalidInput,
			fmt.Errorf("invalid YouTube URL or video ID: %s", input))
	}

	return nil
}

// IsAvailable checks if the YouTube video is available.
func (s *YouTubeSource) IsAvailable(ctx context.Context, input string) (bool, error) {
	videoID := s.extractVideoID(input)
	if videoID == "" {
		return false, nil
	}

	if s.contentService == nil {
		// Without content service, assume available
		return true, nil
	}

	// Try to fetch metadata to check availability (with 1 retry)
	_, err := s.contentService.GetSubtitleGoOutputWithRetry(ctx, videoID, 1)
	if err != nil {
		// Check if it's a "video not found" type error
		if isVideoUnavailable(err) {
			return false, nil
		}
		// Network errors - source might still be available
		return true, err
	}

	return true, nil
}

// Fetch fetches subtitle content from YouTube using the existing ContentService.
func (s *YouTubeSource) Fetch(ctx context.Context, input string, opts FetchOptions) (*RawContent, error) {
	videoID := s.extractVideoID(input)
	if videoID == "" {
		return nil, NonRetryableError(SourceTypeYouTube, input, ErrCodeInvalidInput,
			fmt.Errorf("invalid YouTube URL or video ID"))
	}

	if s.contentService == nil {
		return nil, NonRetryableError(SourceTypeYouTube, input, ErrCodeUnavailable,
			fmt.Errorf("content service not initialized"))
	}

	// Fetch video metadata and subtitle token using ContentService with retry
	pyOut, err := s.contentService.GetSubtitleGoOutputWithRetry(ctx, videoID, s.maxRetries)
	if err != nil {
		if isVideoUnavailable(err) {
			return nil, NonRetryableError(SourceTypeYouTube, input, ErrCodeNotFound, err)
		}

		return nil, RetryableError(SourceTypeYouTube, input, ErrCodeUnavailable, err)
	}

	// Download subtitle content using ContentService
	format := "txt"

	if opts.Extra != nil {
		if f, ok := opts.Extra["format"].(string); ok {
			format = f
		}
	}

	subtitleData, err := s.contentService.DownloadAndSaveSubtitleWithPyOut(ctx, videoID, format, pyOut)
	if err != nil {
		if strings.Contains(err.Error(), "no subtitle") {
			return nil, NonRetryableError(SourceTypeYouTube, input, ErrCodeNotFound,
				fmt.Errorf("no subtitles available for video"))
		}

		return nil, RetryableError(SourceTypeYouTube, input, ErrCodeUnavailable, err)
	}

	language := opts.Language
	if language == "" {
		language = "en"
	}

	return &RawContent{
		ID:            videoID,
		SourceType:    SourceTypeYouTube,
		OriginalInput: input,
		Title:         pyOut.Title,
		Data:          subtitleData,
		ContentType:   ContentTypeSubtitle,
		MimeType:      "text/plain",
		Metadata: map[string]interface{}{
			"video_id": videoID,
			"language": language,
			"token":    pyOut.Token,
			"duration": pyOut.Duration,
		},
		FetchedAt: time.Now(),
		Language:  language,
	}, nil
}

// Extract extracts text from subtitle content.
func (s *YouTubeSource) Extract(_ context.Context, raw *RawContent) (*ExtractedContent, error) {
	if raw.ContentType != ContentTypeSubtitle {
		return nil, NonRetryableError(SourceTypeYouTube, raw.OriginalInput, ErrCodeUnsupported,
			fmt.Errorf("expected subtitle content type, got %s", raw.ContentType))
	}

	text := string(raw.Data)

	// Parse subtitle format and extract chunks
	chunks := parseSubtitleChunks(text)

	return &ExtractedContent{
		SourceID:    raw.ID,
		Text:        text,
		Chunks:      chunks,
		WordCount:   countWords(text),
		CharCount:   len(text),
		Language:    raw.Language,
		ExtractedAt: time.Now(),
	}, nil
}

// extractVideoID extracts the video ID from various YouTube URL formats or returns the ID itself.
func (s *YouTubeSource) extractVideoID(input string) string {
	input = strings.TrimSpace(input)

	// Already a video ID (11 characters, alphanumeric + _ -)
	if regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`).MatchString(input) {
		return input
	}

	// Parse as URL
	u, err := url.Parse(input)
	if err != nil {
		return ""
	}

	// youtube.com/watch?v=VIDEO_ID
	if strings.Contains(u.Host, "youtube.com") {
		if v := u.Query().Get("v"); v != "" {
			return v
		}
		// youtube.com/embed/VIDEO_ID
		if strings.HasPrefix(u.Path, "/embed/") {
			return strings.TrimPrefix(u.Path, "/embed/")
		}
		// youtube.com/v/VIDEO_ID
		if strings.HasPrefix(u.Path, "/v/") {
			return strings.TrimPrefix(u.Path, "/v/")
		}
	}

	// youtu.be/VIDEO_ID
	if strings.Contains(u.Host, "youtu.be") {
		return strings.TrimPrefix(u.Path, "/")
	}

	return ""
}

// parseSubtitleChunks parses subtitle text into chunks with timestamps.
func parseSubtitleChunks(text string) []Chunk {
	// Simple line-based chunking for now
	// TODO: Implement proper SRT/VTT parsing with timestamps
	lines := strings.Split(text, "\n")

	var (
		chunks       []Chunk
		currentChunk strings.Builder
	)

	chunkIndex := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			if currentChunk.Len() > 0 {
				chunks = append(chunks, Chunk{
					ID:      fmt.Sprintf("chunk_%d", chunkIndex),
					Content: currentChunk.String(),
					Index:   chunkIndex,
				})
				currentChunk.Reset()

				chunkIndex++
			}

			continue
		}

		if currentChunk.Len() > 0 {
			currentChunk.WriteString(" ")
		}

		currentChunk.WriteString(line)
	}

	// Don't forget the last chunk
	if currentChunk.Len() > 0 {
		chunks = append(chunks, Chunk{
			ID:      fmt.Sprintf("chunk_%d", chunkIndex),
			Content: currentChunk.String(),
			Index:   chunkIndex,
		})
	}

	return chunks
}

// isVideoUnavailable checks if the error indicates the video is unavailable.
func isVideoUnavailable(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())

	return strings.Contains(errStr, "video unavailable") ||
		strings.Contains(errStr, "video not found") ||
		strings.Contains(errStr, "private video") ||
		strings.Contains(errStr, "deleted") ||
		strings.Contains(errStr, "removed") ||
		strings.Contains(errStr, "not available") ||
		strings.Contains(errStr, "no subtitles")
}

// countWords counts words in text.
func countWords(text string) int {
	words := strings.Fields(text)
	return len(words)
}
