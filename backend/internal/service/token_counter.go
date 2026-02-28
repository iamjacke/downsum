package service

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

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

	var (
		chunks       []string
		currentChunk strings.Builder
		currentTokens int
	)

	for i, sentence := range sentences { //nolint:wsl_v5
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

// Common abbreviations that shouldn't trigger sentence breaks
var abbreviations = map[string]bool{
	"mr": true, "mrs": true, "ms": true, "dr": true, "prof": true,
	"sr": true, "jr": true, "vs": true, "etc": true, "inc": true,
	"ltd": true, "corp": true, "co": true, "no": true, "vol": true,
	"rev": true, "gen": true, "col": true, "lt": true, "capt": true,
	"st": true, "ave": true, "blvd": true, "rd": true, "apt": true,
	"fig": true, "eq": true, "ex": true, "ie": true, "eg": true,
	"cf": true, "al": true, "ed": true, "pp": true, "ch": true,
}

// Sentence ending pattern - matches . ! ? followed by space and uppercase letter or end
var sentenceEndPattern = regexp.MustCompile(`([.!?]+)\s+`)

// splitIntoSentences splits text into sentences based on common punctuation
// using a more robust approach that handles abbreviations and edge cases
func (tc *TokenCounter) splitIntoSentences(text string) []string {
	if text == "" {
		return []string{}
	}

	var (
		sentences []string
		current   strings.Builder
	)

	// First, split by newlines (paragraph breaks)
	paragraphs := strings.Split(text, "\n")

	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}

		// Find all potential sentence boundaries
		matches := sentenceEndPattern.FindAllStringSubmatchIndex(para, -1)

		if len(matches) == 0 {
			// No sentence endings found, treat whole paragraph as one sentence
			if current.Len() > 0 {
				current.WriteString(" ")
			}

			current.WriteString(para)

			continue
		}

		lastEnd := 0

		for _, match := range matches {
			// match[0], match[1] = full match start/end
			// match[2], match[3] = punctuation group start/end
			punctEnd := match[1]
			punctStart := match[2]

			// Check if this is a real sentence boundary
			textBefore := para[lastEnd:punctStart]
			if !tc.isRealSentenceBoundary(textBefore, para, punctEnd) {
				continue
			}

			// Add the sentence (including punctuation, excluding trailing space)
			sentence := para[lastEnd : punctEnd-1] // -1 to exclude the space after punctuation
			sentence = strings.TrimSpace(sentence)

			if sentence != "" {
				if current.Len() > 0 {
					current.WriteString(" ")
					current.WriteString(sentence)
					sentences = append(sentences, strings.TrimSpace(current.String()))
					current.Reset()
				} else {
					sentences = append(sentences, sentence)
				}
			}

			lastEnd = punctEnd
		}

		// Add remaining text
		if lastEnd < len(para) {
			remaining := strings.TrimSpace(para[lastEnd:])
			if remaining != "" {
				if current.Len() > 0 {
					current.WriteString(" ")
				}

				current.WriteString(remaining)
			}
		}
	}

	// Add any remaining content
	if current.Len() > 0 {
		sentences = append(sentences, strings.TrimSpace(current.String()))
	}

	// If no sentences were found, return the original text as one sentence
	if len(sentences) == 0 && text != "" {
		return []string{strings.TrimSpace(text)}
	}

	return sentences
}

// isRealSentenceBoundary checks if a potential sentence boundary is real
// (not an abbreviation, decimal number, etc.)
func (tc *TokenCounter) isRealSentenceBoundary(textBefore, fullText string, punctEnd int) bool {
	// Get the word before the punctuation
	words := strings.Fields(textBefore)
	if len(words) == 0 {
		return false
	}

	lastWord := strings.ToLower(strings.TrimRight(words[len(words)-1], ".,!?;:"))

	// Check if it's a known abbreviation
	if abbreviations[lastWord] {
		return false
	}

	// Check if it's a single letter (likely an initial: "J. Smith")
	if len(lastWord) == 1 && unicode.IsLetter(rune(lastWord[0])) {
		return false
	}

	// Check if it looks like a decimal number (e.g., "3.14")
	if len(words) > 0 {
		fullLastWord := words[len(words)-1]
		if isDecimalNumber(fullLastWord) {
			return false
		}
	}

	// Check if what follows looks like a new sentence (starts with uppercase or is end of text)
	if punctEnd < len(fullText) {
		nextChar := rune(fullText[punctEnd])
		// If next char is lowercase, probably not a sentence boundary
		if unicode.IsLower(nextChar) {
			return false
		}
	}

	return true
}

// isDecimalNumber checks if a string looks like a decimal number
func isDecimalNumber(s string) bool {
	// Pattern: digits followed by period followed by digits
	hasDigitBefore := false
	hasPeriod := false
	hasDigitAfter := false

	for i, r := range s {
		if unicode.IsDigit(r) {
			if hasPeriod {
				hasDigitAfter = true
			} else {
				hasDigitBefore = true
			}
		} else if r == '.' && i > 0 && i < len(s)-1 {
			hasPeriod = true
		}
	}

	return hasDigitBefore && hasPeriod && hasDigitAfter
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
