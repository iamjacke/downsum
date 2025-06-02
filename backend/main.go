package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"strconv"

	"github.com/Jacke/downsub/summarizer"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"

	"github.com/Jacke/downsub/config"
	"github.com/Jacke/downsub/db"
	"github.com/Jacke/downsub/internal/repository"
	"github.com/Jacke/downsub/models"
	"github.com/Jacke/downsub/svc"
)

var (
	s3Client *s3.Client
	repo     *repository.SubtitleRepository
	mu       sync.Mutex
)

// SubtitleState represents the possible states of subtitle processing
type SubtitleState string

const (
	StateUnknown     SubtitleState = "unknown"
	StateDownloading SubtitleState = "downloading"
	StateSummarizing SubtitleState = "summarizing"
	StateCompleted   SubtitleState = "completed"
	StateError       SubtitleState = "error"
)

// SubtitleProgress represents progress within a specific state
type SubtitleProgress struct {
	State     SubtitleState `json:"state"`
	Progress  uint8         `json:"progress"`
	Error     string        `json:"error,omitempty"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// SubtitleStateManager handles state transitions and progress tracking
type SubtitleStateManager struct {
	states sync.Map // map[string]SubtitleProgress
}

// NewSubtitleStateManager creates a new state manager
func NewSubtitleStateManager() *SubtitleStateManager {
	return &SubtitleStateManager{}
}

// SetState sets the state and progress for a video
func (m *SubtitleStateManager) SetState(videoID string, state SubtitleState, progress uint8, err error) {
	if progress > 100 {
		progress = 100
	}

	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}

	m.states.Store(videoID, SubtitleProgress{
		State:     state,
		Progress:  progress,
		Error:     errMsg,
		UpdatedAt: time.Now(),
	})
}

// GetState returns the current state and progress for a video
func (m *SubtitleStateManager) GetState(videoID string) SubtitleProgress {
	if v, ok := m.states.Load(videoID); ok {
		return v.(SubtitleProgress)
	}
	return SubtitleProgress{
		State:     StateUnknown,
		Progress:  0,
		UpdatedAt: time.Now(),
	}
}

// UpdateProgress updates only the progress for a video
func (m *SubtitleStateManager) UpdateProgress(videoID string, progress uint8) {
	if v, ok := m.states.Load(videoID); ok {
		current := v.(SubtitleProgress)
		m.SetState(videoID, current.State, progress, nil)
	}
}

// ValidateStateTransition checks if a state transition is valid
func (m *SubtitleStateManager) ValidateStateTransition(from, to SubtitleState) bool {
	validTransitions := map[SubtitleState][]SubtitleState{
		StateUnknown:     {StateDownloading, StateError},
		StateDownloading: {StateSummarizing, StateError},
		StateSummarizing: {StateCompleted, StateError},
		StateCompleted:   {StateError},
		StateError:       {StateDownloading},
	}

	if allowed, ok := validTransitions[from]; ok {
		for _, state := range allowed {
			if state == to {
				return true
			}
		}
	}
	return false
}

var stateManager = NewSubtitleStateManager()

// Update the SetSubtitleStatus function to use the new state manager
func SetSubtitleStatus(videoID string, state SubtitleState, progress uint8) {
	stateManager.SetState(videoID, state, progress, nil)
}

// Update the GetSubtitleStatus function to use the new state manager
func GetSubtitleStatus(s *svc.SubtitleService, videoID string) models.SubtitleStatus {
	state := stateManager.GetState(videoID)
	if state.State == StateUnknown && s.HasSubtitles(videoID) {
		return models.SubtitleStatus{
			State:    string(StateCompleted),
			Progress: 100,
		}
	}
	return models.SubtitleStatus{
		State:    string(state.State),
		Progress: state.Progress,
	}
}

// Только обновить прогресс, не меняя статус
func UpdateSubtitleProgress(s *svc.SubtitleService, videoID string, progress uint8) {
	state := stateManager.GetState(videoID)
	stateManager.SetState(videoID, state.State, progress, nil)
}

func statusHandler(s *svc.SubtitleService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		videoID := chi.URLParam(r, "videoId")
		status := GetSubtitleStatus(s, videoID)

		// Базовая структура (все поля пустые по умолчанию)
		res := models.SubtitleInfo{
			VideoID: videoID,
		}

		// Если статус "completed", пробуем подгрузить метаданные
		if status.State == "completed" {
			meta, err := FetchAndSaveMetadata(videoID, filepath.Join(getStoragePath(), videoID), false)
			if err == nil {
				res = meta
			} else {
				status.State = "error"
				// Если не получилось — остаётся только VideoID, остальное пусто
			}
		}

		type resp struct {
			Status models.SubtitleStatus `json:"status"`
			Data   models.SubtitleInfo   `json:"data"`
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp{
			Status: status,
			Data:   res,
		})
	}
}

func fetchHandler(s *svc.SubtitleService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// ctx := r.Context()
		logger := s.Logger

		normalizedUrl, err := svc.NormalizeYouTubeURLWithValidation(strings.TrimPrefix(r.URL.Path, "/api/v1/fetch/"))
		if err != nil {
			logger.Error("failed to normalize URL", zap.Error(err))
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		videoID := svc.ExtractYouTubeID(normalizedUrl)
		if videoID == "" {
			http.Error(w, "Invalid video URL", http.StatusBadRequest)
			return
		}

		// 1. Ставим статус "downloading"
		SetSubtitleStatus(videoID, "downloading", 10)

		logger.Info("Started goroutine for videoID=%s", zap.String("videoID", videoID))
		// 2. Запускаем фоновую обработку!
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()

			errCh := make(chan error, 1)

			go func() {
				errCh <- processVideoJob(ctx, s, normalizedUrl, videoID, logger)
			}()

			select {
			case err := <-errCh:
				if err != nil {
					logger.Error("processVideoJob error", zap.String("videoID", videoID), zap.Error(err))
				} else {
					logger.Info("processVideoJob completed", zap.String("videoID", videoID))
				}
			case <-ctx.Done():
				logger.Warn("processVideoJob timed out", zap.String("videoID", videoID), zap.Error(ctx.Err()))
			}
		}()
		// 3. Сразу пробуем достать метаданные (или частичные)
		meta, err := FetchAndSaveMetadata(videoID, filepath.Join(getStoragePath(), videoID), false)
		// meta может быть nil, если метаданные ещё не появились

		// 4. Формируем ответ: даже если meta пустая — всегда возвращаем videoID и статус
		res := models.SubtitleInfo{
			VideoID: videoID,
		}
		status := GetSubtitleStatus(s, videoID)
		res.Status = &status
		log.Printf("Fetched metadata %v %v", meta, err)
		if err == nil {
			res.Title = meta.Title
			res.Files = meta.Files
			res.AddedAt = meta.AddedAt
			res.Author = meta.Author
			res.AuthorURL = meta.AuthorURL
			res.URL = meta.URL
			res.Thumbnail = meta.Thumbnail
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(res)
	}
}

// --------------- Фоновая задача -----------------

func processVideoJob(ctx context.Context, s *svc.SubtitleService, normalizedUrl, videoID string, logger *zap.Logger) error {
	defer func() {
		if r := recover(); r != nil {
			SetSubtitleStatus(videoID, "error", 0)
			logger.Error("panic in processVideoJob", zap.Any("err", r))
		}
	}()

	logger.Info("starting subtitle processing", zap.String("videoID", videoID))
	select {
	case <-ctx.Done():
		logger.Warn("context cancelled", zap.Error(ctx.Err()))
		SetSubtitleStatus(videoID, "error", 0)
		return ctx.Err()
	default:
		// continue execution
	}

	// 1. Запуск main.py
	cmd := exec.Command("python3", "../main.py", normalizedUrl)
	stdoutPipe, err1 := cmd.StdoutPipe()
	stderrPipe, err2 := cmd.StderrPipe()
	if err := errors.Join(err1, err2); err != nil {
		logger.Error("failed to create pipes", zap.Error(err))
		SetSubtitleStatus(videoID, "error", 0)
		return fmt.Errorf("pipe creation failed: %w", err)
	}

	logger.Info("starting python script", zap.String("videoID", videoID))
	if err := cmd.Start(); err != nil {
		logger.Error("failed to start python script", zap.Error(err))
		SetSubtitleStatus(videoID, "error", 0)
		return fmt.Errorf("failed to start python script: %w", err)
	}

	var stdoutBuf bytes.Buffer
	stdoutScanner := bufio.NewScanner(stdoutPipe)
	done := make(chan struct{})

	go func() {
		for stdoutScanner.Scan() {
			line := stdoutScanner.Text()
			stdoutBuf.WriteString(line)
			logger.Debug("python stdout", zap.String("videoID", videoID), zap.String("line", line))
		}
		close(done)
	}()

	go func() {
		for stderrScanner := bufio.NewScanner(stderrPipe); stderrScanner.Scan(); {
			logger.Warn("stderr python", zap.String("videoID", videoID), zap.String("stderr", stderrScanner.Text()))
		}
	}()

	<-done
	if err := cmd.Wait(); err != nil {
		logger.Error("python script failed", zap.Error(err))
		SetSubtitleStatus(videoID, "error", 0)
		return fmt.Errorf("python script failed: %w", err)
	}
	SetSubtitleStatus(videoID, "downloading", 30)
	logger.Info("python script completed", zap.String("videoID", videoID))

	var pyOut models.PyOutput
	if err := json.Unmarshal(stdoutBuf.Bytes(), &pyOut); err != nil {
		logger.Error("invalid python JSON output", zap.Error(err), zap.String("raw", stdoutBuf.String()))
		SetSubtitleStatus(videoID, "error", 0)
		return fmt.Errorf("invalid python JSON output: %w", err)
	}

	if pyOut.Status == "404" {
		logger.Error("video not found or returned 404", zap.String("videoID", videoID))
		SetSubtitleStatus(videoID, "error", 0)
		return fmt.Errorf("video not found: status 404")
	}

	// 2. Скачать субтитры
	logger.Info("downloading subtitles", zap.String("videoID", videoID))
	if _, err := downloadSubtitle(pyOut.Title, pyOut.Token, videoID); err != nil {
		logger.Error("failed to download subtitle", zap.String("videoID", videoID), zap.Error(err))
		SetSubtitleStatus(videoID, "error", 0)
		return fmt.Errorf("failed to download subtitle: %w", err)
	}
	SetSubtitleStatus(videoID, "downloading", 50)
	logger.Info("subtitle downloaded", zap.String("videoID", videoID))

	// 3. Получить и сохранить метаданные
	logger.Info("fetching metadata", zap.String("videoID", videoID))
	meta, err := FetchAndSaveMetadata(videoID, filepath.Join(getStoragePath(), videoID), false)
	if err != nil {
		logger.Warn("metadata fetch failed", zap.String("videoID", videoID), zap.Error(err))
	}
	SetSubtitleStatus(videoID, "downloading", 70)
	logger.Info("metadata processed", zap.String("videoID", videoID))

	// 4. Загрузка в S3
	logger.Info("uploading to S3", zap.String("videoID", videoID))
	if err := UploadDirectoryToS3(s3Client, "subs", filepath.Join(getStoragePath(), videoID), videoID); err != nil {
		logger.Error("s3 upload failed", zap.String("videoID", videoID), zap.Error(err))
		SetSubtitleStatus(videoID, "error", 0)
		return fmt.Errorf("s3 upload failed: %w", err)
	}
	SetSubtitleStatus(videoID, "downloading", 90)
	logger.Info("upload to S3 completed", zap.String("videoID", videoID))

	// 5. Запись в БД
	logger.Info("inserting into DB", zap.String("videoID", videoID))
	err = repository.New(db.DB).InsertSubtitle(context.Background(), repository.InsertSubtitleParams{
		VideoID:   videoID,
		Title:     nullStr(meta.Title),
		AddedAt:   nullStr(meta.AddedAt),
		Author:    nullStr(meta.Author),
		AuthorUrl: nullStr(meta.AuthorURL),
		Url:       nullStr(meta.URL),
		Thumbnail: nullStr(meta.Thumbnail),
	})
	if err != nil {
		logger.Warn("failed to save in DB", zap.String("videoID", videoID), zap.Error(err))
	}
	logger.Info("DB insert completed", zap.String("videoID", videoID))

	// 6. Успешно
	SetSubtitleStatus(videoID, "completed", 100)
	logger.Info("subtitle processing complete", zap.String("videoID", videoID))
	return nil
}

func listHandler(sv *svc.SubtitleService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Получаем все субтитры из базы данных
		subtitles, err := repo.GetAllSubtitles(context.Background())
		if err != nil {
			http.Error(w, "❌ Ошибка при получении субтитров из базы", http.StatusInternalServerError)
			return
		}

		var results []models.SubtitleInfo

		// Для каждого субтитра проверяем, есть ли локальные файлы
		for _, s := range subtitles {
			videoID := s.VideoID
			localDir := filepath.Join(getStoragePath(), videoID)

			var files []string
			var summary *string

			if _, err := os.Stat(filepath.Join(localDir, "subtitle.txt")); err == nil {
				files = append(files, "subtitle.txt")
			}
			if _, err := os.Stat(filepath.Join(localDir, "subtitle.srt")); err == nil {
				files = append(files, "subtitle.srt")
			}

			if _, err := os.Stat(filepath.Join(localDir, "summary_common.txt")); err == nil {
				path := "summary_common.txt"
				summary = &path
			}
			subtitleStatus := GetSubtitleStatus(sv, videoID)
			status := &subtitleStatus

			// Возвращаем только те, у которых есть локальные файлы
			if len(files) > 0 {
				results = append(results, models.SubtitleInfo{
					VideoID:   s.VideoID,
					Title:     s.Title.String,
					Files:     files,
					AddedAt:   s.AddedAt,
					Author:    s.Author,
					AuthorURL: s.AuthorURL,
					URL:       s.URL,
					Thumbnail: s.Thumbnail,
					Summary:   summary,
					Status:    status,
				})
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	}
}

func viewSubtitleHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoId")
	format := chi.URLParam(r, "format")

	if !slices.Contains(SubtitleTypes, format) {
		http.Error(w, "Invalid file type", http.StatusBadRequest)
		return
	}

	key := fmt.Sprintf("%s/subtitle.%s", videoID, format)
	resp, err := s3Client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String("subs"),
		Key:    aws.String(key),
	})
	if err != nil {
		http.Error(w, "Subtitle not found", http.StatusNotFound)
		return
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	response := models.SubtitleResponse{
		VideoID: videoID,
		Format:  format,
		Content: string(cleanAwsBody(raw)),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func getVideoSummaryHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoId")
	summaryPath := filepath.Join(getStoragePath(), videoID, "summary_common.txt")

	var summary *string
	if data, err := os.ReadFile(summaryPath); err == nil {
		text := string(data)
		summary = &text
	}
	log.Printf("⚠️ Sumamry: %s %s", summary, summaryPath)

	resp := models.SummaryResponse{
		VideoID: videoID,
		Summary: summary,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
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
	if err := deleteS3Prefix(context.Background(), s3Client, "subs", id+"/"); err != nil {
		log.Printf("❌ Не удалось удалить файлы из S3 с префиксом %s: %v", id+"/", err)
		http.Error(w, "Failed to delete S3 files", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func initOpenAIClient() *openai.Client {
	// apiKey := os.Getenv("OPENAI_API_KEY")
	// if apiKey == "" {
	// 	log.Fatal("❌ OPENAI_API_KEY not set")
	// }
	cfg := openai.DefaultConfig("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")
	cfg.BaseURL = "https://openrouter.ai/api/v1"

	return openai.NewClientWithConfig(cfg)
}

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				zap.L().Error("panic in http handler",
					zap.Any("err", err),
					zap.ByteString("stack", debug.Stack()),
					zap.String("path", r.URL.Path),
				)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC in main: %v\n%s", r, debug.Stack())
		}
	}()
	config := config.Init()
	db.InitDB(config.DBPath)
	repo = repository.NewSubtitleRepository(db.DB)

	port := config.ServerPort
	host := fmt.Sprintf("0.0.0.0:%s", port)
	forceUpdate := config.ForceRefresh

	s3Client = initS3Client()
	openAIClient := initOpenAIClient()
	setup(s3Client, forceUpdate, openAIClient)

	r := chi.NewRouter()
	r.Use(corsMiddleware)
	r.Use(recoveryMiddleware)

	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)

	subService := &svc.SubtitleService{
		Logger:        logger,
		Repo:          repo,
		S3Uploader:    nil,
		Downloader:    nil,
		MetaFetcher:   nil,
		StoragePathFn: getStoragePath,
	}

	r.Handle("/", http.FileServer(http.Dir("frontend")))
	r.Get("/api/v1/fetch/*", fetchHandler(subService))
	r.Get("/api/v1/list", listHandler(subService))
	r.Get("/api/v1/view/{videoId}/status", statusHandler(subService))
	r.Get("/api/v1/view/{videoId}/summary", getVideoSummaryHandler)
	r.Get("/api/v1/view/{videoId}/summary", getVideoSummaryHandler)
	r.Get("/api/v1/view/{videoId}/{format}", viewSubtitleHandler)
	r.Get("/api/v1/metadata/*", metadataHandler)
	r.Delete("/api/v1/delete/*", deleteHandler)

	// --- Admin Routes ---
	r.Get("/api/v1/admin/list", adminListHandler(subService))
	// r.Get("/api/v1/admin/refetch/{videoId}", adminRefetchHandler(subService))
	r.Get("/api/v1/admin/summarize", adminSummarizeHandler(openAIClient))

	srv := &http.Server{
		Addr:    host,
		Handler: r,
	}
	go func() {
		log.Printf("✅ Server running at http://%s", host)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("⏳ Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Graceful shutdown failed: %v", err)
	}
	log.Println("✅ Server gracefully stopped")
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- Admin Handlers ---

// /api/v1/admin/list — расширенный список SubtitleInfo c файловой и metadata-информацией.
func adminListHandler(sv *svc.SubtitleService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		subtitles, err := repo.GetAllSubtitles(context.Background())
		if err != nil {
			http.Error(w, "❌ Ошибка при получении субтитров из базы", http.StatusInternalServerError)
			return
		}
		var results []map[string]interface{}
		for _, s := range subtitles {
			videoID := s.VideoID
			localDir := filepath.Join(getStoragePath(), videoID)
			info := map[string]interface{}{
				"video_id":   s.VideoID,
				"title":      s.Title.String,
				"added_at":   s.AddedAt,
				"author":     s.Author,
				"author_url": s.AuthorURL,
				"url":        s.URL,
				"thumbnail":  s.Thumbnail,
			}
			// Файлы в директории
			files, _ := os.ReadDir(localDir)
			var fileList []string
			for _, f := range files {
				fileList = append(fileList, f.Name())
			}
			info["files"] = fileList
			// metadata.json (если есть)
			metaPath := filepath.Join(localDir, "metadata.json")
			if metaBytes, err := os.ReadFile(metaPath); err == nil {
				var meta map[string]interface{}
				if err := json.Unmarshal(metaBytes, &meta); err == nil {
					info["metadata"] = meta
				}
			}
			results = append(results, info)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	}
}

// /api/v1/admin/refetch/{videoId} — повторное скачивание субтитров по videoId.
// func adminRefetchHandler(sv *svc.SubtitleService) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		videoID := chi.URLParam(r, "videoId")
// 		if videoID == "" {
// 			http.Error(w, "Missing videoId", http.StatusBadRequest)
// 			return
// 		}
// 		// TODO: выделить downloadSubtitleOnly как отдельную функцию, если потребуется.
// 		// Здесь повторяем только скачивание субтитров (без метаданных и прочего)
// 		storageDir := filepath.Join(getStoragePath(), videoID)
// 		// Удаляем только subtitle.txt и subtitle.srt для повторной загрузки
// 		_ = os.Remove(filepath.Join(storageDir, "subtitle.txt"))
// 		_ = os.Remove(filepath.Join(storageDir, "subtitle.srt"))
// 		// Попробуем загрузить субтитры снова (реализация зависит от существующего пайплайна)
// 		// В данном проекте нет чистой функции "downloadSubtitleOnly", только через processVideoJob.
// 		// Поэтому повторяем processVideoJob только для скачивания субтитров — в реальной ситуации лучше вынести отдельную функцию.
// 		// Для простоты: вызываем processVideoJob с пустым normalizedUrl (или можно получить url из БД)
// 		sub, err := repo.GetSubtitleByID(context.Background(), videoID)
// 		if err != nil || !sub.URL.Valid {
// 			http.Error(w, "Video not found in DB or URL missing", http.StatusNotFound)
// 			return
// 		}
// 		normalizedUrl := sub.URL.String
// 		go func() {
// 			// Только скачивание субтитров — но processVideoJob выполнит весь пайплайн
// 			_ = processVideoJob(context.Background(), sv, normalizedUrl, videoID, sv.Logger)
// 		}()
// 		w.Header().Set("Content-Type", "application/json")
// 		json.NewEncoder(w).Encode(map[string]string{"status": "refetch started"})
// 	}
// }

// /api/v1/admin/summarize — запуск SummarizeSubtitlesFromStorage.
func adminSummarizeHandler(openAIClient *openai.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// maxSummaries — по умолчанию 10, можно задать через query param
		maxSummaries := 10
		if ms := r.URL.Query().Get("max"); ms != "" {
			if n, err := strconv.Atoi(ms); err == nil {
				maxSummaries = n
			}
		}
		storagePath := getStoragePath()
		go func() {
			// SummarizeSubtitlesFromStorage работает асинхронно
			imported := false
			// Импортируем summarizer только здесь, чтобы не ломать основной импорт
			if !imported {
				// nothing to do, already imported at top
			}
			// Вызов summarizer
			// summarizer.SummarizeSubtitlesFromStorage(openAIClient, storagePath, maxSummaries)
			// Пакет импортирован, вызываем напрямую:
			// (импорт summarizer уже есть в go.mod)
			// (импортируйте summarizer, если потребуется)
			// Импорт summarizer в начале файла:
			// "github.com/Jacke/downsub/summarizer"
			// Вызываем:
			summarizer.SummarizeSubtitlesFromStorage(openAIClient, storagePath, maxSummaries)
		}()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "summarization started"})
	}
}
