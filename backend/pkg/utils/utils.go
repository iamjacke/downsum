package utils

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var SubtitleTypes = []string{"txt", "srt"}

func GetStoragePath() string {
	if custom := os.Getenv("STORAGE_PATH"); custom != "" {
		return custom
	}

	root, err := os.Getwd()
	if err != nil {
		log.Fatal("Cannot get working directory:", err)
	}
	return filepath.Join(root, "../storage")
}

func DownloadSubtitle(title, token, videoID string) (map[string]string, error) {
	baseURL := "https://download.subtitle.to/"
	encodedTitle := strings.ReplaceAll(url.QueryEscape(title), "+", "%20")

	results := make(map[string]string)
	for _, ext := range SubtitleTypes {
		downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s", baseURL, encodedTitle, token, ext)
		log.Printf("📥 Загружаем %s из: %s", ext, downloadURL)

		resp, err := http.Get(downloadURL)
		if err != nil {
			log.Printf("❌ Download error .%s: %v", ext, err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			log.Printf("⚠️ Can't load .%s: HTTP %d", ext, resp.StatusCode)
			continue
		}

		// Создаем директорию для хранения субтитров
		dirPath := filepath.Join(GetStoragePath(), videoID)
		if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
			log.Printf("❌ Dir create error: %v", err)
			continue
		}

		// Сохраняем файл
		filePath := filepath.Join(dirPath, fmt.Sprintf("subtitle.%s", ext))
		outFile, err := os.Create(filePath)
		if err != nil {
			log.Printf("❌ Create file error: %v", err)
			continue
		}
		defer outFile.Close()

		_, err = io.Copy(outFile, resp.Body)
		if err != nil {
			log.Printf("❌ Save file error: %v", err)
			continue
		}

		results[ext] = filePath
		log.Printf("✅ Subtitles .%s saved at: %s", ext, filePath)
	}

	return results, nil
}

func CleanJSONBody(body []byte) []byte {
	start := bytes.IndexByte(body, '{')
	end := bytes.LastIndexByte(body, '}')
	if start != -1 && end != -1 && end > start {
		return body[start : end+1]
	}
	return body // вернём как есть, если что-то пошло не так
}

func CleanAwsBody(body []byte) []byte {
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

func NullStr(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// FindUpwards ищет файл target начиная с startDir и поднимаясь вверх по дереву
func FindUpwards(startDir, target string) (string, error) {
	dir := startDir
	for i := 0; i < 6; i++ {
		candidate := filepath.Join(dir, target)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", errors.New("not found: " + target)
}

// GetPythonBin возвращает путь к python из .venv (или из ENV)
func GetPythonBin() (string, error) {
	if val := os.Getenv("DOWNSUM_PYTHON_BIN"); val != "" {
		return val, nil
	}
	start, _ := os.Getwd()
	pyName := "python3"
	if runtime.GOOS == "windows" {
		pyName = "python.exe"
	}
	return FindUpwards(start, filepath.Join(".venv", "bin", pyName))
}

// GetMainPy возвращает путь к main.py (или из ENV)
func GetMainPy() (string, error) {
	if val := os.Getenv("DOWNSUM_PY_SCRIPT"); val != "" {
		return val, nil
	}
	start, _ := os.Getwd()
	return FindUpwards(start, "main.py")
}

// GetGoBin возвращает путь к short_en_bin (или из ENV)
func GetGoBin() (string, error) {
	if val := os.Getenv("DOWNSUM_GO_BIN"); val != "" {
		return val, nil
	}
	start, _ := os.Getwd()
	return FindUpwards(start, "short_en_bin")
}
