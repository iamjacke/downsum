// Package repository provides data access layer implementations for all domain entities.
package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

// NotebookRepository implements model.NotebookRepository
type NotebookRepository struct {
	db *sqlx.DB
}

// NewNotebookRepository creates a new NotebookRepository
func NewNotebookRepository(db *sqlx.DB) *NotebookRepository {
	return &NotebookRepository{db: db}
}

// ============================================================================
// Notebook CRUD
// ============================================================================

// Create creates a new notebook
func (r *NotebookRepository) Create(notebook *model.Notebook) error {
	if err := notebook.SerializeSettings(); err != nil {
		return fmt.Errorf("failed to serialize settings: %w", err)
	}

	query := `
		INSERT INTO notebooks (id, name, description, owner_id, vector_namespace, settings_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	_, err := r.db.Exec(query,
		notebook.ID,
		notebook.Name,
		notebook.Description,
		notebook.OwnerID,
		notebook.VectorNamespace,
		notebook.SettingsJSON,
		now,
		now,
	)
	if err != nil {
		return err
	}

	notebook.CreatedAt = now
	notebook.UpdatedAt = now

	return nil
}

// GetByID gets a notebook by ID
func (r *NotebookRepository) GetByID(id string) (*model.Notebook, error) {
	var notebook model.Notebook

	err := r.db.Get(&notebook, "SELECT * FROM notebooks WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if err := notebook.ParseSettings(); err != nil {
		return nil, fmt.Errorf("failed to parse settings: %w", err)
	}

	return &notebook, nil
}

// GetByIDAndOwner gets a notebook by ID and owner
func (r *NotebookRepository) GetByIDAndOwner(id string, ownerID int64) (*model.Notebook, error) {
	var notebook model.Notebook

	err := r.db.Get(&notebook, "SELECT * FROM notebooks WHERE id = ? AND owner_id = ?", id, ownerID)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if err := notebook.ParseSettings(); err != nil {
		return nil, fmt.Errorf("failed to parse settings: %w", err)
	}

	return &notebook, nil
}

// ListByOwner lists all notebooks for an owner
func (r *NotebookRepository) ListByOwner(ownerID int64) ([]*model.Notebook, error) {
	var notebooks []*model.Notebook

	err := r.db.Select(&notebooks, "SELECT * FROM notebooks WHERE owner_id = ? ORDER BY updated_at DESC", ownerID)
	if err != nil {
		return nil, err
	}

	for _, nb := range notebooks {
		if err := nb.ParseSettings(); err != nil {
			return nil, fmt.Errorf("failed to parse settings for notebook %s: %w", nb.ID, err)
		}
	}

	return notebooks, nil
}

// Update updates a notebook
func (r *NotebookRepository) Update(notebook *model.Notebook) error {
	if err := notebook.SerializeSettings(); err != nil {
		return fmt.Errorf("failed to serialize settings: %w", err)
	}

	query := `
		UPDATE notebooks
		SET name = ?, description = ?, settings_json = ?, updated_at = ?
		WHERE id = ? AND owner_id = ?
	`

	now := time.Now()

	_, err := r.db.Exec(query,
		notebook.Name,
		notebook.Description,
		notebook.SettingsJSON,
		now,
		notebook.ID,
		notebook.OwnerID,
	)
	if err != nil {
		return err
	}

	notebook.UpdatedAt = now

	return nil
}

// Delete deletes a notebook
func (r *NotebookRepository) Delete(id string, ownerID int64) error {
	_, err := r.db.Exec("DELETE FROM notebooks WHERE id = ? AND owner_id = ?", id, ownerID)
	return err
}

// CountByOwner counts notebooks for an owner
func (r *NotebookRepository) CountByOwner(ownerID int64) (int, error) {
	var count int

	err := r.db.Get(&count, "SELECT COUNT(*) FROM notebooks WHERE owner_id = ?", ownerID)

	return count, err
}

// ============================================================================
// Notebook Sources
// ============================================================================

// AddSource adds a new source to a notebook
func (r *NotebookRepository) AddSource(source *model.NotebookSource) error {
	if err := source.SerializeMetadata(); err != nil {
		return fmt.Errorf("failed to serialize metadata: %w", err)
	}

	query := `
		INSERT INTO notebook_sources (id, notebook_id, source_type, input, title, status, metadata_json, added_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	_, err := r.db.Exec(query,
		source.ID,
		source.NotebookID,
		source.SourceType,
		source.Input,
		source.Title,
		source.Status,
		source.MetadataJSON,
		now,
	)
	if err != nil {
		return err
	}

	source.AddedAt = now

	return nil
}

// GetSource gets a source by ID
func (r *NotebookRepository) GetSource(id string) (*model.NotebookSource, error) {
	var source model.NotebookSource

	err := r.db.Get(&source, "SELECT * FROM notebook_sources WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if err := source.ParseMetadata(); err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	return &source, nil
}

// GetSourceByInput gets a source by notebook, type and input
func (r *NotebookRepository) GetSourceByInput(notebookID, sourceType, input string) (*model.NotebookSource, error) {
	var source model.NotebookSource

	err := r.db.Get(&source,
		"SELECT * FROM notebook_sources WHERE notebook_id = ? AND source_type = ? AND input = ?",
		notebookID, sourceType, input)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if err := source.ParseMetadata(); err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	return &source, nil
}

// ListSources lists all sources in a notebook
func (r *NotebookRepository) ListSources(notebookID string) ([]*model.NotebookSource, error) {
	var sources []*model.NotebookSource

	err := r.db.Select(&sources,
		"SELECT * FROM notebook_sources WHERE notebook_id = ? ORDER BY added_at DESC",
		notebookID)
	if err != nil {
		return nil, err
	}

	for _, s := range sources {
		if err := s.ParseMetadata(); err != nil {
			return nil, fmt.Errorf("failed to parse metadata for source %s: %w", s.ID, err)
		}
	}

	return sources, nil
}

// ListSourcesByStatus lists sources by status
func (r *NotebookRepository) ListSourcesByStatus(notebookID string, status model.NotebookSourceStatus) ([]*model.NotebookSource, error) {
	var sources []*model.NotebookSource

	err := r.db.Select(&sources,
		"SELECT * FROM notebook_sources WHERE notebook_id = ? AND status = ? ORDER BY added_at DESC",
		notebookID, status)
	if err != nil {
		return nil, err
	}

	for _, s := range sources {
		if err := s.ParseMetadata(); err != nil {
			return nil, fmt.Errorf("failed to parse metadata for source %s: %w", s.ID, err)
		}
	}

	return sources, nil
}

// UpdateSourceStatus updates a source's status
func (r *NotebookRepository) UpdateSourceStatus(id string, status model.NotebookSourceStatus, errorMsg string) error {
	query := `
		UPDATE notebook_sources
		SET status = ?, error_message = ?,
		    processed_at = CASE WHEN ? IN ('completed', 'failed', 'non_retryable') THEN ? ELSE processed_at END
		WHERE id = ?
	`

	now := time.Now()

	_, err := r.db.Exec(query, status, errorMsg, status, now, id)

	return err
}

// UpdateSourceContent updates a source with content info (does NOT change status)
func (r *NotebookRepository) UpdateSourceContent(id, contentID, title string) error {
	if id == "" {
		return nil // No source to update
	}

	query := `
		UPDATE notebook_sources
		SET content_id = ?, title = ?
		WHERE id = ?
	`

	_, err := r.db.Exec(query, contentID, title, id)

	return err
}

// DeleteSource deletes a source
func (r *NotebookRepository) DeleteSource(id string) error {
	_, err := r.db.Exec("DELETE FROM notebook_sources WHERE id = ?", id)
	return err
}

// CountSources counts sources in a notebook
func (r *NotebookRepository) CountSources(notebookID string) (int, error) {
	var count int

	err := r.db.Get(&count, "SELECT COUNT(*) FROM notebook_sources WHERE notebook_id = ?", notebookID)

	return count, err
}

// ============================================================================
// Notebook Content
// ============================================================================

// CreateContent creates notebook content
func (r *NotebookRepository) CreateContent(content *model.NotebookContent) error {
	query := `
		INSERT INTO notebook_content (id, notebook_id, source_id, source_type, title, char_count, word_count, chunk_count, embedding_count, language, summary_id, raw_content_path, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	_, err := r.db.Exec(query,
		content.ID,
		content.NotebookID,
		content.SourceID,
		content.SourceType,
		content.Title,
		content.CharCount,
		content.WordCount,
		content.ChunkCount,
		content.EmbeddingCount,
		content.Language,
		content.SummaryID,
		content.RawContentPath,
		now,
		now,
	)
	if err != nil {
		return err
	}

	content.CreatedAt = now
	content.UpdatedAt = now

	return nil
}

// GetContent gets content by ID
func (r *NotebookRepository) GetContent(id string) (*model.NotebookContent, error) {
	var content model.NotebookContent

	err := r.db.Get(&content, "SELECT * FROM notebook_content WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &content, err
}

// GetContentBySourceID gets content by source ID
func (r *NotebookRepository) GetContentBySourceID(sourceID string) (*model.NotebookContent, error) {
	var content model.NotebookContent

	err := r.db.Get(&content, "SELECT * FROM notebook_content WHERE source_id = ?", sourceID)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &content, err
}

// ListContent lists all content in a notebook
func (r *NotebookRepository) ListContent(notebookID string) ([]*model.NotebookContent, error) {
	var content []*model.NotebookContent

	err := r.db.Select(&content,
		"SELECT * FROM notebook_content WHERE notebook_id = ? ORDER BY created_at DESC",
		notebookID)

	return content, err
}

// UpdateContentStats updates content statistics
func (r *NotebookRepository) UpdateContentStats(id string, chunkCount, embeddingCount int) error {
	query := `
		UPDATE notebook_content
		SET chunk_count = ?, embedding_count = ?, updated_at = ?
		WHERE id = ?
	`

	_, err := r.db.Exec(query, chunkCount, embeddingCount, time.Now(), id)

	return err
}

// UpdateContentSummary updates content summary reference
func (r *NotebookRepository) UpdateContentSummary(id, summaryID string) error {
	query := `
		UPDATE notebook_content
		SET summary_id = ?, updated_at = ?
		WHERE id = ?
	`

	_, err := r.db.Exec(query, summaryID, time.Now(), id)

	return err
}

// DeleteContent deletes content
func (r *NotebookRepository) DeleteContent(id string) error {
	_, err := r.db.Exec("DELETE FROM notebook_content WHERE id = ?", id)
	return err
}

// ============================================================================
// Notebook Chunks
// ============================================================================

// CreateChunk creates a single chunk
func (r *NotebookRepository) CreateChunk(chunk *model.NotebookChunk) error {
	query := `
		INSERT INTO notebook_chunks (id, notebook_id, content_id, chunk_index, content, level, parent_id, char_start, char_end, start_char, end_char, page_number, start_time, end_time, speaker, embedding_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	_, err := r.db.Exec(query,
		chunk.ID,
		chunk.NotebookID,
		chunk.ContentID,
		chunk.ChunkIndex,
		chunk.Content,
		chunk.Level,
		chunk.ParentID,
		chunk.CharStart,
		chunk.CharEnd,
		chunk.StartChar,
		chunk.EndChar,
		chunk.PageNumber,
		chunk.StartTime,
		chunk.EndTime,
		chunk.Speaker,
		chunk.EmbeddingID,
		now,
	)
	if err != nil {
		return err
	}

	chunk.CreatedAt = now

	return nil
}

// CreateChunks creates multiple chunks in a transaction
func (r *NotebookRepository) CreateChunks(chunks []*model.NotebookChunk) error {
	if len(chunks) == 0 {
		return nil
	}

	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback() }()

	query := `
		INSERT INTO notebook_chunks (id, notebook_id, content_id, chunk_index, content, level, parent_id, char_start, char_end, start_char, end_char, page_number, start_time, end_time, speaker, embedding_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	stmt, err := tx.Preparex(query)
	if err != nil {
		return err
	}

	defer func() { _ = stmt.Close() }()

	now := time.Now()

	for _, chunk := range chunks {
		_, err := stmt.Exec(
			chunk.ID,
			chunk.NotebookID,
			chunk.ContentID,
			chunk.ChunkIndex,
			chunk.Content,
			chunk.Level,
			chunk.ParentID,
			chunk.CharStart,
			chunk.CharEnd,
			chunk.StartChar,
			chunk.EndChar,
			chunk.PageNumber,
			chunk.StartTime,
			chunk.EndTime,
			chunk.Speaker,
			chunk.EmbeddingID,
			now,
		)
		if err != nil {
			return err
		}

		chunk.CreatedAt = now
	}

	return tx.Commit()
}

// GetChunk gets a chunk by ID
func (r *NotebookRepository) GetChunk(id string) (*model.NotebookChunk, error) {
	var chunk model.NotebookChunk

	err := r.db.Get(&chunk, "SELECT * FROM notebook_chunks WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &chunk, err
}

// ListChunks lists all chunks in a notebook
func (r *NotebookRepository) ListChunks(notebookID string) ([]*model.NotebookChunk, error) {
	var chunks []*model.NotebookChunk

	err := r.db.Select(&chunks,
		"SELECT * FROM notebook_chunks WHERE notebook_id = ? ORDER BY content_id, chunk_index",
		notebookID)

	return chunks, err
}

// ListContentChunks lists chunks for a specific content
func (r *NotebookRepository) ListContentChunks(contentID string) ([]*model.NotebookChunk, error) {
	var chunks []*model.NotebookChunk

	err := r.db.Select(&chunks,
		"SELECT * FROM notebook_chunks WHERE content_id = ? ORDER BY chunk_index",
		contentID)

	return chunks, err
}

// GetChunksByEmbeddingIDs gets chunks by embedding IDs
func (r *NotebookRepository) GetChunksByEmbeddingIDs(embeddingIDs []string) ([]*model.NotebookChunk, error) {
	if len(embeddingIDs) == 0 {
		return []*model.NotebookChunk{}, nil
	}

	query, args, err := sqlx.In(
		"SELECT * FROM notebook_chunks WHERE embedding_id IN (?)",
		embeddingIDs,
	)
	if err != nil {
		return nil, err
	}

	query = r.db.Rebind(query)

	var chunks []*model.NotebookChunk

	err = r.db.Select(&chunks, query, args...)

	return chunks, err
}

// GetChunksByIDs gets chunks by their primary IDs
func (r *NotebookRepository) GetChunksByIDs(ids []string) ([]*model.NotebookChunk, error) {
	if len(ids) == 0 {
		return []*model.NotebookChunk{}, nil
	}

	query, args, err := sqlx.In(
		"SELECT * FROM notebook_chunks WHERE id IN (?)",
		ids,
	)
	if err != nil {
		return nil, err
	}

	query = r.db.Rebind(query)

	var chunks []*model.NotebookChunk

	err = r.db.Select(&chunks, query, args...)

	return chunks, err
}

// UpdateChunkEmbeddingID updates a chunk's embedding ID
func (r *NotebookRepository) UpdateChunkEmbeddingID(id, embeddingID string) error {
	_, err := r.db.Exec("UPDATE notebook_chunks SET embedding_id = ? WHERE id = ?", embeddingID, id)
	return err
}

// DeleteContentChunks deletes all chunks for a content
func (r *NotebookRepository) DeleteContentChunks(contentID string) error {
	_, err := r.db.Exec("DELETE FROM notebook_chunks WHERE content_id = ?", contentID)
	return err
}

// CountChunks counts chunks in a notebook
func (r *NotebookRepository) CountChunks(notebookID string) (int, error) {
	var count int

	err := r.db.Get(&count, "SELECT COUNT(*) FROM notebook_chunks WHERE notebook_id = ?", notebookID)

	return count, err
}

// ============================================================================
// Notebook Summaries
// ============================================================================

// CreateSummary creates a summary
func (r *NotebookRepository) CreateSummary(summary *model.NotebookSummary) error {
	query := `
		INSERT INTO notebook_summaries (id, notebook_id, content_id, summary_type, summary, provider, model, language, token_count, cost, params_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	_, err := r.db.Exec(query,
		summary.ID,
		summary.NotebookID,
		nullIfEmpty(summary.ContentID),
		summary.SummaryType,
		summary.Summary,
		summary.Provider,
		summary.Model,
		summary.Language,
		summary.TokenCount,
		summary.Cost,
		summary.ParamsHash,
		now,
	)
	if err != nil {
		return err
	}

	summary.CreatedAt = now

	return nil
}

// GetSummary gets a summary by ID
func (r *NotebookRepository) GetSummary(id string) (*model.NotebookSummary, error) {
	var summary model.NotebookSummary

	err := r.db.Get(&summary, "SELECT * FROM notebook_summaries WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &summary, err
}

// GetSummaryByHash gets a summary by notebook, content and params hash
func (r *NotebookRepository) GetSummaryByHash(notebookID, contentID, paramsHash string) (*model.NotebookSummary, error) {
	var summary model.NotebookSummary

	var err error

	if contentID == "" {
		err = r.db.Get(&summary,
			"SELECT * FROM notebook_summaries WHERE notebook_id = ? AND content_id IS NULL AND params_hash = ?",
			notebookID, paramsHash)
	} else {
		err = r.db.Get(&summary,
			"SELECT * FROM notebook_summaries WHERE notebook_id = ? AND content_id = ? AND params_hash = ?",
			notebookID, contentID, paramsHash)
	}

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &summary, err
}

// ListSummaries lists all summaries in a notebook
func (r *NotebookRepository) ListSummaries(notebookID string) ([]*model.NotebookSummary, error) {
	var summaries []*model.NotebookSummary

	err := r.db.Select(&summaries,
		"SELECT * FROM notebook_summaries WHERE notebook_id = ? ORDER BY created_at DESC",
		notebookID)

	return summaries, err
}

// ListContentSummaries lists summaries for a specific content
func (r *NotebookRepository) ListContentSummaries(contentID string) ([]*model.NotebookSummary, error) {
	var summaries []*model.NotebookSummary

	err := r.db.Select(&summaries,
		"SELECT * FROM notebook_summaries WHERE content_id = ? ORDER BY created_at DESC",
		contentID)

	return summaries, err
}

// DeleteSummary deletes a summary
func (r *NotebookRepository) DeleteSummary(id string) error {
	_, err := r.db.Exec("DELETE FROM notebook_summaries WHERE id = ?", id)
	return err
}

// ============================================================================
// Content full text / summary
// ============================================================================

// UpdateContentFullText updates content full text
func (r *NotebookRepository) UpdateContentFullText(id, fullText string) error {
	_, err := r.db.Exec("UPDATE notebook_content SET full_text = ?, updated_at = ? WHERE id = ?", fullText, time.Now(), id)
	return err
}

// UpdateContentSummaryText updates content summary text
func (r *NotebookRepository) UpdateContentSummaryText(id, summaryText string) error {
	_, err := r.db.Exec("UPDATE notebook_content SET summary_text = ?, updated_at = ? WHERE id = ?", summaryText, time.Now(), id)
	return err
}

// ============================================================================
// Notebook Sessions
// ============================================================================

// CreateSession creates a new notebook session
func (r *NotebookRepository) CreateSession(session *model.NotebookSession) error {
	query := `
		INSERT INTO notebook_sessions (id, notebook_id, owner_id, messages_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	_, err := r.db.Exec(query,
		session.ID,
		session.NotebookID,
		session.OwnerID,
		session.MessagesJSON,
		now,
		now,
	)
	if err != nil {
		return err
	}

	session.CreatedAt = now
	session.UpdatedAt = now

	return nil
}

// GetSession gets a session by ID
func (r *NotebookRepository) GetSession(id string) (*model.NotebookSession, error) {
	var session model.NotebookSession

	err := r.db.Get(&session, "SELECT * FROM notebook_sessions WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &session, err
}

// GetSessionByNotebookAndOwner gets the most recent session for a notebook and owner
func (r *NotebookRepository) GetSessionByNotebookAndOwner(notebookID string, ownerID int64) (*model.NotebookSession, error) {
	var session model.NotebookSession

	err := r.db.Get(&session,
		"SELECT * FROM notebook_sessions WHERE notebook_id = ? AND owner_id = ? ORDER BY updated_at DESC LIMIT 1",
		notebookID, ownerID)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &session, err
}

// UpdateSessionMessages updates session messages JSON
func (r *NotebookRepository) UpdateSessionMessages(id string, messagesJSON string) error {
	_, err := r.db.Exec(
		"UPDATE notebook_sessions SET messages_json = ?, updated_at = ? WHERE id = ?",
		messagesJSON, time.Now(), id)

	return err
}

// DeleteSession deletes a session
func (r *NotebookRepository) DeleteSession(id string) error {
	_, err := r.db.Exec("DELETE FROM notebook_sessions WHERE id = ?", id)
	return err
}

// ListSessions lists sessions for an owner
func (r *NotebookRepository) ListSessions(ownerID int64, limit int) ([]*model.NotebookSession, error) {
	var sessions []*model.NotebookSession

	err := r.db.Select(&sessions,
		"SELECT * FROM notebook_sessions WHERE owner_id = ? ORDER BY updated_at DESC LIMIT ?",
		ownerID, limit)

	return sessions, err
}

// ListNotebookSessions lists sessions for a specific notebook
func (r *NotebookRepository) ListNotebookSessions(notebookID string, limit int) ([]*model.NotebookSession, error) {
	var sessions []*model.NotebookSession

	err := r.db.Select(&sessions,
		"SELECT * FROM notebook_sessions WHERE notebook_id = ? ORDER BY updated_at DESC LIMIT ?",
		notebookID, limit)

	return sessions, err
}

// ============================================================================
// Workflow Instances
// ============================================================================

// CreateWorkflowInstance creates a workflow instance
func (r *NotebookRepository) CreateWorkflowInstance(instance *model.WorkflowInstance) error {
	if err := instance.SerializeInput(); err != nil {
		return fmt.Errorf("failed to serialize input: %w", err)
	}

	query := `
		INSERT INTO workflow_instances (id, workflow_type, notebook_id, source_id, status, input_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	_, err := r.db.Exec(query,
		instance.ID,
		instance.WorkflowType,
		nullIfEmpty(instance.NotebookID),
		nullIfEmpty(instance.SourceID),
		instance.Status,
		instance.InputJSON,
		now,
	)
	if err != nil {
		return err
	}

	instance.CreatedAt = now

	return nil
}

// GetWorkflowInstance gets a workflow instance by ID
func (r *NotebookRepository) GetWorkflowInstance(id string) (*model.WorkflowInstance, error) {
	var instance model.WorkflowInstance

	err := r.db.Get(&instance, "SELECT * FROM workflow_instances WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if err := instance.ParseInput(); err != nil {
		return nil, fmt.Errorf("failed to parse input: %w", err)
	}

	if err := instance.ParseOutput(); err != nil {
		return nil, fmt.Errorf("failed to parse output: %w", err)
	}

	return &instance, nil
}

// ListWorkflowInstances lists workflow instances for a notebook
func (r *NotebookRepository) ListWorkflowInstances(notebookID string, limit int) ([]*model.WorkflowInstance, error) {
	var instances []*model.WorkflowInstance

	err := r.db.Select(&instances,
		"SELECT * FROM workflow_instances WHERE notebook_id = ? ORDER BY created_at DESC LIMIT ?",
		notebookID, limit)
	if err != nil {
		return nil, err
	}

	for _, inst := range instances {
		_ = inst.ParseInput()
		_ = inst.ParseOutput()
	}

	return instances, nil
}

// ListWorkflowInstancesByStatus lists workflow instances by status
func (r *NotebookRepository) ListWorkflowInstancesByStatus(status model.WorkflowInstanceStatus, limit int) ([]*model.WorkflowInstance, error) {
	var instances []*model.WorkflowInstance

	err := r.db.Select(&instances,
		"SELECT * FROM workflow_instances WHERE status = ? ORDER BY created_at DESC LIMIT ?",
		status, limit)
	if err != nil {
		return nil, err
	}

	for _, inst := range instances {
		_ = inst.ParseInput()
		_ = inst.ParseOutput()
	}

	return instances, nil
}

// UpdateWorkflowInstanceStatus updates a workflow instance status
func (r *NotebookRepository) UpdateWorkflowInstanceStatus(id string, status model.WorkflowInstanceStatus, errorMsg string) error {
	query := `
		UPDATE workflow_instances
		SET status = ?,
		    started_at = CASE WHEN ? = 'running' AND started_at IS NULL THEN ? ELSE started_at END,
		    completed_at = CASE WHEN ? IN ('completed', 'failed', 'cancelled') THEN ? ELSE completed_at END,
		    error_message = ?
		WHERE id = ?
	`

	now := time.Now()

	_, err := r.db.Exec(query, status, status, now, status, now, errorMsg, id)

	return err
}

// UpdateWorkflowInstanceOutput updates a workflow instance output
func (r *NotebookRepository) UpdateWorkflowInstanceOutput(id, outputJSON string) error {
	query := `
		UPDATE workflow_instances
		SET output_json = ?, status = 'completed', completed_at = ?
		WHERE id = ?
	`

	_, err := r.db.Exec(query, outputJSON, time.Now(), id)

	return err
}

// DeleteWorkflowInstance deletes a workflow instance
func (r *NotebookRepository) DeleteWorkflowInstance(id string) error {
	_, err := r.db.Exec("DELETE FROM workflow_instances WHERE id = ?", id)
	return err
}

// CleanupOldWorkflowInstances deletes old completed workflow instances
func (r *NotebookRepository) CleanupOldWorkflowInstances(before time.Time) error {
	_, err := r.db.Exec("DELETE FROM workflow_instances WHERE completed_at < ?", before)
	return err
}

// ============================================================================
// Helper functions
// ============================================================================

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}

	return s
}

// Ensure NotebookRepository implements model.NotebookRepository
var _ model.NotebookRepository = (*NotebookRepository)(nil)
