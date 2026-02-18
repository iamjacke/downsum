package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/storage"
)

// NotebookService handles notebook-related business logic.
type NotebookService struct {
	logger          *zap.Logger
	repo            model.NotebookRepository
	embeddingSvc    *EmbeddingService
	vectorStore     storage.VectorStore
	providerFactory *ProviderFactory
}

// NewNotebookService creates a new NotebookService.
func NewNotebookService(
	logger *zap.Logger,
	repo model.NotebookRepository,
	embeddingSvc *EmbeddingService,
) *NotebookService {
	return &NotebookService{
		logger:       logger.Named("notebook-service"),
		repo:         repo,
		embeddingSvc: embeddingSvc,
	}
}

// SetVectorStore sets the vector store for embedding storage.
func (s *NotebookService) SetVectorStore(vs storage.VectorStore) {
	s.vectorStore = vs
}

// SetProviderFactory sets the AI provider factory for LLM queries.
func (s *NotebookService) SetProviderFactory(pf *ProviderFactory) {
	s.providerFactory = pf
}

// ============================================================================
// Notebook operations
// ============================================================================

// CreateNotebookInput is the input for creating a notebook.
type CreateNotebookInput struct {
	Name        string                  `json:"name"`
	Description string                  `json:"description,omitempty"`
	OwnerID     int64                   `json:"owner_id"`
	Settings    *model.NotebookSettings `json:"settings,omitempty"`
}

// CreateNotebook creates a new notebook.
func (s *NotebookService) CreateNotebook(ctx context.Context, input CreateNotebookInput) (*model.Notebook, error) {
	if input.Name == "" {
		return nil, fmt.Errorf("notebook name is required")
	}

	notebook := &model.Notebook{
		ID:              uuid.New().String(),
		Name:            input.Name,
		Description:     input.Description,
		OwnerID:         input.OwnerID,
		VectorNamespace: generateVectorNamespace(input.OwnerID, input.Name),
		Settings:        input.Settings,
	}

	if notebook.Settings == nil {
		notebook.Settings = &model.NotebookSettings{
			DefaultLanguage: "en",
			ChunkSize:       512,
			ChunkOverlap:    50,
			AutoSummarize:   true,
			SummaryStyle:    "default",
		}
	}

	if err := s.repo.Create(notebook); err != nil {
		return nil, fmt.Errorf("failed to create notebook: %w", err)
	}

	s.logger.Info("notebook created",
		zap.String("id", notebook.ID),
		zap.String("name", notebook.Name),
		zap.Int64("owner_id", notebook.OwnerID),
	)

	return notebook, nil
}

// GetNotebook gets a notebook by ID.
func (s *NotebookService) GetNotebook(ctx context.Context, id string, ownerID int64) (*model.Notebook, error) {
	notebook, err := s.repo.GetByIDAndOwner(id, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get notebook: %w", err)
	}
	if notebook == nil {
		return nil, fmt.Errorf("notebook not found")
	}

	// Enrich with counts
	sourceCount, _ := s.repo.CountSources(id)
	chunkCount, _ := s.repo.CountChunks(id)
	notebook.SourceCount = sourceCount
	notebook.ChunkCount = chunkCount

	return notebook, nil
}

// ListNotebooks lists all notebooks for an owner.
func (s *NotebookService) ListNotebooks(ctx context.Context, ownerID int64) ([]*model.Notebook, error) {
	notebooks, err := s.repo.ListByOwner(ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to list notebooks: %w", err)
	}

	// Enrich with counts
	for _, nb := range notebooks {
		nb.SourceCount, _ = s.repo.CountSources(nb.ID)
		nb.ChunkCount, _ = s.repo.CountChunks(nb.ID)
	}

	return notebooks, nil
}

// UpdateNotebookInput is the input for updating a notebook.
type UpdateNotebookInput struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name,omitempty"`
	Description string                  `json:"description,omitempty"`
	OwnerID     int64                   `json:"owner_id"`
	Settings    *model.NotebookSettings `json:"settings,omitempty"`
}

// UpdateNotebook updates a notebook.
func (s *NotebookService) UpdateNotebook(ctx context.Context, input UpdateNotebookInput) (*model.Notebook, error) {
	notebook, err := s.repo.GetByIDAndOwner(input.ID, input.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get notebook: %w", err)
	}
	if notebook == nil {
		return nil, fmt.Errorf("notebook not found")
	}

	if input.Name != "" {
		notebook.Name = input.Name
	}
	if input.Description != "" {
		notebook.Description = input.Description
	}
	if input.Settings != nil {
		notebook.Settings = input.Settings
	}

	if err := s.repo.Update(notebook); err != nil {
		return nil, fmt.Errorf("failed to update notebook: %w", err)
	}

	s.logger.Info("notebook updated",
		zap.String("id", notebook.ID),
		zap.String("name", notebook.Name),
	)

	return notebook, nil
}

// DeleteNotebook deletes a notebook and all its content.
func (s *NotebookService) DeleteNotebook(ctx context.Context, id string, ownerID int64) error {
	notebook, err := s.repo.GetByIDAndOwner(id, ownerID)
	if err != nil {
		return fmt.Errorf("failed to get notebook: %w", err)
	}
	if notebook == nil {
		return fmt.Errorf("notebook not found")
	}

	// Delete vectors from vector DB first (before DB cascade delete)
	if s.vectorStore != nil {
		if err := s.vectorStore.DeleteByFilter(ctx, map[string]interface{}{
			"notebook_id": id,
		}); err != nil {
			s.logger.Warn("failed to delete vectors from vector DB",
				zap.String("notebook_id", id),
				zap.Error(err),
			)
		} else {
			s.logger.Info("vectors deleted from vector DB",
				zap.String("notebook_id", id),
			)
		}
	}

	// Delete notebook (cascades to sources, content, chunks, summaries via FK)
	if err := s.repo.Delete(id, ownerID); err != nil {
		return fmt.Errorf("failed to delete notebook: %w", err)
	}

	s.logger.Info("notebook deleted",
		zap.String("id", id),
		zap.Int64("owner_id", ownerID),
	)

	return nil
}

// ============================================================================
// Source operations
// ============================================================================

// AddSourceInput is the input for adding a source to a notebook.
type AddSourceInput struct {
	NotebookID string         `json:"notebook_id"`
	SourceType string         `json:"source_type"` // youtube, pdf, txt, url
	Input      string         `json:"input"`       // URL, file path, etc.
	Title      string         `json:"title,omitempty"`
	OwnerID    int64          `json:"owner_id"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// AddSource adds a source to a notebook.
func (s *NotebookService) AddSource(ctx context.Context, input AddSourceInput) (*model.NotebookSource, error) {
	// Verify notebook exists and belongs to owner
	notebook, err := s.repo.GetByIDAndOwner(input.NotebookID, input.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get notebook: %w", err)
	}
	if notebook == nil {
		return nil, fmt.Errorf("notebook not found")
	}

	// Check for duplicate
	existing, err := s.repo.GetSourceByInput(input.NotebookID, input.SourceType, input.Input)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing source: %w", err)
	}
	if existing != nil {
		return existing, nil // Return existing source
	}

	source := &model.NotebookSource{
		ID:         uuid.New().String(),
		NotebookID: input.NotebookID,
		SourceType: input.SourceType,
		Input:      input.Input,
		Title:      input.Title,
		Status:     model.NotebookSourceStatusPending,
		Metadata:   input.Metadata,
	}

	if err := s.repo.AddSource(source); err != nil {
		return nil, fmt.Errorf("failed to add source: %w", err)
	}

	s.logger.Info("source added to notebook",
		zap.String("source_id", source.ID),
		zap.String("notebook_id", input.NotebookID),
		zap.String("source_type", input.SourceType),
	)

	return source, nil
}

// GetSource gets a source by ID.
func (s *NotebookService) GetSource(ctx context.Context, id string) (*model.NotebookSource, error) {
	return s.repo.GetSource(id)
}

// ListSources lists all sources in a notebook.
func (s *NotebookService) ListSources(ctx context.Context, notebookID string, ownerID int64) ([]*model.NotebookSource, error) {
	// Verify notebook belongs to owner
	notebook, err := s.repo.GetByIDAndOwner(notebookID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get notebook: %w", err)
	}
	if notebook == nil {
		return nil, fmt.Errorf("notebook not found")
	}

	return s.repo.ListSources(notebookID)
}

// UpdateSourceStatus updates a source's status.
func (s *NotebookService) UpdateSourceStatus(ctx context.Context, id string, status model.NotebookSourceStatus, errorMsg string) error {
	return s.repo.UpdateSourceStatus(id, status, errorMsg)
}

// DeleteSource deletes a source from a notebook.
func (s *NotebookService) DeleteSource(ctx context.Context, id string, ownerID int64) error {
	source, err := s.repo.GetSource(id)
	if err != nil {
		return fmt.Errorf("failed to get source: %w", err)
	}
	if source == nil {
		return fmt.Errorf("source not found")
	}

	// Verify ownership via notebook
	notebook, err := s.repo.GetByIDAndOwner(source.NotebookID, ownerID)
	if err != nil || notebook == nil {
		return fmt.Errorf("not authorized to delete this source")
	}

	// Delete content chunks if exists
	if source.ContentID != "" {
		// Delete vectors from vector DB first
		if s.vectorStore != nil {
			if err := s.vectorStore.DeleteByFilter(ctx, map[string]interface{}{
				"content_id": source.ContentID,
			}); err != nil {
				s.logger.Warn("failed to delete vectors from vector DB",
					zap.String("content_id", source.ContentID),
					zap.Error(err),
				)
			} else {
				s.logger.Info("vectors deleted from vector DB",
					zap.String("content_id", source.ContentID),
				)
			}
		}

		if err := s.repo.DeleteContentChunks(source.ContentID); err != nil {
			s.logger.Warn("failed to delete content chunks", zap.Error(err))
		}
		if err := s.repo.DeleteContent(source.ContentID); err != nil {
			s.logger.Warn("failed to delete content", zap.Error(err))
		}
	}

	return s.repo.DeleteSource(id)
}

// ============================================================================
// Content operations
// ============================================================================

// CreateContentInput is the input for creating content.
type CreateContentInput struct {
	NotebookID     string `json:"notebook_id"`
	SourceID       string `json:"source_id"`
	SourceType     string `json:"source_type"`
	Title          string `json:"title"`
	CharCount      int    `json:"char_count"`
	WordCount      int    `json:"word_count"`
	Language       string `json:"language,omitempty"`
	RawContentPath string `json:"raw_content_path,omitempty"`
}

// CreateContent creates content for a source.
func (s *NotebookService) CreateContent(ctx context.Context, input CreateContentInput) (*model.NotebookContent, error) {
	content := &model.NotebookContent{
		ID:             uuid.New().String(),
		NotebookID:     input.NotebookID,
		SourceID:       input.SourceID,
		SourceType:     input.SourceType,
		Title:          input.Title,
		CharCount:      input.CharCount,
		WordCount:      input.WordCount,
		Language:       input.Language,
		RawContentPath: input.RawContentPath,
	}

	if err := s.repo.CreateContent(content); err != nil {
		return nil, fmt.Errorf("failed to create content: %w", err)
	}

	// Update source with content ID
	if err := s.repo.UpdateSourceContent(input.SourceID, content.ID, input.Title); err != nil {
		s.logger.Warn("failed to update source content", zap.Error(err))
	}

	return content, nil
}

// GetContent gets content by ID.
func (s *NotebookService) GetContent(ctx context.Context, id string) (*model.NotebookContent, error) {
	return s.repo.GetContent(id)
}

// ListContent lists all content in a notebook.
func (s *NotebookService) ListContent(ctx context.Context, notebookID string) ([]*model.NotebookContent, error) {
	return s.repo.ListContent(notebookID)
}

// ============================================================================
// Chunk operations
// ============================================================================

// CreateChunksInput is the input for creating chunks.
type CreateChunksInput struct {
	NotebookID string
	ContentID  string
	Chunks     []ChunkData
}

// ChunkData represents a single chunk.
type ChunkData struct {
	Content    string
	StartChar  *int
	EndChar    *int
	PageNumber *int
	StartTime  string
	EndTime    string
	Speaker    string
}

// CreateChunks creates chunks for content.
func (s *NotebookService) CreateChunks(ctx context.Context, input CreateChunksInput) ([]*model.NotebookChunk, error) {
	chunks := make([]*model.NotebookChunk, len(input.Chunks))
	for i, c := range input.Chunks {
		chunks[i] = &model.NotebookChunk{
			ID:         uuid.New().String(),
			NotebookID: input.NotebookID,
			ContentID:  input.ContentID,
			ChunkIndex: i,
			Content:    c.Content,
			StartChar:  c.StartChar,
			EndChar:    c.EndChar,
			PageNumber: c.PageNumber,
			StartTime:  c.StartTime,
			EndTime:    c.EndTime,
			Speaker:    c.Speaker,
		}
	}

	if err := s.repo.CreateChunks(chunks); err != nil {
		return nil, fmt.Errorf("failed to create chunks: %w", err)
	}

	// Update content stats
	if err := s.repo.UpdateContentStats(input.ContentID, len(chunks), 0); err != nil {
		s.logger.Warn("failed to update content stats", zap.Error(err))
	}

	s.logger.Info("chunks created",
		zap.String("content_id", input.ContentID),
		zap.Int("count", len(chunks)),
	)

	return chunks, nil
}

// ListChunks lists chunks for a notebook.
func (s *NotebookService) ListChunks(ctx context.Context, notebookID string) ([]*model.NotebookChunk, error) {
	return s.repo.ListChunks(notebookID)
}

// ListContentChunks lists chunks for specific content.
func (s *NotebookService) ListContentChunks(ctx context.Context, contentID string) ([]*model.NotebookChunk, error) {
	return s.repo.ListContentChunks(contentID)
}

// ============================================================================
// Embedding operations
// ============================================================================

// EmbedChunksInput is the input for embedding chunks.
type EmbedChunksInput struct {
	NotebookID string
	ContentID  string
	ChunkIDs   []string
	Texts      []string
}

// EmbedChunks generates embeddings for chunks and stores them.
func (s *NotebookService) EmbedChunks(ctx context.Context, input EmbedChunksInput) (int, error) {
	if s.embeddingSvc == nil {
		return 0, fmt.Errorf("embedding service not available")
	}

	if len(input.Texts) == 0 {
		return 0, nil
	}

	// Generate embeddings
	embeddings, err := s.embeddingSvc.GenerateEmbeddings(ctx, input.Texts)
	if err != nil {
		return 0, fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Get notebook for vector namespace
	var vectorNamespace string
	if input.NotebookID != "" {
		notebook, err := s.repo.GetByID(input.NotebookID)
		if err == nil && notebook != nil {
			vectorNamespace = notebook.VectorNamespace
		}
	}

	// Store embeddings in vector DB if available
	if s.vectorStore != nil && len(embeddings) > 0 {
		vectorItems := make([]storage.VectorItem, len(embeddings))
		for i, embedding := range embeddings {
			embeddingID := fmt.Sprintf("emb_%s_%d", input.ContentID, i)
			chunkID := ""
			if i < len(input.ChunkIDs) {
				chunkID = input.ChunkIDs[i]
			}

			vectorItems[i] = storage.VectorItem{
				ID:     embeddingID,
				Vector: embedding,
				Metadata: map[string]interface{}{
					"notebook_id":      input.NotebookID,
					"content_id":       input.ContentID,
					"chunk_id":         chunkID,
					"chunk_index":      i,
					"vector_namespace": vectorNamespace,
				},
			}
		}

		if err := s.vectorStore.BatchUpsert(ctx, vectorItems); err != nil {
			s.logger.Warn("failed to store embeddings in vector DB",
				zap.Error(err),
				zap.String("content_id", input.ContentID),
			)
			// Continue - we can still update the chunk IDs
		} else {
			s.logger.Info("embeddings stored in vector DB",
				zap.String("content_id", input.ContentID),
				zap.Int("count", len(vectorItems)),
			)
		}
	}

	// Update chunk embedding IDs in database
	for i, chunkID := range input.ChunkIDs {
		embeddingID := fmt.Sprintf("emb_%s_%d", input.ContentID, i)
		if err := s.repo.UpdateChunkEmbeddingID(chunkID, embeddingID); err != nil {
			s.logger.Warn("failed to update chunk embedding ID",
				zap.String("chunk_id", chunkID),
				zap.Error(err),
			)
		}
	}

	// Update content embedding count
	if err := s.repo.UpdateContentStats(input.ContentID, len(input.ChunkIDs), len(embeddings)); err != nil {
		s.logger.Warn("failed to update content embedding count", zap.Error(err))
	}

	s.logger.Info("chunks embedded",
		zap.String("content_id", input.ContentID),
		zap.Int("count", len(embeddings)),
	)

	return len(embeddings), nil
}

// ============================================================================
// Summary operations
// ============================================================================

// CreateSummaryInput is the input for creating a summary.
type CreateSummaryInput struct {
	NotebookID  string  `json:"notebook_id"`
	ContentID   string  `json:"content_id,omitempty"` // Empty for notebook-level
	SummaryType string  `json:"summary_type"`         // base, deep, custom
	Summary     string  `json:"summary"`
	Provider    string  `json:"provider"`
	Model       string  `json:"model"`
	Language    string  `json:"language,omitempty"`
	TokenCount  int     `json:"token_count"`
	Cost        float64 `json:"cost"`
	ParamsHash  string  `json:"params_hash,omitempty"`
}

// CreateSummary creates a summary.
func (s *NotebookService) CreateSummary(ctx context.Context, input CreateSummaryInput) (*model.NotebookSummary, error) {
	summary := &model.NotebookSummary{
		ID:          uuid.New().String(),
		NotebookID:  input.NotebookID,
		ContentID:   input.ContentID,
		SummaryType: input.SummaryType,
		Summary:     input.Summary,
		Provider:    input.Provider,
		Model:       input.Model,
		Language:    input.Language,
		TokenCount:  input.TokenCount,
		Cost:        input.Cost,
		ParamsHash:  input.ParamsHash,
	}

	if err := s.repo.CreateSummary(summary); err != nil {
		return nil, fmt.Errorf("failed to create summary: %w", err)
	}

	// Update content with summary reference
	if input.ContentID != "" {
		if err := s.repo.UpdateContentSummary(input.ContentID, summary.ID); err != nil {
			s.logger.Warn("failed to update content summary", zap.Error(err))
		}
	}

	s.logger.Info("summary created",
		zap.String("summary_id", summary.ID),
		zap.String("notebook_id", input.NotebookID),
		zap.String("provider", input.Provider),
	)

	return summary, nil
}

// GetSummary gets a summary by ID.
func (s *NotebookService) GetSummary(ctx context.Context, id string) (*model.NotebookSummary, error) {
	return s.repo.GetSummary(id)
}

// GetCachedSummary tries to get a cached summary by params hash.
func (s *NotebookService) GetCachedSummary(ctx context.Context, notebookID, contentID, paramsHash string) (*model.NotebookSummary, error) {
	return s.repo.GetSummaryByHash(notebookID, contentID, paramsHash)
}

// ListSummaries lists all summaries in a notebook.
func (s *NotebookService) ListSummaries(ctx context.Context, notebookID string) ([]*model.NotebookSummary, error) {
	return s.repo.ListSummaries(notebookID)
}

// ============================================================================
// Workflow instance operations
// ============================================================================

// CreateWorkflowInstanceInput is the input for creating a workflow instance.
type CreateWorkflowInstanceInput struct {
	ID           string
	WorkflowType string
	NotebookID   string
	SourceID     string
	Input        map[string]any
}

// CreateWorkflowInstance creates a workflow instance record.
func (s *NotebookService) CreateWorkflowInstance(ctx context.Context, input CreateWorkflowInstanceInput) (*model.WorkflowInstance, error) {
	instance := &model.WorkflowInstance{
		ID:           input.ID,
		WorkflowType: input.WorkflowType,
		NotebookID:   input.NotebookID,
		SourceID:     input.SourceID,
		Status:       model.WorkflowInstanceStatusPending,
		Input:        input.Input,
	}

	if err := s.repo.CreateWorkflowInstance(instance); err != nil {
		return nil, fmt.Errorf("failed to create workflow instance: %w", err)
	}

	return instance, nil
}

// GetWorkflowInstance gets a workflow instance by ID.
func (s *NotebookService) GetWorkflowInstance(ctx context.Context, id string) (*model.WorkflowInstance, error) {
	return s.repo.GetWorkflowInstance(id)
}

// UpdateWorkflowStatus updates a workflow instance status.
func (s *NotebookService) UpdateWorkflowStatus(ctx context.Context, id string, status model.WorkflowInstanceStatus, errorMsg string) error {
	return s.repo.UpdateWorkflowInstanceStatus(id, status, errorMsg)
}

// ListWorkflowInstances lists workflow instances for a notebook.
func (s *NotebookService) ListWorkflowInstances(ctx context.Context, notebookID string, limit int) ([]*model.WorkflowInstance, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.ListWorkflowInstances(notebookID, limit)
}

// CleanupOldWorkflows deletes old completed workflow instances.
func (s *NotebookService) CleanupOldWorkflows(ctx context.Context, olderThan time.Duration) error {
	before := time.Now().Add(-olderThan)
	return s.repo.CleanupOldWorkflowInstances(before)
}

// ============================================================================
// Helper functions
// ============================================================================

func generateVectorNamespace(ownerID int64, name string) string {
	hash := sha256.Sum256([]byte(fmt.Sprintf("%d:%s:%d", ownerID, name, time.Now().UnixNano())))
	return fmt.Sprintf("nb_%s", hex.EncodeToString(hash[:8]))
}

// ============================================================================
// RAG query
// ============================================================================

// NotebookQueryInput is the input for querying a notebook.
type NotebookQueryInput struct {
	NotebookID string
	OwnerID    int64
	Query      string
	TopK       int
}

// NotebookCitation is a chunk used as a source in a notebook query response.
type NotebookCitation struct {
	ChunkID     string  `json:"chunk_id"`
	ContentID   string  `json:"content_id"`
	Title       string  `json:"title,omitempty"`
	TextPreview string  `json:"text_preview"`
	Score       float32 `json:"score"`
	StartTime   string  `json:"start_time,omitempty"`
	EndTime     string  `json:"end_time,omitempty"`
	PageNumber  *int    `json:"page_number,omitempty"`
}

// NotebookQueryResult is the result of a notebook RAG query.
type NotebookQueryResult struct {
	Answer     string             `json:"answer"`
	Citations  []NotebookCitation `json:"citations,omitempty"`
	TokenCount int                `json:"token_count"`
	Cost       float64            `json:"cost"`
	Model      string             `json:"model"`
	Provider   string             `json:"provider"`
}

// QueryNotebook queries a notebook using vector search + LLM.
func (s *NotebookService) QueryNotebook(ctx context.Context, input NotebookQueryInput) (*NotebookQueryResult, error) {
	notebook, err := s.repo.GetByIDAndOwner(input.NotebookID, input.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get notebook: %w", err)
	}

	if notebook == nil {
		return nil, fmt.Errorf("notebook not found")
	}

	topK := input.TopK
	if topK <= 0 {
		topK = 5
	}

	// Retrieve relevant chunks via semantic search
	chunks, scores := s.retrieveNotebookChunks(ctx, input.NotebookID, input.Query, topK)

	// Build context from chunks
	contextText := s.buildNotebookContext(chunks, notebook.Name)

	// If no LLM provider, return citations only
	if s.providerFactory == nil {
		return &NotebookQueryResult{
			Answer:    "AI provider not configured. Retrieved chunks are available in citations.",
			Citations: buildNotebookCitations(chunks, scores),
		}, nil
	}

	// Build messages
	messages := []Message{
		{
			Role:    "system",
			Content: contextText,
		},
		{
			Role:    "user",
			Content: input.Query,
		},
	}

	provider, err := s.providerFactory.GetDefaultProvider()
	if err != nil {
		return nil, fmt.Errorf("failed to get AI provider: %w", err)
	}

	resp, err := provider.GenerateCompletion(ctx, &CompletionRequest{
		Messages: messages,
	})
	if err != nil {
		return nil, fmt.Errorf("LLM completion failed: %w", err)
	}

	var cost float64

	modelName := resp.Model
	modelInfo, _ := provider.GetModelInfo(modelName)

	if modelInfo != nil {
		cost = float64(resp.InputTokens)*modelInfo.InputPrice +
			float64(resp.OutputTokens)*modelInfo.OutputPrice
	}

	s.logger.Info("notebook query completed",
		zap.String("notebook_id", input.NotebookID),
		zap.Int("chunks_retrieved", len(chunks)),
		zap.Int("total_tokens", resp.TotalTokens),
	)

	return &NotebookQueryResult{
		Answer:     resp.Content,
		Citations:  buildNotebookCitations(chunks, scores),
		TokenCount: resp.TotalTokens,
		Cost:       cost,
		Model:      modelName,
		Provider:   provider.GetProviderName(),
	}, nil
}

// retrieveNotebookChunks retrieves relevant chunks from the vector store.
func (s *NotebookService) retrieveNotebookChunks(ctx context.Context, notebookID, query string, topK int) ([]*model.NotebookChunk, []float32) {
	if s.embeddingSvc == nil || s.vectorStore == nil {
		s.logger.Warn("embedding service or vector store not available, skipping semantic search")
		return nil, nil
	}

	embedding, err := s.embeddingSvc.GenerateEmbedding(ctx, query)
	if err != nil {
		s.logger.Warn("failed to generate query embedding", zap.Error(err))
		return nil, nil
	}

	results, err := s.vectorStore.Search(ctx, embedding, topK, map[string]interface{}{
		"notebook_id": notebookID,
	})
	if err != nil {
		s.logger.Warn("vector search failed", zap.Error(err))
		return nil, nil
	}

	if len(results) == 0 {
		return nil, nil
	}

	embeddingIDs := make([]string, len(results))
	scoreMap := make(map[string]float32, len(results))

	for i, r := range results {
		embeddingIDs[i] = r.ID
		scoreMap[r.ID] = r.Score
	}

	chunks, err := s.repo.GetChunksByEmbeddingIDs(embeddingIDs)
	if err != nil {
		s.logger.Warn("failed to fetch chunks by embedding IDs", zap.Error(err))
		return nil, nil
	}

	scores := make([]float32, len(chunks))
	for i, c := range chunks {
		scores[i] = scoreMap[c.EmbeddingID]
	}

	return chunks, scores
}

// buildNotebookContext builds the system prompt with retrieved context.
func (s *NotebookService) buildNotebookContext(chunks []*model.NotebookChunk, notebookName string) string {
	var sb strings.Builder

	sb.WriteString("You are a helpful assistant answering questions about a notebook titled \"")
	sb.WriteString(notebookName)
	sb.WriteString("\". ")
	sb.WriteString("Use only the provided context to answer. If the answer is not in the context, say so honestly.\n\n")

	if len(chunks) == 0 {
		sb.WriteString("No context available.")
		return sb.String()
	}

	sb.WriteString("Relevant context:\n\n")

	for i, chunk := range chunks {
		sb.WriteString(fmt.Sprintf("[%d] ", i+1))

		if chunk.StartTime != "" {
			sb.WriteString(fmt.Sprintf("[%s] ", chunk.StartTime))
		}

		if chunk.PageNumber != nil {
			sb.WriteString(fmt.Sprintf("[page %d] ", *chunk.PageNumber))
		}

		if chunk.Speaker != "" {
			sb.WriteString(fmt.Sprintf("<%s> ", chunk.Speaker))
		}

		sb.WriteString(chunk.Content)
		sb.WriteString("\n\n")
	}

	return sb.String()
}

// buildNotebookCitations builds citation objects from chunks and scores.
func buildNotebookCitations(chunks []*model.NotebookChunk, scores []float32) []NotebookCitation {
	if len(chunks) == 0 {
		return nil
	}

	citations := make([]NotebookCitation, len(chunks))

	for i, chunk := range chunks {
		preview := chunk.Content
		if len(preview) > 200 {
			preview = preview[:200] + "..."
		}

		var score float32
		if i < len(scores) {
			score = scores[i]
		}

		citations[i] = NotebookCitation{
			ChunkID:     chunk.ID,
			ContentID:   chunk.ContentID,
			TextPreview: preview,
			Score:       score,
			StartTime:   chunk.StartTime,
			EndTime:     chunk.EndTime,
			PageNumber:  chunk.PageNumber,
		}
	}

	return citations
}
