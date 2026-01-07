package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	apperrors "github.com/Jacke/downsum/internal/errors"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// PromptTemplateHandler handles HTTP requests for prompt templates.
type PromptTemplateHandler struct {
	service *service.PromptTemplateService
	logger  *zap.Logger
}

// NewPromptTemplateHandler creates a new PromptTemplateHandler.
func NewPromptTemplateHandler(service *service.PromptTemplateService, logger *zap.Logger) *PromptTemplateHandler {
	return &PromptTemplateHandler{
		service: service,
		logger:  logger,
	}
}

// RegisterRoutes registers prompt template routes.
func (h *PromptTemplateHandler) RegisterRoutes(r chi.Router) {
	r.Route("/prompt-templates", func(r chi.Router) {
		r.Get("/", h.ListTemplates)
		r.Post("/", h.CreateTemplate)

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetTemplate)
			r.Put("/", h.UpdateTemplate)
			r.Delete("/", h.DeleteTemplate)
		})
	})
}

type promptTemplateRequest struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// ListTemplates handles GET /api/v1/prompt-templates
// @Summary List prompt templates
// @Description Returns all prompt templates
// @Tags prompt-templates
// @Accept json
// @Produce json
// @Security AdminAuth
// @Success 200 {array} model.PromptTemplate
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates [get]
func (h *PromptTemplateHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := h.service.ListTemplates(r.Context())
	if err != nil {
		h.logger.Error("failed to list prompt templates", zap.Error(err))
		http.Error(w, "Failed to list prompt templates", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(templates); err != nil {
		h.logger.Error("failed to encode prompt templates", zap.Error(err))
		http.Error(w, "Failed to encode prompt templates", http.StatusInternalServerError)
		return
	}
}

// GetTemplate handles GET /api/v1/prompt-templates/{id}
// @Summary Get prompt template
// @Description Returns a prompt template by ID
// @Tags prompt-templates
// @Accept json
// @Produce json
// @Param id path int true "Template ID"
// @Security AdminAuth
// @Success 200 {object} model.PromptTemplate
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates/{id} [get]
func (h *PromptTemplateHandler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := parseTemplateID(r)
	if err != nil {
		http.Error(w, "Invalid template ID", http.StatusBadRequest)
		return
	}

	template, err := h.service.GetTemplate(r.Context(), id)
	if err != nil {
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, err.Error(), statusCode)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(template); err != nil {
		h.logger.Error("failed to encode prompt template", zap.Int64("id", id), zap.Error(err))
		http.Error(w, "Failed to encode prompt template", http.StatusInternalServerError)
		return
	}
}

// CreateTemplate handles POST /api/v1/prompt-templates
// @Summary Create prompt template
// @Description Creates a new prompt template
// @Tags prompt-templates
// @Accept json
// @Produce json
// @Param request body promptTemplateRequest true "Template data"
// @Security AdminAuth
// @Success 201 {object} model.PromptTemplate
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates [post]
func (h *PromptTemplateHandler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	var req promptTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(req.Name)
	content := strings.TrimSpace(req.Content)
	if name == "" || content == "" {
		http.Error(w, "name and content are required", http.StatusBadRequest)
		return
	}

	template := &model.PromptTemplate{
		Name:    name,
		Content: content,
	}

	if err := h.service.CreateTemplate(r.Context(), template); err != nil {
		h.logger.Error("failed to create prompt template", zap.Error(err))
		http.Error(w, "Failed to create prompt template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(template); err != nil {
		h.logger.Error("failed to encode prompt template", zap.Int64("id", template.ID), zap.Error(err))
		http.Error(w, "Failed to encode prompt template", http.StatusInternalServerError)
		return
	}
}

// UpdateTemplate handles PUT /api/v1/prompt-templates/{id}
// @Summary Update prompt template
// @Description Updates an existing prompt template
// @Tags prompt-templates
// @Accept json
// @Produce json
// @Param id path int true "Template ID"
// @Param request body promptTemplateRequest true "Template data"
// @Security AdminAuth
// @Success 200 {object} model.PromptTemplate
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates/{id} [put]
func (h *PromptTemplateHandler) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := parseTemplateID(r)
	if err != nil {
		http.Error(w, "Invalid template ID", http.StatusBadRequest)
		return
	}

	var req promptTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(req.Name)
	content := strings.TrimSpace(req.Content)
	if req.Name != "" && name == "" {
		http.Error(w, "name cannot be blank", http.StatusBadRequest)
		return
	}
	if req.Content != "" && content == "" {
		http.Error(w, "content cannot be blank", http.StatusBadRequest)
		return
	}
	if name == "" && content == "" {
		http.Error(w, "at least one of name or content is required", http.StatusBadRequest)
		return
	}

	template, err := h.service.GetTemplate(r.Context(), id)
	if err != nil {
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, err.Error(), statusCode)
		return
	}

	if name != "" {
		template.Name = name
	}
	if content != "" {
		template.Content = content
	}

	if err := h.service.UpdateTemplate(r.Context(), template); err != nil {
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, err.Error(), statusCode)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(template); err != nil {
		h.logger.Error("failed to encode prompt template", zap.Int64("id", id), zap.Error(err))
		http.Error(w, "Failed to encode prompt template", http.StatusInternalServerError)
		return
	}
}

// DeleteTemplate handles DELETE /api/v1/prompt-templates/{id}
// @Summary Delete prompt template
// @Description Deletes a prompt template by ID
// @Tags prompt-templates
// @Accept json
// @Produce json
// @Param id path int true "Template ID"
// @Security AdminAuth
// @Success 204
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates/{id} [delete]
func (h *PromptTemplateHandler) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := parseTemplateID(r)
	if err != nil {
		http.Error(w, "Invalid template ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteTemplate(r.Context(), id); err != nil {
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, err.Error(), statusCode)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseTemplateID(r *http.Request) (int64, error) {
	idStr := chi.URLParam(r, "id")
	return strconv.ParseInt(idStr, 10, 64)
}
