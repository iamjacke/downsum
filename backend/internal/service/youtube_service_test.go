package service

import (
	"context"
	"os/exec"
	"testing"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/youtube"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestYouTubeService(t *testing.T) *YouTubeService {
	cfg, err := config.LoadConfig("../../config.yaml")
	require.NoError(t, err, "Failed to load config")

	youtubeService, err := youtube.NewService(cfg.YouTube.APIKey)
	require.NoError(t, err, "Failed to create YouTube service")

	return NewYouTubeService(youtubeService)
}

func TestGetVideoMetadataByAPI(t *testing.T) {
	service := setupTestYouTubeService(t)

	// Test with a known video ID
	meta, err := service.GetVideoMetadataByAPI(context.Background(), "dQw4w9WgXcQ")
	require.NoError(t, err)
	assert.NotNil(t, meta)
	assert.Equal(t, "dQw4w9WgXcQ", meta.VideoID)
	assert.NotEmpty(t, meta.Title)
	assert.NotEmpty(t, meta.Author)
	assert.NotEmpty(t, meta.AuthorURL)
	assert.NotEmpty(t, meta.Thumbnail)
	assert.Equal(t, "pending", meta.Status.State)

	// Test with invalid video ID
	_, err = service.GetVideoMetadataByAPI(context.Background(), "invalid_id")
	assert.Error(t, err)
}

func TestFetchMetadataNoEmbed(t *testing.T) {
	// Используем реальный URL noembed.com
	service := setupTestYouTubeService(t)
	meta, err := service.fetchMetadataNoEmbed("bDOYN-6gdRE")
	require.NoError(t, err)
	assert.Equal(t, "bDOYN-6gdRE", meta.VideoID)
	assert.Equal(t, "dragons. geese. Michael Vick. (ft. T-Pain) // Auto-Tune the News #8", meta.Title)
	assert.Equal(t, "schmoyoho", meta.Author)
	assert.Equal(t, "https://www.youtube.com/@schmoyoho", meta.AuthorURL)
	assert.Equal(t, "https://i.ytimg.com/vi/bDOYN-6gdRE/hqdefault.jpg", meta.Thumbnail)
}

func TestFetchMetadataYTDLP(t *testing.T) {
	// Skip if yt-dlp is not installed
	_, err := exec.LookPath("yt-dlp")
	if err != nil {
		t.Skip("yt-dlp not installed, skipping test")
	}

	service := setupTestYouTubeService(t)

	// Test with a known video ID
	meta, err := service.fetchMetadataYTDLP("dQw4w9WgXcQ")
	require.NoError(t, err)
	assert.Equal(t, "dQw4w9WgXcQ", meta.VideoID)
	assert.NotEmpty(t, meta.Title)
	assert.NotEmpty(t, meta.Author)
	assert.NotEmpty(t, meta.AuthorURL)
	assert.NotEmpty(t, meta.Thumbnail)

	// Test with invalid video ID
	_, err = service.fetchMetadataYTDLP("invalid_id")
	assert.Error(t, err)
}

func TestGetVideoMetadata(t *testing.T) {
	service := setupTestYouTubeService(t)

	// Test with a known video ID
	meta, err := service.GetVideoMetadata(context.Background(), "dQw4w9WgXcQ")
	require.NoError(t, err)
	assert.NotNil(t, meta)
	assert.Equal(t, "dQw4w9WgXcQ", meta.VideoID)
	assert.NotEmpty(t, meta.Title)
	assert.NotEmpty(t, meta.Author)
	assert.NotEmpty(t, meta.AuthorURL)
	assert.NotEmpty(t, meta.Thumbnail)
	assert.Equal(t, "pending", meta.Status.State)

	// Test with invalid video ID
	_, err = service.GetVideoMetadata(context.Background(), "invalid_id")
	assert.Error(t, err)
}

func TestGetVideoMetadataFallback(t *testing.T) {
	// Create a service with nil YouTube client to force fallback
	service := &YouTubeService{
		service: nil,
	}

	// Test fallback to noembed
	meta, err := service.GetVideoMetadata(context.Background(), "dQw4w9WgXcQ")
	require.NoError(t, err)
	assert.NotNil(t, meta)
	assert.Equal(t, "dQw4w9WgXcQ", meta.VideoID)
	assert.NotEmpty(t, meta.Title)
	assert.NotEmpty(t, meta.Author)
	assert.NotEmpty(t, meta.AuthorURL)
	assert.NotEmpty(t, meta.Thumbnail)
}
