package youtube

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// Service handles YouTube API interactions
type Service struct {
	client *youtube.Service
}

// NewService creates a new YouTube service
func NewService(apiKey string) (*Service, error) {
	client, err := youtube.NewService(context.Background(), option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube client: %w", err)
	}

	return &Service{
		client: client,
	}, nil
}

// GetVideoInfo retrieves information about a YouTube video
func (s *Service) GetVideoInfo(ctx context.Context, videoID string) (*youtube.Video, error) {
	call := s.client.Videos.List([]string{"snippet", "contentDetails", "statistics"}).
		Id(videoID)

	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get video info: %w", err)
	}

	if len(response.Items) == 0 {
		return nil, fmt.Errorf("video not found")
	}

	return response.Items[0], nil
}

// ExtractVideoID extracts the video ID from a YouTube URL
func ExtractVideoID(url string) string {
	if strings.Contains(url, "youtu.be/") {
		parts := strings.Split(url, "/")
		return parts[len(parts)-1]
	}

	if strings.Contains(url, "youtube.com/watch") {
		parts := strings.Split(url, "v=")
		if len(parts) > 1 {
			return strings.Split(parts[1], "&")[0]
		}
	}

	return url
}
