package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	apperrors "github.com/Jacke/downsum/internal/errors"
	"github.com/Jacke/downsum/internal/middleware"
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
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Content     string `json:"content"`
	Language    string `json:"language"`
	Intent      string `json:"intent,omitempty"`
	IsSystem    bool   `json:"is_system,omitempty"`
}

// ListTemplates handles GET /api/v1/prompt-templates
// @Summary List prompt templates
// @Description Returns all prompt templates
// @Tags prompt-templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} model.PromptTemplate
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates [get]
func (h *PromptTemplateHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var (
		templates []*model.PromptTemplate
		err       error
	)
	if user.Role == "admin" {
		templates, err = h.service.ListTemplates(r.Context())
	} else {
		templates, err = h.service.ListTemplatesForUser(r.Context(), user.ID)
	}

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
// @Security BearerAuth
// @Success 200 {object} model.PromptTemplate
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates/{id} [get]
func (h *PromptTemplateHandler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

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

	if template.OwnerUserID != nil && *template.OwnerUserID != user.ID && user.Role != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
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
// @Security BearerAuth
// @Success 201 {object} model.PromptTemplate
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates [post]
func (h *PromptTemplateHandler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req promptTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(req.Name)
	content := strings.TrimSpace(req.Content)
	description := strings.TrimSpace(req.Description)
	language := strings.TrimSpace(req.Language)
	intent := strings.TrimSpace(req.Intent)

	if name == "" || content == "" || language == "" {
		http.Error(w, "name, content, and language are required", http.StatusBadRequest)
		return
	}

	template := &model.PromptTemplate{
		Name:        name,
		Description: description,
		Content:     content,
		Language:    language,
		Intent:      intent,
	}

	if req.IsSystem {
		if user.Role != "admin" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
	} else {
		template.OwnerUserID = &user.ID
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
// @Security BearerAuth
// @Success 200 {object} model.PromptTemplate
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates/{id} [put]
func (h *PromptTemplateHandler) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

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
	description := strings.TrimSpace(req.Description)
	language := strings.TrimSpace(req.Language)
	intent := strings.TrimSpace(req.Intent)

	if req.Name != "" && name == "" {
		http.Error(w, "name cannot be blank", http.StatusBadRequest)
		return
	}

	if req.Content != "" && content == "" {
		http.Error(w, "content cannot be blank", http.StatusBadRequest)
		return
	}

	if req.Description != "" && description == "" {
		http.Error(w, "description cannot be blank", http.StatusBadRequest)
		return
	}

	if req.Language != "" && language == "" {
		http.Error(w, "language cannot be blank", http.StatusBadRequest)
		return
	}

	if req.Intent != "" && intent == "" {
		http.Error(w, "intent cannot be blank", http.StatusBadRequest)
		return
	}

	if name == "" && content == "" {
		if description == "" && language == "" && intent == "" {
			http.Error(w, "at least one of name, content, description, language, or intent is required", http.StatusBadRequest)
			return
		}
	}

	template, err := h.service.GetTemplate(r.Context(), id)
	if err != nil {
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, err.Error(), statusCode)

		return
	}

	if template.OwnerUserID != nil && *template.OwnerUserID != user.ID && user.Role != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if template.OwnerUserID == nil && user.Role != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if name != "" {
		template.Name = name
	}

	if content != "" {
		template.Content = content
	}

	if description != "" {
		template.Description = description
	}

	if language != "" {
		template.Language = language
	}

	if intent != "" {
		template.Intent = intent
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
// @Security BearerAuth
// @Success 204
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /prompt-templates/{id} [delete]
func (h *PromptTemplateHandler) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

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

	if template.OwnerUserID != nil && *template.OwnerUserID != user.ID && user.Role != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if template.OwnerUserID == nil && user.Role != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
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
