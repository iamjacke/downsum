// Package youtube provides a client for interacting with the YouTube Data API.
package youtube

import (
	"context"
	"fmt"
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
func (s *Service) GetVideoInfo(_ context.Context, videoID string) (*youtube.Video, error) {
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

// GetClient returns the YouTube client
func (s *Service) GetClient() *youtube.Service {
	return s.client
}

// IsAvailable checks if the YouTube service is available
func (s *Service) IsAvailable() bool {
	return s.client != nil && s.apiKey != ""
}
