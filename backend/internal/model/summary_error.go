package model

import (
	"fmt"
	"strings"
)

const maxSummaryErrorLen = 200

// SanitizeSummaryError returns a short, user-facing error message.
func SanitizeSummaryError(err error) string {
	if err == nil {
		return ""
	}

	return sanitizeSummaryErrorMessage(err.Error())
}

// SanitizeSummaryErrorMessage returns a short, user-facing error message.
func SanitizeSummaryErrorMessage(msg string) string {
	return sanitizeSummaryErrorMessage(msg)
}

func sanitizeSummaryErrorMessage(msg string) string {
	trimmed := strings.TrimSpace(msg)
	if trimmed == "" {
		return ""
	}

	normalized := strings.ReplaceAll(trimmed, "\r", " ")
	normalized = strings.ReplaceAll(normalized, "\n", " ")
	normalized = strings.Join(strings.Fields(normalized), " ")

	if containsHTML(normalized) {
		if code := extractHTTPStatusCode(normalized); code != "" {
			return fmt.Sprintf("upstream provider error (HTTP %s)", code)
		}

		return "upstream provider returned an error page"
	}

	if code := extractHTTPStatusCode(normalized); code != "" && strings.Contains(strings.ToLower(normalized), "openrouter") {
		return fmt.Sprintf("openrouter API error (HTTP %s)", code)
	}

	if len(normalized) > maxSummaryErrorLen {
		return normalized[:maxSummaryErrorLen] + "..."
	}

	return normalized
}

func containsHTML(msg string) bool {
	lower := strings.ToLower(msg)

	return strings.Contains(lower, "<!doctype") ||
		strings.Contains(lower, "<html") ||
		strings.Contains(lower, "<head") ||
		strings.Contains(lower, "<body")
}

func extractHTTPStatusCode(msg string) string {
	idx := strings.Index(msg, "status code:")
	if idx == -1 {
		return ""
	}

	start := idx + len("status code:")
	for start < len(msg) && msg[start] == ' ' {
		start++
	}

	end := start
	for end < len(msg) && msg[end] >= '0' && msg[end] <= '9' {
		end++
	}

	if end-start < 3 {
		return ""
	}

	return msg[start:end]
}
