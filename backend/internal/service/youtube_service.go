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
// source: "auto" (default) — fallback, "noembed" — только noembed, "ytdlp" — только yt-dlp
func (s *YouTubeService) GetVideoMetadata(ctx context.Context, videoID string, source string) (*model.SubtitleMetadataRaw, error) {
	switch source {
	case "noembed":
		info, raw, err := s.fetchMetadataNoEmbed(videoID)
		if err != nil {
			return nil, fmt.Errorf("noembed failed: %w", err)
		}
		return &model.SubtitleMetadataRaw{
			Metadata: &model.SubtitleMetadata{
				VideoID:   info.VideoID,
				Title:     info.Title,
				Author:    info.Author,
				AuthorURL: info.AuthorURL,
				Thumbnail: info.Thumbnail,
				URL:       info.URL,
				CreatedAt: time.Now(),
				Files:     []model.SubtitleFile{},
			},
			RawJSON: raw,
		}, nil
	case "ytdlp":
		info, raw, err := s.fetchMetadataYTDLP(videoID)
		if err != nil {
			return nil, fmt.Errorf("yt-dlp failed: %w", err)
		}
		return &model.SubtitleMetadataRaw{
			Metadata: &model.SubtitleMetadata{
				VideoID:   info.VideoID,
				Title:     info.Title,
				Author:    info.Author,
				AuthorURL: info.AuthorURL,
				Thumbnail: info.Thumbnail,
				URL:       info.URL,
				CreatedAt: time.Now(),
				Files:     []model.SubtitleFile{},
			},
			RawJSON: raw,
		}, nil
	default: // "auto"
		// Try YouTube API first
		metadata, err := s.GetVideoMetadataByAPI(ctx, videoID)
		if err == nil {
			return &model.SubtitleMetadataRaw{
				Metadata: metadata,
				RawJSON:  nil,
			}, nil
		}
		// Try noembed.com as fallback
		info, raw, err := s.fetchMetadataNoEmbed(videoID)
		if err == nil {
			return &model.SubtitleMetadataRaw{
				Metadata: &model.SubtitleMetadata{
					VideoID:   info.VideoID,
					Title:     info.Title,
					Author:    info.Author,
					AuthorURL: info.AuthorURL,
					Thumbnail: info.Thumbnail,
					URL:       info.URL,
					CreatedAt: time.Now(),
					Files:     []model.SubtitleFile{},
				},
				RawJSON: raw,
			}, nil
		}
		// Try yt-dlp as last resort
		info, raw, err = s.fetchMetadataYTDLP(videoID)
		if err != nil {
			return nil, fmt.Errorf("all metadata sources failed: %w", err)
		}
		return &model.SubtitleMetadataRaw{
			Metadata: &model.SubtitleMetadata{
				VideoID:   info.VideoID,
				Title:     info.Title,
				Author:    info.Author,
				AuthorURL: info.AuthorURL,
				Thumbnail: info.Thumbnail,
				URL:       info.URL,
				CreatedAt: time.Now(),
				Files:     []model.SubtitleFile{},
			},
			RawJSON: raw,
		}, nil
	}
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
		Files:     []model.SubtitleFile{},
	}, nil
}

// .
// fetchMetadataNoEmbed возвращает и распарсенные данные, и исходный json
func (s *YouTubeService) fetchMetadataNoEmbed(videoID string) (model.SubtitleInfo, []byte, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	apiURL := fmt.Sprintf("https://noembed.com/embed?url=%s", url)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return model.SubtitleInfo{}, nil, fmt.Errorf("error requesting noembed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.SubtitleInfo{}, nil, fmt.Errorf("unexpected noembed response status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.SubtitleInfo{}, nil, fmt.Errorf("error reading noembed response: %v", err)
	}

	var noembedResp model.NoEmbedResponse
	if err := json.Unmarshal(body, &noembedResp); err != nil {
		return model.SubtitleInfo{}, body, fmt.Errorf("error parsing noembed JSON: %v", err)
	}

	if noembedResp.Error != "" || noembedResp.Title == "" {
		return model.SubtitleInfo{}, body, fmt.Errorf("noembed returned error or missing title")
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

	return meta, body, nil
}

// fetchMetadataYTDLP возвращает и распарсенные данные, и исходный json
func (s *YouTubeService) fetchMetadataYTDLP(videoID string) (model.SubtitleInfo, []byte, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)

	// Prepare yt-dlp command with cookies if available
	args := []string{"-j", url}
	cookiesPath := "/tmp/yt-dlp/youtube_cookies.txt"
	if _, err := os.Stat(cookiesPath); err == nil {
		args = append([]string{"--cookies", cookiesPath}, args...)
	}

	cmd := exec.Command("yt-dlp", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return model.SubtitleInfo{}, nil, fmt.Errorf("error executing yt-dlp: %w", err)
	}

	var ytData map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &ytData); err != nil {
		return model.SubtitleInfo{}, out.Bytes(), fmt.Errorf("error parsing yt-dlp JSON: %w", err)
	}

	// Safely extract metadata fields with explicit empty string defaults
	// These fields are optional in YouTube metadata, so missing values are acceptable
	title := getStringFromYTData(ytData, "title")
	author := getStringFromYTData(ytData, "uploader")
	authorURL := getStringFromYTData(ytData, "uploader_url")
	thumbnail := getStringFromYTData(ytData, "thumbnail")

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

	return subtitleInfo, out.Bytes(), nil
}

// getStringFromYTData safely extracts a string value from YouTube metadata map.
// Returns empty string if key is missing or value is not a string.
func getStringFromYTData(data map[string]interface{}, key string) string {
	if val, ok := data[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}
