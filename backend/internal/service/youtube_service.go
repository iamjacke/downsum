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

	"github.com/Jacke/downsub/internal/model"
	yt "github.com/Jacke/downsub/internal/youtube"
)

// YouTubeService handles YouTube API interactions
type YouTubeService struct {
	service *yt.Service
}

// NewYouTubeService creates a new YouTubeService instance
func NewYouTubeService(service *yt.Service) *YouTubeService {
	return &YouTubeService{
		service: service,
	}
}

// GetVideoMetadata tries YouTube API first, then noembed, then yt-dlp as fallback
func (s *YouTubeService) GetVideoMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error) {
	// Try YouTube API first if available
	if s.service != nil && s.service.IsAvailable() {
		meta, err := s.GetVideoMetadataByAPI(ctx, videoID)
		if err == nil {
			return meta, nil
		}
	}

	// Try noembed as fallback
	meta, err := s.fetchMetadataNoEmbed(videoID)
	if err != nil {
		// Try yt-dlp as last resort
		meta, err = s.fetchMetadataYTDLP(videoID)
		if err != nil {
			return nil, fmt.Errorf("не удалось получить метаданные: %v", err)
		}
	}

	return &model.SubtitleMetadata{
		VideoID:   meta.VideoID,
		Title:     meta.Title,
		Author:    meta.Author,
		AuthorURL: meta.AuthorURL,
		Thumbnail: meta.Thumbnail,
		URL:       meta.URL,
		CreatedAt: meta.AddedAt,
		Status:    model.Status{State: "pending"},
		Files:     []model.SubtitleFile{},
	}, nil
}

// GetVideoMetadataByAPI gets video metadata using the YouTube API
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

// fetchMetadataNoEmbed gets metadata through noembed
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

// fetchMetadataYTDLP gets metadata through yt-dlp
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
