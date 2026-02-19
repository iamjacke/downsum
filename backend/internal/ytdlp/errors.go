package ytdlp

import (
	"strings"

	apperrors "github.com/Jacke/downsum/internal/errors"
)

// ClassifyStderr maps yt-dlp stderr output to a typed YouTubeError.
// Patterns are matched case-insensitively. Unknown output returns
// YouTubeErrorUnknown which is retryable.
func ClassifyStderr(stderr string) *apperrors.YouTubeError {
	lower := strings.ToLower(stderr)

	switch {
	// Bot / age-verification check — transient, retry (ideally with cookies).
	case strings.Contains(lower, "sign in to confirm"),
		strings.Contains(lower, "confirm you're not a bot"),
		strings.Contains(lower, "bot detection"):
		return apperrors.NewYouTubeError(apperrors.YouTubeErrorNetworkError, stderr)

	// Terminal: video deleted / does not exist.
	case strings.Contains(lower, "video unavailable"),
		strings.Contains(lower, "this video is not available"),
		strings.Contains(lower, "video has been removed"),
		strings.Contains(lower, "this video does not exist"):
		return apperrors.NewYouTubeError(apperrors.YouTubeErrorVideoUnavailable, stderr)

	// Terminal: private video.
	case strings.Contains(lower, "private video"),
		strings.Contains(lower, "this is a private video"):
		return apperrors.NewYouTubeError(apperrors.YouTubeErrorVideoPrivate, stderr)

	// Terminal: live stream (no static subtitles).
	case strings.Contains(lower, "live event will begin"),
		strings.Contains(lower, "is a live video"),
		strings.Contains(lower, "this live event has ended"):
		return apperrors.NewYouTubeError(apperrors.YouTubeErrorLiveStream, stderr)

	// Terminal: copyright block.
	case strings.Contains(lower, "copyright"),
		strings.Contains(lower, "blocked on copyright grounds"):
		return apperrors.NewYouTubeError(apperrors.YouTubeErrorCopyrightClaim, stderr)

	// Retryable: rate limited by YouTube.
	case strings.Contains(lower, "http error 429"),
		strings.Contains(lower, "too many requests"):
		return apperrors.NewYouTubeError(apperrors.YouTubeErrorRateLimited, stderr)

	// No captions: video may still have captions, downsub can try.
	case strings.Contains(lower, "no subtitles"),
		strings.Contains(lower, "no automatic captions"),
		strings.Contains(lower, "no captions"):
		return apperrors.NewYouTubeError(apperrors.YouTubeErrorNoCaptions, stderr)
	}

	// Catch-all: unknown output — retryable.
	return apperrors.NewYouTubeError(apperrors.YouTubeErrorUnknown, stderr)
}
