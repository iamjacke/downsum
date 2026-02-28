// Package subtitle provides utilities for downloading subtitle files from
// the subtitle.to service and saving them to local storage.
package subtitle

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/Jacke/downsum/pkg/utils"
)

// SubtitleTypes is the list of subtitle file formats supported for download.
var SubtitleTypes = []string{"txt", "srt"}

// DownloadSubtitle downloads subtitle files for the given title, token and videoID
// and saves them under the configured storage path.
func DownloadSubtitle(title, token, videoID string) (map[string]string, error) {
	baseURL := "https://download.subtitle.to/"
	encodedTitle := strings.ReplaceAll(url.QueryEscape(title), "+", "%20")

	results := make(map[string]string)

	for _, ext := range SubtitleTypes {
		downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s", baseURL, encodedTitle, token, ext)
		log.Printf("📥 Downloading %s from: %s", ext, downloadURL)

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

		// Create directory for storing subtitles
		dirPath := filepath.Join(utils.GetStoragePath(), videoID)
		if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
			log.Printf("❌ Dir create error: %v", err)
			continue
		}

		// Save file
		filePath := filepath.Join(dirPath, fmt.Sprintf("subtitle.%s", ext))

		outFile, err := os.Create(filePath)
		if err != nil {
			log.Printf("❌ Create file error: %v", err)
			continue
		}

		defer func() { _ = outFile.Close() }()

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
