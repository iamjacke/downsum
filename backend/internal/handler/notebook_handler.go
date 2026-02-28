package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Jacke/downsum/internal/llm"
	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/workflow"
	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// NotebookHandler handles HTTP requests for notebook operations.
type NotebookHandler struct {
	svc             *service.NotebookService
	workflowManager *workflow.Manager
	logger          *zap.Logger
}

// NewNotebookHandler creates a new NotebookHandler.
func NewNotebookHandler(svc *service.NotebookService, logger *zap.Logger) *NotebookHandler {
	return &NotebookHandler{
		svc:    svc,
		logger: logger.Named("notebook-handler"),
	}
}

// SetWorkflowManager sets the workflow manager for async processing.
func (h *NotebookHandler) SetWorkflowManager(manager *workflow.Manager) {
	h.workflowManager = manager
}

// ============================================================================
// Request/Response types
// ============================================================================

// CreateNotebookRequest is the request body for creating a notebook.
type CreateNotebookRequest struct {
	Name        string                  `json:"name"`
	Description string                  `json:"description,omitempty"`
	Settings    *model.NotebookSettings `json:"settings,omitempty"`
}

// UpdateNotebookRequest is the request body for updating a notebook.
type UpdateNotebookRequest struct {
	Name        string                  `json:"name,omitempty"`
	Description string                  `json:"description,omitempty"`
	Settings    *model.NotebookSettings `json:"settings,omitempty"`
}

// AddSourceRequest is the request body for adding a source to a notebook.
type AddSourceRequest struct {
	SourceType string         `json:"source_type"` // youtube, pdf, txt, url
	Input      string         `json:"input"`       // URL, file path, etc.
	Title      string         `json:"title,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// NotebookResponse is the standard response wrapper.
type NotebookResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ============================================================================
// Notebook CRUD endpoints
// ============================================================================

// CreateNotebook handles POST /api/v1/notebooks
func (h *NotebookHandler) CreateNotebook(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateNotebookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if req.Name == "" {
		h.respondError(w, http.StatusBadRequest, "name is required")
		return
	}

	notebook, err := h.svc.CreateNotebook(r.Context(), service.CreateNotebookInput{
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     userID,
		Settings:    req.Settings,
	})
	if err != nil {
		h.logger.Error("failed to create notebook", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusCreated, NotebookResponse{
		Success: true,
		Data:    notebook,
	})
}

// GetNotebook handles GET /api/v1/notebooks/{notebookID}
func (h *NotebookHandler) GetNotebook(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	notebook, err := h.svc.GetNotebook(r.Context(), notebookID, userID)
	if err != nil {
		h.logger.Error("failed to get notebook", zap.Error(err), zap.String("id", notebookID))
		h.respondError(w, http.StatusNotFound, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    notebook,
	})
}

// ListNotebooks handles GET /api/v1/notebooks
func (h *NotebookHandler) ListNotebooks(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebooks, err := h.svc.ListNotebooks(r.Context(), userID)
	if err != nil {
		h.logger.Error("failed to list notebooks", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    notebooks,
	})
}

// UpdateNotebook handles PUT /api/v1/notebooks/{notebookID}
func (h *NotebookHandler) UpdateNotebook(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	var req UpdateNotebookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	notebook, err := h.svc.UpdateNotebook(r.Context(), service.UpdateNotebookInput{
		ID:          notebookID,
		Name:        req.Name,
		Description: req.Description,
		OwnerID:     userID,
		Settings:    req.Settings,
	})
	if err != nil {
		h.logger.Error("failed to update notebook", zap.Error(err), zap.String("id", notebookID))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    notebook,
	})
}

// DeleteNotebook handles DELETE /api/v1/notebooks/{notebookID}
func (h *NotebookHandler) DeleteNotebook(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	if err := h.svc.DeleteNotebook(r.Context(), notebookID, userID); err != nil {
		h.logger.Error("failed to delete notebook", zap.Error(err), zap.String("id", notebookID))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
	})
}

// ============================================================================
// Source endpoints
// ============================================================================

// AddSource handles POST /api/v1/notebooks/{notebookID}/sources
func (h *NotebookHandler) AddSource(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	var req AddSourceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if req.Input == "" {
		h.respondError(w, http.StatusBadRequest, "input is required")
		return
	}

	// Validate source type
	var sourceType source.SourceType

	switch req.SourceType {
	case "youtube":
		sourceType = source.SourceTypeYouTube
	case "pdf":
		sourceType = source.SourceTypePDF
	case "txt":
		sourceType = source.SourceTypeTXT
	case "url":
		sourceType = source.SourceTypeURL
	default:
		h.respondError(w, http.StatusBadRequest, "invalid source_type, must be: youtube, pdf, txt, url")
		return
	}

	notebookSource, err := h.svc.AddSource(r.Context(), service.AddSourceInput{
		NotebookID: notebookID,
		SourceType: req.SourceType,
		Input:      req.Input,
		Title:      req.Title,
		OwnerID:    userID,
		Metadata:   req.Metadata,
	})
	if err != nil {
		h.logger.Error("failed to add source", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	// Start workflow to process the source if workflow manager is available
	var workflowID string
	if h.workflowManager != nil && notebookSource.Status == model.NotebookSourceStatusPending {
		workflowID, err = h.workflowManager.AddToNotebook(r.Context(), workflow.AddToNotebookRequest{
			NotebookID: notebookID,
			SourceID:   notebookSource.ID,
			SourceType: sourceType,
			Input:      req.Input,
		})
		if err != nil {
			h.logger.Warn("failed to start workflow, source added but not processing",
				zap.Error(err),
				zap.String("source_id", notebookSource.ID),
			)
			// Don't fail the request - source was added, workflow can be started later
		} else {
			h.logger.Info("workflow started for source",
				zap.String("source_id", notebookSource.ID),
				zap.String("workflow_id", workflowID),
			)
		}
	}

	// Return response with workflow ID if available
	response := map[string]interface{}{
		"source": notebookSource,
	}
	if workflowID != "" {
		response["workflow_id"] = workflowID
	}

	h.respondJSON(w, http.StatusCreated, NotebookResponse{
		Success: true,
		Data:    response,
	})
}

// ListSources handles GET /api/v1/notebooks/{notebookID}/sources
func (h *NotebookHandler) ListSources(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	sources, err := h.svc.ListSources(r.Context(), notebookID, userID)
	if err != nil {
		h.logger.Error("failed to list sources", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    sources,
	})
}

// GetSource handles GET /api/v1/notebooks/{notebookID}/sources/{sourceID}
func (h *NotebookHandler) GetSource(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	sourceID := chi.URLParam(r, "sourceID")
	if sourceID == "" {
		h.respondError(w, http.StatusBadRequest, "sourceID is required")
		return
	}

	// Verify notebook ownership
	if _, err := h.svc.GetNotebook(r.Context(), notebookID, userID); err != nil {
		h.respondError(w, http.StatusForbidden, "notebook not found or access denied")
		return
	}

	source, err := h.svc.GetSource(r.Context(), sourceID)
	if err != nil {
		h.logger.Error("failed to get source", zap.Error(err))
		h.respondError(w, http.StatusNotFound, err.Error())

		return
	}

	// Verify source belongs to the notebook
	if source.NotebookID != notebookID {
		h.respondError(w, http.StatusForbidden, "source does not belong to this notebook")
		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    source,
	})
}

// DeleteSource handles DELETE /api/v1/notebooks/{notebookID}/sources/{sourceID}
func (h *NotebookHandler) DeleteSource(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	sourceID := chi.URLParam(r, "sourceID")
	if sourceID == "" {
		h.respondError(w, http.StatusBadRequest, "sourceID is required")
		return
	}

	if err := h.svc.DeleteSource(r.Context(), sourceID, userID); err != nil {
		h.logger.Error("failed to delete source", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
	})
}

// ============================================================================
// Content endpoints
// ============================================================================

// ListContent handles GET /api/v1/notebooks/{notebookID}/content
func (h *NotebookHandler) ListContent(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	// Verify notebook ownership
	if _, err := h.svc.GetNotebook(r.Context(), notebookID, userID); err != nil {
		h.respondError(w, http.StatusForbidden, "notebook not found or access denied")
		return
	}

	content, err := h.svc.ListContent(r.Context(), notebookID)
	if err != nil {
		h.logger.Error("failed to list content", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    content,
	})
}

// ListChunks handles GET /api/v1/notebooks/{notebookID}/chunks
func (h *NotebookHandler) ListChunks(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	// Verify notebook ownership
	if _, err := h.svc.GetNotebook(r.Context(), notebookID, userID); err != nil {
		h.respondError(w, http.StatusForbidden, "notebook not found or access denied")
		return
	}

	chunks, err := h.svc.ListChunks(r.Context(), notebookID)
	if err != nil {
		h.logger.Error("failed to list chunks", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    chunks,
	})
}

// ListSummaries handles GET /api/v1/notebooks/{notebookID}/summaries
func (h *NotebookHandler) ListSummaries(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	// Verify notebook ownership
	if _, err := h.svc.GetNotebook(r.Context(), notebookID, userID); err != nil {
		h.respondError(w, http.StatusForbidden, "notebook not found or access denied")
		return
	}

	summaries, err := h.svc.ListSummaries(r.Context(), notebookID)
	if err != nil {
		h.logger.Error("failed to list summaries", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    summaries,
	})
}

// ============================================================================
// Workflow instance endpoints
// ============================================================================

// ListWorkflowInstances handles GET /api/v1/notebooks/{notebookID}/workflows
func (h *NotebookHandler) ListWorkflowInstances(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	// Verify notebook ownership
	if _, err := h.svc.GetNotebook(r.Context(), notebookID, userID); err != nil {
		h.respondError(w, http.StatusForbidden, "notebook not found or access denied")
		return
	}

	instances, err := h.svc.ListWorkflowInstances(r.Context(), notebookID, 50)
	if err != nil {
		h.logger.Error("failed to list workflow instances", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    instances,
	})
}

// ============================================================================
// Query endpoint
// ============================================================================

// NotebookQueryRequest is the request body for querying a notebook.
type NotebookQueryRequest struct {
	Query     string `json:"query"`
	TopK      int    `json:"top_k,omitempty"`
	SessionID string `json:"session_id,omitempty"`
	QueryType string `json:"query_type,omitempty"` // "general", "code", "math", "deep_reasoning"
}

// QueryNotebook handles POST /api/v1/notebooks/{notebookID}/query
func (h *NotebookHandler) QueryNotebook(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	var req NotebookQueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if req.Query == "" {
		h.respondError(w, http.StatusBadRequest, "query is required")
		return
	}

	// Derive user tier from role
	user := middleware.GetUserFromContext(r.Context())
	userTier := roleToTier(user)

	result, err := h.svc.QueryNotebook(r.Context(), service.NotebookQueryInput{
		NotebookID: notebookID,
		OwnerID:    userID,
		Query:      req.Query,
		TopK:       req.TopK,
		SessionID:  req.SessionID,
		UserTier:   userTier,
		QueryType:  llm.QueryType(req.QueryType),
	})
	if err != nil {
		h.logger.Error("failed to query notebook", zap.Error(err), zap.String("id", notebookID))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    result,
	})
}

// ============================================================================
// Streaming query endpoint
// ============================================================================

// StreamQueryNotebook handles POST /api/v1/notebooks/{notebookID}/query/stream
// It streams the LLM response as Server-Sent Events.
func (h *NotebookHandler) StreamQueryNotebook(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	var req NotebookQueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if req.Query == "" {
		h.respondError(w, http.StatusBadRequest, "query is required")
		return
	}

	// Set SSE headers before calling service (headers must be sent before first write)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// Derive user tier from role
	user := middleware.GetUserFromContext(r.Context())
	userTier := roleToTier(user)

	ch, citations, err := h.svc.StreamQueryNotebook(ctx, service.NotebookQueryInput{
		NotebookID: notebookID,
		OwnerID:    userID,
		Query:      req.Query,
		TopK:       req.TopK,
		SessionID:  req.SessionID,
		UserTier:   userTier,
		QueryType:  llm.QueryType(req.QueryType),
	})
	if err != nil {
		h.logger.Error("failed to start streaming query", zap.Error(err), zap.String("id", notebookID))
		// Headers already set to SSE, send error as SSE event
		h.sendSSE(w, flusher, "error", map[string]interface{}{"error": err.Error()})

		return
	}

	// Send citations as first event so the client has them immediately
	if len(citations) > 0 {
		h.sendSSE(w, flusher, "citations", map[string]interface{}{"citations": citations})
	}

	// Stream LLM chunks
	for chunk := range ch {
		if chunk.Err != nil {
			h.sendSSE(w, flusher, "error", map[string]interface{}{"error": chunk.Err.Error()})
			return
		}

		if chunk.Delta != "" {
			h.sendSSE(w, flusher, "chunk", map[string]interface{}{"delta": chunk.Delta})
		}

		if chunk.Done {
			h.sendSSE(w, flusher, "done", map[string]interface{}{"status": "complete"})
			return
		}
	}

	// Channel closed without Done — send done anyway
	h.sendSSE(w, flusher, "done", map[string]interface{}{"status": "complete"})
}

// sendSSE writes a single SSE event.
func (h *NotebookHandler) sendSSE(w http.ResponseWriter, flusher http.Flusher, event string, data interface{}) {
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

// ============================================================================
// Session endpoints
// ============================================================================

// CreateSession handles POST /api/v1/notebooks/{notebookID}/sessions
func (h *NotebookHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	session, err := h.svc.CreateSession(r.Context(), notebookID, userID)
	if err != nil {
		h.logger.Error("failed to create session", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusCreated, NotebookResponse{
		Success: true,
		Data:    session,
	})
}

// ListSessions handles GET /api/v1/notebooks/{notebookID}/sessions
func (h *NotebookHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	sessions, err := h.svc.ListNotebookSessions(r.Context(), notebookID, userID, 50)
	if err != nil {
		h.logger.Error("failed to list sessions", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    sessions,
	})
}

// GetSession handles GET /api/v1/notebooks/{notebookID}/sessions/{sessionID}
func (h *NotebookHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	notebookID := chi.URLParam(r, "notebookID")
	if notebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebookID is required")
		return
	}

	sessionID := chi.URLParam(r, "sessionID")
	if sessionID == "" {
		h.respondError(w, http.StatusBadRequest, "sessionID is required")
		return
	}

	// Verify notebook ownership
	if _, err := h.svc.GetNotebook(r.Context(), notebookID, userID); err != nil {
		h.respondError(w, http.StatusForbidden, "notebook not found or access denied")
		return
	}

	session, err := h.svc.GetSession(r.Context(), sessionID)
	if err != nil {
		h.logger.Error("failed to get session", zap.Error(err))
		h.respondError(w, http.StatusNotFound, err.Error())

		return
	}

	if session.NotebookID != notebookID {
		h.respondError(w, http.StatusForbidden, "session does not belong to this notebook")
		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
		Data:    session,
	})
}

// DeleteSession handles DELETE /api/v1/notebooks/{notebookID}/sessions/{sessionID}
func (h *NotebookHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromContext(r.Context())
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	sessionID := chi.URLParam(r, "sessionID")
	if sessionID == "" {
		h.respondError(w, http.StatusBadRequest, "sessionID is required")
		return
	}

	if err := h.svc.DeleteSession(r.Context(), sessionID, userID); err != nil {
		h.logger.Error("failed to delete session", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, NotebookResponse{
		Success: true,
	})
}

// ============================================================================
// Helper methods
// ============================================================================

func (h *NotebookHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode JSON response", zap.Error(err))
	}
}

func (h *NotebookHandler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, NotebookResponse{
		Success: false,
		Error:   message,
	})
}

// getUserIDFromContext extracts user ID from context using the middleware user.
func getUserIDFromContext(ctx context.Context) (int64, error) {
	user := middleware.GetUserFromContext(ctx)
	if user == nil {
		return 0, fmt.Errorf("user not found in context")
	}

	return user.ID, nil
}

// roleToTier maps a user's Role to an LLM tier string.
// admin → enterprise, pro → pro, everything else → free.
func roleToTier(user *model.User) string {
	if user == nil {
		return llm.TierFree
	}

	switch user.Role {
	case "admin":
		return llm.TierEnterprise
	case "pro":
		return llm.TierPro
	default:
		return llm.TierFree
	}
}
