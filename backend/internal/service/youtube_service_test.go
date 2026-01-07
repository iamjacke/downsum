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

	if cfg.YouTube.APIKey == "" {
		t.Skip("YouTube API key not configured, skipping API tests")
	}

	youtubeService, err := youtube.NewService(cfg.YouTube.APIKey)
	if err != nil {
		t.Skipf("YouTube API not available: %v", err)
	}

	return NewYouTubeService(youtubeService)
}

func TestGetVideoMetadataByAPI(t *testing.T) {
	service := setupTestYouTubeService(t)

	// Test with a known video ID
	metaRaw, err := service.GetVideoMetadataByAPI(context.Background(), "dQw4w9WgXcQ")
	require.NoError(t, err)
	assert.NotNil(t, metaRaw)
	assert.Equal(t, "dQw4w9WgXcQ", metaRaw.VideoID)
	assert.NotEmpty(t, metaRaw.Title)
	assert.NotEmpty(t, metaRaw.Author)
	assert.NotEmpty(t, metaRaw.AuthorURL)
	assert.NotEmpty(t, metaRaw.Thumbnail)
	assert.Nil(t, metaRaw.Status)

	// Test with invalid video ID
	_, err = service.GetVideoMetadataByAPI(context.Background(), "invalid_id")
	assert.Error(t, err)
}

func TestFetchMetadataNoEmbed(t *testing.T) {
	// Используем реальный URL noembed.com
	service := &YouTubeService{}
	meta, raw, err := service.fetchMetadataNoEmbed("bDOYN-6gdRE")
	require.NoError(t, err)
	assert.Equal(t, "bDOYN-6gdRE", meta.VideoID)
	assert.Equal(t, "dragons. geese. Michael Vick. (ft. T-Pain) // Auto-Tune the News #8", meta.Title)
	assert.Equal(t, "schmoyoho", meta.Author)
	assert.Equal(t, "https://www.youtube.com/@schmoyoho", meta.AuthorURL)
	assert.Equal(t, "https://i.ytimg.com/vi/bDOYN-6gdRE/hqdefault.jpg", meta.Thumbnail)
	assert.NotNil(t, raw)
}

func TestFetchMetadataYTDLP(t *testing.T) {
	// Skip if yt-dlp is not installed
	_, err := exec.LookPath("yt-dlp")
	if err != nil {
		t.Skip("yt-dlp not installed, skipping test")
	}

	service := &YouTubeService{}

	// Test with a known video ID
	meta, raw, err := service.fetchMetadataYTDLP("dQw4w9WgXcQ")
	require.NoError(t, err)
	assert.Equal(t, "dQw4w9WgXcQ", meta.VideoID)
	assert.NotEmpty(t, meta.Title)
	assert.NotEmpty(t, meta.Author)
	assert.NotEmpty(t, meta.AuthorURL)
	assert.NotEmpty(t, meta.Thumbnail)
	assert.NotNil(t, raw)

	// Test with invalid video ID
	meta, raw, err = service.fetchMetadataYTDLP("invalid_id")
	assert.Error(t, err)
}

func TestGetVideoMetadata(t *testing.T) {
	service := &YouTubeService{}

	// Test with a known video ID
	metaRaw, err := service.GetVideoMetadata(context.Background(), "dQw4w9WgXcQ", "noembed")
	require.NoError(t, err)
	assert.NotNil(t, metaRaw)
	meta := metaRaw.Metadata
	assert.Equal(t, "dQw4w9WgXcQ", meta.VideoID)
	assert.NotEmpty(t, meta.Title)
	assert.NotEmpty(t, meta.Author)
	assert.NotEmpty(t, meta.AuthorURL)
	assert.NotEmpty(t, meta.Thumbnail)
	assert.NotNil(t, metaRaw.RawJSON)

	// Test with invalid video ID
	_, err = service.GetVideoMetadata(context.Background(), "invalid_id", "noembed")
	assert.Error(t, err)
}

func TestGetVideoMetadataFallback(t *testing.T) {
	// Create a service with nil YouTube client to force fallback
	service := &YouTubeService{
		service: nil,
	}

	// Test fallback to noembed
	metaRaw, err := service.GetVideoMetadata(context.Background(), "dQw4w9WgXcQ", "noembed")
	require.NoError(t, err)
	assert.NotNil(t, metaRaw)
	meta := metaRaw.Metadata
	assert.Equal(t, "dQw4w9WgXcQ", meta.VideoID)
	assert.NotEmpty(t, meta.Title)
	assert.NotEmpty(t, meta.Author)
	assert.NotEmpty(t, meta.AuthorURL)
	assert.NotEmpty(t, meta.Thumbnail)
	assert.NotNil(t, metaRaw.RawJSON)
}
