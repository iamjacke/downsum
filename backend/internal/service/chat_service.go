package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"go.uber.org/zap"
)

// ChatService handles RAG-enhanced chat conversations
type ChatService struct {
	hybridSearch    *HybridSearchService
	chunkRepo       repository.ChunkRepository
	subtitleRepo    repository.SubtitleRepository
	providerFactory *ProviderFactory
	tokenCounter    *TokenCounter
	apiUsageLogger  *APIUsageLogger
	logger          *zap.Logger
	aiConfig        config.AIConfig
	ragConfig       config.RAGConfig
}

// NewChatService creates a new chat service
func NewChatService(
	hybridSearch *HybridSearchService,
	chunkRepo repository.ChunkRepository,
	subtitleRepo repository.SubtitleRepository,
	providerFactory *ProviderFactory,
	tokenCounter *TokenCounter,
	apiUsageLogger *APIUsageLogger,
	logger *zap.Logger,
	aiConfig config.AIConfig,
	ragConfig config.RAGConfig,
) *ChatService {
	return &ChatService{
		hybridSearch:    hybridSearch,
		chunkRepo:       chunkRepo,
		subtitleRepo:    subtitleRepo,
		providerFactory: providerFactory,
		tokenCounter:    tokenCounter,
		apiUsageLogger:  apiUsageLogger,
		logger:          logger,
		aiConfig:        aiConfig,
		ragConfig:       ragConfig,
	}
}

// Chat generates a response using RAG retrieval and AI completion
func (s *ChatService) Chat(ctx context.Context, req *model.ChatRequest) (*model.ChatResponse, error) {
	startTime := time.Now()

	s.logger.Info("starting chat request",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("message", truncateForLog(req.Message, 100)),
		zap.Int("history_length", len(req.History)),
	)

	// Validate request
	if req.SubtitleID <= 0 {
		return nil, fmt.Errorf("invalid subtitle_id")
	}

	if strings.TrimSpace(req.Message) == "" {
		return nil, fmt.Errorf("message cannot be empty")
	}

	// Set defaults
	topK := req.TopK
	if topK <= 0 {
		topK = 5
	}

	// Get AI provider
	provider, err := s.getProvider(req.Provider, req.Model)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Retrieve relevant chunks using hybrid search
	chunks, err := s.retrieveRelevantChunks(ctx, req.Message, req.SubtitleID, topK)
	if err != nil {
		s.logger.Warn("failed to retrieve chunks, continuing without context",
			zap.Error(err),
			zap.Int64("subtitle_id", req.SubtitleID),
		)

		chunks = nil
	}

	// Build context from retrieved chunks
	contextText := s.buildContextFromChunks(chunks)

	// Build messages for AI completion
	messages := s.buildChatMessages(req, contextText)

	// Get model name
	modelName := s.getModelName(req.Model)

	// Call AI provider
	completionReq := &CompletionRequest{
		Model:       modelName,
		Messages:    messages,
		Temperature: s.aiConfig.Summarization.Temperature,
		MaxTokens:   s.aiConfig.Summarization.MaxTokens,
	}

	response, err := provider.GenerateCompletion(ctx, completionReq)
	if err != nil {
		return nil, fmt.Errorf("failed to generate completion: %w", err)
	}

	// Extract citations from used chunks
	citations := s.extractCitations(chunks)

	// Calculate cost and processing time
	processingTime := time.Since(startTime).Milliseconds()

	modelInfo, _ := provider.GetModelInfo(modelName)

	var cost float64

	if modelInfo != nil {
		cost = float64(response.InputTokens)*modelInfo.InputPrice +
			float64(response.OutputTokens)*modelInfo.OutputPrice
	}

	// Log API usage
	if s.apiUsageLogger != nil {
		_ = s.apiUsageLogger.LogCompletionRequest(
			ctx,
			nil,      // userID - can be extracted from context if available
			nil,      // summaryID - not applicable for chat
			provider.GetProviderName(),
			modelName,
			"chat",
			completionReq,
			response,
			cost,
			int(processingTime),
			nil, // no error
		)
	}

	s.logger.Info("chat request completed",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.Int("chunks_retrieved", len(chunks)),
		zap.Int("total_tokens", response.TotalTokens),
		zap.Float64("cost", cost),
		zap.Int64("processing_ms", processingTime),
	)

	return &model.ChatResponse{
		Message:   response.Content,
		Citations: citations,
		Metadata: &model.ChatMetadata{
			TokenCount:      response.TotalTokens,
			Cost:            cost,
			Model:           modelName,
			Provider:        provider.GetProviderName(),
			ChunksRetrieved: len(chunks),
			ProcessingMs:    processingTime,
		},
	}, nil
}

// getProvider returns the appropriate AI provider
func (s *ChatService) getProvider(providerName, modelName string) (AIProvider, error) {
	if providerName != "" {
		return s.providerFactory.GetProvider(providerName)
	}

	if modelName != "" {
		return s.providerFactory.GetProviderForModel(modelName)
	}

	return s.providerFactory.GetDefaultProvider()
}

// getModelName returns the model name to use
func (s *ChatService) getModelName(requestedModel string) string {
	if requestedModel != "" {
		return requestedModel
	}

	return s.aiConfig.Summarization.DefaultModel //nolint:wsl_v5
}

// retrieveRelevantChunks retrieves relevant chunks for the query
func (s *ChatService) retrieveRelevantChunks(ctx context.Context, query string, subtitleID int64, topK int) ([]*HybridSearchResult, error) {
	if s.hybridSearch == nil {
		s.logger.Warn("hybrid search service not available")
		return nil, nil
	}

	results, err := s.hybridSearch.Search(ctx, query, subtitleID, topK)
	if err != nil {
		return nil, err
	}

	return results, nil
}

// buildContextFromChunks builds context string from retrieved chunks
func (s *ChatService) buildContextFromChunks(chunks []*HybridSearchResult) string {
	if len(chunks) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("Relevant context from the video transcript:\n\n")

	for i, chunk := range chunks {
		fmt.Fprintf(&sb, "[%d] ", i+1)

		if chunk.StartTime != "" {
			fmt.Fprintf(&sb, "[%s] ", chunk.StartTime)
		}

		if chunk.Speaker != "" {
			fmt.Fprintf(&sb, "<%s> ", chunk.Speaker)
		}

		sb.WriteString(chunk.Content)
		sb.WriteString("\n\n")
	}

	return sb.String()
}

// buildChatMessages builds the messages array for AI completion
func (s *ChatService) buildChatMessages(req *model.ChatRequest, contextText string) []Message {
	messages := make([]Message, 0, len(req.History)+3)

	// System message with instructions
	systemPrompt := s.buildSystemPrompt(req.Language, contextText)
	messages = append(messages, Message{
		Role:    "system",
		Content: systemPrompt,
	})

	// Add conversation history
	for _, msg := range req.History {
		messages = append(messages, Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// Add current user message
	messages = append(messages, Message{
		Role:    "user",
		Content: req.Message,
	})

	return messages
}

// buildSystemPrompt builds the system prompt with context
func (s *ChatService) buildSystemPrompt(language, contextText string) string {
	lang := language
	if lang == "" {
		lang = "en"
	}

	var sb strings.Builder

	sb.WriteString("You are a helpful assistant that answers questions about video content based on its transcript. ")
	sb.WriteString("Use the provided context to answer questions accurately. ")
	sb.WriteString("If the answer is not in the context, say so honestly. ")
	sb.WriteString("When referencing specific parts, mention the timestamp if available.\n\n")

	if lang == "ru" {
		sb.WriteString("Please respond in Russian.\n\n")
	} else if lang != "en" {
		fmt.Fprintf(&sb, "Please respond in %s.\n\n", lang)
	}

	if contextText != "" {
		sb.WriteString(contextText)
	} else {
		sb.WriteString("No context available from the video transcript.\n")
	}

	return sb.String()
}

// extractCitations extracts citations from the retrieved chunks
func (s *ChatService) extractCitations(chunks []*HybridSearchResult) []model.Citation {
	if len(chunks) == 0 {
		return nil
	}

	citations := make([]model.Citation, len(chunks))
	for i, chunk := range chunks {
		preview := chunk.Content
		if len(preview) > 150 {
			preview = preview[:150] + "..."
		}

		citations[i] = model.Citation{
			ChunkID:        chunk.ChunkID,
			StartTime:      chunk.StartTime,
			EndTime:        chunk.EndTime,
			TextPreview:    preview,
			RelevanceScore: float32(chunk.Score),
		}
	}

	return citations
}

// truncateForLog truncates a string for logging purposes
func truncateForLog(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	return s[:maxLen] + "..." //nolint:wsl_v5
}

// ChatStreamCallback is called for each chunk in streaming response
type ChatStreamCallback func(chunk *model.ChatStreamChunk)

// ChatStream generates a streaming response using RAG retrieval and AI completion
func (s *ChatService) ChatStream(ctx context.Context, req *model.ChatRequest, onChunk ChatStreamCallback) error {
	startTime := time.Now()

	s.logger.Info("starting streaming chat request",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("message", truncateForLog(req.Message, 100)),
	)

	// Validate request
	if req.SubtitleID <= 0 {
		return fmt.Errorf("invalid subtitle_id")
	}

	if strings.TrimSpace(req.Message) == "" {
		return fmt.Errorf("message cannot be empty")
	}

	// Set defaults
	topK := req.TopK
	if topK <= 0 {
		topK = 5
	}

	// Get AI provider and check if it supports streaming
	provider, err := s.getProvider(req.Provider, req.Model)
	if err != nil {
		return fmt.Errorf("failed to get AI provider: %w", err)
	}

	streamingProvider, ok := provider.(StreamingAIProvider)
	if !ok || !streamingProvider.SupportsStreaming() {
		return fmt.Errorf("provider does not support streaming")
	}

	// Retrieve relevant chunks using hybrid search
	chunks, err := s.retrieveRelevantChunks(ctx, req.Message, req.SubtitleID, topK)
	if err != nil {
		s.logger.Warn("failed to retrieve chunks, continuing without context",
			zap.Error(err),
			zap.Int64("subtitle_id", req.SubtitleID),
		)

		chunks = nil
	}

	// Build context from retrieved chunks
	contextText := s.buildContextFromChunks(chunks)

	// Build messages for AI completion
	messages := s.buildChatMessages(req, contextText)

	// Get model name
	modelName := s.getModelName(req.Model)

	// Create completion request
	completionReq := &CompletionRequest{
		Model:       modelName,
		Messages:    messages,
		Temperature: s.aiConfig.Summarization.Temperature,
		MaxTokens:   s.aiConfig.Summarization.MaxTokens,
	}

	// Create channel for streaming chunks (unbuffered for proper backpressure)
	streamChunks := make(chan StreamChunk)

	// Use WaitGroup and error channel to properly track goroutine
	var wg sync.WaitGroup

	errChan := make(chan error, 1)

	wg.Add(1)

	go func() {
		defer wg.Done()

		err := streamingProvider.GenerateCompletionStream(ctx, completionReq, streamChunks)
		if err != nil {
			errChan <- err
		}
	}()

	// Process stream chunks
	var totalContent strings.Builder

	var streamErr error

	for chunk := range streamChunks {
		// Check for context cancellation
		select {
		case <-ctx.Done():
			streamErr = ctx.Err()

			onChunk(&model.ChatStreamChunk{
				Type:  "error",
				Error: "Request cancelled",
			})

			// Wait for goroutine to finish
			wg.Wait()

			return streamErr
		default:
		}

		if chunk.Error != nil {
			streamErr = chunk.Error
			onChunk(&model.ChatStreamChunk{
				Type:  "error",
				Error: chunk.Error.Error(),
			})
			// Don't return immediately, wait for channel to close
			continue
		}

		if chunk.Content != "" {
			totalContent.WriteString(chunk.Content)
			onChunk(&model.ChatStreamChunk{
				Type:    "content",
				Content: chunk.Content,
			})
		}

		if chunk.Done {
			break
		}
	}

	// Wait for goroutine to complete
	wg.Wait()

	// Check if there was an error from the provider
	select {
	case err := <-errChan:
		if streamErr == nil {
			streamErr = err
		}
	default:
	}

	// If there was an error, don't send citations/metadata
	if streamErr != nil {
		return streamErr
	}

	// Send citations
	citations := s.extractCitations(chunks)
	if len(citations) > 0 {
		onChunk(&model.ChatStreamChunk{
			Type:      "citations",
			Citations: citations,
		})
	}

	// Calculate processing time
	processingTime := time.Since(startTime).Milliseconds()

	// Send final metadata
	onChunk(&model.ChatStreamChunk{
		Type: "done",
		Metadata: &model.ChatMetadata{
			Model:           modelName,
			Provider:        provider.GetProviderName(),
			ChunksRetrieved: len(chunks),
			ProcessingMs:    processingTime,
		},
	})

	s.logger.Info("streaming chat request completed",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.Int("chunks_retrieved", len(chunks)),
		zap.Int64("processing_ms", processingTime),
	)

	return streamErr
}
