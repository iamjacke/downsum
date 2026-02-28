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

	"github.com/Jacke/downsum/internal/llm"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/reranker"
	"github.com/Jacke/downsum/internal/retrieval"
	"github.com/Jacke/downsum/internal/storage"
)

// NotebookService handles notebook-related business logic.
type NotebookService struct {
	logger          *zap.Logger
	repo            model.NotebookRepository
	embeddingSvc    *EmbeddingService
	vectorStore     storage.VectorStore
	providerFactory *ProviderFactory
	llmRouter       *llm.Router
	hierRetriever   *retrieval.HierarchicalRetriever
	reranker        reranker.Reranker
	budgetMgr       *retrieval.BudgetManager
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

// SetHierarchicalRetriever sets the hierarchical retriever for L1→L2→L3 search.
func (s *NotebookService) SetHierarchicalRetriever(r *retrieval.HierarchicalRetriever) {
	s.hierRetriever = r
}

// SetReranker sets the reranker for post-retrieval reranking.
func (s *NotebookService) SetReranker(r reranker.Reranker) {
	s.reranker = r
}

// SetBudgetManager sets the budget manager for context window control.
func (s *NotebookService) SetBudgetManager(bm *retrieval.BudgetManager) {
	s.budgetMgr = bm
}

// SetLLMRouter sets the LLM router for intelligent provider selection.
func (s *NotebookService) SetLLMRouter(r *llm.Router) {
	s.llmRouter = r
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
func (s *NotebookService) CreateNotebook(_ context.Context, input CreateNotebookInput) (*model.Notebook, error) {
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
func (s *NotebookService) GetNotebook(_ context.Context, id string, ownerID int64) (*model.Notebook, error) {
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
func (s *NotebookService) ListNotebooks(_ context.Context, ownerID int64) ([]*model.Notebook, error) {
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
func (s *NotebookService) UpdateNotebook(_ context.Context, input UpdateNotebookInput) (*model.Notebook, error) {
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
func (s *NotebookService) AddSource(_ context.Context, input AddSourceInput) (*model.NotebookSource, error) {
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
func (s *NotebookService) GetSource(_ context.Context, id string) (*model.NotebookSource, error) {
	return s.repo.GetSource(id)
}

// ListSources lists all sources in a notebook.
func (s *NotebookService) ListSources(_ context.Context, notebookID string, ownerID int64) ([]*model.NotebookSource, error) {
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
func (s *NotebookService) UpdateSourceStatus(_ context.Context, id string, status model.NotebookSourceStatus, errorMsg string) error {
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
func (s *NotebookService) CreateContent(_ context.Context, input CreateContentInput) (*model.NotebookContent, error) {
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
func (s *NotebookService) GetContent(_ context.Context, id string) (*model.NotebookContent, error) {
	return s.repo.GetContent(id)
}

// ListContent lists all content in a notebook.
func (s *NotebookService) ListContent(_ context.Context, notebookID string) ([]*model.NotebookContent, error) {
	return s.repo.ListContent(notebookID)
}

// UpdateContentFullText updates the full text cache for a content item.
func (s *NotebookService) UpdateContentFullText(_ context.Context, id, fullText string) error {
	return s.repo.UpdateContentFullText(id, fullText)
}

// UpdateContentSummaryText updates the summary text cache for a content item.
func (s *NotebookService) UpdateContentSummaryText(_ context.Context, id, summaryText string) error {
	return s.repo.UpdateContentSummaryText(id, summaryText)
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
	Level      int    // 1=section, 2=paragraph, 3=sentence; defaults to 3 if 0
	ParentID   string // empty for L1
	CharStart  int
	CharEnd    int
	StartChar  *int
	EndChar    *int
	PageNumber *int
	StartTime  string
	EndTime    string
	Speaker    string
}

// CreateChunks creates chunks for content.
func (s *NotebookService) CreateChunks(_ context.Context, input CreateChunksInput) ([]*model.NotebookChunk, error) {
	chunks := make([]*model.NotebookChunk, len(input.Chunks))
	for i, c := range input.Chunks {
		level := c.Level
		if level == 0 {
			level = 3
		}

		chunks[i] = &model.NotebookChunk{
			ID:         uuid.New().String(),
			NotebookID: input.NotebookID,
			ContentID:  input.ContentID,
			ChunkIndex: i,
			Content:    c.Content,
			Level:      level,
			ParentID:   c.ParentID,
			CharStart:  c.CharStart,
			CharEnd:    c.CharEnd,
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
func (s *NotebookService) ListChunks(_ context.Context, notebookID string) ([]*model.NotebookChunk, error) {
	return s.repo.ListChunks(notebookID)
}

// ListContentChunks lists chunks for specific content.
func (s *NotebookService) ListContentChunks(_ context.Context, contentID string) ([]*model.NotebookChunk, error) {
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
	Levels     []int    // parallel to Texts, defaults to 3 if empty/zero
	ParentIDs  []string // parallel to Texts; parent chunk IDs for L3 → L2 scoping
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

			chunkLevel := 3
			if i < len(input.Levels) && input.Levels[i] > 0 {
				chunkLevel = input.Levels[i]
			}

			chunkContent := ""
			if i < len(input.Texts) {
				chunkContent = input.Texts[i]
			}

			parentID := ""
			if i < len(input.ParentIDs) {
				parentID = input.ParentIDs[i]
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
					"level":            chunkLevel,
					"content":          chunkContent,
					"parent_id":        parentID,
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
func (s *NotebookService) CreateSummary(_ context.Context, input CreateSummaryInput) (*model.NotebookSummary, error) {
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
func (s *NotebookService) GetSummary(_ context.Context, id string) (*model.NotebookSummary, error) {
	return s.repo.GetSummary(id)
}

// GetCachedSummary tries to get a cached summary by params hash.
func (s *NotebookService) GetCachedSummary(_ context.Context, notebookID, contentID, paramsHash string) (*model.NotebookSummary, error) {
	return s.repo.GetSummaryByHash(notebookID, contentID, paramsHash)
}

// ListSummaries lists all summaries in a notebook.
func (s *NotebookService) ListSummaries(_ context.Context, notebookID string) ([]*model.NotebookSummary, error) {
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
func (s *NotebookService) CreateWorkflowInstance(_ context.Context, input CreateWorkflowInstanceInput) (*model.WorkflowInstance, error) {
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
func (s *NotebookService) GetWorkflowInstance(_ context.Context, id string) (*model.WorkflowInstance, error) {
	return s.repo.GetWorkflowInstance(id)
}

// UpdateWorkflowStatus updates a workflow instance status.
func (s *NotebookService) UpdateWorkflowStatus(_ context.Context, id string, status model.WorkflowInstanceStatus, errorMsg string) error {
	return s.repo.UpdateWorkflowInstanceStatus(id, status, errorMsg)
}

// ListWorkflowInstances lists workflow instances for a notebook.
func (s *NotebookService) ListWorkflowInstances(_ context.Context, notebookID string, limit int) ([]*model.WorkflowInstance, error) {
	if limit <= 0 {
		limit = 50
	}

	return s.repo.ListWorkflowInstances(notebookID, limit)
}

// CleanupOldWorkflows deletes old completed workflow instances.
func (s *NotebookService) CleanupOldWorkflows(_ context.Context, olderThan time.Duration) error {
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
	SessionID  string        // optional: for conversation persistence
	UserTier   string        // "free", "pro", "enterprise"; defaults to "free"
	QueryType  llm.QueryType // "general", "code", "math", "deep_reasoning"; defaults to "general"
}

// NotebookQueryResult is the result of a notebook RAG query.
type NotebookQueryResult struct {
	Answer     string                   `json:"answer"`
	Citations  []model.NotebookCitation `json:"citations,omitempty"`
	TokenCount int                      `json:"token_count"`
	Cost       float64                  `json:"cost"`
	Model      string                   `json:"model"`
	Provider   string                   `json:"provider"`
	LatencyMs  int64                    `json:"latency_ms"`
}

// QueryNotebook queries a notebook using vector search + LLM.
func (s *NotebookService) QueryNotebook(ctx context.Context, input NotebookQueryInput) (*NotebookQueryResult, error) {
	start := time.Now()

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

	// Build context — use BudgetManager if available, otherwise simple context
	var systemPrompt, docsBlock string

	if s.budgetMgr != nil && len(chunks) > 0 {
		rankedChunks := chunksToRanked(chunks, scores)
		sources := s.buildRetrievalSources(ctx, input.NotebookID)
		contextItems := s.budgetMgr.BuildContext(sources, rankedChunks, input.Query)
		systemPrompt, docsBlock = buildContextPrompt(contextItems, notebook.Name)
	} else {
		systemPrompt, docsBlock = s.buildNotebookPrompt(chunks, notebook.Name)
	}

	// If no LLM provider, return citations only
	if s.llmRouter == nil && s.providerFactory == nil {
		return &NotebookQueryResult{
			Answer:    "AI provider not configured. Retrieved chunks are available in citations.",
			Citations: buildNotebookCitations(chunks, scores),
			LatencyMs: time.Since(start).Milliseconds(),
		}, nil
	}

	// Resolve tier and query type
	tier := resolveUserTier(input.UserTier)

	queryType := input.QueryType
	if queryType == "" {
		queryType = llm.QueryTypeGeneral
	}

	// Load session history if session ID provided
	var session *model.NotebookSession

	var historyMessages []model.SessionMessage

	if input.SessionID != "" {
		session, err = s.repo.GetSession(input.SessionID)
		if err != nil {
			s.logger.Warn("failed to load session", zap.String("session_id", input.SessionID), zap.Error(err))
		}

		if session != nil {
			if parseErr := session.ParseMessages(); parseErr == nil {
				historyMessages = session.Messages
			}
		}
	}

	citations := buildNotebookCitations(chunks, scores)

	// Use LLM router if available, otherwise fall back to providerFactory
	if s.llmRouter != nil {
		chatResp, routerErr := s.llmRouter.Complete(ctx, llm.RoutingRequest{
			Tier:          tier,
			QueryType:     queryType,
			ContextTokens: estimateTokens(docsBlock),
		}, llm.ChatRequest{
			SystemPrompt: systemPrompt,
			DocsBlock:    docsBlock,
			Messages:     toLLMMessages(historyMessages, input.Query),
			MaxTokens:    4096,
			UseCache:     docsBlock != "",
		})
		if routerErr != nil {
			return nil, fmt.Errorf("LLM completion failed: %w", routerErr)
		}

		persistSession(session, input.Query, chatResp.Content, citations, s.repo, s.logger)

		s.logger.Info("notebook query completed (llm router)",
			zap.String("notebook_id", input.NotebookID),
			zap.Int("chunks_retrieved", len(chunks)),
			zap.Int("input_tokens", chatResp.InputTokens),
			zap.Int("output_tokens", chatResp.OutputTokens),
			zap.String("provider", chatResp.Provider),
		)

		return &NotebookQueryResult{
			Answer:     chatResp.Content,
			Citations:  citations,
			TokenCount: chatResp.InputTokens + chatResp.OutputTokens,
			Model:      chatResp.Model,
			Provider:   chatResp.Provider,
			LatencyMs:  time.Since(start).Milliseconds(),
		}, nil
	}

	// Fallback: use providerFactory (merges system+docs into single system message)
	combined := systemPrompt
	if docsBlock != "" {
		combined += "\n\n" + docsBlock
	}

	messages := []Message{
		{Role: "system", Content: combined},
	}
	for _, m := range historyMessages {
		messages = append(messages, Message{Role: m.Role, Content: m.Content})
	}

	messages = append(messages, Message{Role: "user", Content: input.Query})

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

	persistSession(session, input.Query, resp.Content, citations, s.repo, s.logger)

	s.logger.Info("notebook query completed",
		zap.String("notebook_id", input.NotebookID),
		zap.Int("chunks_retrieved", len(chunks)),
		zap.Int("total_tokens", resp.TotalTokens),
	)

	return &NotebookQueryResult{
		Answer:     resp.Content,
		Citations:  citations,
		TokenCount: resp.TotalTokens,
		Cost:       cost,
		Model:      modelName,
		Provider:   provider.GetProviderName(),
		LatencyMs:  time.Since(start).Milliseconds(),
	}, nil
}

// buildRetrievalSources loads NotebookContent items and converts them to retrieval Sources.
func (s *NotebookService) buildRetrievalSources(_ context.Context, notebookID string) []retrieval.Source {
	contents, err := s.repo.ListContent(notebookID)
	if err != nil {
		s.logger.Warn("failed to load content for budget manager", zap.Error(err))
		return nil
	}

	sources := make([]retrieval.Source, len(contents))
	for i, c := range contents {
		sources[i] = retrieval.Source{
			ID:       c.ID,
			Title:    c.Title,
			FullText: c.FullText,
			Summary:  c.SummaryText,
		}
	}

	return sources
}

// buildContextPrompt splits BudgetManager ContextItems into a system prompt
// (stable instruction) and a separate docs block (cacheable by Anthropic).
func buildContextPrompt(items []retrieval.ContextItem, notebookName string) (systemPrompt, docsBlock string) {
	systemPrompt = fmt.Sprintf(
		"You are a helpful assistant answering questions about a notebook titled %q. "+
			"Use only the provided context to answer. If the answer is not in the context, say so honestly.",
		notebookName,
	)

	if len(items) == 0 {
		return systemPrompt, ""
	}

	var sb strings.Builder
	sb.WriteString("## Source Documents\n\n")

	for i, item := range items {
		fmt.Fprintf(&sb, "### [%d] %s (%s)\n\n", i+1, item.Title, item.Mode)
		sb.WriteString(item.Content)
		sb.WriteString("\n\n---\n\n")
	}

	return systemPrompt, sb.String()
}

// retrieveNotebookChunks retrieves relevant chunks from the vector store.
// When a HierarchicalRetriever is set it tries L1→L2→L3 search first,
// falling through to flat vector search on failure.
// After retrieval, chunks are reranked if a reranker is available.
func (s *NotebookService) retrieveNotebookChunks(ctx context.Context, notebookID, query string, topK int) ([]*model.NotebookChunk, []float32) {
	var chunks []*model.NotebookChunk

	var scores []float32

	// Try hierarchical retrieval first
	if s.hierRetriever != nil {
		hierChunks, err := s.hierRetriever.Retrieve(ctx, query, map[string]any{"notebook_id": notebookID})
		if err == nil && len(hierChunks) > 0 {
			chunks, scores = s.convertHierResults(hierChunks, topK)
		}

		if err != nil {
			s.logger.Warn("hierarchical retrieval failed, falling back to flat search", zap.Error(err))
		}
	}

	// Fall through to flat search if hierarchical returned nothing
	if len(chunks) == 0 {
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

		dbChunks, err := s.repo.GetChunksByEmbeddingIDs(embeddingIDs)
		if err != nil {
			s.logger.Warn("failed to fetch chunks by embedding IDs", zap.Error(err))
			return nil, nil
		}

		chunks = dbChunks

		scores = make([]float32, len(chunks))
		for i, c := range chunks {
			scores[i] = scoreMap[c.EmbeddingID]
		}
	}

	// Rerank retrieved chunks if reranker is available
	if s.reranker != nil && len(chunks) > 1 {
		chunks, scores = s.rerankNotebookChunks(ctx, query, chunks, scores)
	}

	return chunks, scores
}

// rerankNotebookChunks applies cross-encoder reranking to the retrieved chunks.
func (s *NotebookService) rerankNotebookChunks(ctx context.Context, query string, chunks []*model.NotebookChunk, scores []float32) ([]*model.NotebookChunk, []float32) {
	docs := make([]reranker.Document, len(chunks))
	for i, c := range chunks {
		score := float64(0)
		if i < len(scores) {
			score = float64(scores[i])
		}

		docs[i] = reranker.Document{ID: c.ID, Content: c.Content, Score: score}
	}

	reranked, err := s.reranker.Rerank(ctx, query, docs, len(docs))
	if err != nil {
		s.logger.Warn("rerank failed, using original order", zap.Error(err))
		return chunks, scores
	}

	// Map reranked back to chunks
	chunkMap := make(map[string]*model.NotebookChunk, len(chunks))
	for _, c := range chunks {
		chunkMap[c.ID] = c
	}

	result := make([]*model.NotebookChunk, 0, len(reranked))

	resultScores := make([]float32, 0, len(reranked))
	for _, r := range reranked {
		if c, ok := chunkMap[r.ID]; ok {
			result = append(result, c)
			resultScores = append(resultScores, float32(r.RerankScore))
		}
	}

	return result, resultScores
}

// convertHierResults converts hierarchical RankedChunks to NotebookChunks by
// looking up chunk IDs in the repository.
func (s *NotebookService) convertHierResults(ranked []retrieval.RankedChunk, topK int) ([]*model.NotebookChunk, []float32) {
	if topK > len(ranked) {
		topK = len(ranked)
	}

	ranked = ranked[:topK]

	ids := make([]string, len(ranked))

	scoreMap := make(map[string]float32, len(ranked))
	for i, rc := range ranked {
		ids[i] = rc.Chunk.ID
		scoreMap[rc.Chunk.ID] = float32(rc.Score)
	}

	// Try by chunk ID first (most reliable)
	chunks, err := s.repo.GetChunksByIDs(ids)
	if err != nil || len(chunks) == 0 {
		// Fallback: try by embedding ID
		chunks, err = s.repo.GetChunksByEmbeddingIDs(ids)
	}

	if err != nil || len(chunks) == 0 {
		// Last resort: build synthetic chunks from ranked metadata
		chunks = make([]*model.NotebookChunk, len(ranked))
		for i, rc := range ranked {
			chunks[i] = &model.NotebookChunk{
				ID:        rc.Chunk.ID,
				ContentID: rc.Chunk.SourceID,
				Content:   rc.Chunk.Content,
				Level:     rc.Chunk.Level,
				CharStart: rc.Chunk.CharStart,
				CharEnd:   rc.Chunk.CharEnd,
			}
		}
	}

	scores := make([]float32, len(chunks))
	for i, c := range chunks {
		if s, ok := scoreMap[c.ID]; ok {
			scores[i] = s
		} else if s, ok := scoreMap[c.EmbeddingID]; ok {
			scores[i] = s
		}
	}

	return chunks, scores
}

// buildNotebookPrompt builds a system prompt and docs block from flat chunks.
func (s *NotebookService) buildNotebookPrompt(chunks []*model.NotebookChunk, notebookName string) (systemPrompt, docsBlock string) {
	systemPrompt = fmt.Sprintf(
		"You are a helpful assistant answering questions about a notebook titled %q. "+
			"Use only the provided context to answer. If the answer is not in the context, say so honestly.",
		notebookName,
	)

	if len(chunks) == 0 {
		return systemPrompt, ""
	}

	var sb strings.Builder
	sb.WriteString("## Relevant Context\n\n")

	for i, chunk := range chunks {
		fmt.Fprintf(&sb, "[%d] ", i+1)

		if chunk.StartTime != "" {
			fmt.Fprintf(&sb, "[%s] ", chunk.StartTime)
		}

		if chunk.PageNumber != nil {
			fmt.Fprintf(&sb, "[page %d] ", *chunk.PageNumber)
		}

		if chunk.Speaker != "" {
			fmt.Fprintf(&sb, "<%s> ", chunk.Speaker)
		}

		sb.WriteString(chunk.Content)
		sb.WriteString("\n\n")
	}

	return systemPrompt, sb.String()
}

// ============================================================================
// Session operations
// ============================================================================

// CreateSession creates a new chat session for a notebook.
func (s *NotebookService) CreateSession(_ context.Context, notebookID string, ownerID int64) (*model.NotebookSession, error) {
	// Verify notebook exists and belongs to owner
	notebook, err := s.repo.GetByIDAndOwner(notebookID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get notebook: %w", err)
	}

	if notebook == nil {
		return nil, fmt.Errorf("notebook not found")
	}

	session := &model.NotebookSession{
		ID:           uuid.New().String(),
		NotebookID:   notebookID,
		OwnerID:      ownerID,
		Messages:     []model.SessionMessage{},
		MessagesJSON: "[]",
	}

	if err := s.repo.CreateSession(session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	s.logger.Info("session created",
		zap.String("session_id", session.ID),
		zap.String("notebook_id", notebookID),
	)

	return session, nil
}

// GetSession gets a session by ID.
func (s *NotebookService) GetSession(_ context.Context, id string) (*model.NotebookSession, error) {
	session, err := s.repo.GetSession(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	if session == nil {
		return nil, fmt.Errorf("session not found")
	}

	if err := session.ParseMessages(); err != nil {
		return nil, fmt.Errorf("failed to parse messages: %w", err)
	}

	return session, nil
}

// ListNotebookSessions lists all sessions for a notebook.
func (s *NotebookService) ListNotebookSessions(_ context.Context, notebookID string, ownerID int64, limit int) ([]*model.NotebookSession, error) {
	// Verify notebook belongs to owner
	notebook, err := s.repo.GetByIDAndOwner(notebookID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get notebook: %w", err)
	}

	if notebook == nil {
		return nil, fmt.Errorf("notebook not found")
	}

	if limit <= 0 {
		limit = 50
	}

	sessions, err := s.repo.ListNotebookSessions(notebookID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}

	for _, sess := range sessions {
		_ = sess.ParseMessages()
	}

	return sessions, nil
}

// DeleteSession deletes a session.
func (s *NotebookService) DeleteSession(_ context.Context, id string, ownerID int64) error {
	session, err := s.repo.GetSession(id)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	if session == nil {
		return fmt.Errorf("session not found")
	}

	if session.OwnerID != ownerID {
		return fmt.Errorf("not authorized to delete this session")
	}

	return s.repo.DeleteSession(id)
}

// StreamQueryNotebook queries a notebook with streaming LLM response via SSE.
// It returns a channel of StreamChunks plus the pre-computed citations.
func (s *NotebookService) StreamQueryNotebook(ctx context.Context, input NotebookQueryInput) (<-chan llm.StreamChunk, []model.NotebookCitation, error) {
	notebook, err := s.repo.GetByIDAndOwner(input.NotebookID, input.OwnerID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get notebook: %w", err)
	}

	if notebook == nil {
		return nil, nil, fmt.Errorf("notebook not found")
	}

	if s.llmRouter == nil {
		return nil, nil, fmt.Errorf("LLM router not configured — streaming requires an LLM router")
	}

	topK := input.TopK
	if topK <= 0 {
		topK = 5
	}

	// Retrieve relevant chunks
	chunks, scores := s.retrieveNotebookChunks(ctx, input.NotebookID, input.Query, topK)

	// Build context
	var systemPrompt, docsBlock string

	if s.budgetMgr != nil && len(chunks) > 0 {
		rankedChunks := chunksToRanked(chunks, scores)
		sources := s.buildRetrievalSources(ctx, input.NotebookID)
		contextItems := s.budgetMgr.BuildContext(sources, rankedChunks, input.Query)
		systemPrompt, docsBlock = buildContextPrompt(contextItems, notebook.Name)
	} else {
		systemPrompt, docsBlock = s.buildNotebookPrompt(chunks, notebook.Name)
	}

	// Load session history
	var historyMessages []model.SessionMessage

	if input.SessionID != "" {
		session, sessionErr := s.repo.GetSession(input.SessionID)
		if sessionErr == nil && session != nil {
			if parseErr := session.ParseMessages(); parseErr == nil {
				historyMessages = session.Messages
			}
		}
	}

	citations := buildNotebookCitations(chunks, scores)

	// Resolve tier and query type
	tier := resolveUserTier(input.UserTier)

	queryType := input.QueryType
	if queryType == "" {
		queryType = llm.QueryTypeGeneral
	}

	// Get streaming provider via router
	provider, err := s.llmRouter.Route(llm.RoutingRequest{
		Tier:          tier,
		QueryType:     queryType,
		ContextTokens: estimateTokens(docsBlock),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("no LLM provider available: %w", err)
	}

	streamProvider, ok := provider.(llm.StreamingProvider)
	if !ok {
		return nil, nil, fmt.Errorf("provider %s does not support streaming", provider.Name())
	}

	ch, err := streamProvider.ChatStream(ctx, llm.ChatRequest{
		SystemPrompt: systemPrompt,
		DocsBlock:    docsBlock,
		Messages:     toLLMMessages(historyMessages, input.Query),
		MaxTokens:    4096,
		UseCache:     docsBlock != "",
	})
	if err != nil {
		return nil, nil, fmt.Errorf("streaming failed: %w", err)
	}

	return ch, citations, nil
}

// resolveUserTier maps a user-supplied tier string to an llm.Tier constant.
// Falls back to TierFree when empty or unknown.
func resolveUserTier(tier string) string {
	switch tier {
	case llm.TierPro:
		return llm.TierPro
	case llm.TierEnterprise:
		return llm.TierEnterprise
	default:
		return llm.TierFree
	}
}

// chunksToRanked converts NotebookChunks + score slice into retrieval.RankedChunk slice.
func chunksToRanked(chunks []*model.NotebookChunk, scores []float32) []retrieval.RankedChunk {
	ranked := make([]retrieval.RankedChunk, len(chunks))
	for i, c := range chunks {
		score := float64(0)
		if i < len(scores) {
			score = float64(scores[i])
		}

		ranked[i] = retrieval.RankedChunk{
			Chunk: retrieval.Chunk{
				ID:        c.ID,
				SourceID:  c.ContentID,
				Content:   c.Content,
				Level:     c.Level,
				CharStart: c.CharStart,
				CharEnd:   c.CharEnd,
			},
			Score: score,
		}
	}

	return ranked
}

// persistSession appends user+assistant messages (with citations) to the session if it exists.
func persistSession(session *model.NotebookSession, query, answer string, citations []model.NotebookCitation, repo model.NotebookRepository, logger *zap.Logger) {
	if session == nil {
		return
	}

	now := time.Now()

	session.Messages = append(session.Messages,
		model.SessionMessage{Role: "user", Content: query, CreatedAt: now},
		model.SessionMessage{Role: "assistant", Content: answer, Citations: citations, CreatedAt: now},
	)
	if err := session.SerializeMessages(); err == nil {
		if err := repo.UpdateSessionMessages(session.ID, session.MessagesJSON); err != nil {
			logger.Warn("failed to update session messages", zap.Error(err))
		}
	}
}

// toLLMMessages converts session history + a new user query into llm.Message slice.
func toLLMMessages(history []model.SessionMessage, query string) []llm.Message {
	msgs := make([]llm.Message, 0, len(history)+1)
	for _, m := range history {
		msgs = append(msgs, llm.Message{Role: m.Role, Content: m.Content})
	}

	msgs = append(msgs, llm.Message{Role: "user", Content: query})

	return msgs
}

// estimateTokens returns a rough token count (~4 chars per token).
func estimateTokens(text string) int {
	return len(text) / 4
}

// buildNotebookCitations builds citation objects from chunks and scores.
func buildNotebookCitations(chunks []*model.NotebookChunk, scores []float32) []model.NotebookCitation {
	if len(chunks) == 0 {
		return nil
	}

	citations := make([]model.NotebookCitation, len(chunks))

	for i, chunk := range chunks {
		preview := chunk.Content
		if len(preview) > 200 {
			preview = preview[:200] + "..."
		}

		var score float32
		if i < len(scores) {
			score = scores[i]
		}

		citations[i] = model.NotebookCitation{
			ChunkID:     chunk.ID,
			ContentID:   chunk.ContentID,
			TextPreview: preview,
			Score:       score,
			CharStart:   chunk.CharStart,
			CharEnd:     chunk.CharEnd,
			StartTime:   chunk.StartTime,
			EndTime:     chunk.EndTime,
			PageNumber:  chunk.PageNumber,
		}
	}

	return citations
}
