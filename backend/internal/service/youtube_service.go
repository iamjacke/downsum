// Package service provides business logic implementation for the application.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/Jacke/downsum/internal/model"
	yt "github.com/Jacke/downsum/internal/youtube"
)

// YouTubeService handles YouTube API interactions and metadata retrieval.
// It provides methods to fetch video metadata from multiple sources:
// 1. YouTube Data API (primary)
// 2. noembed.com API (fallback)
// 3. yt-dlp (last resort)
//
// The service implements a fallback mechanism to ensure reliable metadata retrieval
// even when the primary YouTube API is unavailable.
type YouTubeService struct {
	service *yt.Service // YouTube API service instance
}

// NewYouTubeService creates a new instance of YouTubeService.
// It requires a YouTube service instance for API interactions.
//
// Parameters:
//   - service: The YouTube service instance for API interactions
//
// Returns:
//   - *YouTubeService: A new YouTubeService instance
func NewYouTubeService(service *yt.Service) *YouTubeService {
	return &YouTubeService{
		service: service,
	}
}

// GetVideoMetadata retrieves metadata for a YouTube video using multiple sources.
// It tries the following sources in order:
// 1. YouTube Data API (if available)
// 2. noembed.com API
// 3. yt-dlp
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - *model.SubtitleMetadata: The video metadata
//   - error: Any error that occurred during the operation
func (s *YouTubeService) GetVideoMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error) {
	// Try YouTube API first
	metadata, err := s.GetVideoMetadataByAPI(ctx, videoID)
	if err == nil {
		return metadata, nil
	}

	// Try noembed.com as fallback
	info, err := s.fetchMetadataNoEmbed(videoID)
	if err == nil {
		return &model.SubtitleMetadata{
			VideoID:   info.VideoID,
			Title:     info.Title,
			Author:    info.Author,
			AuthorURL: info.AuthorURL,
			Thumbnail: info.Thumbnail,
			URL:       info.URL,
			CreatedAt: time.Now(),
			Status:    model.Status{State: "pending"},
			Files:     []model.SubtitleFile{},
		}, nil
	}

	// Try yt-dlp as last resort
	info, err = s.fetchMetadataYTDLP(videoID)
	if err != nil {
		return nil, fmt.Errorf("all metadata sources failed: %w", err)
	}

	return &model.SubtitleMetadata{
		VideoID:   info.VideoID,
		Title:     info.Title,
		Author:    info.Author,
		AuthorURL: info.AuthorURL,
		Thumbnail: info.Thumbnail,
		URL:       info.URL,
		CreatedAt: time.Now(),
		Status:    model.Status{State: "pending"},
		Files:     []model.SubtitleFile{},
	}, nil
}

// GetVideoMetadataByAPI retrieves video metadata using the YouTube Data API.
// This is the primary method for getting video metadata.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - *model.SubtitleMetadata: The video metadata
//   - error: Any error that occurred during the operation
func (s *YouTubeService) GetVideoMetadataByAPI(ctx context.Context, videoID string) (*model.SubtitleMetadata, error) {
	if s.service == nil || !s.service.IsAvailable() {
		return nil, fmt.Errorf("YouTube API service is not available")
	}

	video, err := s.service.GetVideoInfo(ctx, videoID)
	if err != nil {
		return nil, fmt.Errorf("failed to get video info from YouTube API: %w", err)
	}

	snippet := video.Snippet
	return &model.SubtitleMetadata{
		VideoID:   videoID,
		Title:     snippet.Title,
		Author:    snippet.ChannelTitle,
		AuthorURL: fmt.Sprintf("https://www.youtube.com/channel/%s", snippet.ChannelId),
		Thumbnail: snippet.Thumbnails.Default.Url,
		URL:       fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID),
		CreatedAt: time.Now(),
		Status:    model.Status{State: "pending"},
		Files:     []model.SubtitleFile{},
	}, nil
}

// fetchMetadataNoEmbed retrieves video metadata using the noembed.com API.
// This is used as a fallback when the YouTube API is not available.
//
// Parameters:
//   - videoID: The YouTube video ID
//
// Returns:
//   - model.SubtitleInfo: The video metadata
//   - error: Any error that occurred during the operation
func (s *YouTubeService) fetchMetadataNoEmbed(videoID string) (model.SubtitleInfo, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	apiURL := fmt.Sprintf("https://noembed.com/embed?url=%s", url)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error requesting noembed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.SubtitleInfo{}, fmt.Errorf("unexpected noembed response status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error reading noembed response: %v", err)
	}

	var noembedResp model.NoEmbedResponse
	if err := json.Unmarshal(body, &noembedResp); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error parsing noembed JSON: %v", err)
	}

	if noembedResp.Error != "" || noembedResp.Title == "" {
		return model.SubtitleInfo{}, fmt.Errorf("noembed returned error or missing title")
	}

	meta := model.SubtitleInfo{
		VideoID:   videoID,
		Title:     noembedResp.Title,
		Author:    noembedResp.AuthorName,
		AuthorURL: noembedResp.AuthorURL,
		Thumbnail: noembedResp.ThumbnailURL,
		URL:       url,
		AddedAt:   time.Now().UTC(),
		Files:     []string{},
	}

	return meta, nil
}

// fetchMetadataYTDLP retrieves video metadata using the yt-dlp tool.
// This is used as a last resort when both YouTube API and noembed.com are unavailable.
//
// Parameters:
//   - videoID: The YouTube video ID
//
// Returns:
//   - model.SubtitleInfo: The video metadata
//   - error: Any error that occurred during the operation
func (s *YouTubeService) fetchMetadataYTDLP(videoID string) (model.SubtitleInfo, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)

	cmd := exec.Command("yt-dlp", "-j", url)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error executing yt-dlp: %w", err)
	}

	var ytData map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &ytData); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error parsing yt-dlp JSON: %w", err)
	}

	title, _ := ytData["title"].(string)
	author, _ := ytData["uploader"].(string)
	authorURL, _ := ytData["uploader_url"].(string)
	thumbnail, _ := ytData["thumbnail"].(string)

	subtitleInfo := model.SubtitleInfo{
		VideoID:   videoID,
		Title:     title,
		Author:    author,
		AuthorURL: authorURL,
		Thumbnail: thumbnail,
		URL:       url,
		AddedAt:   time.Now().UTC(),
		Files:     []string{},
	}

	return subtitleInfo, nil
}
