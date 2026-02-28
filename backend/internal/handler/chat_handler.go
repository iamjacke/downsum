package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// streamingTimeout is the maximum duration for a streaming chat request
const streamingTimeout = 5 * time.Minute

// ChatHandler handles chat-related HTTP requests
type ChatHandler struct {
	chatService *service.ChatService
	logger      *zap.Logger
}

// NewChatHandler creates a new ChatHandler instance
func NewChatHandler(
	chatService *service.ChatService,
	logger *zap.Logger,
) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
		logger:      logger,
	}
}

// RegisterRoutes registers the chat routes
func (h *ChatHandler) RegisterRoutes(r chi.Router) {
	r.Post("/chat", h.HandleChat)
	r.Get("/chat/stream", h.HandleChatStream)
}

// HandleChat processes a non-streaming chat request
// @Summary Chat with video content
// @Description Send a message and get a RAG-enhanced response based on video transcript
// @Tags rag
// @Accept json
// @Produce json
// @Param request body model.ChatRequest true "Chat request"
// @Success 200 {object} model.ChatResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/chat [post]
func (h *ChatHandler) HandleChat(w http.ResponseWriter, r *http.Request) {
	var req model.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to decode chat request", zap.Error(err))
		writeJSONError(w, "Invalid request body", http.StatusBadRequest)

		return
	}

	// Validate required fields
	if req.SubtitleID <= 0 {
		writeJSONError(w, "subtitle_id is required and must be positive", http.StatusBadRequest)
		return
	}

	if req.Message == "" {
		writeJSONError(w, "message is required", http.StatusBadRequest)
		return
	}

	// Process chat request
	response, err := h.chatService.Chat(r.Context(), &req)
	if err != nil {
		h.logger.Error("failed to process chat request",
			zap.Int64("subtitle_id", req.SubtitleID),
			zap.Error(err),
		)
		writeJSONError(w, "Failed to process chat request: "+err.Error(), http.StatusInternalServerError)

		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("failed to encode chat response", zap.Error(err))
	}
}

// HandleChatStream processes a streaming chat request via SSE
// @Summary Stream chat with video content
// @Description Send a message and get a streaming RAG-enhanced response
// @Tags rag
// @Produce text/event-stream
// @Param subtitle_id query int true "Subtitle ID"
// @Param message query string true "User message"
// @Param history query string false "JSON-encoded chat history"
// @Param language query string false "Response language"
// @Success 200 {string} string "SSE stream"
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/chat/stream [get]
func (h *ChatHandler) HandleChatStream(w http.ResponseWriter, r *http.Request) {
	// Add timeout to prevent indefinite streaming
	ctx, cancel := context.WithTimeout(r.Context(), streamingTimeout)
	defer cancel()

	// Parse query parameters
	subtitleIDStr := r.URL.Query().Get("subtitle_id")

	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil || subtitleID <= 0 {
		h.logger.Error("invalid subtitle_id", zap.String("subtitle_id", subtitleIDStr))
		writeJSONError(w, "Invalid subtitle_id", http.StatusBadRequest)

		return
	}

	message := r.URL.Query().Get("message")
	if message == "" {
		writeJSONError(w, "message is required", http.StatusBadRequest)
		return
	}

	// Parse optional history
	var history []model.ChatMessage

	historyStr := r.URL.Query().Get("history")
	if historyStr != "" {
		if err := json.Unmarshal([]byte(historyStr), &history); err != nil {
			h.logger.Warn("failed to parse history, ignoring", zap.Error(err))

			history = nil
		}
	}

	language := r.URL.Query().Get("language")

	// Set SSE headers (CORS is handled by middleware)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Get flusher
	flusher, ok := w.(http.Flusher)
	if !ok {
		h.logger.Error("streaming not supported")
		writeJSONError(w, "Streaming not supported", http.StatusInternalServerError)

		return
	}

	// Create request
	req := &model.ChatRequest{
		SubtitleID: subtitleID,
		Message:    message,
		History:    history,
		Language:   language,
	}

	// Track if we've sent an error to avoid sending [DONE] after error
	var hasError bool

	// Stream response using context with timeout
	err = h.chatService.ChatStream(ctx, req, func(chunk *model.ChatStreamChunk) {
		if hasError {
			return // Stop processing after error
		}

		// Check if chunk is an error type
		if chunk.Type == "error" {
			hasError = true
		}

		data, marshalErr := json.Marshal(chunk)
		if marshalErr != nil {
			h.logger.Error("failed to marshal chunk", zap.Error(marshalErr))

			hasError = true
			// Send error event to client
			_, _ = fmt.Fprintf(w, "data: {\"type\":\"error\",\"error\":\"serialization failed\"}\n\n")

			flusher.Flush()

			return
		}

		_, _ = fmt.Fprintf(w, "data: %s\n\n", data)

		flusher.Flush()
	})
	if err != nil {
		h.logger.Error("streaming chat error", zap.Error(err))
		// Only send error if we haven't already sent one
		if !hasError {
			errChunk := model.ChatStreamChunk{
				Type:  "error",
				Error: err.Error(),
			}
			if data, marshalErr := json.Marshal(errChunk); marshalErr == nil {
				_, _ = fmt.Fprintf(w, "data: %s\n\n", data)

				flusher.Flush()
			}

			hasError = true
		}
	}

	// Only send [DONE] if there was no error
	if !hasError {
		_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")

		flusher.Flush()
	}
}
