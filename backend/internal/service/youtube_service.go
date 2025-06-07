package service

import (
	"context"
	"fmt"
	"time"

	"github.com/Jacke/downsub/internal/model"
	"google.golang.org/api/youtube/v3"
)

// YouTubeService handles YouTube API interactions
type YouTubeService struct {
	service *youtube.Service
}

// NewYouTubeService creates a new YouTubeService instance
func NewYouTubeService(service *youtube.Service) *YouTubeService {
	return &YouTubeService{
		service: service,
	}
}

// GetVideoMetadata retrieves video metadata from YouTube API
func (s *YouTubeService) GetVideoMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error) {
	call := s.service.Videos.List([]string{"snippet"}).Id(videoID)
	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get video metadata: %w", err)
	}

	if len(response.Items) == 0 {
		return nil, fmt.Errorf("video not found")
	}

	item := response.Items[0]
	snippet := item.Snippet

	return &model.SubtitleMetadata{
		VideoID:   videoID,
		Title:     snippet.Title,
		Author:    snippet.ChannelTitle,
		AuthorURL: fmt.Sprintf("https://www.youtube.com/@%s", snippet.ChannelId),
		Thumbnail: snippet.Thumbnails.Default.Url,
		URL:       fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID),
		CreatedAt: time.Now().UTC(),
		Status:    model.Status{State: "pending"},
		Files:     []model.SubtitleFile{},
	}, nil
}
