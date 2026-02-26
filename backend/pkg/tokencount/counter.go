// Package tokencount provides lightweight token estimation utilities.
// It uses the common heuristic of ~4 characters per token which works well
// for English and Russian text without requiring a tokenizer dependency.
package tokencount

import "strings"

// CharsPerToken is the assumed average character count per token.
const CharsPerToken = 4

// Estimate returns the approximate token count for a text string.
// Uses ceiling division: (len+3)/4 so a single character counts as 1 token.
func Estimate(text string) int {
	n := len(text)
	if n == 0 {
		return 0
	}

	return (n + CharsPerToken - 1) / CharsPerToken
}

// EstimateMessages estimates the total token count for a slice of message
// pairs (role, content). OpenAI-style overhead: +4 tokens per message and
// +3 tokens for the reply primer are included.
func EstimateMessages(pairs [][2]string) int {
	total := 3 // reply primer
	for _, pair := range pairs {
		total += 4 // per-message overhead
		total += Estimate(pair[0]) // role
		total += Estimate(pair[1]) // content
	}

	return total
}

// EstimateWords returns a word-based token estimate.
// Uses the heuristic that the average English word is ~1.3 tokens.
func EstimateWords(text string) int {
	words := strings.Fields(text)
	if len(words) == 0 {
		return 0
	}
	// Round up: (words * 13 + 9) / 10
	return (len(words)*13 + 9) / 10
}
