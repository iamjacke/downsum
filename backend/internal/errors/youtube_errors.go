package errors

import (
	"fmt"
	"strings"
)

// YouTubeErrorType represents the type of YouTube-specific error
type YouTubeErrorType string

const (
	// YouTubeErrorVideoUnavailable - video was deleted, removed, or doesn't exist
	YouTubeErrorVideoUnavailable YouTubeErrorType = "video_unavailable"
	// YouTubeErrorVideoPrivate - video is set to private
	YouTubeErrorVideoPrivate YouTubeErrorType = "video_private"
	// YouTubeErrorAgeRestricted - video requires age verification
	YouTubeErrorAgeRestricted YouTubeErrorType = "age_restricted"
	// YouTubeErrorGeoBlocked - video is not available in user's region
	YouTubeErrorGeoBlocked YouTubeErrorType = "geo_blocked"
	// YouTubeErrorCopyrightClaim - video blocked due to copyright
	YouTubeErrorCopyrightClaim YouTubeErrorType = "copyright_claim"
	// YouTubeErrorLiveStream - live streams don't have subtitles
	YouTubeErrorLiveStream YouTubeErrorType = "live_stream"
	// YouTubeErrorNoCaptions - video has no captions/subtitles available
	YouTubeErrorNoCaptions YouTubeErrorType = "no_captions"
	// YouTubeErrorRateLimited - too many requests
	YouTubeErrorRateLimited YouTubeErrorType = "rate_limited"
	// YouTubeErrorNetworkError - temporary network failure
	YouTubeErrorNetworkError YouTubeErrorType = "network_error"
	// YouTubeErrorUnknown - unclassified error
	YouTubeErrorUnknown YouTubeErrorType = "unknown"
)

// YouTubeError wraps YouTube-specific errors with type and user-friendly message
type YouTubeError struct {
	Type        YouTubeErrorType
	Message     string // User-friendly message
	RawError    string // Original error from API
	IsRetryable bool   // Whether retry might help
}

// Error implements the error interface
func (e *YouTubeError) Error() string {
	return fmt.Sprintf("youtube error [%s]: %s", e.Type, e.Message)
}

// userMessages maps error types to user-friendly messages
var userMessages = map[YouTubeErrorType]string{
	YouTubeErrorVideoUnavailable: "This video is no longer available",
	YouTubeErrorVideoPrivate:     "This video is private",
	YouTubeErrorAgeRestricted:    "This video is age-restricted",
	YouTubeErrorGeoBlocked:       "This video is not available in your region",
	YouTubeErrorCopyrightClaim:   "This video was blocked due to copyright",
	YouTubeErrorLiveStream:       "Live streams do not have subtitles",
	YouTubeErrorNoCaptions:       "This video has no captions available",
	YouTubeErrorRateLimited:      "Too many requests - please try again later",
	YouTubeErrorNetworkError:     "Network error - please try again",
	YouTubeErrorUnknown:          "An unknown error occurred",
}

// retryableErrors defines which error types can be retried
var retryableErrors = map[YouTubeErrorType]bool{
	YouTubeErrorVideoUnavailable: false,
	YouTubeErrorVideoPrivate:     false,
	YouTubeErrorAgeRestricted:    false,
	YouTubeErrorGeoBlocked:       false,
	YouTubeErrorCopyrightClaim:   false,
	YouTubeErrorLiveStream:       false,
	YouTubeErrorNoCaptions:       false,
	YouTubeErrorRateLimited:      true,
	YouTubeErrorNetworkError:     true,
	YouTubeErrorUnknown:          true,
}

// ParseYouTubeError parses a raw error message and returns a typed YouTubeError
func ParseYouTubeError(rawError string) *YouTubeError {
	lower := strings.ToLower(rawError)

	var errType YouTubeErrorType

	switch {
	// Video unavailable patterns
	case strings.Contains(lower, "video unavailable"),
		strings.Contains(lower, "video is unavailable"),
		strings.Contains(lower, "video has been removed"),
		strings.Contains(lower, "video doesn't exist"),
		strings.Contains(lower, "video does not exist"):
		errType = YouTubeErrorVideoUnavailable

	// Private video patterns
	case strings.Contains(lower, "private video"),
		strings.Contains(lower, "video is private"),
		strings.Contains(lower, "this is a private video"):
		errType = YouTubeErrorVideoPrivate

	// Age restriction patterns
	case strings.Contains(lower, "age"),
		strings.Contains(lower, "sign in to confirm"),
		strings.Contains(lower, "verify your age"),
		strings.Contains(lower, "age-restricted"):
		errType = YouTubeErrorAgeRestricted

	// Geo-blocking patterns
	case strings.Contains(lower, "not available in your country"),
		strings.Contains(lower, "blocked in your country"),
		strings.Contains(lower, "geo"),
		strings.Contains(lower, "region"):
		errType = YouTubeErrorGeoBlocked

	// Copyright patterns
	case strings.Contains(lower, "copyright"),
		strings.Contains(lower, "blocked on copyright grounds"),
		strings.Contains(lower, "content owner"):
		errType = YouTubeErrorCopyrightClaim

	// Live stream patterns
	case strings.Contains(lower, "live"),
		strings.Contains(lower, "premiere"),
		strings.Contains(lower, "stream"):
		errType = YouTubeErrorLiveStream

	// No captions patterns
	case strings.Contains(lower, "no subtitle"),
		strings.Contains(lower, "no caption"),
		strings.Contains(lower, "subtitles are disabled"),
		strings.Contains(lower, "captions are disabled"),
		strings.Contains(lower, "subtitle token not found"):
		errType = YouTubeErrorNoCaptions

	// Rate limiting patterns
	case strings.Contains(lower, "rate limit"),
		strings.Contains(lower, "too many requests"),
		strings.Contains(lower, "quota exceeded"):
		errType = YouTubeErrorRateLimited

	// Network error patterns
	case strings.Contains(lower, "network"),
		strings.Contains(lower, "timeout"),
		strings.Contains(lower, "connection"),
		strings.Contains(lower, "dns"),
		strings.Contains(lower, "tls"):
		errType = YouTubeErrorNetworkError

	default:
		errType = YouTubeErrorUnknown
	}

	return &YouTubeError{
		Type:        errType,
		Message:     userMessages[errType],
		RawError:    rawError,
		IsRetryable: retryableErrors[errType],
	}
}

// NewYouTubeError creates a new YouTubeError with the specified type
func NewYouTubeError(errType YouTubeErrorType, rawError string) *YouTubeError {
	return &YouTubeError{
		Type:        errType,
		Message:     userMessages[errType],
		RawError:    rawError,
		IsRetryable: retryableErrors[errType],
	}
}

// IsYouTubeError checks if the error is a YouTubeError
func IsYouTubeError(err error) bool {
	_, ok := err.(*YouTubeError)
	return ok
}

// GetYouTubeError extracts YouTubeError from an error if present
func GetYouTubeError(err error) *YouTubeError {
	if ytErr, ok := err.(*YouTubeError); ok {
		return ytErr
	}
	return nil
}
