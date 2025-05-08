package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var s3Client *s3.Client

type SubtitleInfo struct {
	VideoID   string   `json:"videoId"`
	Title     string   `json:"title,omitempty"`
	Files     []string `json:"files"`
	AddedAt   string   `json:"createdAt,omitempty"`
	Author    string   `json:"author,omitempty"`
	AuthorURL string   `json:"authorUrl,omitempty"`
	URL       string   `json:"url,omitempty"`
	Thumbnail string   `json:"thumbnail,omitempty"`
}
type PyOutput struct {
	Title string `json:"title"`
	Token string `json:"token"`
}

func fetchHandler(w http.ResponseWriter, r *http.Request) {
	url := strings.TrimPrefix(r.URL.Path, "/api/v1/fetch/")
	if url == "" {
		http.Error(w, "URL not provided", http.StatusBadRequest)
		return
	}
	normalizedUrl := normalizeYouTubeURL(url)

	cmd := exec.Command("python3", "../main.py", normalizedUrl)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		log.Fatalf("Ошибка при получении stdout: %v", err)
	}

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		log.Fatalf("Ошибка при получении stderr: %v", err)
	}

	if err := cmd.Start(); err != nil {
		log.Fatalf("Ошибка при запуске команды: %v", err)
	}

	var stdoutBuf bytes.Buffer
	stdoutScanner := bufio.NewScanner(stdoutPipe)
	go func() {
		for stdoutScanner.Scan() {
			line := stdoutScanner.Text()
			stdoutBuf.WriteString(line)
		}
	}()

	stderrScanner := bufio.NewScanner(stderrPipe)
	go func() {
		for stderrScanner.Scan() {
			log.Printf("stderr: %s", stderrScanner.Text())
		}
	}()

	if err := cmd.Wait(); err != nil {
		log.Fatalf("Команда завершилась с ошибкой: %v", err)
	}

	var pyOut PyOutput
	if err := json.Unmarshal(stdoutBuf.Bytes(), &pyOut); err != nil {
		log.Fatalf("Ошибка при разборе JSON: %v\nВывод:\n%s", err, stdoutBuf.String())
	}

	videoID := extractYouTubeID(normalizedUrl)
	if videoID == "" {
		http.Error(w, "Invalid video URL", http.StatusBadRequest)
		return
	}

	_, err = downloadSubtitle(pyOut.Title, pyOut.Token, videoID)
	if err != nil {
		log.Printf("Ошибка при загрузке субтитров: %v", err)
		http.Error(w, "Ошибка при загрузке субтитров", http.StatusInternalServerError)
		return
	}

	meta, err := fetchAndSaveMetadata(videoID, filepath.Join(getStoragePath(), videoID), false)
	if err != nil {
		log.Printf("⚠️ Could not fetch metadata for %s %s", filepath.Join(getStoragePath(), videoID), videoID)
	}

	if videoID == "" {
		http.Error(w, "Invalid video URL", http.StatusBadRequest)
		return
	}

	localDir := filepath.Join(getStoragePath(), videoID)
	s3Prefix := videoID

	err = uploadDirectoryToS3(s3Client, "subs", localDir, s3Prefix)
	if err != nil {
		log.Printf("Ошибка при загрузке папки в S3: %v", err)
		http.Error(w, "Ошибка при загрузке папки в S3", http.StatusInternalServerError)
		return
	}

	res := SubtitleInfo{
		VideoID:   videoID,
		Title:     meta.Title,
		Files:     meta.Files,
		AddedAt:   meta.AddedAt,
		Author:    meta.Author,
		AuthorURL: meta.AuthorURL,
		URL:       meta.URL,
		Thumbnail: meta.Thumbnail,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func listHandler2(w http.ResponseWriter, r *http.Request) {
	var results []SubtitleInfo

	filepath.WalkDir(getStoragePath(), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && path != getStoragePath() {
			videoID := filepath.Base(path)
			files := []string{}

			if _, err := os.Stat(filepath.Join(path, "subtitle.txt")); err == nil {
				files = append(files, "subtitle.txt")
			}
			if _, err := os.Stat(filepath.Join(path, "subtitle.srt")); err == nil {
				files = append(files, "subtitle.srt")
			}

			var title, author, authorURL, URL, thumbnail string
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
					if a, ok := meta["authorUrl"].(string); ok {
						authorURL = a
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
					AuthorURL: authorURL,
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

func listHandler(w http.ResponseWriter, r *http.Request) {
	const bucket = "subs"

	existing, err := listObjectsMap(s3Client, bucket, "")
	if err != nil {
		http.Error(w, "❌ Ошибка при получении списка объектов из S3", http.StatusInternalServerError)
		return
	}

	videoMap := make(map[string][]string)
	for key := range existing {
		parts := strings.SplitN(key, "/", 2)
		if len(parts) == 2 {
			videoID := parts[0]
			file := parts[1]
			videoMap[videoID] = append(videoMap[videoID], file)
		}
	}

	type job struct {
		videoID string
		files   []string
	}

	jobs := make(chan job, len(videoMap))
	results := make(chan SubtitleInfo, len(videoMap))

	var wg sync.WaitGroup
	workerCount := 100 // Adjust the number of workers as needed

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				meta := SubtitleInfo{
					VideoID:   j.videoID,
					Files:     j.files,
					URL:       "https://www.youtube.com/watch?v=" + j.videoID,
					Thumbnail: "https://i.ytimg.com/vi/" + j.videoID + "/hqdefault.jpg",
				}

				key := fmt.Sprintf("%s/metadata.json", j.videoID)
				if existing[key] {
					resp, err := s3Client.GetObject(context.TODO(), &s3.GetObjectInput{
						Bucket: aws.String(bucket),
						Key:    aws.String(key),
					})
					if err == nil {
						defer resp.Body.Close()
						uglyBody, _ := io.ReadAll(resp.Body)
						body := cleanJSONBody(uglyBody)

						var raw map[string]interface{}
						if json.Unmarshal(body, &raw) == nil {
							if t, ok := raw["title"].(string); ok {
								meta.Title = t
							}
							if a, ok := raw["createdAt"].(string); ok {
								meta.AddedAt = a
							}
							if auth, ok := raw["author"].(string); ok {
								meta.Author = auth
							}
							if authU, ok := raw["authorUrl"].(string); ok {
								meta.AuthorURL = authU
							}
							if url, ok := raw["url"].(string); ok && url != "" {
								meta.URL = url
							}
							if thumb, ok := raw["thumbnail"].(string); ok && thumb != "" {
								meta.Thumbnail = thumb
							}
						}
					}
				}

				results <- meta
			}
		}()
	}

	for videoID, files := range videoMap {
		jobs <- job{videoID: videoID, files: files}
	}
	close(jobs)

	wg.Wait()
	close(results)

	var finalResults []SubtitleInfo
	for r := range results {
		finalResults = append(finalResults, r)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(finalResults)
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

	key := fmt.Sprintf("%s/subtitle.%s", videoID, fileType)
	resp, err := s3Client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String("subs"),
		Key:    aws.String(key),
	})
	if err != nil {
		http.Error(w, "Subtitle not found", http.StatusNotFound)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	raw, _ := io.ReadAll(resp.Body)

	w.Write(cleanAwsBody(raw))
}

func uploadIfNotExists(client *s3.Client, bucket string, videoID string, existing map[string]bool, forced bool) {
	dirPath := filepath.Join(getStoragePath(), videoID)

	for _, file := range SubtitleFiles {
		fullPath := filepath.Join(dirPath, file)

		if _, err := os.Stat(fullPath); err != nil {
			log.Printf("⚠️ Локальный файл не найден: %s", fullPath)
			continue
		}

		key := fmt.Sprintf("%s/%s", videoID, file)

		if forced == false {
			if existing[key] {
				log.Printf("ℹ️ Уже загружен в S3: %s", key)
				continue
			}
		}

		content, err := os.ReadFile(fullPath)
		if err != nil {
			log.Printf("❌ Ошибка при чтении файла %s: %v", fullPath, err)
			continue
		}

		_, err = client.PutObject(context.TODO(), &s3.PutObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
			Body:   bytes.NewReader(content),
		})
		if err != nil {
			log.Printf("❌ Не удалось загрузить %s: %v", key, err)
		} else {
			log.Printf("✅ Загружено: %s", key)
		}
	}
}

func metadataHandler(w http.ResponseWriter, r *http.Request) {
	videoID := strings.TrimPrefix(r.URL.Path, "/api/v1/metadata/")
	if videoID == "" {
		http.Error(w, "Video ID required", http.StatusBadRequest)
		return
	}

	filePath := filepath.Join(getStoragePath(), videoID, "metadata.json")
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

	// Удаление локальной директории
	dir := filepath.Join(getStoragePath(), id)
	if err := os.RemoveAll(dir); err != nil {
		log.Printf("❌ Не удалось удалить локальную директорию %s: %v", dir, err)
		http.Error(w, "Failed to delete local files", http.StatusInternalServerError)
		return
	}

	// Удаление файлов из S3
	if err := deleteS3Prefix(context.TODO(), s3Client, "subs", id+"/"); err != nil {
		log.Printf("❌ Не удалось удалить файлы из S3 с префиксом %s: %v", id+"/", err)
		http.Error(w, "Failed to delete S3 files", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func setup(s3Client *s3.Client, forceUpdate bool) {
	log.Println("📦 Running metadata migration...")
	bucket := "subs"

	localDirs := map[string]bool{}
	_ = filepath.WalkDir(getStoragePath(), func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == getStoragePath() || !d.IsDir() {
			return nil
		}
		localDirs[filepath.Base(path)] = true
		return nil
	})

	// Получаем все объекты в бакете
	existingObjects, err := listObjectsMap(s3Client, bucket, "")
	if err != nil {
		log.Printf("❌ Ошибка при получении всех объектов S3: %v", err)
		return
	}

	videoMap := make(map[string][]string)
	for key := range existingObjects {
		parts := strings.SplitN(key, "/", 2)
		if len(parts) == 2 {
			videoID := parts[0]
			file := parts[1]
			videoMap[videoID] = append(videoMap[videoID], file)
		}
	}

	for videoID, files := range videoMap {
		localPath := filepath.Join(getStoragePath(), videoID)
		_, err := os.Stat(localPath)
		if os.IsNotExist(err) || forceUpdate {
			log.Printf("⬇️ Загрузка %s из S3...", videoID)
			if err := os.MkdirAll(localPath, os.ModePerm); err != nil {
				log.Printf("❌ Не удалось создать директорию %s: %v", localPath, err)
				continue
			}
			for _, file := range files {
				key := fmt.Sprintf("%s/%s", videoID, file)
				outPath := filepath.Join(localPath, file)

				resp, err := s3Client.GetObject(context.TODO(), &s3.GetObjectInput{
					Bucket: aws.String(bucket),
					Key:    aws.String(key),
				})
				if err != nil {
					log.Printf("⚠️ Не удалось скачать %s: %v", key, err)
					continue
				}
				defer resp.Body.Close()

				data, _ := io.ReadAll(resp.Body)
				_ = os.WriteFile(outPath, data, 0644)
				log.Printf("✅ Скачан: %s", outPath)
			}
		}
	}
	for videoID := range videoMap {
		path := filepath.Join(getStoragePath(), videoID)
		log.Printf("🔍 Updating metadata for %s...", videoID)
		_, err := fetchAndSaveMetadata(videoID, path, forceUpdate)
		if err != nil {
			log.Printf("⚠️ Failed to update metadata for %s: %v", videoID, err)
		}
	}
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
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	host := fmt.Sprintf("0.0.0.0:%s", port)

	forceUpdate := os.Getenv("FORCE") != ""

	s3Client = initS3Client()
	setup(s3Client, forceUpdate)

	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("frontend")))
	mux.HandleFunc("/api/v1/fetch/", fetchHandler)
	mux.HandleFunc("/api/v1/list", listHandler)
	mux.HandleFunc("/api/v1/view/", viewSubtitleHandler)
	mux.HandleFunc("/api/v1/metadata/", metadataHandler)
	mux.HandleFunc("/api/v1/delete/", deleteHandler)

	log.Printf("✅ Server running at http://%s", host)
	log.Fatal(http.ListenAndServe(host, withCORS(mux)))
}

type NoEmbedResponse struct {
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	AuthorURL    string `json:"author_url"`
	ProviderName string `json:"provider_name"`
	ThumbnailURL string `json:"thumbnail_url"`
}

func fetchAndSaveMetadata(videoID string, targetDir string, force bool) (SubtitleInfo, error) {
	metadataPath := filepath.Join(targetDir, "metadata.json")

	// Check if metadata.json already exists
	if force != true {
		if _, err := os.Stat(metadataPath); err == nil {
			data, err := os.ReadFile(metadataPath)
			if err != nil {
				return SubtitleInfo{}, err
			}

			var meta SubtitleInfo
			if err := json.Unmarshal(cleanJSONBody(data), &meta); err != nil {
				return SubtitleInfo{}, err
			}

			// Add AddedAt if missing
			if meta.AddedAt == "" {
				meta.AddedAt = time.Now().UTC().Format(time.RFC3339)
				newData, _ := json.MarshalIndent(meta, "", "  ")
				_ = os.WriteFile(metadataPath, newData, 0644)
			}

			return meta, nil
		}
	}

	// Fetch metadata from noembed API
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	apiURL := fmt.Sprintf("https://noembed.com/embed?url=%s", url)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return SubtitleInfo{}, fmt.Errorf("error fetching metadata: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return SubtitleInfo{}, fmt.Errorf("non-OK HTTP status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return SubtitleInfo{}, fmt.Errorf("error reading response body: %v", err)
	}

	var noembedResp NoEmbedResponse
	if err := json.Unmarshal(body, &noembedResp); err != nil {
		return SubtitleInfo{}, fmt.Errorf("error unmarshalling JSON: %v", err)
	}

	meta := SubtitleInfo{
		VideoID:   videoID,
		Title:     noembedResp.Title,
		Author:    noembedResp.AuthorName,
		AuthorURL: noembedResp.AuthorURL,
		Thumbnail: noembedResp.ThumbnailURL,
		URL:       url,
		AddedAt:   time.Now().UTC().Format(time.RFC3339),
		Files:     []string{},
	}

	// Check for existing subtitle files
	if _, err := os.Stat(filepath.Join(targetDir, "subtitle.txt")); err == nil {
		meta.Files = append(meta.Files, "subtitle.txt")
	}
	if _, err := os.Stat(filepath.Join(targetDir, "subtitle.srt")); err == nil {
		meta.Files = append(meta.Files, "subtitle.srt")
	}

	// Save metadata to file
	final, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return SubtitleInfo{}, fmt.Errorf("error marshalling metadata: %v", err)
	}

	if err := os.WriteFile(metadataPath, final, 0644); err != nil {
		return SubtitleInfo{}, fmt.Errorf("error writing metadata file: %v", err)
	}

	return meta, nil
}
