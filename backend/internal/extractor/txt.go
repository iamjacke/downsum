package extractor

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"go.uber.org/zap"
)

const maxTXTBytes = 10 * 1024 * 1024 // 10 MB

// TXTExtractor reads plain-text files (TXT, DOCX source text, etc.) from storage.
type TXTExtractor struct {
	storage StorageGetter
	logger  *zap.Logger
}

// Supports returns true for the "txt" source type.
func (t *TXTExtractor) Supports(sourceType string) bool {
	return sourceType == "txt"
}

// Extract reads the file at key from storage and returns its content as text.
// Files larger than 10 MB are truncated.
func (t *TXTExtractor) Extract(ctx context.Context, key string) (*Result, error) {
	data, err := t.storage.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("txt extractor: fetch from storage (%s): %w", key, err)
	}

	// Truncate if necessary.
	if len(data) > maxTXTBytes {
		data = data[:maxTXTBytes]
		t.logger.Warn("txt file truncated to 10 MB", zap.String("key", key))
	}

	text := string(data)
	if !utf8.ValidString(text) {
		text = strings.ToValidUTF8(text, "")
	}

	title := strings.TrimSuffix(filepath.Base(key), filepath.Ext(key))

	t.logger.Debug("TXT extracted",
		zap.String("key", key),
		zap.Int("text_bytes", len(text)),
	)

	return &Result{
		Text:       strings.TrimSpace(text),
		Title:      title,
		SourceType: "txt",
	}, nil
}
