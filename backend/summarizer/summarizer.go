package summarizer

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/abadojack/whatlanggo"
	"github.com/pkoukk/tiktoken-go"
	"github.com/sashabaranov/go-openai"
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

func SummarizeSubtitlesFromStorage(client *openai.Client, storagePath string, maxSummaries int) {
	count := 0

	_ = filepath.Walk(storagePath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if count >= maxSummaries {
			return filepath.SkipDir
		}

		if filepath.Base(path) == "subtitle.txt" {
			videoDir := filepath.Dir(path)
			summaryPath := filepath.Join(videoDir, "summary_common.txt")
			if _, err := os.Stat(summaryPath); err == nil {
				log.Printf("✅ Already summarized: %s", videoDir)
				return nil
			}

			content, err := os.ReadFile(path)
			if err != nil {
				log.Printf("❌ Failed to read %s: %v", path, err)
				return nil
			}

			lang := whatlanggo.Detect(string(content)).Lang.Iso6391()
			if lang == "" {
				lang = "en"
			}

			chunks, err := splitIntoChunks(string(content), maxTokensPerChunk)
			if err != nil {
				log.Printf("❌ Tokenization error in %s: %v", videoDir, err)
				return nil
			}

			log.Printf("📚 Summarizing %d chunk(s) for %s", len(chunks), videoDir)

			var allSummaries []string
			ctx := context.Background()
			enc, _ := tiktoken.EncodingForModel("gpt-4o")

			start := time.Now()
			totalPromptTokens := 0
			totalCompletionTokens := 0

			for i, chunk := range chunks {
				prompt := buildMapPrompt(chunk, lang)
				stream, err := client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
					Model:    llmModels.CurrentModel.ID,
					Messages: []openai.ChatCompletionMessage{{Role: "user", Content: prompt}},
					Stream:   true,
				})
				if err != nil {
					log.Printf("❌ Error opening stream for chunk %d in %s: %v", i+1, videoDir, err)
					continue
				}
				promptTokens := enc.Encode(prompt, nil, nil)
				totalPromptTokens += len(promptTokens)

				defer stream.Close()
				log.Printf("🟡 Streaming summary for chunk %d in %s:", i+1, videoDir)

				var chunkSummary strings.Builder
				for {
					resp, err := stream.Recv()
					if err == io.EOF {
						break
					}
					if err != nil {
						log.Printf("❌ Stream receive error in chunk %d: %v", i+1, err)
						break
					}
					totalCompletionTokens += len(enc.Encode(resp.Choices[0].Delta.Content, nil, nil))
					fmt.Print(resp.Choices[0].Delta.Content)
					chunkSummary.WriteString(resp.Choices[0].Delta.Content)
				}

				allSummaries = append(allSummaries, chunkSummary.String())

				// (optional) добавь паузу, если получишь ошибку rate limit даже при последовательном вызове
				time.Sleep(2 * time.Second)
			}

			// Reduce stage (unchanged except context added and defer removed)
			ctxReduce, cancelReduce := context.WithTimeout(context.Background(), 1*time.Minute)
			defer cancelReduce()

			finalPrompt := buildReducePrompt(allSummaries)
			reduceStream, err := client.CreateChatCompletionStream(ctxReduce, openai.ChatCompletionRequest{
				//Model:    openai.GPT4oMini,
				Model:    llmModels.CurrentModel.ID,
				Messages: []openai.ChatCompletionMessage{{Role: "user", Content: finalPrompt}},
				Stream:   true,
			})
			if err != nil {
				log.Printf("❌ Error opening reduce stream: %v", err)
				return nil
			}
			defer reduceStream.Close()
			enc, _ = tiktoken.EncodingForModel("gpt-4o")
			promptTokens := enc.Encode(finalPrompt, nil, nil)
			totalPromptTokens += len(promptTokens)

			log.Println("🔵 Starting final reduce stage...")

			var reducedSummary strings.Builder
			for {
				resp, err := reduceStream.Recv()
				if err == io.EOF {
					break
				}
				if err != nil {
					log.Printf("❌ Stream receive error (reduce): %v", err)
					break
				}
				totalCompletionTokens += len(enc.Encode(resp.Choices[0].Delta.Content, nil, nil))
				fmt.Print(resp.Choices[0].Delta.Content)
				reducedSummary.WriteString(resp.Choices[0].Delta.Content)
			}
			fmt.Println("\n✅ Final summary complete.")

			count++
			duration := time.Since(start)
			fmt.Printf("⏱ Время суммаризации: %v\n", duration)

			totalTokens := totalPromptTokens + totalCompletionTokens

			pricePer1K := 0.005
			cost := float64(totalTokens) / 1000 * pricePer1K
			fmt.Printf("💸 Оценочная стоимость: $%.4f (%d токенов)\n", cost, totalTokens)

			if err := os.WriteFile(summaryPath, []byte(reducedSummary.String()), 0644); err != nil {
				log.Printf("❌ Failed to save summary for %s: %v", videoDir, err)
			} else {
				log.Printf("✅ Summary saved: %s", videoDir)
			}
		}
		return nil
	})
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

// Разбивает текст на чанки, не превышающие maxTokens
func splitIntoChunks(text string, maxTokens int) ([]string, error) {
	enc, err := tiktoken.EncodingForModel("gpt-4")
	if err != nil {
		return nil, err
	}

	words := strings.Split(text, " ")
	var chunks []string
	var currentChunk []string
	currentTokens := 0

	for _, word := range words {
		tokens := len(enc.Encode(word, nil, nil))
		if currentTokens+tokens > maxTokens {
			chunks = append(chunks, strings.Join(currentChunk, " "))
			currentChunk = []string{word}
			currentTokens = tokens
		} else {
			currentChunk = append(currentChunk, word)
			currentTokens += tokens
		}
	}

	if len(currentChunk) > 0 {
		chunks = append(chunks, strings.Join(currentChunk, " "))
	}
	return chunks, nil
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
