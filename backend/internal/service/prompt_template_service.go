// Package service provides business logic implementation for the application.
package service

import (
	"context"
	"strings"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
)

// PromptTemplateService handles operations related to prompt templates.
// It manages the creation, retrieval, updating, and deletion of prompt templates
// used for generating summaries from subtitles.
type PromptTemplateService struct {
	promptRepo repository.PromptTemplateRepository
}

// NewPromptTemplateService creates a new instance of PromptTemplateService.
// It requires a prompt template repository for data operations.
//
// Parameters:
//   - promptRepo: The repository for prompt template operations
//
// Returns:
//   - *PromptTemplateService: A new PromptTemplateService instance
func NewPromptTemplateService(promptRepo repository.PromptTemplateRepository) *PromptTemplateService {
	return &PromptTemplateService{
		promptRepo: promptRepo,
	}
}

// CreateTemplate creates a new prompt template.
//
// Parameters:
//   - ctx: The context for the operation
//   - template: The prompt template to create
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *PromptTemplateService) CreateTemplate(ctx context.Context, template *model.PromptTemplate) error {
	if strings.TrimSpace(template.Language) == "" {
		template.Language = "en"
	}

	if strings.TrimSpace(template.Intent) == "" {
		template.Intent = "overview"
	}

	if template.Description == "" {
		template.Description = ""
	}

	return s.promptRepo.Create(ctx, template)
}

// GetTemplate retrieves a prompt template by its ID.
//
// Parameters:
//   - ctx: The context for the operation
//   - id: The ID of the prompt template
//
// Returns:
//   - *model.PromptTemplate: The found prompt template
//   - error: Any error that occurred during the operation
func (s *PromptTemplateService) GetTemplate(ctx context.Context, id int64) (*model.PromptTemplate, error) {
	return s.promptRepo.Get(ctx, id)
}

// ListTemplates retrieves all available prompt templates.
//
// Parameters:
//   - ctx: The context for the operation
//
// Returns:
//   - []*model.PromptTemplate: List of all prompt templates
//   - error: Any error that occurred during the operation
func (s *PromptTemplateService) ListTemplates(ctx context.Context) ([]*model.PromptTemplate, error) {
	return s.promptRepo.List(ctx)
}

// ListTemplatesForUser retrieves system templates and templates owned by the user.
func (s *PromptTemplateService) ListTemplatesForUser(ctx context.Context, userID int64) ([]*model.PromptTemplate, error) {
	return s.promptRepo.ListForUser(ctx, userID)
}

// UpdateTemplate updates an existing prompt template.
//
// Parameters:
//   - ctx: The context for the operation
//   - template: The updated prompt template
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *PromptTemplateService) UpdateTemplate(ctx context.Context, template *model.PromptTemplate) error {
	return s.promptRepo.Update(ctx, template)
}

// DeleteTemplate removes a prompt template from the system.
//
// Parameters:
//   - ctx: The context for the operation
//   - id: The ID of the prompt template to delete
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *PromptTemplateService) DeleteTemplate(ctx context.Context, id int64) error {
	return s.promptRepo.Delete(ctx, id)
}
