package repository

import (
	"context"
	"database/sql"

	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

type SQLitePromptTemplateRepository struct {
	db *sql.DB
}

func NewSQLitePromptTemplateRepository(db *sql.DB) *SQLitePromptTemplateRepository {
	return &SQLitePromptTemplateRepository{db: db}
}

func (r *SQLitePromptTemplateRepository) Create(ctx context.Context, template *model.PromptTemplate) error {
	// TODO: implement
	return nil
}

func (r *SQLitePromptTemplateRepository) Get(ctx context.Context, id int64) (*model.PromptTemplate, error) {
	// TODO: implement
	return nil, nil
}

func (r *SQLitePromptTemplateRepository) List(ctx context.Context) ([]*model.PromptTemplate, error) {
	// TODO: implement
	return nil, nil
}

func (r *SQLitePromptTemplateRepository) Delete(ctx context.Context, id int64) error {
	// TODO: implement
	return nil
}

func (r *SQLitePromptTemplateRepository) Update(ctx context.Context, template *model.PromptTemplate) error {
	// TODO: implement
	return nil
}

type promptTemplateRepository struct {
	db *sqlx.DB
}

func NewPromptTemplateRepository(db *sqlx.DB) *promptTemplateRepository {
	return &promptTemplateRepository{db: db}
}

func (r *promptTemplateRepository) Create(ctx context.Context, template *model.PromptTemplate) error {
	// TODO: implement
	return nil
}

func (r *promptTemplateRepository) Get(ctx context.Context, id int64) (*model.PromptTemplate, error) {
	// TODO: implement
	return nil, nil
}

func (r *promptTemplateRepository) List(ctx context.Context) ([]*model.PromptTemplate, error) {
	// TODO: implement
	return nil, nil
}

func (r *promptTemplateRepository) Delete(ctx context.Context, id int64) error {
	// TODO: implement
	return nil
}

func (r *promptTemplateRepository) Update(ctx context.Context, template *model.PromptTemplate) error {
	// TODO: implement
	return nil
}
