package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func getStoragePath() string {
	root, err := os.Getwd()
	if err != nil {
		log.Fatal("Cannot get working directory:", err)
	}
	storagePath := filepath.Join(root, "../storage")
	return storagePath
}

func downloadSubtitle(title, token, videoID string) (map[string]string, error) {
	baseURL := "https://download.subtitle.to/"
	encodedTitle := strings.ReplaceAll(url.QueryEscape(title), "+", "%20")

	results := make(map[string]string)
	for _, ext := range []string{"txt", "srt"} {
		downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s", baseURL, encodedTitle, token, ext)
		log.Printf("📥 Загружаем %s из: %s", ext, downloadURL)

		resp, err := http.Get(downloadURL)
		if err != nil {
			log.Printf("❌ Ошибка при загрузке .%s: %v", ext, err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			log.Printf("⚠️ Не удалось загрузить .%s: HTTP %d", ext, resp.StatusCode)
			continue
		}

		// Создаем директорию для хранения субтитров
		dirPath := filepath.Join(getStoragePath(), videoID)
		if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
			log.Printf("❌ Ошибка при создании директории: %v", err)
			continue
		}

		// Сохраняем файл
		filePath := filepath.Join(dirPath, fmt.Sprintf("subtitle.%s", ext))
		outFile, err := os.Create(filePath)
		if err != nil {
			log.Printf("❌ Ошибка при создании файла: %v", err)
			continue
		}
		defer outFile.Close()

		_, err = io.Copy(outFile, resp.Body)
		if err != nil {
			log.Printf("❌ Ошибка при сохранении файла: %v", err)
			continue
		}

		results[ext] = filePath
		log.Printf("✅ Субтитры .%s сохранены в: %s", ext, filePath)
	}

	return results, nil
}

func cleanJSONBody(body []byte) []byte {
	start := bytes.IndexByte(body, '{')
	end := bytes.LastIndexByte(body, '}')
	if start != -1 && end != -1 && end > start {
		return body[start : end+1]
	}
	return body // вернём как есть, если что-то пошло не так
}

func cleanAwsBody(body []byte) []byte {
	lines := bytes.Split(body, []byte("\n"))

	// Удалим пустые строки с конца
	for len(lines) > 0 && len(bytes.TrimSpace(lines[len(lines)-1])) == 0 {
		lines = lines[:len(lines)-1]
	}

	// Проверим, есть ли хотя бы 3 строки и предпоследняя — это x-amz-checksum
	if len(lines) >= 2 {
		checksumLine := bytes.TrimSpace(lines[len(lines)-1])
		if bytes.HasPrefix(checksumLine, []byte("x-amz-checksum-")) {
			lines = lines[1 : len(lines)-1] // удаляем первую и последнюю строки
			lines = lines[0 : len(lines)-1]
		}
	}

	return bytes.Join(lines, []byte("\n"))
}

func extractYouTubeID(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	if u.Host == "youtu.be" {
		return strings.TrimPrefix(u.Path, "/")
	}
	if u.Host == "www.youtube.com" || u.Host == "youtube.com" {
		query := u.Query()
		if v := query.Get("v"); v != "" {
			return v
		}
		parts := strings.Split(u.Path, "/")
		if len(parts) > 1 {
			return parts[len(parts)-1]
		}
	}
	re := regexp.MustCompile(`(?i)(?:v=|\/)([a-zA-Z0-9_-]{11})`)
	match := re.FindStringSubmatch(link)
	if len(match) > 1 {
		return match[1]
	}
	return ""
}

func normalizeYouTubeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}

	switch {
	case u.Host == "youtu.be":
		return "https://www.youtube.com/watch?v=" + strings.Trim(u.Path, "/")

	case strings.HasPrefix(u.Path, "/watch"):
		q := u.Query()
		id := q.Get("v")
		if id != "" {
			return "https://www.youtube.com/watch?v=" + id
		}

	case strings.HasPrefix(u.Path, "/embed/"):
		return "https://www.youtube.com/watch?v=" + strings.TrimPrefix(u.Path, "/embed/")

	case strings.HasPrefix(u.Path, "/shorts/"):
		return "https://www.youtube.com/watch?v=" + strings.TrimPrefix(u.Path, "/shorts/")
	}

	// fallback: try to extract video ID from any path
	re := regexp.MustCompile(`[a-zA-Z0-9_-]{11}`)
	if id := re.FindString(raw); len(id) == 11 {
		return "https://www.youtube.com/watch?v=" + id
	}

	return raw
}
