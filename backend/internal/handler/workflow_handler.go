package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Jacke/downsum/internal/workflow"
	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// WorkflowHandler handles HTTP requests for workflow operations.
type WorkflowHandler struct {
	manager *workflow.Manager
	logger  *zap.Logger
}

// NewWorkflowHandler creates a new WorkflowHandler.
func NewWorkflowHandler(manager *workflow.Manager, logger *zap.Logger) *WorkflowHandler {
	return &WorkflowHandler{
		manager: manager,
		logger:  logger.Named("workflow-handler"),
	}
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

	// Parse source type
	sourceType := source.SourceType(req.SourceType)
	switch sourceType {
	case source.SourceTypeYouTube, source.SourceTypePDF, source.SourceTypeTXT, source.SourceTypeURL:
		// Valid
	default:
		h.respondError(w, http.StatusBadRequest, "Invalid source_type. Must be one of: youtube, pdf, txt, url")
		return
	}

	instanceID, err := h.manager.AddToNotebook(r.Context(), workflow.AddToNotebookRequest{
		NotebookID: req.NotebookID,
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

	status, err := h.manager.GetWorkflowStatus(r.Context(), instanceID)
	if err != nil {
		h.logger.Error("Failed to get workflow status", zap.Error(err), zap.String("instance_id", instanceID))
		h.respondError(w, http.StatusInternalServerError, "Failed to get workflow status: "+err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"instance_id": instanceID,
		"status":      status,
	})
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
