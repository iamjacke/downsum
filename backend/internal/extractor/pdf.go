package extractor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Jacke/downsum/pkg/apperr"
	"go.uber.org/zap"
)

// PDFExtractor extracts text from PDF files using pdftotext.
// The file is fetched from storage into a temporary file first.
type PDFExtractor struct {
	storage StorageGetter
	logger  *zap.Logger
}

// Supports returns true for the "pdf" source type.
func (p *PDFExtractor) Supports(sourceType string) bool {
	return sourceType == "pdf"
}

// Extract downloads the PDF from storage (key = storage path) and converts
// it to plain text using pdftotext. Returns an AppError when pdftotext is
// not installed.
func (p *PDFExtractor) Extract(ctx context.Context, key string) (*Result, error) {
	// Check pdftotext is available.
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return nil, apperr.Internal(
			"pdftotext is not installed — please install poppler-utils",
			err,
		)
	}

	// Download the PDF from storage.
	data, err := p.storage.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("pdf extractor: fetch from storage (%s): %w", key, err)
	}

	// Write to a temp file.
	tmpFile, err := os.CreateTemp("", "pdf-extract-*.pdf")
	if err != nil {
		return nil, fmt.Errorf("pdf extractor: create temp file: %w", err)
	}
	defer func() { _ = os.Remove(tmpFile.Name()) }()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return nil, fmt.Errorf("pdf extractor: write temp file: %w", err)
	}

	if err := tmpFile.Close(); err != nil {
		return nil, fmt.Errorf("pdf extractor: close temp file: %w", err)
	}

	// Run pdftotext.
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, "pdftotext", "-layout", "-enc", "UTF-8", tmpFile.Name(), "-")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("pdf extractor: pdftotext failed: %w", err)
	}

	text := strings.TrimSpace(string(output))

	// Derive title from storage path (filename without extension).
	title := strings.TrimSuffix(filepath.Base(key), ".pdf")

	p.logger.Debug("PDF extracted",
		zap.String("key", key),
		zap.Int("text_bytes", len(text)),
	)

	return &Result{
		Text:       text,
		Title:      title,
		SourceType: "pdf",
	}, nil
}
