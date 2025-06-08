package youtube

import (
	"context"
	"fmt"
	"strings"
	"time"

	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// Service handles YouTube API interactions
type Service struct {
	client *youtube.Service
	apiKey string
}

// NewService creates a new YouTube service
func NewService(apiKey string) (*Service, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("YouTube API key is required")
	}

	// Validate API key format (basic check)
	if len(apiKey) < 20 {
		return nil, fmt.Errorf("invalid YouTube API key format")
	}

	client, err := youtube.NewService(context.Background(), option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube client: %w", err)
	}

	service := &Service{
		client: client,
		apiKey: apiKey,
	}

	// Test API connection
	if err := service.testConnection(); err != nil {
		return nil, fmt.Errorf("failed to connect to YouTube API: %w", err)
	}

	return service, nil
}

// testConnection tests the connection to YouTube API
func (s *Service) testConnection() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Try to get a test video (using a known video ID)
	call := s.client.Videos.List([]string{"snippet"}).Id("dQw4w9WgXcQ")
	_, err := call.Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("API test failed: %w", err)
	}

	return nil
}

// GetVideoInfo retrieves information about a YouTube video
func (s *Service) GetVideoInfo(ctx context.Context, videoID string) (*youtube.Video, error) {
	if videoID == "" {
		return nil, fmt.Errorf("video ID is required")
	}

	call := s.client.Videos.List([]string{"snippet", "contentDetails", "statistics"}).
		Id(videoID)

	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get video info: %w", err)
	}

	if len(response.Items) == 0 {
		return nil, fmt.Errorf("video not found: %s", videoID)
	}

	return response.Items[0], nil
}

// ExtractVideoID extracts the video ID from a YouTube URL
func ExtractVideoID(url string) (string, error) {
	if url == "" {
		return "", fmt.Errorf("URL is required")
	}

	// Handle youtu.be URLs
	if strings.Contains(url, "youtu.be/") {
		parts := strings.Split(url, "/")
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid youtu.be URL format")
		}
		return parts[len(parts)-1], nil
	}

	// Handle youtube.com URLs
	if strings.Contains(url, "youtube.com/watch") {
		parts := strings.Split(url, "v=")
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid youtube.com URL format")
		}
		videoID := strings.Split(parts[1], "&")[0]
		if videoID == "" {
			return "", fmt.Errorf("video ID not found in URL")
		}
		return videoID, nil
	}

	// If it's not a URL, assume it's a video ID
	if len(url) == 11 {
		return url, nil
	}

	return "", fmt.Errorf("invalid YouTube URL or video ID format")
}

// GetClient returns the YouTube client
func (s *Service) GetClient() *youtube.Service {
	return s.client
}

// IsAvailable checks if the YouTube service is available
func (s *Service) IsAvailable() bool {
	return s.client != nil && s.apiKey != ""
}
