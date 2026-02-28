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

// SubtitleTypes lists the supported subtitle file extensions.
var SubtitleTypes = []string{"txt", "srt"}

// GetStoragePath returns the path to the subtitle storage directory.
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

// DownloadSubtitle downloads subtitle files for the given video and saves them to local storage.
func DownloadSubtitle(title, token, videoID string) (map[string]string, error) {
	baseURL := "https://download.subtitle.to/"
	encodedTitle := strings.ReplaceAll(url.QueryEscape(title), "+", "%20")

	results := make(map[string]string)

	for _, ext := range SubtitleTypes {
		downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s", baseURL, encodedTitle, token, ext)
		log.Printf("Downloading %s from: %s", ext, downloadURL)

		resp, err := http.Get(downloadURL) //nolint:noctx
		if err != nil {
			log.Printf("Download error .%s: %v", ext, err)

			continue
		}
		defer resp.Body.Close() //nolint:errcheck

		if resp.StatusCode != http.StatusOK {
			log.Printf("Can't load .%s: HTTP %d", ext, resp.StatusCode)

			continue
		}

		// Create the directory for storing subtitles
		dirPath := filepath.Join(GetStoragePath(), videoID)

		if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
			log.Printf("Dir create error: %v", err)

			continue
		}

		// Save the file
		filePath := filepath.Join(dirPath, fmt.Sprintf("subtitle.%s", ext))

		outFile, err := os.Create(filePath)
		if err != nil {
			log.Printf("Create file error: %v", err)

			continue
		}

		defer func() { _ = outFile.Close() }()

		_, err = io.Copy(outFile, resp.Body)
		if err != nil {
			log.Printf("Save file error: %v", err)

			continue
		}

		results[ext] = filePath
		log.Printf("Subtitles .%s saved at: %s", ext, filePath)
	}

	return results, nil
}

// CleanJSONBody strips leading/trailing non-JSON content from body, returning only the JSON object.
func CleanJSONBody(body []byte) []byte {
	start := bytes.IndexByte(body, '{')
	end := bytes.LastIndexByte(body, '}')

	if start != -1 && end != -1 && end > start {
		return body[start : end+1]
	}

	return body // return as-is if something went wrong
}

// CleanAwsBody strips AWS metadata lines (first line and x-amz-checksum trailer) from a response body.
func CleanAwsBody(body []byte) []byte {
	lines := bytes.Split(body, []byte("\n"))

	// Strip trailing empty lines
	for len(lines) > 0 && len(bytes.TrimSpace(lines[len(lines)-1])) == 0 {
		lines = lines[:len(lines)-1]
	}

	// Check if there are at least 2 lines and the last one is an x-amz-checksum header
	if len(lines) >= 2 {
		checksumLine := bytes.TrimSpace(lines[len(lines)-1])

		if bytes.HasPrefix(checksumLine, []byte("x-amz-checksum-")) {
			lines = lines[1 : len(lines)-1] // remove first and last lines
			lines = lines[0 : len(lines)-1]
		}
	}

	return bytes.Join(lines, []byte("\n"))
}

// NullStr converts a string to a sql.NullString, marking it valid only when non-empty.
func NullStr(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// FindUpwards searches for the target file starting from startDir and walking up the directory tree.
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

// GetPythonBin returns the path to python from .venv (or from ENV).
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

// GetMainPy returns the path to main.py (or from ENV).
func GetMainPy() (string, error) {
	if val := os.Getenv("DOWNSUM_PY_SCRIPT"); val != "" {
		return val, nil
	}

	start, _ := os.Getwd()

	return FindUpwards(start, "main.py")
}

// GetGoBin returns the path to short_en_bin (or from ENV).
func GetGoBin() (string, error) {
	if val := os.Getenv("DOWNSUM_GO_BIN"); val != "" {
		return val, nil
	}

	start, _ := os.Getwd()

	return FindUpwards(start, "short_en_bin")
}
