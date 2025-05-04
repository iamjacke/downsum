package main

import (
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func fetchHandler(w http.ResponseWriter, r *http.Request) {
	url := strings.TrimPrefix(r.URL.Path, "/api/v1/fetch/")
	if url == "" {
		http.Error(w, "URL not provided", http.StatusBadRequest)
		return
	}
	normalizedUrl := normalizeYouTubeURL(url)

	// Call Python script
	cmd := exec.Command("python3", "./main.py", normalizedUrl)
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Println("Python script error:", string(out))
		http.Error(w, "Error running Python script", http.StatusInternalServerError)
		return
	}
	log.Printf("Sub script %s %s", normalizedUrl, out)

	// Extract video ID from URL (you already have logic in Python — duplicate or parse here)
	videoID := extractYouTubeID(normalizedUrl)
	if videoID == "" {
		http.Error(w, "Invalid video URL", http.StatusBadRequest)
		return
	}

	// 🎯 Подкачка метаданных
	if err := fetchAndSaveMetadata(videoID, filepath.Join("storage", videoID)); err != nil {
		log.Printf("⚠️ Could not fetch metadata for %s", videoID)
	}

	txtPath := filepath.Join("storage", videoID, "subtitle.txt")
	srtPath := filepath.Join("storage", videoID, "subtitle.srt")

	txtData, _ := os.ReadFile(txtPath)
	srtData, _ := os.ReadFile(srtPath)

	json.NewEncoder(w).Encode(map[string]string{
		"txt": string(txtData),
		"srt": string(srtData),
	})
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	results := make(map[string][]string)

	filepath.WalkDir("storage", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if d.IsDir() && path != "storage" {
			videoID := filepath.Base(path)
			files := []string{}

			if _, err := os.Stat(filepath.Join(path, "subtitle.txt")); err == nil {
				files = append(files, "subtitle.txt")
			}
			if _, err := os.Stat(filepath.Join(path, "subtitle.srt")); err == nil {
				files = append(files, "subtitle.srt")
			}

			if len(files) > 0 {
				results[videoID] = files
			}
		}

		return nil
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func viewSubtitleHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/view/")
	parts := strings.SplitN(path, "/", 2)

	if len(parts) != 2 {
		http.Error(w, "Invalid path format", http.StatusBadRequest)
		return
	}

	videoID := parts[0]
	fileType := parts[1]

	if fileType != "txt" && fileType != "srt" {
		http.Error(w, "Invalid file type", http.StatusBadRequest)
		return
	}

	filePath := filepath.Join("storage", videoID, "subtitle."+fileType)
	data, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(data)
}

func metadataHandler(w http.ResponseWriter, r *http.Request) {
	videoID := strings.TrimPrefix(r.URL.Path, "/api/v1/metadata/")
	if videoID == "" {
		http.Error(w, "Video ID required", http.StatusBadRequest)
		return
	}

	filePath := filepath.Join("storage", videoID, "metadata.json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, "Metadata not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func init() {
	log.Println("📦 Running metadata sync...")

	filepath.WalkDir("storage", func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == "storage" || !d.IsDir() {
			return nil
		}

		videoID := filepath.Base(path)
		return fetchAndSaveMetadata(videoID, path)
	})
}

func main() {
	fs := http.FileServer(http.Dir("frontend"))
	http.Handle("/", fs)

	http.HandleFunc("/api/v1/fetch/", fetchHandler)
	http.HandleFunc("/api/v1/list", listHandler)
	http.HandleFunc("/api/v1/view/", viewSubtitleHandler)
	http.HandleFunc("/api/v1/metadata/", metadataHandler)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func fetchAndSaveMetadata(videoID string, targetDir string) error {
	metadataPath := filepath.Join(targetDir, "metadata.json")

	if _, err := os.Stat(metadataPath); err == nil {
		// Уже есть
		return nil
	}

	log.Printf("🔍 Fetching metadata for %s\n", videoID)
	cmd := exec.Command("python3", "scripts/get_yt_metadata.py", videoID)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("❌ Error fetching metadata: %v\nOutput:\n%s", err, string(output))
		return err
	}

	if len(output) > 0 {
		if writeErr := os.WriteFile(metadataPath, output, 0644); writeErr != nil {
			log.Printf("❌ Failed to write metadata.json for %s: %v", videoID, writeErr)
			return writeErr
		}
		log.Printf("✅ Saved metadata for %s", videoID)
	}

	return nil
}

// TODO: Реализовать парсинг YouTube ID
func extractYouTubeID(url string) string {
	parts := strings.Split(url, "v=")
	if len(parts) > 1 {
		return strings.Split(parts[1], "&")[0]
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
