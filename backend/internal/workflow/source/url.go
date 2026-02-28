package source

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// MaxURLContentSize is the maximum content size from URLs (10MB).
const MaxURLContentSize = 10 * 1024 * 1024

// URLSource handles fetching content from web URLs.
type URLSource struct {
	client *http.Client
}

// NewURLSource creates a new URL source.
func NewURLSource() *URLSource {
	return &URLSource{
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(_ *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}

				return nil
			},
		},
	}
}

// Type returns the source type.
func (s *URLSource) Type() SourceType {
	return SourceTypeURL
}

// Validate validates the URL.
func (s *URLSource) Validate(input string) error {
	u, err := url.Parse(input)
	if err != nil {
		return NonRetryableError(SourceTypeURL, input, ErrCodeInvalidInput, err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return NonRetryableError(SourceTypeURL, input, ErrCodeInvalidInput,
			fmt.Errorf("unsupported URL scheme: %s", u.Scheme))
	}

	if u.Host == "" {
		return NonRetryableError(SourceTypeURL, input, ErrCodeInvalidInput,
			fmt.Errorf("missing host in URL"))
	}

	return nil
}

// IsAvailable checks if the URL is accessible.
func (s *URLSource) IsAvailable(ctx context.Context, input string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, input, nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("User-Agent", "DownSum/1.0 (Content Processor)")

	resp, err := s.client.Do(req)
	if err != nil {
		// Network error - might be temporary
		return true, err
	}
	defer resp.Body.Close()

	// 4xx errors indicate the resource is not available
	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		return false, nil
	}

	return true, nil
}

// Fetch fetches content from the URL.
func (s *URLSource) Fetch(ctx context.Context, input string, opts FetchOptions) (*RawContent, error) {
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, input, nil)
	if err != nil {
		return nil, NonRetryableError(SourceTypeURL, input, ErrCodeInvalidInput, err)
	}

	req.Header.Set("User-Agent", "DownSum/1.0 (Content Processor)")
	req.Header.Set("Accept", "text/html,text/plain,application/xhtml+xml")

	resp, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, RetryableError(SourceTypeURL, input, ErrCodeTimeout, err)
		}

		return nil, RetryableError(SourceTypeURL, input, ErrCodeUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, NonRetryableError(SourceTypeURL, input, ErrCodeNotFound,
			fmt.Errorf("URL not found: %d", resp.StatusCode))
	}

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		return nil, NonRetryableError(SourceTypeURL, input, ErrCodePermission,
			fmt.Errorf("access denied: %d", resp.StatusCode))
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, RetryableError(SourceTypeURL, input, ErrCodeRateLimited,
			fmt.Errorf("rate limited: %d", resp.StatusCode))
	}

	if resp.StatusCode >= 500 {
		return nil, RetryableError(SourceTypeURL, input, ErrCodeUnavailable,
			fmt.Errorf("server error: %d", resp.StatusCode))
	}

	if resp.StatusCode != http.StatusOK {
		return nil, RetryableError(SourceTypeURL, input, ErrCodeUnavailable,
			fmt.Errorf("unexpected status: %d", resp.StatusCode))
	}

	// Read body with size limit
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxURLContentSize+1))
	if err != nil {
		return nil, RetryableError(SourceTypeURL, input, ErrCodeUnavailable, err)
	}

	if len(data) > MaxURLContentSize {
		return nil, NonRetryableError(SourceTypeURL, input, ErrCodeTooLarge,
			fmt.Errorf("content size exceeds maximum %d bytes", MaxURLContentSize))
	}

	contentType := resp.Header.Get("Content-Type")

	title := extractTitleFromHTML(string(data))
	if title == "" {
		title = input
	}

	return &RawContent{
		ID:            uuid.NewString(),
		SourceType:    SourceTypeURL,
		OriginalInput: input,
		Title:         title,
		Data:          data,
		ContentType:   ContentTypeText,
		MimeType:      contentType,
		Metadata: map[string]interface{}{
			"url":          input,
			"status_code":  resp.StatusCode,
			"content_type": contentType,
		},
		FetchedAt: time.Now(),
	}, nil
}

// Extract extracts text content from HTML.
func (s *URLSource) Extract(_ context.Context, raw *RawContent) (*ExtractedContent, error) {
	html := string(raw.Data)

	// Extract main text content from HTML
	text := extractTextFromHTML(html)
	if text == "" {
		return nil, NonRetryableError(SourceTypeURL, raw.OriginalInput, ErrCodeExtraction,
			fmt.Errorf("no text could be extracted from page"))
	}

	chunks := SplitTextIntoChunks(text, 1000, 100)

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

// extractTitleFromHTML extracts the title from HTML content.
func extractTitleFromHTML(html string) string {
	re := regexp.MustCompile(`(?i)<title[^>]*>([^<]+)</title>`)

	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}

	return ""
}

// extractTextFromHTML extracts plain text from HTML content.
func extractTextFromHTML(html string) string {
	// Remove script and style tags
	html = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`).ReplaceAllString(html, "")
	html = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`).ReplaceAllString(html, "")
	html = regexp.MustCompile(`(?is)<noscript[^>]*>.*?</noscript>`).ReplaceAllString(html, "")

	// Remove comments
	html = regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(html, "")

	// Replace block elements with newlines
	blockTags := []string{"p", "div", "br", "li", "h1", "h2", "h3", "h4", "h5", "h6", "tr", "td", "th"}
	for _, tag := range blockTags {
		html = regexp.MustCompile(`(?i)</?`+tag+`[^>]*>`).ReplaceAllString(html, "\n")
	}

	// Remove all remaining HTML tags
	html = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(html, "")

	// Decode common HTML entities
	html = strings.ReplaceAll(html, "&nbsp;", " ")
	html = strings.ReplaceAll(html, "&amp;", "&")
	html = strings.ReplaceAll(html, "&lt;", "<")
	html = strings.ReplaceAll(html, "&gt;", ">")
	html = strings.ReplaceAll(html, "&quot;", "\"")
	html = strings.ReplaceAll(html, "&#39;", "'")

	// Clean up whitespace
	html = regexp.MustCompile(`[ \t]+`).ReplaceAllString(html, " ")
	html = regexp.MustCompile(`\n\s*\n`).ReplaceAllString(html, "\n\n")

	return strings.TrimSpace(html)
}
