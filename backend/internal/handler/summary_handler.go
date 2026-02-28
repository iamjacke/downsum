package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// SummaryHandler handles summary-related HTTP requests
type SummaryHandler struct {
	summarySvc    *service.SummaryService
	pool          *worker.Pool
	storageSvc    storage.Storage
	logger        *zap.Logger
	retryPriority string // "normal", "high", or "adaptive"
}

// NewSummaryHandler creates a new SummaryHandler instance
func NewSummaryHandler(summarySvc *service.SummaryService, pool *worker.Pool, storageSvc storage.Storage, logger *zap.Logger) *SummaryHandler {
	return &SummaryHandler{
		summarySvc:    summarySvc,
		pool:          pool,
		storageSvc:    storageSvc,
		logger:        logger,
		retryPriority: "normal", // Default to normal priority
	}
}

// SetRetryPriority sets the priority mode for retry tasks
// Options: "normal" (default), "high", "adaptive"
// Adaptive mode uses lower priority for tasks that have failed multiple times
func (h *SummaryHandler) SetRetryPriority(priority string) {
	h.retryPriority = priority
}

// RegisterRoutes registers the summary routes
func (h *SummaryHandler) RegisterRoutes(r chi.Router) {
	r.Route("/summaries", func(r chi.Router) {
		r.Post("/create", h.CreateSummary)               // Create and queue summary
		r.Get("/{id}", h.Handle)                         // Get summary by ID
		r.Get("/{id}/status", h.GetSummaryStatus)        // Get summary status
		r.Get("/{id}/content", h.GetSummaryContent)      // Get summary content
		r.Get("/{id}/stream", h.StreamSummary)           // Stream summary via SSE
		r.Post("/{id}/retry", h.RetrySummary)            // Retry failed summary
		r.Get("/subtitle/{subtitleID}", h.ListSummaries) // List summaries for subtitle
		r.Delete("/{id}", h.DeleteSummary)               // Delete summary
		r.Post("/{id}/regenerate", h.RegenerateSummary)  // Regenerate summary
	})
}

// Handle gets the summary for a subtitle.
// @Summary Get summary
// @Description Get summary for a subtitle
// @Tags subtitles
// @Accept json
// @Produce json
// @Param id path string true "Subtitle ID"
// @Param include_content query bool false "Include summary content in response"
// @Success 200 {object} model.Summary
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /summary/{id} [get]
func (h *SummaryHandler) Handle(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "id")
	if summaryID == "" {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	summary, err := h.summarySvc.GetSummary(r.Context(), summaryID)
	if err != nil {
		h.logger.Error("failed to get summary",
			zap.String("videoID", summaryID),
			zap.Error(err),
		)
		http.Error(w, "Failed to get summary", http.StatusInternalServerError)

		return
	}

	if summary == nil {
		http.Error(w, "Summary not found", http.StatusNotFound)
		return
	}

	if includeContent(r) {
		if summary.Status == "completed" && summary.StoragePath != "" {
			contentBytes, err := h.storageSvc.Get(r.Context(), summary.StoragePath)
			if err != nil {
				h.logger.Error("failed to load summary content",
					zap.String("id", summaryID),
					zap.String("storage_path", summary.StoragePath),
					zap.Error(err))
				http.Error(w, "Failed to load summary content", http.StatusInternalServerError)

				return
			}

			summary.Content = string(contentBytes)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(summary)
}

// ListSummaries handles GET /api/summaries/subtitle/{subtitleID}
// @Summary List all summaries for a subtitle
// @Description Returns all summaries (different templates/languages/revisions) for a given subtitle
// @Tags summaries
// @Accept json
// @Produce json
// @Param subtitleID path int true "Subtitle ID"
// @Param include_content query bool false "Include summary content in response"
// @Success 200 {array} model.Summary "List of summaries"
// @Failure 400 {object} model.ErrorResponse "Invalid subtitle ID"
// @Failure 500 {object} model.ErrorResponse "Failed to list summaries"
// @Router /summaries/subtitle/{subtitleID} [get]
func (h *SummaryHandler) ListSummaries(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")

	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid subtitle ID", http.StatusBadRequest)
		return
	}

	summaries, err := h.summarySvc.ListSummariesBySubtitle(r.Context(), subtitleID)
	if err != nil {
		h.logger.Error("failed to list summaries",
			zap.Int64("subtitle_id", subtitleID),
			zap.Error(err))
		http.Error(w, "Failed to list summaries", http.StatusInternalServerError)

		return
	}

	// Ensure no NULL values in the response
	for _, summary := range summaries {
		if summary.Error == "" {
			summary.Error = "" // Ensure empty string instead of NULL
		}
	}

	if includeContent(r) {
		for _, summary := range summaries {
			if summary.Status != "completed" || summary.StoragePath == "" {
				continue
			}

			contentBytes, err := h.storageSvc.Get(r.Context(), summary.StoragePath)
			if err != nil {
				h.logger.Error("failed to load summary content",
					zap.String("id", summary.ID),
					zap.String("storage_path", summary.StoragePath),
					zap.Error(err))
				http.Error(w, "Failed to load summary content", http.StatusInternalServerError)

				return
			}

			summary.Content = string(contentBytes)
		}
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(summaries); err != nil {
		h.logger.Error("failed to encode summaries",
			zap.Int64("subtitle_id", subtitleID),
			zap.Error(err))
		http.Error(w, "Failed to encode summaries", http.StatusInternalServerError)

		return
	}
}

// DeleteSummary handles DELETE /api/summaries/{id}
func (h *SummaryHandler) DeleteSummary(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "id")
	if summaryID == "" {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	if err := h.summarySvc.DeleteSummary(r.Context(), summaryID); err != nil {
		h.logger.Error("failed to delete summary",
			zap.String("id", summaryID),
			zap.Error(err))
		http.Error(w, "Failed to delete summary", http.StatusInternalServerError)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RegenerateSummary handles POST /api/summaries/{id}/regenerate
func (h *SummaryHandler) RegenerateSummary(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "id")
	if summaryID == "" {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	summary, err := h.summarySvc.RegenerateSummary(r.Context(), summaryID)
	if err != nil {
		h.logger.Error("failed to regenerate summary",
			zap.String("id", summaryID),
			zap.Error(err))
		http.Error(w, "Failed to regenerate summary: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(summary)
}

// RetrySummary handles POST /api/summaries/{id}/retry
// @Summary Retry a failed summary
// @Description Resets a failed summary back to pending status and queues it for reprocessing
// @Tags summaries
// @Accept json
// @Produce json
// @Param id path string true "Summary ID"
// @Success 200 {object} CreateSummaryResponse "Summary queued for retry"
// @Failure 400 {object} model.ErrorResponse "Invalid summary ID or summary not in failed state"
// @Failure 404 {object} model.ErrorResponse "Summary not found"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Router /summaries/{id}/retry [post]
func (h *SummaryHandler) RetrySummary(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "id")
	if summaryID == "" {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	// Reset the summary status to pending
	summary, err := h.summarySvc.RetrySummary(r.Context(), summaryID)
	if err != nil {
		h.logger.Error("failed to retry summary",
			zap.String("id", summaryID),
			zap.Error(err))

		// Check if it's a bad request (not failed status) or not found
		if err.Error() != "" && (err.Error()[0:6] == "cannot" || err.Error()[0:6] == "failed") {
			http.Error(w, err.Error(), http.StatusBadRequest)

			return
		}

		http.Error(w, "Failed to retry summary: "+err.Error(), http.StatusInternalServerError)

		return
	}

	// Submit task to worker pool with configurable priority
	task := worker.NewSummaryTask(
		summary.ID,
		summary.SubtitleID,
		summary.PromptTemplateID,
		summary.Language,
	)

	// Set priority based on configuration
	priorityMsg := "normal"

	switch h.retryPriority {
	case "high":
		task.Priority = worker.PriorityHigh
		priorityMsg = "high"
	case "adaptive":
		// Use lower priority for tasks that have been retried multiple times
		// Check retry count from summary if available (assumes RetryCount field exists)
		if summary.RevisionNumber > 2 {
			task.Priority = worker.PriorityLow
			priorityMsg = "low (adaptive)"
		} else {
			task.Priority = worker.PriorityNormal
			priorityMsg = "normal (adaptive)"
		}
	default:
		task.Priority = worker.PriorityNormal
	}

	if err := h.pool.SubmitTask(task); err != nil {
		h.logger.Error("failed to submit retry task",
			zap.String("summary_id", summaryID),
			zap.Error(err))
		http.Error(w, "Failed to queue retry task: "+err.Error(), http.StatusInternalServerError)

		return
	}

	h.logger.Info("summary retry queued",
		zap.String("summary_id", summaryID),
		zap.String("task_id", task.ID),
		zap.String("priority", priorityMsg),
	)

	// Return 202 Accepted with summary ID
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(CreateSummaryResponse{
		SummaryID: summary.ID,
		Status:    "pending",
		Cached:    false,
		Message:   "Summary retry task submitted with " + priorityMsg + " priority",
	})
}

// CreateSummaryRequest represents the request body for creating a summary
type CreateSummaryRequest struct {
	SubtitleID int64  `json:"subtitle_id"`
	TemplateID int64  `json:"template_id,omitempty"`
	Language   string `json:"language,omitempty"`
	Provider   string `json:"provider,omitempty"`
	Model      string `json:"model,omitempty"`
}

// CreateSummaryResponse represents the response for creating a summary
type CreateSummaryResponse struct {
	SummaryID string `json:"summary_id"`
	Status    string `json:"status"`
	Cached    bool   `json:"cached"`
	Message   string `json:"message,omitempty"`
}

// CreateSummary handles POST /api/v1/summaries/create
// @Summary Create or retrieve cached summary
// @Description Creates a new summary task or returns existing cached summary. Summary is processed asynchronously by worker pool.
// @Tags summaries
// @Accept json
// @Produce json
// @Param request body CreateSummaryRequest true "Summary creation request"
// @Success 200 {object} CreateSummaryResponse "Summary already exists (cached)"
// @Success 202 {object} CreateSummaryResponse "Summary task queued for processing"
// @Failure 400 {object} model.ErrorResponse "Invalid request"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Router /summaries/create [post]
func (h *SummaryHandler) CreateSummary(w http.ResponseWriter, r *http.Request) {
	var req CreateSummaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.SubtitleID == 0 {
		http.Error(w, "subtitle_id is required", http.StatusBadRequest)
		return
	}

	// Set defaults
	if req.TemplateID == 0 {
		req.TemplateID = 1 // default template
	}

	if req.Language == "" {
		req.Language = "en"
	}

	// Check cache
	summary, cached, err := h.summarySvc.GetOrCreateSummary(
		r.Context(),
		req.SubtitleID,
		req.TemplateID,
		req.Language,
	)
	if err != nil {
		h.logger.Error("failed to get or create summary",
			zap.Int64("subtitle_id", req.SubtitleID),
			zap.Error(err))
		http.Error(w, "Failed to create summary: "+err.Error(), http.StatusInternalServerError)

		return
	}

	// If cached and completed, return immediately
	if cached {
		h.logger.Info("returning cached summary",
			zap.String("summary_id", summary.ID),
			zap.Int64("subtitle_id", req.SubtitleID),
		)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(CreateSummaryResponse{
			SummaryID: summary.ID,
			Status:    summary.Status,
			Cached:    true,
			Message:   "Summary already exists and is completed",
		})

		return
	}

	// Submit task to worker pool
	var task *worker.Task
	if req.Provider != "" && req.Model != "" {
		task = worker.NewSummaryTaskWithProvider(
			summary.ID,
			req.SubtitleID,
			req.TemplateID,
			req.Language,
			req.Provider,
			req.Model,
		)
	} else {
		task = worker.NewSummaryTask(
			summary.ID,
			req.SubtitleID,
			req.TemplateID,
			req.Language,
		)
	}

	_ = h.pool.SubmitTask(task)

	h.logger.Info("summary task submitted",
		zap.String("summary_id", summary.ID),
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("task_id", task.ID),
	)

	// Return 202 Accepted with summary ID
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(CreateSummaryResponse{
		SummaryID: summary.ID,
		Status:    "pending",
		Cached:    false,
		Message:   "Summary generation task submitted",
	})
}

// SummaryStatusResponse represents the status of a summary
type SummaryStatusResponse struct {
	SummaryID      string  `json:"summary_id"`
	Status         string  `json:"status"`
	TokenCount     int32   `json:"token_count,omitempty"`
	Cost           float64 `json:"cost,omitempty"`
	ProcessingTime int32   `json:"processing_time_ms,omitempty"`
	Error          string  `json:"error,omitempty"`
	Provider       string  `json:"provider,omitempty"`
	Model          string  `json:"model,omitempty"`
}

// GetSummaryStatus handles GET /api/v1/summaries/{id}/status
// @Summary Get summary processing status
// @Description Returns current processing status of a summary task (pending/processing/completed/failed)
// @Tags summaries
// @Accept json
// @Produce json
// @Param id path int true "Summary ID"
// @Success 200 {object} SummaryStatusResponse "Summary status with metadata"
// @Failure 400 {object} model.ErrorResponse "Invalid summary ID"
// @Failure 404 {object} model.ErrorResponse "Summary not found"
// @Router /summaries/{id}/status [get]
func (h *SummaryHandler) GetSummaryStatus(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "id")
	if summaryID == "" {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	summary, err := h.summarySvc.GetSummary(r.Context(), summaryID)
	if err != nil {
		h.logger.Error("failed to get summary",
			zap.String("id", summaryID),
			zap.Error(err))
		http.Error(w, "Failed to get summary: "+err.Error(), http.StatusNotFound)

		return
	}

	response := SummaryStatusResponse{
		SummaryID:      summary.ID,
		Status:         summary.Status,
		TokenCount:     summary.TokenCount,
		Cost:           summary.Cost,
		ProcessingTime: summary.ProcessingTime,
		Error:          model.SanitizeSummaryErrorMessage(summary.Error),
		Provider:       summary.Provider,
		Model:          summary.Model,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// SummaryContentResponse represents the content of a summary
type SummaryContentResponse struct {
	SummaryID string                 `json:"summary_id"`
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// GetSummaryContent handles GET /api/v1/summaries/{id}/content
// @Summary Get summary content
// @Description Returns the actual summary text content. Only available when status is 'completed'.
// @Tags summaries
// @Accept json
// @Produce json
// @Param id path int true "Summary ID"
// @Success 200 {object} SummaryContentResponse "Summary content and metadata"
// @Success 202 {string} string "Summary not ready yet (status: pending/processing)"
// @Failure 400 {object} model.ErrorResponse "Invalid summary ID"
// @Failure 404 {object} model.ErrorResponse "Summary not found"
// @Failure 500 {object} model.ErrorResponse "Failed to load content"
// @Router /summaries/{id}/content [get]
func (h *SummaryHandler) GetSummaryContent(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "id")
	if summaryID == "" {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	summary, err := h.summarySvc.GetSummary(r.Context(), summaryID)
	if err != nil {
		h.logger.Error("failed to get summary",
			zap.String("id", summaryID),
			zap.Error(err))
		http.Error(w, "Failed to get summary: "+err.Error(), http.StatusNotFound)

		return
	}

	// Check if summary is completed
	if summary.Status != "completed" {
		http.Error(w, "Summary is not ready yet. Status: "+summary.Status, http.StatusAccepted)
		return
	}

	// Load content from storage
	contentBytes, err := h.storageSvc.Get(r.Context(), summary.StoragePath)
	if err != nil {
		h.logger.Error("failed to load summary content",
			zap.String("id", summaryID),
			zap.String("storage_path", summary.StoragePath),
			zap.Error(err))
		http.Error(w, "Failed to load summary content: "+err.Error(), http.StatusInternalServerError)

		return
	}

	response := SummaryContentResponse{
		SummaryID: summary.ID,
		Content:   string(contentBytes),
		Metadata: map[string]interface{}{
			"language":        summary.Language,
			"token_count":     summary.TokenCount,
			"cost":            summary.Cost,
			"processing_time": summary.ProcessingTime,
			"provider":        summary.Provider,
			"model":           summary.Model,
			"revision_number": summary.RevisionNumber,
			"template_id":     summary.PromptTemplateID,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// streamingTimeout is the maximum duration for a streaming summary request
const summaryStreamTimeout = 10 * time.Minute

// StreamSummary handles GET /api/v1/summaries/{id}/stream
// Streams the summary content via Server-Sent Events (SSE) as it's generated.
// If the summary is already completed, sends the full content as a single event.
// If pending/processing, starts generation inline and streams tokens in real-time.
func (h *SummaryHandler) StreamSummary(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "id")
	if summaryID == "" {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	summary, err := h.summarySvc.GetSummary(r.Context(), summaryID)
	if err != nil {
		h.logger.Error("failed to get summary", zap.String("id", summaryID), zap.Error(err))
		http.Error(w, "Summary not found", http.StatusNotFound)

		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)

		return
	}

	// If already completed, send full content and done
	if summary.Status == "completed" && summary.StoragePath != "" {
		h.streamCompleted(w, r, flusher, summary, summaryID)

		return
	}

	// If failed, send error
	if summary.Status == "failed" {
		data, _ := json.Marshal(map[string]string{"type": "error", "error": model.SanitizeSummaryErrorMessage(summary.Error)})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", data)

		flusher.Flush()

		return
	}

	// Start streaming generation
	ctx, cancel := context.WithTimeout(r.Context(), summaryStreamTimeout)
	defer cancel()

	h.logger.Info("starting streaming summary generation",
		zap.String("summary_id", summaryID),
		zap.Int64("subtitle_id", summary.SubtitleID),
	)

	streamErr := h.summarySvc.RunSummaryGenerationStream(
		ctx,
		summaryID,
		summary.SubtitleID,
		summary.PromptTemplateID,
		summary.Language,
		func(content string) {
			data, marshalErr := json.Marshal(map[string]string{"type": "chunk", "content": content})
			if marshalErr != nil {
				return
			}

			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)

			flusher.Flush()
		},
	)
	if streamErr != nil {
		h.logger.Error("streaming summary generation failed",
			zap.String("summary_id", summaryID),
			zap.Error(streamErr),
		)

		errData, _ := json.Marshal(map[string]string{"type": "error", "error": streamErr.Error()})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", errData)

		flusher.Flush()

		return
	}

	// Send done
	h.writeSSEDone(w, flusher, summaryID)
}

func (h *SummaryHandler) streamCompleted(w http.ResponseWriter, r *http.Request, flusher http.Flusher, summary *model.Summary, summaryID string) {
	contentBytes, loadErr := h.storageSvc.Get(r.Context(), summary.StoragePath)
	if loadErr != nil {
		data, _ := json.Marshal(map[string]string{"type": "error", "error": "Failed to load content"})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", data)

		flusher.Flush()

		return
	}

	data, _ := json.Marshal(map[string]string{"type": "chunk", "content": string(contentBytes)})
	_, _ = fmt.Fprintf(w, "data: %s\n\n", data)

	flusher.Flush()

	h.writeSSEDone(w, flusher, summaryID)
}

func (h *SummaryHandler) writeSSEDone(w http.ResponseWriter, flusher http.Flusher, summaryID string) {
	doneData, _ := json.Marshal(map[string]string{"type": "done", "summary_id": summaryID})
	_, _ = fmt.Fprintf(w, "data: %s\n\n", doneData)

	flusher.Flush()

	_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")

	flusher.Flush()
}

func includeContent(r *http.Request) bool {
	raw := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("include_content")))
	return raw == "1" || raw == "true" || raw == "yes"
}
