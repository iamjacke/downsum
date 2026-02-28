package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/workflow"
	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// WorkflowHandler handles HTTP requests for workflow operations.
type WorkflowHandler struct {
	manager     *workflow.Manager
	notebookSvc *service.NotebookService
	logger      *zap.Logger
}

// NewWorkflowHandler creates a new WorkflowHandler.
func NewWorkflowHandler(manager *workflow.Manager, logger *zap.Logger) *WorkflowHandler {
	return &WorkflowHandler{
		manager: manager,
		logger:  logger.Named("workflow-handler"),
	}
}

// SetNotebookService sets the notebook service for source tracking.
func (h *WorkflowHandler) SetNotebookService(svc *service.NotebookService) {
	h.notebookSvc = svc
}

// ProcessYouTubeRequest is the request body for processing YouTube videos.
type ProcessYouTubeRequest struct {
	VideoURL   string   `json:"video_url"`
	NotebookID string   `json:"notebook_id"`
	Language   string   `json:"language,omitempty"`
	Providers  []string `json:"providers,omitempty"`
}

// ProcessPDFRequest is the request body for processing PDF documents.
type ProcessPDFRequest struct {
	FilePath   string   `json:"file_path"`
	NotebookID string   `json:"notebook_id"`
	Providers  []string `json:"providers,omitempty"`
}

// ProcessURLRequest is the request body for processing URLs.
type ProcessURLRequest struct {
	URL        string   `json:"url"`
	NotebookID string   `json:"notebook_id"`
	Providers  []string `json:"providers,omitempty"`
}

// AddToNotebookRequest is the request body for adding content to a notebook.
type AddToNotebookRequest struct {
	NotebookID string `json:"notebook_id"`
	SourceType string `json:"source_type"` // youtube, pdf, txt, url
	Input      string `json:"input"`
	Language   string `json:"language,omitempty"`
	Providers  []string `json:"providers,omitempty"`
}

// WorkflowResponse is the response for workflow operations.
type WorkflowResponse struct {
	Success    bool   `json:"success"`
	InstanceID string `json:"instance_id,omitempty"`
	Message    string `json:"message,omitempty"`
	Error      string `json:"error,omitempty"`
}

// validateNotebookOwnership checks if the user owns the notebook.
func (h *WorkflowHandler) validateNotebookOwnership(r *http.Request, notebookID string) error {
	if h.notebookSvc == nil {
		return nil // Skip validation if service not available
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		return fmt.Errorf("user not authenticated")
	}

	notebook, err := h.notebookSvc.GetNotebook(r.Context(), notebookID, user.ID)
	if err != nil {
		return fmt.Errorf("notebook not found or access denied")
	}

	if notebook == nil {
		return fmt.Errorf("notebook not found")
	}

	return nil
}

// ProcessYouTube handles POST /api/v1/workflows/youtube
func (h *WorkflowHandler) ProcessYouTube(w http.ResponseWriter, r *http.Request) {
	if h.manager == nil {
		h.respondError(w, http.StatusServiceUnavailable, "Workflow manager not available")
		return
	}

	var req ProcessYouTubeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if req.VideoURL == "" {
		h.respondError(w, http.StatusBadRequest, "video_url is required")
		return
	}

	if req.NotebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebook_id is required")
		return
	}

	// Validate notebook ownership
	if err := h.validateNotebookOwnership(r, req.NotebookID); err != nil {
		h.respondError(w, http.StatusForbidden, err.Error())
		return
	}

	instanceID, err := h.manager.ProcessYouTube(r.Context(), workflow.ProcessYouTubeRequest{
		VideoURL:   req.VideoURL,
		NotebookID: req.NotebookID,
		Language:   req.Language,
		Providers:  req.Providers,
	})
	if err != nil {
		h.logger.Error("Failed to start YouTube workflow", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, "Failed to start workflow: "+err.Error())

		return
	}

	h.respondJSON(w, http.StatusAccepted, WorkflowResponse{
		Success:    true,
		InstanceID: instanceID,
		Message:    "Workflow started successfully",
	})
}

// ProcessPDF handles POST /api/v1/workflows/pdf
func (h *WorkflowHandler) ProcessPDF(w http.ResponseWriter, r *http.Request) {
	if h.manager == nil {
		h.respondError(w, http.StatusServiceUnavailable, "Workflow manager not available")
		return
	}

	var req ProcessPDFRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if req.FilePath == "" {
		h.respondError(w, http.StatusBadRequest, "file_path is required")
		return
	}

	if req.NotebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebook_id is required")
		return
	}

	// Validate notebook ownership
	if err := h.validateNotebookOwnership(r, req.NotebookID); err != nil {
		h.respondError(w, http.StatusForbidden, err.Error())
		return
	}

	instanceID, err := h.manager.ProcessPDF(r.Context(), workflow.ProcessPDFRequest{
		FilePath:   req.FilePath,
		NotebookID: req.NotebookID,
		Providers:  req.Providers,
	})
	if err != nil {
		h.logger.Error("Failed to start PDF workflow", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, "Failed to start workflow: "+err.Error())

		return
	}

	h.respondJSON(w, http.StatusAccepted, WorkflowResponse{
		Success:    true,
		InstanceID: instanceID,
		Message:    "Workflow started successfully",
	})
}

// ProcessURL handles POST /api/v1/workflows/url
func (h *WorkflowHandler) ProcessURL(w http.ResponseWriter, r *http.Request) {
	if h.manager == nil {
		h.respondError(w, http.StatusServiceUnavailable, "Workflow manager not available")
		return
	}

	var req ProcessURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if req.URL == "" {
		h.respondError(w, http.StatusBadRequest, "url is required")
		return
	}

	if req.NotebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebook_id is required")
		return
	}

	// Validate notebook ownership
	if err := h.validateNotebookOwnership(r, req.NotebookID); err != nil {
		h.respondError(w, http.StatusForbidden, err.Error())
		return
	}

	instanceID, err := h.manager.ProcessURL(r.Context(), workflow.ProcessURLRequest{
		URL:        req.URL,
		NotebookID: req.NotebookID,
		Providers:  req.Providers,
	})
	if err != nil {
		h.logger.Error("Failed to start URL workflow", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, "Failed to start workflow: "+err.Error())

		return
	}

	h.respondJSON(w, http.StatusAccepted, WorkflowResponse{
		Success:    true,
		InstanceID: instanceID,
		Message:    "Workflow started successfully",
	})
}

// AddToNotebook handles POST /api/v1/workflows/notebook/add
func (h *WorkflowHandler) AddToNotebook(w http.ResponseWriter, r *http.Request) {
	if h.manager == nil {
		h.respondError(w, http.StatusServiceUnavailable, "Workflow manager not available")
		return
	}

	var req AddToNotebookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if req.NotebookID == "" {
		h.respondError(w, http.StatusBadRequest, "notebook_id is required")
		return
	}

	if req.Input == "" {
		h.respondError(w, http.StatusBadRequest, "input is required")
		return
	}

	// Validate notebook ownership
	if err := h.validateNotebookOwnership(r, req.NotebookID); err != nil {
		h.respondError(w, http.StatusForbidden, err.Error())
		return
	}

	// Parse source type
	sourceType := source.SourceType(req.SourceType)
	switch sourceType {
	case source.SourceTypeYouTube, source.SourceTypePDF, source.SourceTypeTXT, source.SourceTypeURL:
		// Valid
	default:
		h.respondError(w, http.StatusBadRequest, "Invalid source_type. Must be one of: youtube, pdf, txt, url")
		return
	}

	// Create source record for tracking (if notebook service is available)
	var sourceID string

	if h.notebookSvc != nil {
		// Get user ID from context
		user := middleware.GetUserFromContext(r.Context())
		if user == nil {
			h.respondError(w, http.StatusUnauthorized, "User not authenticated")
			return
		}

		notebookSource, err := h.notebookSvc.AddSource(r.Context(), service.AddSourceInput{
			NotebookID: req.NotebookID,
			SourceType: req.SourceType,
			Input:      req.Input,
			OwnerID:    user.ID,
		})
		if err != nil {
			h.logger.Error("Failed to create source record", zap.Error(err))
			h.respondError(w, http.StatusInternalServerError, "Failed to create source: "+err.Error())

			return
		}

		sourceID = notebookSource.ID
	}

	instanceID, err := h.manager.AddToNotebook(r.Context(), workflow.AddToNotebookRequest{
		NotebookID: req.NotebookID,
		SourceID:   sourceID,
		SourceType: sourceType,
		Input:      req.Input,
		Language:   req.Language,
		Providers:  req.Providers,
	})
	if err != nil {
		h.logger.Error("Failed to start add-to-notebook workflow", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, "Failed to start workflow: "+err.Error())

		return
	}

	h.respondJSON(w, http.StatusAccepted, WorkflowResponse{
		Success:    true,
		InstanceID: instanceID,
		Message:    "Workflow started successfully",
	})
}

// GetWorkflowStatus handles GET /api/v1/workflows/{instanceID}
func (h *WorkflowHandler) GetWorkflowStatus(w http.ResponseWriter, r *http.Request) {
	if h.manager == nil {
		h.respondError(w, http.StatusServiceUnavailable, "Workflow manager not available")
		return
	}

	instanceID := chi.URLParam(r, "instanceID")
	if instanceID == "" {
		h.respondError(w, http.StatusBadRequest, "instanceID is required")
		return
	}

	// Validate workflow ownership
	if err := h.validateWorkflowOwnership(r, instanceID); err != nil {
		h.respondError(w, http.StatusForbidden, err.Error())
		return
	}

	status, err := h.manager.GetWorkflowStatus(r.Context(), instanceID)
	if err != nil {
		h.logger.Error("Failed to get workflow status", zap.Error(err), zap.String("instance_id", instanceID))
		h.respondError(w, http.StatusInternalServerError, "Failed to get workflow status: "+err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, status)
}

// GetWorkflowResult handles GET /api/v1/workflows/{instanceID}/result
func (h *WorkflowHandler) GetWorkflowResult(w http.ResponseWriter, r *http.Request) {
	if h.manager == nil {
		h.respondError(w, http.StatusServiceUnavailable, "Workflow manager not available")
		return
	}

	instanceID := chi.URLParam(r, "instanceID")
	if instanceID == "" {
		h.respondError(w, http.StatusBadRequest, "instanceID is required")
		return
	}

	// Validate workflow ownership
	if err := h.validateWorkflowOwnership(r, instanceID); err != nil {
		h.respondError(w, http.StatusForbidden, err.Error())
		return
	}

	// Use a short timeout - we don't want to block
	result, err := h.manager.GetWorkflowResult(r.Context(), instanceID, 5*time.Second)
	if err != nil {
		h.logger.Error("Failed to get workflow result", zap.Error(err), zap.String("instance_id", instanceID))
		h.respondError(w, http.StatusInternalServerError, "Failed to get workflow result: "+err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, result)
}

// CancelWorkflow handles POST /api/v1/workflows/{instanceID}/cancel
func (h *WorkflowHandler) CancelWorkflow(w http.ResponseWriter, r *http.Request) {
	if h.manager == nil {
		h.respondError(w, http.StatusServiceUnavailable, "Workflow manager not available")
		return
	}

	instanceID := chi.URLParam(r, "instanceID")
	if instanceID == "" {
		h.respondError(w, http.StatusBadRequest, "instanceID is required")
		return
	}

	// Validate workflow ownership
	if err := h.validateWorkflowOwnership(r, instanceID); err != nil {
		h.respondError(w, http.StatusForbidden, err.Error())
		return
	}

	if err := h.manager.CancelWorkflow(r.Context(), instanceID); err != nil {
		h.logger.Error("Failed to cancel workflow", zap.Error(err), zap.String("instance_id", instanceID))
		h.respondError(w, http.StatusInternalServerError, "Failed to cancel workflow: "+err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, WorkflowResponse{
		Success:    true,
		InstanceID: instanceID,
		Message:    "Workflow cancelled successfully",
	})
}

// GetStats handles GET /api/v1/workflows/stats
func (h *WorkflowHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	if h.manager == nil {
		h.respondError(w, http.StatusServiceUnavailable, "Workflow manager not available")
		return
	}

	stats, err := h.manager.GetStats(r.Context())
	if err != nil {
		h.logger.Error("Failed to get workflow stats", zap.Error(err))
		h.respondError(w, http.StatusInternalServerError, "Failed to get workflow stats: "+err.Error())

		return
	}

	h.respondJSON(w, http.StatusOK, stats)
}

// extractNotebookIDFromInstanceID extracts notebook ID from workflow instance ID.
// Instance ID format: {type}__{notebookID}__{hash} (e.g., "youtube__uuid__abc", "add__uuid__youtube__hash")
// Uses "__" as delimiter to avoid conflict with UUIDs which contain "-"
func extractNotebookIDFromInstanceID(instanceID string) string {
	parts := strings.Split(instanceID, "__")
	if len(parts) >= 2 {
		return parts[1] // Second part is notebook ID (full UUID)
	}

	return ""
}

// validateWorkflowOwnership validates that the user owns the workflow's notebook.
func (h *WorkflowHandler) validateWorkflowOwnership(r *http.Request, instanceID string) error {
	if h.notebookSvc == nil {
		return nil // Skip validation if service not available
	}

	notebookID := extractNotebookIDFromInstanceID(instanceID)

	if notebookID == "" {
		return nil // Cannot extract - skip validation (legacy or different format)
	}

	user := middleware.GetUserFromContext(r.Context())

	if user == nil {
		return fmt.Errorf("user not authenticated")
	}

	notebook, err := h.notebookSvc.GetNotebook(r.Context(), notebookID, user.ID)
	if err != nil {
		return fmt.Errorf("workflow not found or access denied")
	}

	if notebook == nil {
		return fmt.Errorf("workflow not found")
	}

	return nil
}

// respondJSON sends a JSON response.
func (h *WorkflowHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("Failed to encode JSON response", zap.Error(err))
	}
}

// respondError sends an error response.
func (h *WorkflowHandler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, WorkflowResponse{
		Success: false,
		Error:   message,
	})
}
