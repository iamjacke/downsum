package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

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
	// Phase 2: r.Get("/chat/stream", h.HandleChatStream)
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
