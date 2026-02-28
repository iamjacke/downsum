package source

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ledongthuc/pdf"
)

// MaxPDFSize is the maximum PDF file size (50MB).
const MaxPDFSize = 50 * 1024 * 1024

// PDFSource handles fetching and extracting content from PDF files.
type PDFSource struct {
	storagePath string
}

// NewPDFSource creates a new PDF source.
func NewPDFSource(storagePath string) *PDFSource {
	return &PDFSource{
		storagePath: storagePath,
	}
}

// Type returns the source type.
func (s *PDFSource) Type() SourceType {
	return SourceTypePDF
}

// Validate validates the PDF file path.
func (s *PDFSource) Validate(input string) error {
	// Check if it's a valid file path
	if !strings.HasSuffix(strings.ToLower(input), ".pdf") {
		return NonRetryableError(SourceTypePDF, input, ErrCodeInvalidInput,
			fmt.Errorf("file must have .pdf extension"))
	}

	return nil
}

// IsAvailable checks if the PDF file is accessible.
func (s *PDFSource) IsAvailable(_ context.Context, input string) (bool, error) {
	info, err := os.Stat(input)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}

		return false, err
	}

	// Check file size
	if info.Size() > MaxPDFSize {
		return false, NonRetryableError(SourceTypePDF, input, ErrCodeTooLarge,
			fmt.Errorf("file size %d exceeds maximum %d", info.Size(), MaxPDFSize))
	}

	return true, nil
}

// Fetch reads the PDF file and returns raw content.
func (s *PDFSource) Fetch(_ context.Context, input string, _ FetchOptions) (*RawContent, error) {
	// Check if file exists
	info, err := os.Stat(input)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, NonRetryableError(SourceTypePDF, input, ErrCodeNotFound, err)
		}

		return nil, RetryableError(SourceTypePDF, input, ErrCodeUnavailable, err)
	}

	// Check file size
	if info.Size() > MaxPDFSize {
		return nil, NonRetryableError(SourceTypePDF, input, ErrCodeTooLarge,
			fmt.Errorf("file size %d exceeds maximum %d bytes", info.Size(), MaxPDFSize))
	}

	// Read file
	data, err := os.ReadFile(input)
	if err != nil {
		return nil, RetryableError(SourceTypePDF, input, ErrCodeUnavailable, err)
	}

	// Generate content ID
	contentID := uuid.NewString()

	return &RawContent{
		ID:            contentID,
		SourceType:    SourceTypePDF,
		OriginalInput: input,
		Title:         filepath.Base(input),
		Data:          data,
		ContentType:   ContentTypeText,
		MimeType:      "application/pdf",
		Metadata: map[string]interface{}{
			"file_path": input,
			"file_size": info.Size(),
		},
		FetchedAt: time.Now(),
		FilePaths: []string{input},
	}, nil
}

// Extract extracts text content from PDF.
func (s *PDFSource) Extract(_ context.Context, raw *RawContent) (*ExtractedContent, error) {
	reader := bytes.NewReader(raw.Data)

	// Parse PDF
	pdfReader, err := pdf.NewReader(reader, int64(len(raw.Data)))
	if err != nil {
		return nil, NonRetryableError(SourceTypePDF, raw.OriginalInput, ErrCodeCorrupted,
			fmt.Errorf("failed to parse PDF: %w", err))
	}

	var (
		textBuilder strings.Builder
		chunks      []Chunk
		sections    []Section
	)

	numPages := pdfReader.NumPage()

	for pageNum := 1; pageNum <= numPages; pageNum++ {
		page := pdfReader.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		// Extract text from page
		pageText, err := extractPageText(page)
		if err != nil {
			// Log warning but continue with other pages
			continue
		}

		if pageText == "" {
			continue
		}

		startChar := textBuilder.Len()
		textBuilder.WriteString(pageText)
		textBuilder.WriteString("\n\n")
		endChar := textBuilder.Len()

		// Create chunk for each page
		chunks = append(chunks, Chunk{
			ID:         fmt.Sprintf("page_%d", pageNum),
			Content:    pageText,
			Index:      pageNum - 1,
			StartChar:  startChar,
			EndChar:    endChar,
			PageNumber: pageNum,
		})

		// Create section for each page
		sections = append(sections, Section{
			Title:   fmt.Sprintf("Page %d", pageNum),
			Content: pageText,
			Level:   1,
			Start:   startChar,
			End:     endChar,
		})
	}

	text := textBuilder.String()

	if text == "" {
		return nil, NonRetryableError(SourceTypePDF, raw.OriginalInput, ErrCodeExtraction,
			fmt.Errorf("no text could be extracted from PDF"))
	}

	return &ExtractedContent{
		SourceID:    raw.ID,
		Text:        text,
		Sections:    sections,
		Chunks:      chunks,
		WordCount:   countWords(text),
		CharCount:   len(text),
		Language:    detectLanguage(text),
		ExtractedAt: time.Now(),
	}, nil
}

// extractPageText extracts text from a PDF page.
func extractPageText(page pdf.Page) (string, error) {
	rows, err := page.GetTextByRow()
	if err != nil {
		return "", err
	}

	var builder strings.Builder

	for _, row := range rows {
		for _, word := range row.Content {
			builder.WriteString(word.S)
			builder.WriteString(" ")
		}

		builder.WriteString("\n")
	}

	return strings.TrimSpace(builder.String()), nil
}

// detectLanguage attempts to detect the language of the text.
// Simple implementation - can be enhanced with a proper language detection library.
func detectLanguage(_ string) string {
	// TODO: Implement proper language detection
	// For now, return "en" as default
	return "en"
}

// PDFFromReader creates a RawContent from an io.Reader.
func PDFFromReader(_ context.Context, r io.Reader, filename string) (*RawContent, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxPDFSize+1))
	if err != nil {
		return nil, RetryableError(SourceTypePDF, filename, ErrCodeUnavailable, err)
	}

	if len(data) > MaxPDFSize {
		return nil, NonRetryableError(SourceTypePDF, filename, ErrCodeTooLarge,
			fmt.Errorf("file size exceeds maximum %d bytes", MaxPDFSize))
	}

	contentID := uuid.NewString()

	return &RawContent{
		ID:            contentID,
		SourceType:    SourceTypePDF,
		OriginalInput: filename,
		Title:         filename,
		Data:          data,
		ContentType:   ContentTypeText,
		MimeType:      "application/pdf",
		Metadata: map[string]interface{}{
			"file_name": filename,
			"file_size": len(data),
		},
		FetchedAt: time.Now(),
	}, nil
}
