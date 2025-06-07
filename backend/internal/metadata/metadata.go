package metadata

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Jacke/downsub/internal/model"
	"github.com/Jacke/downsub/internal/storage"
	"github.com/Jacke/downsub/pkg/utils"
)

type MetadataService struct {
	storage storage.Storage
}

func NewMetadataService(storage storage.Storage) *MetadataService {
	return &MetadataService{
		storage: storage,
	}
}

func (s *MetadataService) FetchAndSaveMetadata(ctx context.Context, videoID string, targetDir string, force bool) (model.SubtitleInfo, error) {
	metadataPath := filepath.Join(targetDir, "metadata.json")

	// Если файл уже существует и не требуется принудительное обновление, читаем его.
	if !force {
		exists, err := s.storage.FileExists(ctx, metadataPath)
		if err == nil && exists {
			data, err := s.storage.GetFile(ctx, metadataPath)
			if err != nil {
				return model.SubtitleInfo{}, err
			}

			var meta model.SubtitleInfo
			if err := json.Unmarshal(utils.CleanJSONBody(data), &meta); err != nil {
				return model.SubtitleInfo{}, err
			}

			// Добавляем дату, если она отсутствует.
			if meta.AddedAt.IsZero() {
				meta.AddedAt = time.Now().UTC()
				newData, _ := json.MarshalIndent(meta, "", "  ")
				_ = s.storage.SaveFile(ctx, metadataPath, newData)
			}

			return meta, nil
		}
	}

	// Пытаемся получить метаданные через noembed.
	meta, err := fetchMetadataNoEmbed(videoID)
	if err != nil {
		meta, err = fetchMetadataYTDLP(videoID)
		if err != nil {
			return model.SubtitleInfo{}, fmt.Errorf("не удалось получить метаданные: %v", err)
		}
	}

	// Проверяем наличие файлов субтитров.
	txtPath := filepath.Join(targetDir, "subtitle.txt")
	srtPath := filepath.Join(targetDir, "subtitle.srt")

	txtExists, _ := s.storage.FileExists(ctx, txtPath)
	if txtExists {
		meta.Files = append(meta.Files, "subtitle.txt")
	}

	srtExists, _ := s.storage.FileExists(ctx, srtPath)
	if srtExists {
		meta.Files = append(meta.Files, "subtitle.srt")
	}

	// Сохраняем метаданные в файл.
	final, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("ошибка при сериализации метаданных: %v", err)
	}

	if err := s.storage.SaveFile(ctx, metadataPath, final); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("ошибка при записи файла метаданных: %v", err)
	}

	return meta, nil
}

// fetchMetadataNoEmbed получает метаданные через noembed.
func fetchMetadataNoEmbed(videoID string) (model.SubtitleInfo, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	apiURL := fmt.Sprintf("https://noembed.com/embed?url=%s", url)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("ошибка при запросе noembed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.SubtitleInfo{}, fmt.Errorf("неожиданный статус ответа noembed: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("ошибка при чтении ответа noembed: %v", err)
	}

	var noembedResp model.NoEmbedResponse
	if err := json.Unmarshal(body, &noembedResp); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("ошибка при разборе JSON noembed: %v", err)
	}

	if noembedResp.Error != "" || noembedResp.Title == "" {
		return model.SubtitleInfo{}, fmt.Errorf("noembed вернул ошибку или отсутствует заголовок")
	}
	log.Printf("⚠️ noembedResp: %s", noembedResp)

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

// fetchMetadataYTDLP получает метаданные через yt-dlp.
func fetchMetadataYTDLP(videoID string) (model.SubtitleInfo, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)

	cmd := exec.Command("yt-dlp", "-j", url)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("ошибка при выполнении yt-dlp: %w", err)
	}

	var ytData map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &ytData); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("ошибка при разборе JSON yt-dlp: %w", err)
	}

	title, _ := ytData["title"].(string)
	author, _ := ytData["uploader"].(string)
	authorURL, _ := ytData["uploader_url"].(string)
	thumbnail, _ := ytData["thumbnail"].(string)
	log.Printf("⚠️ ytData: %s", title)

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
