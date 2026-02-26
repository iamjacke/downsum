package extractor

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"go.uber.org/zap"
	"golang.org/x/net/html"
)

const (
	maxURLBodyBytes = 10 * 1024 * 1024 // 10 MB
)

// URLExtractor fetches a web page and converts its HTML to plain text.
type URLExtractor struct {
	client *http.Client
	logger *zap.Logger
}

// NewURLExtractor creates a URLExtractor with a 30-second timeout.
func NewURLExtractor(logger *zap.Logger) *URLExtractor {
	return &URLExtractor{
		client: &http.Client{Timeout: 30 * time.Second},
		logger: logger,
	}
}

// Supports returns true for the "url" source type.
func (u *URLExtractor) Supports(sourceType string) bool {
	return sourceType == "url"
}

// Extract fetches the URL and returns the extracted plain text.
func (u *URLExtractor) Extract(ctx context.Context, rawURL string) (*Result, error) {
	if u.client == nil {
		u.client = &http.Client{Timeout: 30 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("url extractor: create request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; DownSum/1.0)")

	resp, err := u.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("url extractor: fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("url extractor: HTTP %d for %s", resp.StatusCode, rawURL)
	}

	// Limit body size.
	limitedBody := io.LimitReader(resp.Body, maxURLBodyBytes)
	body, err := io.ReadAll(limitedBody)
	if err != nil {
		return nil, fmt.Errorf("url extractor: read body: %w", err)
	}

	if !utf8.Valid(body) {
		// Best-effort UTF-8 coercion.
		body = []byte(strings.ToValidUTF8(string(body), ""))
	}

	title, text := extractHTMLText(string(body))
	if title == "" {
		title = rawURL
	}

	u.logger.Debug("URL extracted",
		zap.String("url", rawURL),
		zap.Int("text_bytes", len(text)),
	)

	return &Result{
		Text:       text,
		Title:      title,
		SourceType: "url",
	}, nil
}

// ─── HTML parsing ─────────────────────────────────────────────────────────────

// skipTags are HTML elements whose content should be ignored.
var skipTags = map[string]bool{
	"script":   true,
	"style":    true,
	"nav":      true,
	"footer":   true,
	"aside":    true,
	"iframe":   true,
	"noscript": true,
	"header":   true,
	"form":     true,
}

// extractHTMLText parses raw HTML and returns (title, plain text).
func extractHTMLText(htmlStr string) (string, string) {
	doc, err := html.Parse(strings.NewReader(htmlStr))
	if err != nil {
		// Fallback: strip any HTML-like tags with a simple replacer.
		return "", htmlStr
	}

	var title string
	var sb strings.Builder
	var skipDepth int

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			tag := strings.ToLower(n.Data)

			// Capture <title>.
			if tag == "title" && n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
				title = strings.TrimSpace(n.FirstChild.Data)
			}

			if skipTags[tag] {
				skipDepth++
				defer func() { skipDepth-- }()
			}
		}

		if n.Type == html.TextNode && skipDepth == 0 {
			text := strings.TrimSpace(n.Data)
			if text != "" {
				sb.WriteString(text)
				sb.WriteString(" ")
			}
		}

		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}

	walk(doc)

	// Normalise whitespace.
	text := strings.Join(strings.Fields(sb.String()), " ")
	return title, text
}
