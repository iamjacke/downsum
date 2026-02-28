// Package translator provides AI-powered text translation using OpenAI.
package translator

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

// Service handles translation of content
type Service struct {
	client *openai.Client
}

// NewService creates a new translator service
func NewService(client *openai.Client) *Service {
	return &Service{
		client: client,
	}
}

// Translate translates content from one language to another
func (s *Service) Translate(ctx context.Context, content string, fromLang, toLang string) (string, error) {
	prompt := fmt.Sprintf("Translate the following text from %s to %s:\n\n%s", fromLang, toLang, content)

	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: openai.GPT4,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
		},
	)
	if err != nil {
		return "", err
	}

	return resp.Choices[0].Message.Content, nil
}
