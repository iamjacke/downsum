package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Jacke/downsub/internal/model"
	"go.uber.org/zap"
)

// MetadataService handles all metadata-related operations
type MetadataService struct {
	Logger        *zap.Logger
	StoragePathFn func() string
}

// NewMetadataService creates a new instance of MetadataService
func NewMetadataService(logger *zap.Logger, storagePathFn func() string) *MetadataService {
	return &MetadataService{
		Logger:        logger,
		StoragePathFn: storagePathFn,
	}
}

// FetchAndSaveMetadata retrieves and saves metadata for a video
func (s *MetadataService) FetchAndSaveMetadata(videoID string, force bool) (model.SubtitleInfo, error) {
	targetDir := filepath.Join(s.StoragePathFn(), videoID)
	metadataPath := filepath.Join(targetDir, "metadata.json")

	// If file exists and no force update, read it
	if !force {
		if _, err := os.Stat(metadataPath); err == nil {
			data, err := os.ReadFile(metadataPath)
			if err != nil {
				return model.SubtitleInfo{}, err
			}

			var meta model.SubtitleInfo
			if err := json.Unmarshal(cleanJSONBody(data), &meta); err != nil {
				return model.SubtitleInfo{}, err
			}

			// Add date if missing
			if meta.AddedAt.IsZero() {
				meta.AddedAt = time.Now().UTC()
				newData, _ := json.MarshalIndent(meta, "", "  ")
				_ = os.WriteFile(metadataPath, newData, 0o644)
			}

			return meta, nil
		}
	}

	// Try to get metadata through noembed
	meta, err := s.fetchMetadataNoEmbed(videoID)
	if err != nil {
		meta, err = s.fetchMetadataYTDLP(videoID)
		if err != nil {
			return model.SubtitleInfo{}, fmt.Errorf("failed to get metadata: %v", err)
		}
	}

	// Check for subtitle files
	if _, err := os.Stat(filepath.Join(targetDir, "subtitle.txt")); err == nil {
		meta.Files = append(meta.Files, "subtitle.txt")
	}
	if _, err := os.Stat(filepath.Join(targetDir, "subtitle.srt")); err == nil {
		meta.Files = append(meta.Files, "subtitle.srt")
	}

	// Save metadata to file
	final, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error serializing metadata: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(metadataPath), 0o755); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error creating directories: %v", err)
	}
	if err := os.WriteFile(metadataPath, final, 0o644); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error writing metadata file: %v", err)
	}

	return meta, nil
}

// fetchMetadataNoEmbed gets metadata through noembed
func (s *MetadataService) fetchMetadataNoEmbed(videoID string) (model.SubtitleInfo, error) {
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
	s.Logger.Debug("noembed response", zap.Any("response", noembedResp))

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
func (s *MetadataService) fetchMetadataYTDLP(videoID string) (model.SubtitleInfo, error) {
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
	s.Logger.Debug("yt-dlp data", zap.String("title", title))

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

// cleanJSONBody removes BOM and other potential issues from JSON data
func cleanJSONBody(data []byte) []byte {
	return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
}
