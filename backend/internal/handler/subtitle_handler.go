package handler

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Jacke/downsum/internal/config"
	apperrors "github.com/Jacke/downsum/internal/errors"
	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/task"
	"github.com/Jacke/downsum/pkg/utils"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// subtitleServicer defines the SubtitleService methods used by SubtitleHandler.
// Using an interface here allows handler tests to inject mocks without instantiating real services.
type subtitleServicer interface {
	GetContent(ctx context.Context, videoID, filename string) ([]byte, error)
	GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error)
	GetSubtitles(ctx context.Context) ([]*model.Subtitle, error)
	DeleteSubtitle(ctx context.Context, videoID string) error
	SubtitlesExist(ctx context.Context, videoID string) (bool, error)
	GetSubtitleMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error)
	FetchAndSaveMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error)
	RetrySubtitle(ctx context.Context, videoID string) (*model.Subtitle, error)
	GetAbsolutePath(videoID, filename string) (string, bool)
	SaveFailedSubtitle(ctx context.Context, videoID, urlValue, errorMsg, errorType string) (*model.SubtitleMetadata, error)
}

// taskServicer defines the TaskService methods used by SubtitleHandler.
type taskServicer interface {
	SubmitSubtitleFetch(ctx context.Context, videoID string, templateID *int64, language *string, skipSummary bool) error
}

// SubtitleHandler handles HTTP requests for subtitles.
// It follows Clean Architecture by depending only on service interfaces.
type SubtitleHandler struct {
	repo        repository.SubtitleRepository
	statusSvc   *service.StatusService
	subSvc      subtitleServicer
	taskSvc     taskServicer
	config      *config.Config
	logger      *zap.Logger
	bulkLimiter *bulkLimiter
	bulkLimit   int
}

const (
	bulkDefaultConcurrency = 3
	bulkMaxConcurrency     = 8
	bulkMaxItems           = 100
	bulkLimitPerHour       = 200
)

type bulkLimiter struct {
	mu      sync.Mutex
	window  time.Duration
	limit   int
	buckets map[string]*bulkBucket
}

type bulkBucket struct {
	start time.Time
	count int
}

func newBulkLimiter(limit int, window time.Duration) *bulkLimiter {
	return &bulkLimiter{
		window:  window,
		limit:   limit,
		buckets: make(map[string]*bulkBucket),
	}
}

func (l *bulkLimiter) allow(key string, n int) (bool, time.Time, int) {
	if n <= 0 {
		n = 1
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	// Evict expired buckets to prevent unbounded map growth.
	for k, b := range l.buckets {
		if now.Sub(b.start) >= l.window {
			delete(l.buckets, k)
		}
	}

	bucket, ok := l.buckets[key]
	if !ok || now.Sub(bucket.start) >= l.window {
		bucket = &bulkBucket{start: now}
		l.buckets[key] = bucket
	}

	if bucket.count+n > l.limit {
		resetAt := bucket.start.Add(l.window)
		remaining := l.limit - bucket.count

		if remaining < 0 {
			remaining = 0
		}

		return false, resetAt, remaining
	}

	bucket.count += n
	resetAt := bucket.start.Add(l.window)
	remaining := l.limit - bucket.count

	return true, resetAt, remaining
}

// NewSubtitleHandler creates a new SubtitleHandler instance.
// Following Clean Architecture, it receives only the services it needs.
func NewSubtitleHandler(
	repo repository.SubtitleRepository,
	statusSvc *service.StatusService,
	subSvc *service.SubtitleService,
	taskSvc *task.TaskService,
	cfg *config.Config,
	logger *zap.Logger,
) *SubtitleHandler {
	limit := bulkLimitPerHour
	if cfg != nil && cfg.RateLimit.BulkSubtitles.MaxPerHour > 0 {
		limit = cfg.RateLimit.BulkSubtitles.MaxPerHour
	}

	return &SubtitleHandler{
		repo:        repo,
		statusSvc:   statusSvc,
		subSvc:      subSvc,
		taskSvc:     taskSvc,
		config:      cfg,
		logger:      logger,
		bulkLimiter: newBulkLimiter(limit, time.Hour),
		bulkLimit:   limit,
	}
}

// RegisterRoutes registers the subtitle routes
func (h *SubtitleHandler) RegisterRoutes(r chi.Router) {
	r.Route("/subtitles", func(r chi.Router) {
		r.Get("/{videoID}", h.GetSubtitle)
		r.Get("/", h.ListSubtitles)
		r.Delete("/{videoID}", h.DeleteSubtitle)
	})

	// Public routes
	r.Get("/view/{videoID}/{filename}", h.ViewHandler)
	r.Get("/view/{videoID}/summary", h.ViewSummaryHandler)
}

// Handle gets the content of a specific subtitle file.
// @Summary Get subtitle content
// @Description Get the content of a specific subtitle file
// @Tags subtitles
// @Accept json
// @Produce json
// @Param videoId path string true "Video ID"
// @Param filename path string true "Subtitle filename"
// @Success 200 {object} model.SubtitleContent
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /subtitle/{videoId}/{filename} [get]
func (h *SubtitleHandler) Handle(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	format := chi.URLParam(r, "filename")

	if videoID == "" || format == "" {
		http.Error(w, "Missing video ID or format", http.StatusBadRequest)
		return
	}

	filename := fmt.Sprintf("subtitle.%s", format)

	h.logger.Info("Getting subtitle content",
		zap.String("videoID", videoID),
		zap.String("format", format),
		zap.String("filename", filename),
	)

	content, err := h.subSvc.GetContent(r.Context(), videoID, filename)
	if err != nil {
		h.logger.Error("Failed to get subtitle content",
			zap.Error(err),
			zap.String("videoID", videoID),
			zap.String("format", format),
			zap.String("filename", filename),
		)
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, http.StatusText(statusCode), statusCode)

		return
	}

	response := model.SubtitleContent{
		Content: string(content),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// GetSubtitle handles GET /api/subtitles/{videoID}
func (h *SubtitleHandler) GetSubtitle(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	subtitle, err := h.subSvc.GetSubtitle(r.Context(), videoID)
	if err != nil {
		h.logger.Error("failed to get subtitle",
			zap.String("video_id", videoID),
			zap.Error(err),
		)
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, http.StatusText(statusCode), statusCode)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(subtitle)
}

// ListSubtitles handles GET /api/subtitles
func (h *SubtitleHandler) ListSubtitles(w http.ResponseWriter, r *http.Request) {
	subtitles, err := h.subSvc.GetSubtitles(r.Context())
	if err != nil {
		h.logger.Error("failed to list subtitles", zap.Error(err))
		http.Error(w, "Failed to list subtitles", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(subtitles)
}

// DeleteSubtitle handles DELETE /api/subtitles/{videoID}
func (h *SubtitleHandler) DeleteSubtitle(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	if err := h.subSvc.DeleteSubtitle(r.Context(), videoID); err != nil {
		h.logger.Error("failed to delete subtitle",
			zap.String("video_id", videoID),
			zap.Error(err),
		)
		http.Error(w, "Failed to delete subtitle", http.StatusInternalServerError)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// FetchHandler handles GET /api/v1/fetch/{url}
// @Summary Fetch subtitle from YouTube URL with optional auto-summary control
// @Description Downloads subtitles from YouTube and optionally generates AI summary based on user settings or request parameters
// @Tags subtitles
// @Accept json
// @Produce json
// @Param url path string true "YouTube video URL (URL-encoded)"
// @Param template_id query int false "Template ID for auto-generated summary (overrides user preference)"
// @Param language query string false "Language for summary (e.g., 'en', 'ru') (overrides user preference)"
// @Param skip_summary query boolean false "Skip automatic summary generation (true/false)"
// @Success 200 {object} model.SubtitleMetadata "Subtitle metadata with download status"
// @Failure 400 {object} model.ErrorResponse "Invalid URL or parameters"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Router /fetch/{url} [get]
func (h *SubtitleHandler) FetchHandler(w http.ResponseWriter, r *http.Request) {
	encodedURL := chi.URLParam(r, "url")
	if encodedURL == "" {
		http.Error(w, "Missing URL", http.StatusBadRequest)
		return
	}

	// Decode URL
	url, err := url.QueryUnescape(encodedURL)
	if err != nil {
		h.logger.Error("Failed to decode URL",
			zap.String("encodedURL", encodedURL),
			zap.Error(err),
		)
		http.Error(w, "Invalid URL encoding", http.StatusBadRequest)

		return
	}

	// Get video ID from URL
	videoID, err := utils.ExtractVideoID(url)
	if err != nil {
		http.Error(w, "Invalid YouTube URL", http.StatusBadRequest)
		return
	}

	exists, err := h.subtitlesExist(r.Context(), videoID)
	if err != nil {
		h.logger.Error("Failed to check existing subtitles",
			zap.String("videoID", videoID),
			zap.Error(err),
		)
	} else if exists {
		metadata, err := h.subSvc.GetSubtitleMetadata(r.Context(), videoID)
		if err == nil {
			metadata.Status = &model.SubtitleStatus{
				State:    "completed",
				Progress: 100,
			}
			utils.RespondJSON(w, http.StatusOK, metadata)

			return
		}

		h.logger.Warn("Failed to load existing metadata, refetching",
			zap.String("videoID", videoID),
			zap.Error(err),
		)
	}

	// Get metadata from YouTube API
	metadata, err := h.subSvc.FetchAndSaveMetadata(r.Context(), videoID)
	if err != nil {
		h.logger.Error("Failed to get metadata",
			zap.String("videoID", videoID),
			zap.Error(err),
		)

		failedMetadata, storeErr := h.storeFailedSubtitle(r.Context(), videoID, url, err.Error())
		if storeErr != nil {
			http.Error(w, "Failed to get metadata", http.StatusInternalServerError)
			return
		}

		utils.RespondJSON(w, http.StatusOK, failedMetadata)

		return
	}

	// Parse optional query parameters for auto-summary control
	var (
		templateID *int64
		language   *string
	)

	skipSummary := false

	if templateIDStr := r.URL.Query().Get("template_id"); templateIDStr != "" {
		var tid int64
		if _, err := fmt.Sscanf(templateIDStr, "%d", &tid); err == nil && tid > 0 {
			templateID = &tid
		}
	}

	if lang := r.URL.Query().Get("language"); lang != "" {
		language = &lang
	}

	if skipSummaryStr := r.URL.Query().Get("skip_summary"); skipSummaryStr == "true" || skipSummaryStr == "1" {
		skipSummary = true
	}

	// Submit task to worker pool in parallel.
	// Use context.Background() — r.Context() is cancelled once the HTTP response is sent.
	// On failure, mark the subtitle record as failed so it does not remain in "pending" forever.
	go func() {
		if err := h.taskSvc.SubmitSubtitleFetch(context.Background(), videoID, templateID, language, skipSummary); err != nil {
			h.logger.Error("Failed to submit subtitle fetch task, marking record as failed",
				zap.String("videoID", videoID),
				zap.Error(err),
			)

			if _, saveErr := h.subSvc.SaveFailedSubtitle(context.Background(), videoID, url, err.Error(), "task_submission_failed"); saveErr != nil {
				h.logger.Error("Failed to mark subtitle as failed after task submission error",
					zap.String("videoID", videoID),
					zap.Error(saveErr),
				)
			}
		}
	}()

	// Add status to metadata
	metadata.Status = &model.SubtitleStatus{
		State:    "downloading",
		Progress: 0,
	}

	// Return metadata
	utils.RespondJSON(w, http.StatusOK, metadata)
}

// BulkFetchItem represents a single item in a bulk fetch request.
type BulkFetchItem struct {
	URL         string  `json:"url" example:"https://www.youtube.com/watch?v=dQw4w9WgXcQ"`
	TemplateID  *int64  `json:"template_id,omitempty" example:"1"`
	Language    *string `json:"language,omitempty" example:"en"`
	SkipSummary *bool   `json:"skip_summary,omitempty" example:"false"`
}

// BulkFetchRequest is the request body for a bulk subtitle fetch operation.
type BulkFetchRequest struct {
	Items          []BulkFetchItem `json:"items"`
	MaxConcurrency int             `json:"max_concurrency,omitempty" example:"3"`
	DelayMs        int             `json:"delay_ms,omitempty" example:"200"`
}

// BulkFetchResult holds the outcome for a single item in a bulk fetch operation.
type BulkFetchResult struct {
	URL      string                  `json:"url" example:"https://www.youtube.com/watch?v=dQw4w9WgXcQ"`
	VideoID  string                  `json:"video_id,omitempty" example:"dQw4w9WgXcQ"`
	Status   string                  `json:"status" example:"queued"`
	Error    string                  `json:"error,omitempty" example:"invalid YouTube URL"`
	Metadata *model.SubtitleMetadata `json:"metadata,omitempty"`
}

// BulkFetchResponse is the response for a bulk subtitle fetch request.
type BulkFetchResponse struct {
	Results    []BulkFetchResult `json:"results"`
	Added      int               `json:"added"`
	Errors     int               `json:"errors"`
	FailedURLs []string          `json:"failed_urls,omitempty"`
}

// BulkFetchHandler handles POST /api/v1/subtitles/bulk
// @Summary Bulk fetch subtitles
// @Description Fetch multiple subtitles with concurrency and delay controls
// @Tags subtitles
// @Accept json
// @Produce json
// @Param request body BulkFetchRequest true "Bulk fetch request" example("{\"items\":[{\"url\":\"https://www.youtube.com/watch?v=dQw4w9WgXcQ\",\"template_id\":1,\"language\":\"en\",\"skip_summary\":false}],\"max_concurrency\":3,\"delay_ms\":200}")
// @Success 200 {object} BulkFetchResponse "Bulk fetch results"
// @Failure 400 {object} model.ErrorResponse "Invalid request"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Router /subtitles/bulk [post]
func (h *SubtitleHandler) BulkFetchHandler(w http.ResponseWriter, r *http.Request) {
	var req BulkFetchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "items is required", http.StatusBadRequest)
		return
	}

	if len(req.Items) > bulkMaxItems {
		http.Error(w, fmt.Sprintf("too many items (max %d)", bulkMaxItems), http.StatusBadRequest)
		return
	}

	key := bulkLimiterKey(r)
	if allowed, resetAt, remaining := h.bulkLimiter.allow(key, len(req.Items)); !allowed {
		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", h.bulkLimit))
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		w.Header().Set("X-RateLimit-Reset", resetAt.Format(time.RFC3339))
		http.Error(w, fmt.Sprintf("bulk limit reached (max %d subtitles per hour)", h.bulkLimit), http.StatusTooManyRequests)

		return
	}

	maxConcurrency := req.MaxConcurrency
	if maxConcurrency <= 0 {
		maxConcurrency = bulkDefaultConcurrency
	}

	if maxConcurrency > bulkMaxConcurrency {
		maxConcurrency = bulkMaxConcurrency
	}

	delay := time.Duration(req.DelayMs) * time.Millisecond
	if delay < 0 {
		delay = 0
	}

	results := make([]BulkFetchResult, len(req.Items))
	sema := make(chan struct{}, maxConcurrency)

	var wg sync.WaitGroup

	var ticker *time.Ticker
	if delay > 0 {
		ticker = time.NewTicker(delay)
		defer ticker.Stop()
	}

	for i, item := range req.Items {
		if ticker != nil {
			select {
			case <-r.Context().Done():
				http.Error(w, "request cancelled", http.StatusRequestTimeout)
				return
			case <-ticker.C:
			}
		}

		sema <- struct{}{}

		wg.Add(1)

		go func(idx int, entry BulkFetchItem) {
			defer wg.Done()
			defer func() { <-sema }()

			results[idx] = h.processBulkFetchItem(r.Context(), entry)
		}(i, item)
	}

	wg.Wait()

	added := 0
	errorsCount := 0
	failedURLs := make([]string, 0)

	for _, result := range results {
		if result.Status == "error" {
			errorsCount++

			if result.URL != "" {
				failedURLs = append(failedURLs, result.URL)
			}

			continue
		}

		added++
	}

	utils.RespondJSON(w, http.StatusOK, BulkFetchResponse{
		Results:    results,
		Added:      added,
		Errors:     errorsCount,
		FailedURLs: failedURLs,
	})
}

func bulkLimiterKey(r *http.Request) string {
	if user := middleware.GetUserFromContext(r.Context()); user != nil {
		return fmt.Sprintf("user:%d", user.ID)
	}

	return fmt.Sprintf("ip:%s", clientIP(r))
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}

func (h *SubtitleHandler) processBulkFetchItem(ctx context.Context, item BulkFetchItem) BulkFetchResult {
	result := BulkFetchResult{
		URL:    item.URL,
		Status: "error",
	}

	if strings.TrimSpace(item.URL) == "" {
		result.Error = "url is required"
		h.storeFailedBulkItem(ctx, item, h.syntheticVideoID(""), result.Error)

		return result
	}

	decodedURL, err := url.QueryUnescape(item.URL)
	if err != nil {
		result.Error = "invalid url encoding"
		h.storeFailedBulkItem(ctx, item, h.syntheticVideoID(item.URL), result.Error)

		return result
	}

	videoID, err := utils.ExtractVideoID(decodedURL)
	if err != nil {
		result.Error = "invalid YouTube URL"
		h.storeFailedBulkItem(ctx, item, h.syntheticVideoID(item.URL), result.Error)

		return result
	}

	exists, err := h.subtitlesExist(ctx, videoID)
	if err != nil {
		h.logger.Error("Failed to check existing subtitles",
			zap.String("videoID", videoID),
			zap.Error(err),
		)
	}

	if exists {
		metadata, err := h.subSvc.GetSubtitleMetadata(ctx, videoID)
		if err != nil {
			h.logger.Error("Failed to get existing metadata",
				zap.String("videoID", videoID),
				zap.Error(err),
			)
			result.Error = "failed to load existing metadata"

			return result
		}

		metadata.Status = &model.SubtitleStatus{
			State:    "completed",
			Progress: 100,
		}

		result.VideoID = videoID
		result.Status = "exists"
		result.Metadata = metadata

		return result
	}

	metadata, err := h.subSvc.FetchAndSaveMetadata(ctx, videoID)
	if err != nil {
		h.logger.Error("Failed to get metadata",
			zap.String("videoID", videoID),
			zap.Error(err),
		)
		result.Error = "failed to get metadata"
		h.storeFailedBulkItem(ctx, item, videoID, result.Error)

		return result
	}

	skipSummary := false
	if item.SkipSummary != nil {
		skipSummary = *item.SkipSummary
	}

	if err := h.taskSvc.SubmitSubtitleFetch(ctx, videoID, item.TemplateID, item.Language, skipSummary); err != nil {
		h.logger.Error("Failed to submit task",
			zap.String("videoID", videoID),
			zap.Error(err),
		)
		result.Error = "failed to submit task"
		h.storeFailedBulkItem(ctx, item, videoID, result.Error)

		return result
	}

	metadata.Status = &model.SubtitleStatus{
		State:    "downloading",
		Progress: 0,
	}

	result.VideoID = videoID
	result.Status = "queued"
	result.Metadata = metadata

	return result
}

func (h *SubtitleHandler) storeFailedBulkItem(ctx context.Context, item BulkFetchItem, videoID string, errorMsg string) {
	if videoID == "" {
		videoID = h.syntheticVideoID(item.URL)
	}

	if _, err := h.storeFailedSubtitle(ctx, videoID, item.URL, errorMsg); err != nil {
		h.logger.Error("Failed to store failed bulk item",
			zap.String("videoID", videoID),
			zap.String("url", item.URL),
			zap.Error(err),
		)
	}
}

func (h *SubtitleHandler) storeFailedSubtitle(ctx context.Context, videoID string, urlValue string, errorMsg string) (*model.SubtitleMetadata, error) {
	return h.storeFailedSubtitleWithType(ctx, videoID, urlValue, errorMsg, "")
}

func (h *SubtitleHandler) storeFailedSubtitleWithType(ctx context.Context, videoID string, urlValue string, errorMsg string, errorType string) (*model.SubtitleMetadata, error) {
	if videoID == "" {
		videoID = h.syntheticVideoID(urlValue)
	}

	return h.subSvc.SaveFailedSubtitle(ctx, videoID, urlValue, errorMsg, errorType)
}

func (h *SubtitleHandler) syntheticVideoID(urlValue string) string {
	if strings.TrimSpace(urlValue) == "" {
		return fmt.Sprintf("invalid_%d", time.Now().UnixNano())
	}

	sum := sha1.Sum([]byte(urlValue))

	return "invalid_" + hex.EncodeToString(sum[:6])
}

func (h *SubtitleHandler) subtitlesExist(ctx context.Context, videoID string) (bool, error) {
	return h.subSvc.SubtitlesExist(ctx, videoID)
}

// MetadataHandler handles GET /api/v1/metadata/{videoID}
func (h *SubtitleHandler) MetadataHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	metadata, err := h.subSvc.GetSubtitleMetadata(r.Context(), videoID)
	if err != nil {
		h.logger.Error("Failed to get metadata",
			zap.String("videoID", videoID),
			zap.Error(err),
		)
		http.Error(w, "Failed to get metadata", http.StatusInternalServerError)

		return
	}

	utils.RespondJSON(w, http.StatusOK, metadata)
}

// ViewSummaryHandler handles GET /api/v1/view/{videoID}/summary
// @Summary View summary content
// @Description Get the content of a summary file
// @Tags subtitles
// @Accept json
// @Produce json
// @Param videoID path string true "Video ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /view/{videoID}/summary [get]
func (h *SubtitleHandler) ViewSummaryHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	content, err := h.subSvc.GetContent(r.Context(), videoID, "summary_common.txt")
	if err != nil {
		h.logger.Error("failed to get summary content",
			zap.String("video_id", videoID),
			zap.Error(err))
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, http.StatusText(statusCode), statusCode)

		return
	}

	response := map[string]string{
		"summary": string(content),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// ViewHandler handles GET /api/v1/view/{videoID}/{filename}
// @Summary View subtitle content
// @Description Get the content of a subtitle file
// @Tags subtitles
// @Accept json
// @Produce text/plain
// @Param videoID path string true "Video ID"
// @Param filename path string true "Subtitle filename"
// @Success 200 {string} string
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /view/{videoID}/{filename} [get]
func (h *SubtitleHandler) ViewHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	format := chi.URLParam(r, "filename")

	if videoID == "" || format == "" {
		http.Error(w, "Missing video ID or filename", http.StatusBadRequest)
		return
	}

	filename := fmt.Sprintf("subtitle.%s", format)

	if absPath, ok := h.subSvc.GetAbsolutePath(videoID, filename); ok {
		http.ServeFile(w, r, absPath)
		return
	}

	// Fallback: legacy behavior (in case storage is not local)
	content, err := h.subSvc.GetContent(r.Context(), videoID, filename)
	if err != nil {
		h.logger.Error("failed to get content",
			zap.String("video_id", videoID),
			zap.String("filename", filename),
			zap.Error(err))
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, http.StatusText(statusCode), statusCode)

		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write(content)
}

// RetryResponse represents the response from subtitle retry endpoint
type RetryResponse struct {
	VideoID string `json:"videoId"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// RetryHandler handles POST /api/v1/subtitles/{videoID}/retry
// @Summary Retry failed subtitle download
// @Description Resets a failed subtitle to pending status and resubmits it for download
// @Tags subtitles
// @Accept json
// @Produce json
// @Param videoID path string true "Video ID"
// @Success 202 {object} RetryResponse "Retry task submitted"
// @Failure 400 {object} model.ErrorResponse "Cannot retry non-failed subtitle"
// @Failure 404 {object} model.ErrorResponse "Subtitle not found"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /subtitles/{videoID}/retry [post]
func (h *SubtitleHandler) RetryHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	// Reset the subtitle status to pending
	subtitle, err := h.subSvc.RetrySubtitle(r.Context(), videoID)
	if err != nil {
		h.logger.Error("failed to retry subtitle",
			zap.String("video_id", videoID),
			zap.Error(err),
		)

		// Check if it's a "cannot retry" error (bad request)
		if strings.Contains(err.Error(), "cannot retry") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Check if it's a not found error
		if apperrors.IsNotFound(err) {
			http.Error(w, "Subtitle not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Failed to retry subtitle", http.StatusInternalServerError)

		return
	}

	// Submit task to worker pool with high priority
	if err := h.taskSvc.SubmitSubtitleFetch(r.Context(), videoID, nil, nil, false); err != nil {
		h.logger.Error("failed to submit retry task",
			zap.String("video_id", videoID),
			zap.Error(err),
		)
		http.Error(w, "Failed to queue retry task", http.StatusInternalServerError)

		return
	}

	h.logger.Info("subtitle retry task submitted",
		zap.String("video_id", videoID),
		zap.Int64("subtitle_id", subtitle.ID),
	)

	response := RetryResponse{
		VideoID: videoID,
		Status:  "pending",
		Message: "Subtitle retry task submitted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(response)
}

// VideoActionableStatus describes what actions can be taken on a video
type VideoActionableStatus struct {
	VideoID           string `json:"videoId"`
	Title             string `json:"title"`
	Status            string `json:"status"`
	Error             string `json:"error,omitempty"`
	ErrorType         string `json:"errorType,omitempty"`
	IsTerminal        bool   `json:"isTerminal"`
	IsRetryable       bool   `json:"isRetryable"`
	RecommendedAction string `json:"recommendedAction"` // "retry", "delete", "wait", "manual"
	UserMessage       string `json:"userMessage"`
}

// FailedVideosResponse contains information about all failed videos
type FailedVideosResponse struct {
	TotalFailed    int                     `json:"totalFailed"`
	TerminalCount  int                     `json:"terminalCount"`
	RetryableCount int                     `json:"retryableCount"`
	Videos         []VideoActionableStatus `json:"videos"`
}

// GetFailedVideosHandler returns status information for all failed videos
// @Summary Get failed videos with actionable status
// @Description Returns list of failed videos with classification (terminal vs retryable)
// @Tags subtitles
// @Produce json
// @Success 200 {object} FailedVideosResponse
// @Router /subtitles/failed [get]
func (h *SubtitleHandler) GetFailedVideosHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get all failed subtitles
	subtitles, err := h.repo.GetFailedSubtitles(ctx)
	if err != nil {
		h.logger.Error("failed to get failed subtitles", zap.Error(err))
		http.Error(w, "Failed to retrieve failed videos", http.StatusInternalServerError)

		return
	}

	response := FailedVideosResponse{
		TotalFailed: len(subtitles),
		Videos:      make([]VideoActionableStatus, 0, len(subtitles)),
	}

	for _, sub := range subtitles {
		classification := apperrors.ClassifyErrorString(sub.Error)

		status := VideoActionableStatus{
			VideoID:           sub.VideoID,
			Title:             sub.Title,
			Status:            sub.GetStatus(),
			Error:             sub.Error,
			ErrorType:         classification.TechnicalReason,
			IsTerminal:        classification.IsTerminal,
			IsRetryable:       classification.IsRetryable,
			RecommendedAction: string(classification.RecommendedAction),
			UserMessage:       classification.UserMessage,
		}

		response.Videos = append(response.Videos, status)

		if classification.IsTerminal {
			response.TerminalCount++
		} else if classification.IsRetryable {
			response.RetryableCount++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// GetVideoStatusHandler returns actionable status for a specific video
// @Summary Get video actionable status
// @Description Returns classification and recommended action for a specific video
// @Tags subtitles
// @Param videoID path string true "Video ID"
// @Produce json
// @Success 200 {object} VideoActionableStatus
// @Router /subtitles/{videoID}/status [get]
func (h *SubtitleHandler) GetVideoStatusHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	subtitle, err := h.repo.GetSubtitle(r.Context(), videoID)
	if err != nil {
		if apperrors.IsNotFound(err) {
			http.Error(w, "Video not found", http.StatusNotFound)
			return
		}

		h.logger.Error("failed to get subtitle", zap.String("video_id", videoID), zap.Error(err))
		http.Error(w, "Failed to get video status", http.StatusInternalServerError)

		return
	}

	classification := apperrors.ClassifyErrorString(subtitle.Error)

	status := VideoActionableStatus{
		VideoID:           subtitle.VideoID,
		Title:             subtitle.Title,
		Status:            subtitle.GetStatus(),
		Error:             subtitle.Error,
		ErrorType:         classification.TechnicalReason,
		IsTerminal:        classification.IsTerminal,
		IsRetryable:       classification.IsRetryable,
		RecommendedAction: string(classification.RecommendedAction),
		UserMessage:       classification.UserMessage,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(status)
}
