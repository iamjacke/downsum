// Package summarizer provides AI-powered content summarization using OpenAI.
package summarizer

import (
	"context"

	"github.com/sashabaranov/go-openai"
)

// Service handles summarization of content
type Service struct {
	client *openai.Client
}

// NewService creates a new summarizer service
func NewService(client *openai.Client) *Service {
	return &Service{
		client: client,
	}
}

// Summarize generates a summary for the given content
func (s *Service) Summarize(ctx context.Context, content string) (string, error) {
	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: openai.GPT4,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: content,
				},
			},
		},
	)
	if err != nil {
		return "", err
	}

	return resp.Choices[0].Message.Content, nil
}
