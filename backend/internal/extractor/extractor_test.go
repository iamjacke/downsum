package extractor

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.uber.org/zap"
)

// mockStorage is an in-memory StorageGetter for tests.
type mockStorage struct {
	files map[string][]byte
}

func (m *mockStorage) Get(_ context.Context, key string) ([]byte, error) {
	data, ok := m.files[key]
	if !ok {
		return nil, errors.New("not found: " + key)
	}
	return data, nil
}

// ─── Registry ─────────────────────────────────────────────────────────────────

func TestRegistry_Dispatch_TXT(t *testing.T) {
	store := &mockStorage{files: map[string][]byte{
		"docs/notes.txt": []byte("Hello World"),
	}}
	reg := NewRegistry(store, "yt-dlp", zap.NewNop())

	res, err := reg.Extract(context.Background(), "txt", "docs/notes.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Text != "Hello World" {
		t.Errorf("text: want %q got %q", "Hello World", res.Text)
	}
	if res.SourceType != "txt" {
		t.Errorf("source_type: want txt got %q", res.SourceType)
	}
	if res.Title != "notes" {
		t.Errorf("title: want 'notes' got %q", res.Title)
	}
}

func TestRegistry_UnsupportedType(t *testing.T) {
	reg := NewRegistry(nil, "yt-dlp", zap.NewNop())
	_, err := reg.Extract(context.Background(), "unsupported-type", "some/key")
	if err == nil {
		t.Fatal("expected error for unsupported source type")
	}
	if !strings.Contains(err.Error(), "unsupported source type") {
		t.Errorf("expected 'unsupported source type' in error, got: %v", err)
	}
}

func TestRegistry_Register(t *testing.T) {
	reg := &Registry{logger: zap.NewNop()}
	reg.Register(NewURLExtractor(zap.NewNop()))

	// URL type should now be supported.
	_, err := reg.Extract(context.Background(), "url", "not-a-real-url-for-test")
	// An error is expected (invalid URL), but not "unsupported source type".
	if err != nil && strings.Contains(err.Error(), "unsupported source type") {
		t.Errorf("url extractor should be registered, got: %v", err)
	}
}

// ─── TXTExtractor ─────────────────────────────────────────────────────────────

func TestTXTExtractor_Extract(t *testing.T) {
	content := "  line one\nline two  "
	store := &mockStorage{files: map[string][]byte{
		"path/to/file.txt": []byte(content),
	}}
	e := &TXTExtractor{storage: store, logger: zap.NewNop()}

	res, err := e.Extract(context.Background(), "path/to/file.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Text != strings.TrimSpace(content) {
		t.Errorf("text: want %q got %q", strings.TrimSpace(content), res.Text)
	}
	if res.Title != "file" {
		t.Errorf("title: want 'file' got %q", res.Title)
	}
	if res.SourceType != "txt" {
		t.Errorf("source_type: want 'txt' got %q", res.SourceType)
	}
}

func TestTXTExtractor_NotFound(t *testing.T) {
	e := &TXTExtractor{storage: &mockStorage{files: map[string][]byte{}}, logger: zap.NewNop()}
	_, err := e.Extract(context.Background(), "missing.txt")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestTXTExtractor_Supports(t *testing.T) {
	e := &TXTExtractor{}
	if !e.Supports("txt") {
		t.Error("TXTExtractor should support 'txt'")
	}
	if e.Supports("pdf") {
		t.Error("TXTExtractor should not support 'pdf'")
	}
}

// ─── URLExtractor ─────────────────────────────────────────────────────────────

func TestURLExtractor_Supports(t *testing.T) {
	e := NewURLExtractor(zap.NewNop())
	if !e.Supports("url") {
		t.Error("URLExtractor should support 'url'")
	}
	if e.Supports("txt") {
		t.Error("URLExtractor should not support 'txt'")
	}
	if e.Supports("youtube") {
		t.Error("URLExtractor should not support 'youtube'")
	}
}

// ─── extractHTMLText ──────────────────────────────────────────────────────────

func TestExtractHTMLText_Basic(t *testing.T) {
	html := `<html><head><title>My Title</title></head><body><p>Hello World</p></body></html>`
	title, text := extractHTMLText(html)
	if title != "My Title" {
		t.Errorf("title: want 'My Title' got %q", title)
	}
	if !strings.Contains(text, "Hello World") {
		t.Errorf("text should contain 'Hello World', got: %q", text)
	}
}

func TestExtractHTMLText_SkipsScript(t *testing.T) {
	html := `<html><body><p>Keep</p><script>remove = this</script></body></html>`
	_, text := extractHTMLText(html)
	if strings.Contains(text, "remove = this") {
		t.Errorf("script content should be stripped, got: %q", text)
	}
	if !strings.Contains(text, "Keep") {
		t.Errorf("body text should be kept, got: %q", text)
	}
}

func TestExtractHTMLText_SkipsNav(t *testing.T) {
	html := `<html><body><main>Content</main><nav>Nav Links</nav><footer>Footer Text</footer></body></html>`
	_, text := extractHTMLText(html)
	if strings.Contains(text, "Nav Links") {
		t.Errorf("nav content should be stripped, got: %q", text)
	}
	if strings.Contains(text, "Footer Text") {
		t.Errorf("footer content should be stripped, got: %q", text)
	}
	if !strings.Contains(text, "Content") {
		t.Errorf("main content should be kept, got: %q", text)
	}
}

func TestExtractHTMLText_NoTitle(t *testing.T) {
	html := `<html><body><p>Just text</p></body></html>`
	title, text := extractHTMLText(html)
	if title != "" {
		t.Errorf("expected empty title, got %q", title)
	}
	if !strings.Contains(text, "Just text") {
		t.Errorf("text should contain 'Just text', got: %q", text)
	}
}

func TestExtractHTMLText_WhitespaceNormalised(t *testing.T) {
	html := `<html><body><p>word1</p><p>word2</p></body></html>`
	_, text := extractHTMLText(html)
	// Both words should appear, whitespace collapsed.
	if !strings.Contains(text, "word1") || !strings.Contains(text, "word2") {
		t.Errorf("expected both words in text, got: %q", text)
	}
}

// ─── PDFExtractor ─────────────────────────────────────────────────────────────

func TestPDFExtractor_Supports(t *testing.T) {
	e := &PDFExtractor{}
	if !e.Supports("pdf") {
		t.Error("PDFExtractor should support 'pdf'")
	}
	if e.Supports("url") {
		t.Error("PDFExtractor should not support 'url'")
	}
}

// ─── YouTubeExtractor ─────────────────────────────────────────────────────────

func TestYouTubeExtractor_Supports(t *testing.T) {
	e := &YouTubeExtractor{binary: "yt-dlp", logger: zap.NewNop()}
	if !e.Supports("youtube") {
		t.Error("YouTubeExtractor should support 'youtube'")
	}
	if e.Supports("url") {
		t.Error("YouTubeExtractor should not support 'url'")
	}
}

func TestParseJSON3Transcript(t *testing.T) {
	json3 := `{
		"events": [
			{"segs": [{"utf8": "Hello "}, {"utf8": "World"}]},
			{"segs": [{"utf8": "Foo"}]}
		]
	}`
	text, err := parseJSON3Transcript([]byte(json3))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(text, "Hello") || !strings.Contains(text, "World") || !strings.Contains(text, "Foo") {
		t.Errorf("expected all segments in transcript, got: %q", text)
	}
}

func TestExtractVideoTitle(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", "YouTube: dQw4w9WgXcQ"},
		{"https://youtu.be/dQw4w9WgXcQ", "YouTube: dQw4w9WgXcQ"},
		{"https://www.youtube.com/shorts/dQw4w9WgXcQ", "YouTube: dQw4w9WgXcQ"},
		{"https://example.com/unknown", "https://example.com/unknown"},
	}
	for _, tc := range tests {
		got := extractVideoTitle(tc.url)
		if got != tc.want {
			t.Errorf("extractVideoTitle(%q): want %q got %q", tc.url, tc.want, got)
		}
	}
}
