package service

import (
	"fmt"
	"strings"

	"github.com/pkoukk/tiktoken-go"
)

// TokenCounter provides token counting and text chunking functionality
type TokenCounter struct {
	encoder *tiktoken.Tiktoken
}

// NewTokenCounter creates a new token counter instance
// Uses cl100k_base encoding which is compatible with GPT-3.5, GPT-4, and most modern models
func NewTokenCounter() (*TokenCounter, error) {
	encoding := "cl100k_base" // Used by gpt-3.5-turbo, gpt-4, text-embedding-ada-002
	encoder, err := tiktoken.GetEncoding(encoding)
	if err != nil {
		return nil, fmt.Errorf("failed to get tiktoken encoding: %w", err)
	}

	return &TokenCounter{
		encoder: encoder,
	}, nil
}

// CountTokens counts the number of tokens in the given text
func (tc *TokenCounter) CountTokens(text string) (int, error) {
	if text == "" {
		return 0, nil
	}

	tokens := tc.encoder.Encode(text, nil, nil)
	return len(tokens), nil
}

// SplitIntoChunks splits text into chunks of approximately chunkSize tokens
// with overlap tokens between chunks to preserve context
func (tc *TokenCounter) SplitIntoChunks(text string, chunkSize int, overlap int) ([]string, error) {
	if text == "" {
		return []string{}, nil
	}

	// First check if we even need to chunk
	totalTokens, err := tc.CountTokens(text)
	if err != nil {
		return nil, err
	}

	if totalTokens <= chunkSize {
		return []string{text}, nil
	}

	// Split by sentences first for better context preservation
	sentences := tc.splitIntoSentences(text)

	var chunks []string
	var currentChunk strings.Builder
	var currentTokens int

	for i, sentence := range sentences {
		sentenceTokens, err := tc.CountTokens(sentence)
		if err != nil {
			return nil, err
		}

		// If a single sentence is larger than chunk size, we need to split it further
		if sentenceTokens > chunkSize {
			// Save current chunk if it has content
			if currentChunk.Len() > 0 {
				chunks = append(chunks, currentChunk.String())
				currentChunk.Reset()
				currentTokens = 0
			}

			// Split the long sentence by words
			wordChunks, err := tc.splitLongSentence(sentence, chunkSize, overlap)
			if err != nil {
				return nil, err
			}
			chunks = append(chunks, wordChunks...)
			continue
		}

		// Check if adding this sentence would exceed chunk size
		if currentTokens+sentenceTokens > chunkSize && currentChunk.Len() > 0 {
			// Save current chunk
			chunks = append(chunks, currentChunk.String())

			// Start new chunk with overlap from previous chunk
			overlapText := tc.getLastNTokens(currentChunk.String(), overlap)
			currentChunk.Reset()
			currentChunk.WriteString(overlapText)
			currentTokens, _ = tc.CountTokens(overlapText)
		}

		// Add sentence to current chunk
		currentChunk.WriteString(sentence)
		if i < len(sentences)-1 {
			currentChunk.WriteString(" ")
		}
		currentTokens += sentenceTokens
	}

	// Add final chunk if it has content
	if currentChunk.Len() > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks, nil
}

// splitIntoSentences splits text into sentences based on common punctuation
func (tc *TokenCounter) splitIntoSentences(text string) []string {
	// Simple sentence splitting on common sentence endings
	// This is a basic implementation - could be enhanced with NLP libraries
	text = strings.ReplaceAll(text, ". ", ".|")
	text = strings.ReplaceAll(text, "! ", "!|")
	text = strings.ReplaceAll(text, "? ", "?|")
	text = strings.ReplaceAll(text, "\n", "|\n")

	sentences := strings.Split(text, "|")

	// Clean up empty sentences and trim whitespace
	var cleaned []string
	for _, s := range sentences {
		s = strings.TrimSpace(s)
		if s != "" {
			cleaned = append(cleaned, s)
		}
	}

	return cleaned
}

// splitLongSentence splits a sentence that's too long into word-based chunks
func (tc *TokenCounter) splitLongSentence(sentence string, chunkSize int, overlap int) ([]string, error) {
	words := strings.Fields(sentence)
	var chunks []string
	var currentChunk []string
	var currentTokens int

	for _, word := range words {
		wordTokens, err := tc.CountTokens(word)
		if err != nil {
			return nil, err
		}

		if currentTokens+wordTokens > chunkSize && len(currentChunk) > 0 {
			chunks = append(chunks, strings.Join(currentChunk, " "))

			// Keep last few words for overlap
			overlapWords := overlap / 2 // Rough estimate: 2 tokens per word
			if overlapWords > len(currentChunk) {
				overlapWords = len(currentChunk)
			}

			currentChunk = currentChunk[len(currentChunk)-overlapWords:]
			currentTokens, _ = tc.CountTokens(strings.Join(currentChunk, " "))
		}

		currentChunk = append(currentChunk, word)
		currentTokens += wordTokens
	}

	if len(currentChunk) > 0 {
		chunks = append(chunks, strings.Join(currentChunk, " "))
	}

	return chunks, nil
}

// getLastNTokens returns the last N tokens from the text
func (tc *TokenCounter) getLastNTokens(text string, n int) string {
	if n <= 0 {
		return ""
	}

	tokens := tc.encoder.Encode(text, nil, nil)
	if len(tokens) <= n {
		return text
	}

	// Decode only the last N tokens
	lastTokens := tokens[len(tokens)-n:]
	return tc.encoder.Decode(lastTokens)
}

// Note: tiktoken-go handles cleanup automatically via Go's garbage collector
// No manual Free() is needed
