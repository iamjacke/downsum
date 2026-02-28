// Package utils provides utility functions for the application.
package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Jacke/downsum/internal/model"
)

// SubtitleValidationError represents a validation error with details.
type SubtitleValidationError struct {
	Field   string
	Message string
}

func (e SubtitleValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// SubtitleValidationResult contains the result of subtitle validation.
type SubtitleValidationResult struct {
	Valid    bool
	Errors   []SubtitleValidationError
	Metadata *model.SubtitleInfo
}

// IsValid returns true if there are no validation errors.
func (r *SubtitleValidationResult) IsValid() bool {
	return len(r.Errors) == 0
}

// Error returns a combined error message or nil if valid.
func (r *SubtitleValidationResult) Error() error {
	if r.IsValid() {
		return nil
	}

	var errs []error

	for _, e := range r.Errors {
		errs = append(errs, e)
	}

	return errors.Join(errs...)
}

// SubtitleValidator validates downloaded subtitle files.
type SubtitleValidator struct {
	minWordCount int
}

// NewSubtitleValidator creates a new SubtitleValidator with default settings.
func NewSubtitleValidator() *SubtitleValidator {
	return &SubtitleValidator{
		minWordCount: 2,
	}
}

// NewSubtitleValidatorWithOptions creates a validator with custom minimum word count.
func NewSubtitleValidatorWithOptions(minWordCount int) *SubtitleValidator {
	if minWordCount < 1 {
		minWordCount = 2
	}

	return &SubtitleValidator{
		minWordCount: minWordCount,
	}
}

// StorageReader interface for reading files from storage.
type StorageReader interface {
	Get(ctx context.Context, path string) ([]byte, error)
	Exists(ctx context.Context, path string) (bool, error)
}

// ValidateSubtitleFiles validates all subtitle files for a video ID.
// It checks:
// - subtitle.txt and subtitle.srt files exist
// - Both files contain at least minWordCount words
// - Both files are valid UTF-8
// - metadata.json exists, is valid JSON, and matches the SubtitleInfo schema
func (v *SubtitleValidator) ValidateSubtitleFiles(ctx context.Context, storage StorageReader, videoID string) *SubtitleValidationResult {
	result := &SubtitleValidationResult{Valid: true}

	// Validate subtitle.txt
	txtErrors := v.validateSubtitleFile(ctx, storage, videoID, "subtitle.txt")
	result.Errors = append(result.Errors, txtErrors...)

	// Validate subtitle.srt
	srtErrors := v.validateSubtitleFile(ctx, storage, videoID, "subtitle.srt")
	result.Errors = append(result.Errors, srtErrors...)

	// Validate metadata.json
	metadata, metaErrors := v.validateMetadataFile(ctx, storage, videoID)
	result.Errors = append(result.Errors, metaErrors...)
	result.Metadata = metadata

	result.Valid = len(result.Errors) == 0

	return result
}

// ValidateSubtitleContent validates just the subtitle content (txt or srt).
func (v *SubtitleValidator) ValidateSubtitleContent(content []byte, filename string) []SubtitleValidationError {
	var errs []SubtitleValidationError

	// Check for empty content
	if len(content) == 0 {
		errs = append(errs, SubtitleValidationError{
			Field:   filename,
			Message: "file is empty",
		})

		return errs
	}

	// Remove BOM if present
	content = bytes.TrimPrefix(content, []byte("\xef\xbb\xbf"))

	// Check UTF-8 encoding
	if !utf8.Valid(content) {
		errs = append(errs, SubtitleValidationError{
			Field:   filename,
			Message: "file is not valid UTF-8",
		})

		return errs
	}

	// Count words
	text := string(content)

	wordCount := countWords(text)
	if wordCount < v.minWordCount {
		errs = append(errs, SubtitleValidationError{
			Field:   filename,
			Message: fmt.Sprintf("file contains only %d word(s), minimum required: %d", wordCount, v.minWordCount),
		})
	}

	return errs
}

// ValidateMetadataContent validates the metadata.json content.
func (v *SubtitleValidator) ValidateMetadataContent(content []byte) (*model.SubtitleInfo, []SubtitleValidationError) {
	var errs []SubtitleValidationError

	// Check for empty content
	if len(content) == 0 {
		errs = append(errs, SubtitleValidationError{
			Field:   "metadata.json",
			Message: "file is empty",
		})

		return nil, errs
	}

	// Remove BOM if present
	content = bytes.TrimPrefix(content, []byte("\xef\xbb\xbf"))

	// Check UTF-8 encoding
	if !utf8.Valid(content) {
		errs = append(errs, SubtitleValidationError{
			Field:   "metadata.json",
			Message: "file is not valid UTF-8",
		})

		return nil, errs
	}

	// Clean JSON (remove leading garbage before '{')
	content = cleanJSONContent(content)

	// Parse JSON
	var metadata model.SubtitleInfo
	if err := json.Unmarshal(content, &metadata); err != nil {
		errs = append(errs, SubtitleValidationError{
			Field:   "metadata.json",
			Message: fmt.Sprintf("invalid JSON: %v", err),
		})

		return nil, errs
	}

	// Validate required fields
	if metadata.VideoID == "" {
		errs = append(errs, SubtitleValidationError{
			Field:   "metadata.json",
			Message: "missing required field: videoId",
		})
	}

	if metadata.Title == "" {
		errs = append(errs, SubtitleValidationError{
			Field:   "metadata.json",
			Message: "missing required field: title",
		})
	}

	return &metadata, errs
}

// validateSubtitleFile validates a single subtitle file.
func (v *SubtitleValidator) validateSubtitleFile(ctx context.Context, storage StorageReader, videoID, filename string) []SubtitleValidationError {
	var errs []SubtitleValidationError

	path := videoID + "/" + filename

	// Check existence
	exists, err := storage.Exists(ctx, path)
	if err != nil {
		errs = append(errs, SubtitleValidationError{
			Field:   filename,
			Message: fmt.Sprintf("error checking file existence: %v", err),
		})

		return errs
	}

	if !exists {
		errs = append(errs, SubtitleValidationError{
			Field:   filename,
			Message: "file does not exist",
		})

		return errs
	}

	// Read content
	content, err := storage.Get(ctx, path)
	if err != nil {
		errs = append(errs, SubtitleValidationError{
			Field:   filename,
			Message: fmt.Sprintf("error reading file: %v", err),
		})

		return errs
	}

	// Validate content
	return v.ValidateSubtitleContent(content, filename)
}

// validateMetadataFile validates the metadata.json file.
func (v *SubtitleValidator) validateMetadataFile(ctx context.Context, storage StorageReader, videoID string) (*model.SubtitleInfo, []SubtitleValidationError) {
	var errs []SubtitleValidationError

	path := videoID + "/metadata.json"

	// Check existence
	exists, err := storage.Exists(ctx, path)
	if err != nil {
		errs = append(errs, SubtitleValidationError{
			Field:   "metadata.json",
			Message: fmt.Sprintf("error checking file existence: %v", err),
		})

		return nil, errs
	}

	if !exists {
		errs = append(errs, SubtitleValidationError{
			Field:   "metadata.json",
			Message: "file does not exist",
		})

		return nil, errs
	}

	// Read content
	content, err := storage.Get(ctx, path)
	if err != nil {
		errs = append(errs, SubtitleValidationError{
			Field:   "metadata.json",
			Message: fmt.Sprintf("error reading file: %v", err),
		})

		return nil, errs
	}

	// Validate content
	return v.ValidateMetadataContent(content)
}

// countWords counts words in a text string.
func countWords(text string) int {
	// Split by whitespace and count non-empty tokens
	words := strings.Fields(text)
	count := 0

	for _, word := range words {
		// Skip purely numeric or timing strings (like SRT timestamps)
		if isMeaningfulWord(word) {
			count++
		}
	}

	return count
}

// isMeaningfulWord checks if a word is meaningful (not just numbers or timestamps).
func isMeaningfulWord(word string) bool {
	// Remove common SRT artifacts
	word = strings.TrimFunc(word, func(r rune) bool {
		return r == '-' || r == ':' || r == ',' || r == '.'
	})

	if word == "" {
		return false
	}

	// Check if it's purely numeric (timestamp-like)
	for _, r := range word {
		if r < '0' || r > '9' {
			return true // Contains non-digit, it's meaningful
		}
	}

	return false // Purely numeric
}

// cleanJSONContent removes leading garbage before the JSON object.
func cleanJSONContent(data []byte) []byte {
	// Find the first '{'
	start := bytes.IndexByte(data, '{')
	if start == -1 {
		return data
	}

	// Find the last '}'
	end := bytes.LastIndexByte(data, '}')
	if end == -1 {
		return data
	}

	return data[start : end+1]
}
