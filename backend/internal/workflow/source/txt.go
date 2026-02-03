package source

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// MaxTXTSize is the maximum TXT file size (10MB).
const MaxTXTSize = 10 * 1024 * 1024

// TXTSource handles fetching and extracting content from text files.
type TXTSource struct{}

// NewTXTSource creates a new TXT source.
func NewTXTSource() *TXTSource {
	return &TXTSource{}
}

// Type returns the source type.
func (s *TXTSource) Type() SourceType {
	return SourceTypeTXT
}

// Validate validates the text file path.
func (s *TXTSource) Validate(input string) error {
	ext := strings.ToLower(filepath.Ext(input))
	validExts := map[string]bool{
		".txt": true, ".md": true, ".markdown": true,
		".rst": true, ".text": true, ".log": true,
	}
	if !validExts[ext] {
		return NonRetryableError(SourceTypeTXT, input, ErrCodeInvalidInput,
			fmt.Errorf("unsupported text file extension: %s", ext))
	}
	return nil
}

// IsAvailable checks if the text file is accessible.
func (s *TXTSource) IsAvailable(ctx context.Context, input string) (bool, error) {
	info, err := os.Stat(input)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	if info.Size() > MaxTXTSize {
		return false, NonRetryableError(SourceTypeTXT, input, ErrCodeTooLarge,
			fmt.Errorf("file size %d exceeds maximum %d", info.Size(), MaxTXTSize))
	}

	return true, nil
}

// Fetch reads the text file and returns raw content.
func (s *TXTSource) Fetch(ctx context.Context, input string, opts FetchOptions) (*RawContent, error) {
	info, err := os.Stat(input)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, NonRetryableError(SourceTypeTXT, input, ErrCodeNotFound, err)
		}
		return nil, RetryableError(SourceTypeTXT, input, ErrCodeUnavailable, err)
	}

	if info.Size() > MaxTXTSize {
		return nil, NonRetryableError(SourceTypeTXT, input, ErrCodeTooLarge,
			fmt.Errorf("file size %d exceeds maximum %d bytes", info.Size(), MaxTXTSize))
	}

	data, err := os.ReadFile(input)
	if err != nil {
		return nil, RetryableError(SourceTypeTXT, input, ErrCodeUnavailable, err)
	}

	contentID := uuid.NewString()
	ext := strings.ToLower(filepath.Ext(input))

	contentType := ContentTypeText
	if ext == ".md" || ext == ".markdown" {
		contentType = ContentTypeMarkdown
	}

	return &RawContent{
		ID:            contentID,
		SourceType:    SourceTypeTXT,
		OriginalInput: input,
		Title:         filepath.Base(input),
		Data:          data,
		ContentType:   contentType,
		MimeType:      "text/plain",
		Metadata: map[string]interface{}{
			"file_path": input,
			"file_size": info.Size(),
			"extension": ext,
		},
		FetchedAt: time.Now(),
		FilePaths: []string{input},
	}, nil
}

// Extract extracts content from text file (minimal processing needed).
func (s *TXTSource) Extract(ctx context.Context, raw *RawContent) (*ExtractedContent, error) {
	text := string(raw.Data)

	// Split into chunks by paragraphs
	chunks := SplitTextIntoChunks(text, 1000, 100) // 1000 chars, 100 overlap

	return &ExtractedContent{
		SourceID:    raw.ID,
		Text:        text,
		Chunks:      chunks,
		WordCount:   countWords(text),
		CharCount:   len(text),
		Language:    detectLanguage(text),
		ExtractedAt: time.Now(),
	}, nil
}

// SplitTextIntoChunks splits text into overlapping chunks.
func SplitTextIntoChunks(text string, chunkSize, overlap int) []Chunk {
	if len(text) <= chunkSize {
		return []Chunk{{
			ID:        "chunk_0",
			Content:   text,
			Index:     0,
			StartChar: 0,
			EndChar:   len(text),
		}}
	}

	var chunks []Chunk
	start := 0
	index := 0

	for start < len(text) {
		end := start + chunkSize
		if end > len(text) {
			end = len(text)
		}

		// Try to break at a sentence or word boundary
		if end < len(text) {
			// Look for sentence end
			for i := end; i > start+chunkSize/2; i-- {
				if text[i] == '.' || text[i] == '!' || text[i] == '?' || text[i] == '\n' {
					end = i + 1
					break
				}
			}
			// If no sentence boundary, look for word boundary
			if end == start+chunkSize {
				for i := end; i > start+chunkSize/2; i-- {
					if text[i] == ' ' {
						end = i + 1
						break
					}
				}
			}
		}

		chunks = append(chunks, Chunk{
			ID:        fmt.Sprintf("chunk_%d", index),
			Content:   strings.TrimSpace(text[start:end]),
			Index:     index,
			StartChar: start,
			EndChar:   end,
		})

		start = end - overlap
		if start <= chunks[len(chunks)-1].StartChar {
			start = end
		}
		index++
	}

	return chunks
}

// TXTFromString creates a RawContent from a string.
func TXTFromString(content, title string) *RawContent {
	return &RawContent{
		ID:            uuid.NewString(),
		SourceType:    SourceTypeTXT,
		OriginalInput: title,
		Title:         title,
		Data:          []byte(content),
		ContentType:   ContentTypeText,
		MimeType:      "text/plain",
		FetchedAt:     time.Now(),
	}
}
