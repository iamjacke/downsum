// Package workflow provides a unified job workflow processor built on go-workflows.
// It supports durable execution, provider fallback, and multiple content sources.
package workflow

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/cschleiden/go-workflows/client"
	"github.com/cschleiden/go-workflows/core"
	goworkflow "github.com/cschleiden/go-workflows/workflow"
	"go.uber.org/zap"

	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/workflow/activities"
	"github.com/Jacke/downsum/internal/workflow/engine"
	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/Jacke/downsum/internal/workflow/workflows"
)

// Manager handles workflow engine lifecycle and provides API for starting workflows.
type Manager struct {
	engine         *engine.Engine
	activities     *activities.Activities
	sourceRegistry *source.Registry
	logger         *zap.Logger
}

// Config holds workflow manager configuration.
type Config struct {
	// Database path for durable execution
	DatabasePath string

	// Worker configuration
	WorkflowWorkers int
	ActivityWorkers int

	// Storage path for content sources
	StoragePath string

	// Content service for YouTube (optional, enables retry logic)
	ContentService *service.SubtitleContentService
}

// DefaultConfig returns default configuration.
func DefaultConfig() Config {
	return Config{
		DatabasePath:    "storage/workflows.db",
		WorkflowWorkers: 4,
		ActivityWorkers: 8,
		StoragePath:     "storage",
	}
}

// NewManager creates a new workflow manager.
func NewManager(
	logger *zap.Logger,
	config Config,
	embeddingSvc *service.EmbeddingService,
	ragSummarySvc *service.RAGSummaryService,
	chunkingSvc *service.RAGChunkingService,
	providerFactory *service.ProviderFactory,
	notebookSvc *service.NotebookService,
) (*Manager, error) {
	// Create workflow engine
	eng, err := engine.New(logger, engine.Config{
		DatabasePath:           config.DatabasePath,
		WorkflowWorkers:        config.WorkflowWorkers,
		ActivityWorkers:        config.ActivityWorkers,
		DefaultActivityTimeout: engine.DefaultConfig().DefaultActivityTimeout,
		DefaultMaxRetries:      engine.DefaultConfig().DefaultMaxRetries,
		DefaultRetryDelay:      engine.DefaultConfig().DefaultRetryDelay,
		DefaultMaxDelay:        engine.DefaultConfig().DefaultMaxDelay,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create workflow engine: %w", err)
	}

	// Create content service adapter for YouTube (with retry logic)
	var contentAdapter source.ContentServicePort
	if config.ContentService != nil {
		contentAdapter = source.NewContentServiceAdapter(config.ContentService)
	}

	// Create source registry with content service
	sourceRegistry := source.DefaultRegistry(config.StoragePath, contentAdapter)

	// Create activities
	acts := activities.NewActivities(
		logger,
		sourceRegistry,
		embeddingSvc,
		ragSummarySvc,
		chunkingSvc,
		providerFactory,
		notebookSvc,
	)

	return &Manager{
		engine:         eng,
		activities:     acts,
		sourceRegistry: sourceRegistry,
		logger:         logger.Named("workflow-manager"),
	}, nil
}

// Start starts the workflow manager.
func (m *Manager) Start(ctx context.Context) error {
	// Register workflows
	m.engine.RegisterWorkflow(workflows.ProcessContent)
	m.engine.RegisterWorkflow(workflows.ProcessYouTubeVideo)
	m.engine.RegisterWorkflow(workflows.ProcessPDF)
	m.engine.RegisterWorkflow(workflows.ProcessURL)
	m.engine.RegisterWorkflow(workflows.ProcessText)
	m.engine.RegisterWorkflow(workflows.AddSourceToNotebook)
	m.engine.RegisterWorkflow(workflows.BatchAddSourcesToNotebook)
	m.engine.RegisterWorkflow(workflows.QueryNotebook)

	// Register activities (using package-level functions that delegate to global instance)
	m.engine.RegisterActivity(activities.FetchContent)
	m.engine.RegisterActivity(activities.ExtractContent)
	m.engine.RegisterActivity(activities.ChunkContent)
	m.engine.RegisterActivity(activities.EmbedChunks)
	m.engine.RegisterActivity(activities.Summarize)
	m.engine.RegisterActivity(activities.CheckSourceAvailability)

	// Register persistence activities
	m.engine.RegisterActivity(activities.SaveContentToNotebook)
	m.engine.RegisterActivity(activities.SaveChunksToNotebook)
	m.engine.RegisterActivity(activities.SaveSummaryToNotebook)
	m.engine.RegisterActivity(activities.UpdateSourceStatus)

	// Start engine
	return m.engine.Start(ctx)
}

// Stop stops the workflow manager.
func (m *Manager) Stop(ctx context.Context) error {
	return m.engine.Stop(ctx)
}

// Client returns the workflow client.
func (m *Manager) Client() *client.Client {
	return m.engine.Client()
}

// ============================================================================
// High-level API for starting workflows
// ============================================================================

// ProcessYouTubeRequest is the request for processing a YouTube video.
type ProcessYouTubeRequest struct {
	VideoURL   string   `json:"video_url"`
	NotebookID string   `json:"notebook_id"`
	Language   string   `json:"language,omitempty"`
	Providers  []string `json:"providers,omitempty"`
}

// ProcessYouTube starts a workflow to process a YouTube video.
func (m *Manager) ProcessYouTube(ctx context.Context, req ProcessYouTubeRequest) (string, error) {
	instance, err := m.engine.StartWorkflow(ctx,
		client.WorkflowInstanceOptions{
			InstanceID: fmt.Sprintf("youtube__%s__%s", req.NotebookID, extractVideoID(req.VideoURL)),
		},
		workflows.ProcessContent,
		workflows.ProcessContentInput{
			SourceType:       source.SourceTypeYouTube,
			Input:            req.VideoURL,
			NotebookID:       req.NotebookID,
			Language:         req.Language,
			SummaryProviders: req.Providers,
		},
	)
	if err != nil {
		return "", err
	}

	return instance.InstanceID, nil
}

// ProcessPDFRequest is the request for processing a PDF document.
type ProcessPDFRequest struct {
	FilePath   string   `json:"file_path"`
	NotebookID string   `json:"notebook_id"`
	Providers  []string `json:"providers,omitempty"`
}

// ProcessPDF starts a workflow to process a PDF document.
func (m *Manager) ProcessPDF(ctx context.Context, req ProcessPDFRequest) (string, error) {
	instance, err := m.engine.StartWorkflow(ctx,
		client.WorkflowInstanceOptions{
			InstanceID: fmt.Sprintf("pdf__%s__%d", req.NotebookID, hashString(req.FilePath)),
		},
		workflows.ProcessContent,
		workflows.ProcessContentInput{
			SourceType:       source.SourceTypePDF,
			Input:            req.FilePath,
			NotebookID:       req.NotebookID,
			ChunkStrategy:    "semantic",
			SummaryProviders: req.Providers,
		},
	)
	if err != nil {
		return "", err
	}

	return instance.InstanceID, nil
}

// ProcessURLRequest is the request for processing a URL.
type ProcessURLRequest struct {
	URL        string   `json:"url"`
	NotebookID string   `json:"notebook_id"`
	Providers  []string `json:"providers,omitempty"`
}

// ProcessURL starts a workflow to process a URL.
func (m *Manager) ProcessURL(ctx context.Context, req ProcessURLRequest) (string, error) {
	instance, err := m.engine.StartWorkflow(ctx,
		client.WorkflowInstanceOptions{
			InstanceID: fmt.Sprintf("url__%s__%d", req.NotebookID, hashString(req.URL)),
		},
		workflows.ProcessContent,
		workflows.ProcessContentInput{
			SourceType:       source.SourceTypeURL,
			Input:            req.URL,
			NotebookID:       req.NotebookID,
			SummaryStyle:     "brief",
			SummaryProviders: req.Providers,
		},
	)
	if err != nil {
		return "", err
	}

	return instance.InstanceID, nil
}

// AddToNotebookRequest is the request for adding content to a notebook.
type AddToNotebookRequest struct {
	NotebookID string            `json:"notebook_id"`
	SourceID   string            `json:"source_id,omitempty"` // If provided, updates source status
	SourceType source.SourceType `json:"source_type"`
	Input      string            `json:"input"`
	Language   string            `json:"language,omitempty"`
	Providers  []string          `json:"providers,omitempty"`
}

// AddToNotebook starts a workflow to add content to a notebook.
func (m *Manager) AddToNotebook(ctx context.Context, req AddToNotebookRequest) (string, error) {
	instance, err := m.engine.StartWorkflow(ctx,
		client.WorkflowInstanceOptions{
			InstanceID: fmt.Sprintf("add__%s__%s__%d", req.NotebookID, req.SourceType, hashString(req.Input)),
		},
		workflows.AddSourceToNotebook,
		workflows.AddSourceToNotebookInput{
			NotebookID:       req.NotebookID,
			SourceID:         req.SourceID,
			SourceType:       req.SourceType,
			Input:            req.Input,
			Language:         req.Language,
			SummaryProviders: req.Providers,
		},
	)
	if err != nil {
		return "", err
	}

	return instance.InstanceID, nil
}

// WorkflowStatus represents the status of a workflow instance.
type WorkflowStatus struct { //nolint:revive
	InstanceID  string    `json:"instance_id"`
	Status      string    `json:"status"` // active, finished, continued_as_new, unknown
	IsCompleted bool      `json:"is_completed"`
	StartedAt   time.Time `json:"started_at,omitempty"`
}

// GetWorkflowStatus returns the status of a workflow.
func (m *Manager) GetWorkflowStatus(ctx context.Context, instanceID string) (*WorkflowStatus, error) {
	instance := &goworkflow.Instance{
		InstanceID: instanceID,
	}

	state, err := m.engine.Client().GetWorkflowInstanceState(ctx, instance)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow state: %w", err)
	}

	status := &WorkflowStatus{
		InstanceID: instanceID,
	}

	switch state {
	case core.WorkflowInstanceStateActive:
		status.Status = "active"
		status.IsCompleted = false
	case core.WorkflowInstanceStateFinished:
		status.Status = "finished"
		status.IsCompleted = true
	case core.WorkflowInstanceStateContinuedAsNew:
		status.Status = "continued_as_new"
		status.IsCompleted = false
	default:
		status.Status = "unknown"
		status.IsCompleted = false
	}

	return status, nil
}

// CancelWorkflow cancels a running workflow.
func (m *Manager) CancelWorkflow(ctx context.Context, instanceID string) error {
	instance := &goworkflow.Instance{
		InstanceID: instanceID,
	}

	if err := m.engine.Client().CancelWorkflowInstance(ctx, instance); err != nil {
		return fmt.Errorf("failed to cancel workflow: %w", err)
	}

	m.logger.Info("workflow cancelled", zap.String("instance_id", instanceID))

	return nil
}

// GetWorkflowResult retrieves the result of a completed workflow.
func (m *Manager) GetWorkflowResult(ctx context.Context, instanceID string, timeout time.Duration) (*workflows.ProcessContentOutput, error) {
	instance := &goworkflow.Instance{
		InstanceID: instanceID,
	}

	result, err := client.GetWorkflowResult[*workflows.ProcessContentOutput](ctx, m.engine.Client(), instance, timeout)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow result: %w", err)
	}

	return result, nil
}

// GetStats returns workflow engine statistics.
func (m *Manager) GetStats(ctx context.Context) (*backend.Stats, error) {
	return m.engine.Client().GetStats(ctx)
}

// ============================================================================
// Helper functions
// ============================================================================

// extractVideoID extracts video ID from YouTube URL or returns the ID if already in correct format.
func extractVideoID(input string) string {
	input = strings.TrimSpace(input)

	// Already a video ID (11 characters, alphanumeric + _ -)
	if regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`).MatchString(input) {
		return input
	}

	// Parse as URL
	u, err := url.Parse(input)
	if err != nil {
		return input
	}

	// youtube.com/watch?v=VIDEO_ID
	if strings.Contains(u.Host, "youtube.com") {
		if v := u.Query().Get("v"); v != "" {
			return v
		}
		// youtube.com/embed/VIDEO_ID
		if strings.HasPrefix(u.Path, "/embed/") {
			return strings.TrimPrefix(u.Path, "/embed/")
		}
		// youtube.com/v/VIDEO_ID
		if strings.HasPrefix(u.Path, "/v/") {
			return strings.TrimPrefix(u.Path, "/v/")
		}
	}

	// youtu.be/VIDEO_ID
	if strings.Contains(u.Host, "youtu.be") {
		return strings.TrimPrefix(u.Path, "/")
	}

	return input
}

func hashString(s string) uint32 {
	var h uint32

	for _, c := range s {
		h = h*31 + uint32(c)
	}

	return h
}
