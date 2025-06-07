package repository

import (
	"context"
	"time"

	"github.com/Jacke/downsub/internal/db"
	"github.com/Jacke/downsub/internal/model"
)

type promptTemplateRepository struct {
	db *db.Queries
}

func NewPromptTemplateRepository(db *db.Queries) *promptTemplateRepository {
	return &promptTemplateRepository{db: db}
}

func (r *promptTemplateRepository) Create(ctx context.Context, template *model.PromptTemplate) error {
	params := db.CreatePromptTemplateParams{
		Name:     template.Name,
		Template: template.Content,
	}

	err := r.db.CreatePromptTemplate(ctx, params)
	if err != nil {
		return err
	}

	// Get the created template to get its ID and timestamps
	result, err := r.db.GetPromptTemplate(ctx, template.ID)
	if err != nil {
		return err
	}

	template.ID = result.ID
	if result.CreatedAt.Valid {
		template.CreatedAt = result.CreatedAt.Time
	}
	if result.UpdatedAt.Valid {
		template.UpdatedAt = result.UpdatedAt.Time
	}
	return nil
}

func (r *promptTemplateRepository) Get(ctx context.Context, id int64) (*model.PromptTemplate, error) {
	result, err := r.db.GetPromptTemplate(ctx, id)
	if err != nil {
		return nil, err
	}

	template := &model.PromptTemplate{
		ID:        result.ID,
		Name:      result.Name,
		Content:   result.Template,
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
	}

	if result.CreatedAt.Valid {
		template.CreatedAt = result.CreatedAt.Time
	}
	if result.UpdatedAt.Valid {
		template.UpdatedAt = result.UpdatedAt.Time
	}

	return template, nil
}

func (r *promptTemplateRepository) List(ctx context.Context) ([]*model.PromptTemplate, error) {
	results, err := r.db.ListPromptTemplates(ctx)
	if err != nil {
		return nil, err
	}

	templates := make([]*model.PromptTemplate, len(results))
	for i, result := range results {
		template := &model.PromptTemplate{
			ID:        result.ID,
			Name:      result.Name,
			Content:   result.Template,
			CreatedAt: time.Time{},
			UpdatedAt: time.Time{},
		}

		if result.CreatedAt.Valid {
			template.CreatedAt = result.CreatedAt.Time
		}
		if result.UpdatedAt.Valid {
			template.UpdatedAt = result.UpdatedAt.Time
		}

		templates[i] = template
	}

	return templates, nil
}

func (r *promptTemplateRepository) Update(ctx context.Context, template *model.PromptTemplate) error {
	params := db.UpdatePromptTemplateParams{
		ID:       template.ID,
		Name:     template.Name,
		Template: template.Content,
	}

	err := r.db.UpdatePromptTemplate(ctx, params)
	if err != nil {
		return err
	}

	// Get the updated template to get its timestamps
	result, err := r.db.GetPromptTemplate(ctx, template.ID)
	if err != nil {
		return err
	}

	if result.UpdatedAt.Valid {
		template.UpdatedAt = result.UpdatedAt.Time
	}
	return nil
}

func (r *promptTemplateRepository) Delete(ctx context.Context, id int64) error {
	return r.db.DeletePromptTemplate(ctx, id)
}
