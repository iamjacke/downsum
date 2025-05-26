package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Jacke/downsub/models"
)

func FetchAndSaveMetadata(videoID string, targetDir string, force bool) (models.SubtitleInfo, error) {
	metadataPath := filepath.Join(targetDir, "metadata.json")

	// Если файл уже существует и не требуется принудительное обновление, читаем его.
	if !force {
		if _, err := os.Stat(metadataPath); err == nil {
			data, err := os.ReadFile(metadataPath)
			if err != nil {
				return models.SubtitleInfo{}, err
			}

			var meta models.SubtitleInfo
			if err := json.Unmarshal(cleanJSONBody(data), &meta); err != nil {
				return models.SubtitleInfo{}, err
			}

			// Добавляем дату, если она отсутствует.
			if meta.AddedAt == "" {
				meta.AddedAt = time.Now().UTC().Format(time.RFC3339)
				newData, _ := json.MarshalIndent(meta, "", "  ")
				_ = os.WriteFile(metadataPath, newData, 0o644)
			}

			return meta, nil
		}
	}

	// Пытаемся получить метаданные через noembed.
	meta, err := fetchMetadataNoEmbed(videoID)
	if err != nil {
		meta, err = fetchMetadataYTDLP(videoID)
		if err != nil {
			return models.SubtitleInfo{}, fmt.Errorf("не удалось получить метаданные: %v", err)
		}
	}

	// Проверяем наличие файлов субтитров.
	if _, err := os.Stat(filepath.Join(targetDir, "subtitle.txt")); err == nil {
		meta.Files = append(meta.Files, "subtitle.txt")
	}
	if _, err := os.Stat(filepath.Join(targetDir, "subtitle.srt")); err == nil {
		meta.Files = append(meta.Files, "subtitle.srt")
	}

	// Сохраняем метаданные в файл.
	final, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return models.SubtitleInfo{}, fmt.Errorf("ошибка при сериализации метаданных: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(metadataPath), 0o755); err != nil {
		return models.SubtitleInfo{}, fmt.Errorf("ошибка при создании директорий: %v", err)
	}
	if err := os.WriteFile(metadataPath, final, 0o644); err != nil {
		return models.SubtitleInfo{}, fmt.Errorf("ошибка при записи файла метаданных: %v", err)
	}

	return meta, nil
}

// fetchMetadataNoEmbed получает метаданные через noembed.
func fetchMetadataNoEmbed(videoID string) (models.SubtitleInfo, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	apiURL := fmt.Sprintf("https://noembed.com/embed?url=%s", url)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return models.SubtitleInfo{}, fmt.Errorf("ошибка при запросе noembed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return models.SubtitleInfo{}, fmt.Errorf("неожиданный статус ответа noembed: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.SubtitleInfo{}, fmt.Errorf("ошибка при чтении ответа noembed: %v", err)
	}

	var noembedResp models.NoEmbedResponse
	if err := json.Unmarshal(body, &noembedResp); err != nil {
		return models.SubtitleInfo{}, fmt.Errorf("ошибка при разборе JSON noembed: %v", err)
	}

	if noembedResp.Error != "" || noembedResp.Title == "" {
		return models.SubtitleInfo{}, fmt.Errorf("noembed вернул ошибку или отсутствует заголовок")
	}
	log.Printf("⚠️ noembedResp: %s", noembedResp)

	meta := models.SubtitleInfo{
		VideoID:   videoID,
		Title:     noembedResp.Title,
		Author:    noembedResp.AuthorName,
		AuthorURL: noembedResp.AuthorURL,
		Thumbnail: noembedResp.ThumbnailURL,
		URL:       url,
		AddedAt:   time.Now().UTC().Format(time.RFC3339),
		Files:     []string{},
	}

	return meta, nil
}

// fetchMetadataYTDLP получает метаданные через yt-dlp.
func fetchMetadataYTDLP(videoID string) (models.SubtitleInfo, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)

	cmd := exec.Command("yt-dlp", "-j", url)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return models.SubtitleInfo{}, fmt.Errorf("ошибка при выполнении yt-dlp: %w", err)
	}

	var ytData map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &ytData); err != nil {
		return models.SubtitleInfo{}, fmt.Errorf("ошибка при разборе JSON yt-dlp: %w", err)
	}

	title, _ := ytData["title"].(string)
	author, _ := ytData["uploader"].(string)
	authorURL, _ := ytData["uploader_url"].(string)
	thumbnail, _ := ytData["thumbnail"].(string)
	log.Printf("⚠️ ytData: %s", title)

	subtitleInfo := models.SubtitleInfo{
		VideoID:   videoID,
		Title:     title,
		Author:    author,
		AuthorURL: authorURL,
		Thumbnail: thumbnail,
		URL:       url,
		AddedAt:   time.Now().UTC().Format(time.RFC3339),
		Files:     []string{},
	}

	return subtitleInfo, nil
}
