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
	"time"
)

type SubtitleInfo struct {
	VideoID   string   `json:"videoId"`
	Title     string   `json:"title,omitempty"`
	Files     []string `json:"files"`
	AddedAt   string   `json:"createdAt,omitempty"`
	Author    string   `json:"author,omitempty"`
	URL       string   `json:"url,omitempty"`
	Thumbnail string   `json:"thumbnail,omitempty"`
}

func fetchHandler(w http.ResponseWriter, r *http.Request) {
	url := strings.TrimPrefix(r.URL.Path, "/api/v1/fetch/")
	if url == "" {
		http.Error(w, "URL not provided", http.StatusBadRequest)
		return
	}
	normalizedUrl := normalizeYouTubeURL(url)

	cmd := exec.Command("python3", "./main.py", normalizedUrl)
	out, err := cmd.CombinedOutput()
	if err != nil {
		log.Println("Python script error:", string(out))
		http.Error(w, "Error running Python script", http.StatusInternalServerError)
		return
	}
	log.Printf("Sub script %s %s", normalizedUrl, out)

	videoID := extractYouTubeID(normalizedUrl)
	if videoID == "" {
		http.Error(w, "Invalid video URL", http.StatusBadRequest)
		return
	}

	meta, err := fetchAndSaveMetadata(videoID, filepath.Join("storage", videoID))
	if err != nil {
		log.Printf("⚠️ Could not fetch metadata for %s", videoID)
	}

	res := SubtitleInfo{
		VideoID:   videoID,
		Title:     meta.Title,
		Files:     meta.Files,
		AddedAt:   meta.AddedAt,
		Author:    meta.Author,
		URL:       meta.URL,
		Thumbnail: meta.Thumbnail,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	var results []SubtitleInfo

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

			var title, author, URL, thumbnail string
			var addedAt string

			metadataPath := filepath.Join(path, "metadata.json")
			if data, err := os.ReadFile(metadataPath); err == nil {
				var meta map[string]interface{}
				if err := json.Unmarshal(data, &meta); err == nil {
					if t, ok := meta["title"].(string); ok {
						title = t
					}
					if a, ok := meta["createdAt"].(string); ok {
						addedAt = a
					}
					if auth, ok := meta["author"].(string); ok {
						author = auth
					}
					if url, ok := meta["url"].(string); ok && url != "" {
						URL = url
					} else {
						URL = "https://www.youtube.com/watch?v=" + videoID
					}
					if thumb, ok := meta["thumbnail"].(string); ok {
						thumbnail = thumb
					}
				}
			}

			// Fallback thumbnail if not present in metadata
			if thumbnail == "" {
				thumbnail = "https://i.ytimg.com/vi/" + videoID + "/hqdefault.jpg"
			}

			if len(files) > 0 {
				results = append(results, SubtitleInfo{
					VideoID:   videoID,
					Title:     title,
					Files:     files,
					AddedAt:   addedAt,
					Author:    author,
					URL:       URL,
					Thumbnail: thumbnail,
				})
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

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/delete/")
	if id == "" {
		http.Error(w, "Missing ID", http.StatusBadRequest)
		return
	}

	dir := filepath.Join("storage", id)
	if err := os.RemoveAll(dir); err != nil {
		http.Error(w, "Failed to delete", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func init() {
	log.Println("📦 Running metadata migration...")

	filepath.WalkDir("storage", func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == "storage" || !d.IsDir() {
			return nil
		}

		videoID := filepath.Base(path)
		_, err = fetchAndSaveMetadata(videoID, path)
		return err
	})
}

func withCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("frontend")))
	mux.HandleFunc("/api/v1/fetch/", fetchHandler)
	mux.HandleFunc("/api/v1/list", listHandler)
	mux.HandleFunc("/api/v1/view/", viewSubtitleHandler)
	mux.HandleFunc("/api/v1/metadata/", metadataHandler)
	mux.HandleFunc("/api/v1/delete/", deleteHandler)

	log.Println("✅ Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", withCORS(mux)))
}

func fetchAndSaveMetadata(videoID string, targetDir string) (SubtitleInfo, error) {
	metadataPath := filepath.Join(targetDir, "metadata.json")

	// Если файл уже существует
	if _, err := os.Stat(metadataPath); err == nil {
		data, err := os.ReadFile(metadataPath)
		if err != nil {
			return SubtitleInfo{}, err
		}

		var meta SubtitleInfo
		if err := json.Unmarshal(data, &meta); err != nil {
			return SubtitleInfo{}, err
		}

		// Добавляем дату, если нет
		if meta.AddedAt == "" {
			meta.AddedAt = time.Now().UTC().Format(time.RFC3339)
			newData, _ := json.MarshalIndent(meta, "", "  ")
			_ = os.WriteFile(metadataPath, newData, 0644)
		}

		return meta, nil
	}

	// Вызываем Python скрипт
	log.Printf("🔍 Fetching metadata for %s\n", videoID)
	cmd := exec.Command("python3", "scripts/get_yt_metadata.py", videoID)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("❌ Error fetching metadata: %v\nOutput:\n%s", err, string(output))
		return SubtitleInfo{}, err
	}

	var meta SubtitleInfo
	if err := json.Unmarshal(output, &meta); err != nil {
		return SubtitleInfo{}, err
	}

	meta.VideoID = videoID
	meta.AddedAt = time.Now().UTC().Format(time.RFC3339)
	meta.Files = []string{}

	// Собираем список файлов
	if _, err := os.Stat(filepath.Join(targetDir, "subtitle.txt")); err == nil {
		meta.Files = append(meta.Files, "subtitle.txt")
	}
	if _, err := os.Stat(filepath.Join(targetDir, "subtitle.srt")); err == nil {
		meta.Files = append(meta.Files, "subtitle.srt")
	}

	// Сохраняем metadata
	final, _ := json.MarshalIndent(meta, "", "  ")
	if err := os.WriteFile(metadataPath, final, 0644); err != nil {
		return SubtitleInfo{}, err
	}

	log.Printf("✅ Saved metadata for %s", videoID)
	return meta, nil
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
