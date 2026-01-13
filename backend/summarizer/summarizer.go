package summarizer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Jacke/downsum/config"
	"github.com/Jacke/downsum/internal/prompts"
	"github.com/Jacke/downsum/internal/service"
	"github.com/pkoukk/tiktoken-go"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

const maxTokensPerChunk = 2000 // безопасный лимит (для GPT-4)
const maxTotalTokens = 8000    // fallback для very long inputs

type ModelInfo struct {
	ID          string
	Name        string
	Description string
}

type ModelManager struct {
	AvailableModels []ModelInfo
	CurrentModel    ModelInfo
}

var (
	GPT4 = ModelInfo{
		ID:          "openai/o4-mini",
		Name:        "GPT-4o Mini",
		Description: "Optimized smaller GPT-4 variant",
	}
	DeepSeek = ModelInfo{
		ID:          "deepseek/deepseek-r1-0528:free",
		Name:        "deepseek-r1 free",
		Description: "",
	}
)

var llmModels = ModelManager{
	AvailableModels: []ModelInfo{GPT4, DeepSeek},
	CurrentModel:    DeepSeek,
}

// Summarizer handles the summarization of subtitles
type Summarizer struct {
	client         *openai.Client
	cfg            *config.Config
	logger         *zap.Logger
	summaryService service.SummaryServiceInterface
}

// NewSummarizer creates a new Summarizer instance
func NewSummarizer(
	client *openai.Client,
	cfg *config.Config,
	logger *zap.Logger,
	summaryService service.SummaryServiceInterface,
) *Summarizer {
	return &Summarizer{
		client:         client,
		cfg:            cfg,
		logger:         logger,
		summaryService: summaryService,
	}
}

func SummarizeSubtitlesFromStorage(
	client *openai.Client,
	storagePath string,
	maxSummaries int,
	cfg *config.Config,
	summaryService service.SummaryServiceInterface,
) error {
	logger := zap.L().Named("summarizer")
	summarizer := NewSummarizer(client, cfg, logger, summaryService)

	// Get all subtitle files
	files, err := filepath.Glob(filepath.Join(storagePath, "*.srt"))
	if err != nil {
		return fmt.Errorf("failed to list subtitle files: %w", err)
	}

	// Process each file
	for _, file := range files {
		// Skip if we've reached the maximum number of summaries
		if maxSummaries <= 0 {
			break
		}

		// Read the subtitle file
		content, err := os.ReadFile(file)
		if err != nil {
			logger.Error("failed to read subtitle file",
				zap.String("file", file),
				zap.Error(err))
			continue
		}

		// Get video ID from filename
		videoID := filepath.Base(file)
		videoID = strings.TrimSuffix(videoID, filepath.Ext(videoID))

		// Process the subtitles
		summary, err := summarizer.processSubtitles(context.Background(), string(content))
		if err != nil {
			logger.Error("failed to process subtitles",
				zap.String("file", file),
				zap.Error(err))
			continue
		}

		// Save the summary using the summary service
		summaryRecord, err := summaryService.GenerateSummaryByVideoID(context.Background(), videoID)
		if err != nil {
			logger.Error("failed to save summary",
				zap.String("file", file),
				zap.Error(err))
			continue
		}

		// Update summary content
		summaryRecord.StoragePath = summary
		if err := summaryService.UpdateSummary(context.Background(), summaryRecord); err != nil {
			logger.Error("failed to update summary content",
				zap.String("file", file),
				zap.Error(err))
			continue
		}

		// Log success
		logger.Info("successfully generated summary",
			zap.String("file", file),
			zap.String("summary_id", summaryRecord.ID),
			zap.String("storage_path", summaryRecord.StoragePath))

		maxSummaries--
	}

	return nil
}

func (s *Summarizer) processSubtitles(ctx context.Context, content string) (string, error) {
	// Split content into chunks
	chunks := splitIntoChunks(content, s.cfg.LLM.MaxTokensPerChunk)

	// Process each chunk
	var summaries []string
	for i, chunk := range chunks {
		summary, err := s.processChunk(ctx, chunk, i+1, len(chunks))
		if err != nil {
			return "", fmt.Errorf("failed to process chunk %d: %w", i+1, err)
		}
		summaries = append(summaries, summary)
	}

	// If we have multiple chunks, reduce them into a final summary
	if len(summaries) > 1 {
		finalSummary, err := s.reduceSummaries(ctx, summaries)
		if err != nil {
			return "", fmt.Errorf("failed to reduce summaries: %w", err)
		}
		return finalSummary, nil
	}

	return summaries[0], nil
}

func splitIntoChunks(content string, maxTokens int) []string {
	// Simple implementation - split by newlines and combine until we reach maxTokens
	var chunks []string
	var currentChunk strings.Builder
	currentTokens := 0

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		// Estimate tokens (rough estimate: 1 token ≈ 4 characters)
		lineTokens := len(line) / 4
		if lineTokens == 0 {
			lineTokens = 1
		}

		if currentTokens+lineTokens > maxTokens && currentChunk.Len() > 0 {
			chunks = append(chunks, currentChunk.String())
			currentChunk.Reset()
			currentTokens = 0
		}

		currentChunk.WriteString(line)
		currentChunk.WriteString("\n")
		currentTokens += lineTokens
	}

	if currentChunk.Len() > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks
}

// Строит промт
func buildReducePrompt(summaries []string) string {
	return fmt.Sprintf(`Ты — эксперт по сжатию и структурированию информации.

Ниже приведены краткие конспекты отдельных фрагментов одного большого текста (транскрипта/статьи/поста).  
Объедини их в **единый итоговый конспект**, без повторов и воды.

Сконцентрируйся на:
1. Главной идее автора
2. Ключевых действиях или событиях
3. Ошибках и недооценках
4. Выводах и уроках
5. Всём, что может быть полезно читателю

Пиши на русском. Структурируй результат списком (до 10–20 пунктов), с ясными формулировками.

---
Сводки фрагментов:
%s`, strings.Join(summaries, "\n\n"))
}

func buildMapPrompt(text string, lang string) string {
	return fmt.Sprintf(`Ты — эксперт по сжатию информации. Проанализируй следующий фрагмент длинного текста (например, транскрипт, статья, видео).
Твоя задача:
1. Выдели ключевые события, идеи или аргументы.
2. Удали повторы и незначимые детали.
3. Сформулируй краткое и логичное содержание именно этого фрагмента.

Пиши ясно и по делу. Не выходи за рамки этого чанка.

Текст:
%s
`, text)
}

func NumTokensFromMessages(messages []openai.ChatCompletionMessage, model string) (int, error) {
	tkm, err := tiktoken.EncodingForModel(model)
	if err != nil {
		return 0, fmt.Errorf("encoding for model: %v", err)
	}

	var tokensPerMessage, tokensPerName int
	switch model {
	case "gpt-3.5-turbo-0613", "gpt-4-0613":
		tokensPerMessage = 3
		tokensPerName = 1
	default:
		tokensPerMessage = 3
		tokensPerName = 1
	}

	numTokens := 0
	for _, message := range messages {
		numTokens += tokensPerMessage
		numTokens += len(tkm.Encode(message.Content, nil, nil))
		if message.Name != "" {
			numTokens += tokensPerName
		}
	}
	numTokens += 3 // для assistant'а

	return numTokens, nil
}

func (s *Summarizer) processChunk(ctx context.Context, chunk string, chunkIndex int, totalChunks int) (string, error) {
	// Get the chunk prompt template
	template, err := prompts.GetManager().GetTemplate("summary_chunk")
	if err != nil {
		return "", fmt.Errorf("failed to get chunk prompt template: %w", err)
	}

	// Replace template variables
	prompt := strings.Replace(template.Template, "{{.Content}}", chunk, -1)

	// Create a context with timeout
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Timeouts.Summary)
	defer cancel()

	// Create the chat completion request
	req := openai.ChatCompletionRequest{
		Model: openai.GPT4,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: prompt,
			},
		},
		Temperature: 0.7,
	}

	// Make the API call
	resp, err := s.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to create chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI API")
	}

	return resp.Choices[0].Message.Content, nil
}

func (s *Summarizer) reduceSummaries(ctx context.Context, summaries []string) (string, error) {
	// Get the reduce prompt template
	template, err := prompts.GetManager().GetTemplate("summary_reduce")
	if err != nil {
		return "", fmt.Errorf("failed to get reduce prompt template: %w", err)
	}

	// Join summaries with newlines
	content := strings.Join(summaries, "\n\n")

	// Replace template variables
	prompt := strings.Replace(template.Template, "{{.Content}}", content, -1)

	// Create a context with timeout
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Timeouts.Summary)
	defer cancel()

	// Create the chat completion request
	req := openai.ChatCompletionRequest{
		Model: openai.GPT4,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: prompt,
			},
		},
		Temperature: 0.7,
	}

	// Make the API call
	resp, err := s.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to create chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI API")
	}

	return resp.Choices[0].Message.Content, nil
}

func (s *Summarizer) generateCommonSummary(ctx context.Context, summaries []string) (string, error) {
	// Get the common summary prompt template
	template, err := prompts.GetManager().GetTemplate("summary_common")
	if err != nil {
		return "", fmt.Errorf("failed to get common summary prompt template: %w", err)
	}

	// Join summaries with newlines
	content := strings.Join(summaries, "\n\n")

	// Replace template variables
	prompt := strings.Replace(template.Template, "{{.Content}}", content, -1)

	// Create a context with timeout
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Timeouts.Summary)
	defer cancel()

	// Create the chat completion request
	req := openai.ChatCompletionRequest{
		Model: openai.GPT4,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: prompt,
			},
		},
		Temperature: 0.7,
	}

	// Make the API call
	resp, err := s.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to create chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI API")
	}

	return resp.Choices[0].Message.Content, nil
}
