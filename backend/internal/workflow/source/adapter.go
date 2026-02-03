package source

import (
	"context"

	"github.com/Jacke/downsum/internal/service"
)

// ContentServiceAdapter adapts SubtitleContentService to ContentServicePort interface.
type ContentServiceAdapter struct {
	svc *service.SubtitleContentService
}

// NewContentServiceAdapter creates a new adapter for SubtitleContentService.
func NewContentServiceAdapter(svc *service.SubtitleContentService) *ContentServiceAdapter {
	return &ContentServiceAdapter{svc: svc}
}

// GetSubtitleGoOutputWithRetry implements ContentServicePort.
func (a *ContentServiceAdapter) GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*SubtitleOutput, error) {
	pyOut, err := a.svc.GetSubtitleGoOutputWithRetry(ctx, videoID, maxRetries)
	if err != nil {
		return nil, err
	}

	return &SubtitleOutput{
		Title:   pyOut.Title,
		Token:   pyOut.Token,
		VideoID: videoID,
	}, nil
}

// DownloadAndSaveSubtitleWithPyOut implements ContentServicePort.
func (a *ContentServiceAdapter) DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID string, format string, pyOut *SubtitleOutput) ([]byte, error) {
	// Convert back to service.PyOutput
	servicePyOut := &service.PyOutput{
		Title: pyOut.Title,
		Token: pyOut.Token,
	}

	return a.svc.DownloadAndSaveSubtitleWithPyOut(ctx, videoID, format, servicePyOut)
}

// Ensure ContentServiceAdapter implements ContentServicePort
var _ ContentServicePort = (*ContentServiceAdapter)(nil)
