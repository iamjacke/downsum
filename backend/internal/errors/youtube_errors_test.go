package errors

import (
	"testing"
)

func TestClassifyErrorString(t *testing.T) {
	tests := []struct {
		name              string
		errorStr          string
		wantTerminal      bool
		wantRetryable     bool
		wantAction        ActionType
	}{
		{
			name:          "video unavailable - terminal",
			errorStr:      "Video unavailable: this video has been removed",
			wantTerminal:  true,
			wantRetryable: false,
			wantAction:    ActionDelete,
		},
		{
			name:          "video private - terminal",
			errorStr:      "this is a private video",
			wantTerminal:  true,
			wantRetryable: false,
			wantAction:    ActionDelete,
		},
		{
			name:          "no captions - retryable (downsub can be wrong)",
			errorStr:      "subtitles are disabled for this video",
			wantTerminal:  false,
			wantRetryable: false,
			wantAction:    ActionManual,
		},
		{
			name:          "rate limited - wait",
			errorStr:      "rate limit exceeded, please wait",
			wantTerminal:  false,
			wantRetryable: true,
			wantAction:    ActionWait,
		},
		{
			name:          "network error - retry",
			errorStr:      "connection reset by peer",
			wantTerminal:  false,
			wantRetryable: true,
			wantAction:    ActionRetry,
		},
		{
			name:          "timeout - retry",
			errorStr:      "context deadline exceeded",
			wantTerminal:  false,
			wantRetryable: true,
			wantAction:    ActionRetry,
		},
		{
			name:          "unknown error - manual",
			errorStr:      "some random error message",
			wantTerminal:  false,
			wantRetryable: false,
			wantAction:    ActionManual,
		},
		{
			name:          "empty error - ready to process",
			errorStr:      "",
			wantTerminal:  false,
			wantRetryable: false,
			wantAction:    ActionRetry,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ClassifyErrorString(tt.errorStr)

			if got.IsTerminal != tt.wantTerminal {
				t.Errorf("IsTerminal = %v, want %v", got.IsTerminal, tt.wantTerminal)
			}
			if got.IsRetryable != tt.wantRetryable {
				t.Errorf("IsRetryable = %v, want %v", got.IsRetryable, tt.wantRetryable)
			}
			if got.RecommendedAction != tt.wantAction {
				t.Errorf("RecommendedAction = %v, want %v", got.RecommendedAction, tt.wantAction)
			}
		})
	}
}

func TestYouTubeError_IsTerminal(t *testing.T) {
	tests := []struct {
		name     string
		errType  YouTubeErrorType
		want     bool
	}{
		{"unavailable is terminal", YouTubeErrorVideoUnavailable, true},
		{"private is terminal", YouTubeErrorVideoPrivate, true},
		{"no captions is not terminal (downsub can be wrong)", YouTubeErrorNoCaptions, false},
		{"rate limited is not terminal", YouTubeErrorRateLimited, false},
		{"network error is not terminal", YouTubeErrorNetworkError, false},
		{"unknown is not terminal", YouTubeErrorUnknown, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &YouTubeError{Type: tt.errType, Message: "test"}
			if got := err.IsTerminal(); got != tt.want {
				t.Errorf("IsTerminal(%v) = %v, want %v", tt.errType, got, tt.want)
			}
		})
	}
}
