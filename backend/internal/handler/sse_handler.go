package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// SSEHandler handles Server-Sent Events for streaming AI responses
type SSEHandler struct {
	ragSvc         *service.RAGSummaryService
	logger         *zap.Logger
	allowedOrigins []string
}

// NewSSEHandler creates a new SSE handler
func NewSSEHandler(ragSvc *service.RAGSummaryService, logger *zap.Logger) *SSEHandler {
	return &SSEHandler{
		ragSvc:         ragSvc,
		logger:         logger,
		allowedOrigins: getDefaultAllowedOrigins(),
	}
}

// NewSSEHandlerWithOrigins creates a new SSE handler with explicit allowed origins
func NewSSEHandlerWithOrigins(ragSvc *service.RAGSummaryService, logger *zap.Logger, allowedOrigins []string) *SSEHandler {
	return &SSEHandler{
		ragSvc:         ragSvc,
		logger:         logger,
		allowedOrigins: allowedOrigins,
	}
}

// getDefaultAllowedOrigins returns default allowed origins based on environment
func getDefaultAllowedOrigins() []string {
	env := os.Getenv("APP_ENV")
	if env == "production" || env == "PROD" {
		// In production, return empty - origins must be explicitly configured
		return []string{}
	}
	// Development defaults
	return []string{
		"http://localhost:3000",
		"http://localhost:5173",
		"http://localhost:8080",
		"http://127.0.0.1:3000",
		"http://127.0.0.1:5173",
		"http://127.0.0.1:8080",
	}
}

// isOriginAllowed checks if the request origin is in the allowed list
func (h *SSEHandler) isOriginAllowed(origin string) bool {
	if origin == "" {
		return false
	}

	for _, allowed := range h.allowedOrigins {
		if allowed == origin {
			return true
		}
	}

	return false
}

// setSSECORSHeaders sets CORS headers for SSE endpoints
// SECURITY: Does not use wildcard, validates against allowed origins
func (h *SSEHandler) setSSECORSHeaders(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")

	// If no Origin header, allow (same-origin request)
	if origin == "" {
		return true
	}

	// Check if origin is allowed
	if h.isOriginAllowed(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		return true
	}

	// Check for localhost in development
	env := os.Getenv("APP_ENV")
	if env != "production" && env != "PROD" && strings.HasPrefix(origin, "http://localhost") {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		return true
	}

	h.logger.Warn("SSE request from unauthorized origin",
		zap.String("origin", origin),
		zap.Strings("allowed_origins", h.allowedOrigins),
	)

	return false
}

// RegisterRoutes registers the SSE routes
func (h *SSEHandler) RegisterRoutes(r chi.Router) {
	r.Route("/stream", func(r chi.Router) {
		// Streaming summary generation
		r.Get("/summary/{subtitleID}", h.StreamSummary)

		// Streaming deep summary generation
		r.Post("/deep-summary", h.StreamDeepSummary)
	})
}

// SSEEvent represents a Server-Sent Event
type SSEEvent struct {
	Event string      `json:"event,omitempty"`
	Data  interface{} `json:"data"`
}

// StreamSummary streams summary generation for a subtitle
// @Summary Stream summary generation
// @Description Streams the summary generation process using Server-Sent Events
// @Tags streaming
// @Produce text/event-stream
// @Param subtitleID path int true "Subtitle ID"
// @Param language query string false "Language code (default: en)"
// @Param provider query string false "AI provider (default: openai)"
// @Param model query string false "Model name"
// @Success 200 {string} string "SSE stream"
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /stream/summary/{subtitleID} [get]
func (h *SSEHandler) StreamSummary(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")

	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil {
		h.logger.Error("invalid subtitle ID", zap.String("subtitleID", subtitleIDStr), zap.Error(err))
		http.Error(w, "Invalid subtitle ID", http.StatusBadRequest)

		return
	}

	language := r.URL.Query().Get("language")
	if language == "" {
		language = "en"
	}

	provider := r.URL.Query().Get("provider")
	modelName := r.URL.Query().Get("model")

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Set CORS headers securely (no wildcard)
	if !h.setSSECORSHeaders(w, r) {
		http.Error(w, "Origin not allowed", http.StatusForbidden)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		h.logger.Error("streaming not supported")
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)

		return
	}

	// Create context that cancels when client disconnects
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// Send initial event
	h.sendSSEEvent(w, flusher, "start", map[string]interface{}{
		"subtitle_id": subtitleID,
		"language":    language,
		"status":      "starting",
	})

	// Create a channel for streaming chunks
	chunks := make(chan service.StreamChunk, 10)

	// Start streaming in background
	go func() {
		defer close(chunks)

		err := h.ragSvc.GenerateBaseSummaryStream(ctx, &model.BaseSummaryRequest{
			SubtitleID: subtitleID,
			Language:   language,
			Provider:   provider,
			Model:      modelName,
		}, chunks)
		if err != nil {
			h.logger.Error("streaming error", zap.Error(err))
		}
	}()

	// Stream chunks to client
	for chunk := range chunks {
		if chunk.Error != nil {
			h.sendSSEEvent(w, flusher, "error", map[string]interface{}{
				"error": chunk.Error.Error(),
			})

			return
		}

		if chunk.Content != "" {
			h.sendSSEEvent(w, flusher, "chunk", map[string]interface{}{
				"content": chunk.Content,
			})
		}

		if chunk.Done {
			h.sendSSEEvent(w, flusher, "done", map[string]interface{}{
				"finish_reason": chunk.FinishReason,
				"input_tokens":  chunk.InputTokens,
				"output_tokens": chunk.OutputTokens,
			})

			return
		}
	}
}

// StreamDeepSummary streams deep summary generation
// @Summary Stream deep summary generation
// @Description Streams the deep summary generation process using Server-Sent Events
// @Tags streaming
// @Accept json
// @Produce text/event-stream
// @Param request body model.DeepSummaryRequest true "Deep summary request"
// @Success 200 {string} string "SSE stream"
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /stream/deep-summary [post]
func (h *SSEHandler) StreamDeepSummary(w http.ResponseWriter, r *http.Request) {
	var req model.DeepSummaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to decode request", zap.Error(err))
		http.Error(w, "Invalid request body", http.StatusBadRequest)

		return
	}

	if req.SubtitleID <= 0 {
		http.Error(w, "subtitle_id is required", http.StatusBadRequest)
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Set CORS headers securely (no wildcard)
	if !h.setSSECORSHeaders(w, r) {
		http.Error(w, "Origin not allowed", http.StatusForbidden)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		h.logger.Error("streaming not supported")
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)

		return
	}

	// Create context that cancels when client disconnects
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// Send initial event
	h.sendSSEEvent(w, flusher, "start", map[string]interface{}{
		"subtitle_id": req.SubtitleID,
		"query":       req.CustomQuery,
		"status":      "starting",
	})

	// Create a channel for streaming chunks
	chunks := make(chan service.StreamChunk, 10)

	// Start streaming in background
	go func() {
		defer close(chunks)

		err := h.ragSvc.GenerateDeepSummaryStream(ctx, &req, chunks)
		if err != nil {
			h.logger.Error("streaming error", zap.Error(err))
		}
	}()

	// Stream chunks to client
	for chunk := range chunks {
		if chunk.Error != nil {
			h.sendSSEEvent(w, flusher, "error", map[string]interface{}{
				"error": chunk.Error.Error(),
			})

			return
		}

		if chunk.Content != "" {
			h.sendSSEEvent(w, flusher, "chunk", map[string]interface{}{
				"content": chunk.Content,
			})
		}

		if chunk.Done {
			h.sendSSEEvent(w, flusher, "done", map[string]interface{}{
				"finish_reason": chunk.FinishReason,
				"input_tokens":  chunk.InputTokens,
				"output_tokens": chunk.OutputTokens,
			})

			return
		}
	}
}

// sendSSEEvent sends an SSE event to the client
func (h *SSEHandler) sendSSEEvent(w http.ResponseWriter, flusher http.Flusher, event string, data interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		h.logger.Error("failed to marshal SSE data", zap.Error(err))
		return
	}

	_, _ = fmt.Fprintf(w, "event: %s\n", event)
	_, _ = fmt.Fprintf(w, "data: %s\n", string(jsonData))
	_, _ = fmt.Fprintf(w, "id: %d\n\n", time.Now().UnixNano())

	flusher.Flush()
}
