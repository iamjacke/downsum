// Package extractor provides text extraction from various source types:
// YouTube transcripts (via yt-dlp), web pages (HTML→text), PDFs (pdftotext),
// and plain text / DOCX files.
//
// Usage:
//
//	reg := extractor.NewRegistry(storageService, logger)
//	result, err := reg.Extract(ctx, "youtube", "https://youtu.be/...")
package extractor

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

// Result holds the extracted text and metadata from a source.
type Result struct {
	// Text is the plain-text content of the source.
	Text string
	// Title is the human-readable title of the source (may be empty).
	Title string
	// PageCount is the number of pages (for PDFs; 0 for other types).
	PageCount int
	// SourceType is the type string that produced this result.
	SourceType string
}

// Extractor is implemented by each source-specific extractor.
type Extractor interface {
	// Extract retrieves and converts the source identified by key into plain text.
	// key is source-type-specific: a URL for web/YouTube, a storage path for PDF/TXT.
	Extract(ctx context.Context, key string) (*Result, error)
	// Supports reports whether this extractor handles the given sourceType token.
	Supports(sourceType string) bool
}

// Registry is a collection of Extractor implementations that dispatches
// extraction requests to the first matching extractor.
type Registry struct {
	extractors []Extractor
	logger     *zap.Logger
}

// StorageGetter is the minimal storage interface needed by file-based extractors.
type StorageGetter interface {
	Get(ctx context.Context, key string) ([]byte, error)
}

// NewRegistry builds a default Registry with all built-in extractors.
//
// Parameters:
//   - storage: used by file-based extractors (PDF, TXT) to download content
//   - ytdlpBinary: path to the yt-dlp binary (may be "yt-dlp" to rely on PATH)
//   - logger: structured logger
func NewRegistry(storage StorageGetter, ytdlpBinary string, logger *zap.Logger) *Registry {
	if ytdlpBinary == "" {
		ytdlpBinary = "yt-dlp"
	}

	reg := &Registry{logger: logger}
	reg.Register(&YouTubeExtractor{binary: ytdlpBinary, logger: logger})
	reg.Register(&URLExtractor{logger: logger})
	reg.Register(&PDFExtractor{storage: storage, logger: logger})
	reg.Register(&TXTExtractor{storage: storage, logger: logger})
	return reg
}

// Register adds an extractor to the registry. Extractors are tried in
// registration order; the first one whose Supports() returns true is used.
func (r *Registry) Register(e Extractor) {
	r.extractors = append(r.extractors, e)
}

// Extract dispatches the extraction request to the appropriate extractor.
// Returns an error if no extractor supports sourceType.
func (r *Registry) Extract(ctx context.Context, sourceType, key string) (*Result, error) {
	for _, e := range r.extractors {
		if e.Supports(sourceType) {
			r.logger.Debug("extracting content",
				zap.String("source_type", sourceType),
				zap.String("key", key),
			)
			return e.Extract(ctx, key)
		}
	}
	return nil, fmt.Errorf("extractor: unsupported source type %q", sourceType)
}
