package ytdlp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	apperrors "github.com/Jacke/downsum/internal/errors"
)

// ─── builder.go tests ────────────────────────────────────────────────────────

func TestBuildArgs_NoProxy(t *testing.T) {
	args := buildArgs("https://youtu.be/abc", "/tmp/out/%(id)s.%(ext)s", "", "")

	assertSliceContains(t, args, "--write-subs")
	assertSliceContains(t, args, "--write-auto-subs")
	assertSliceContains(t, args, "--skip-download")
	assertSliceContains(t, args, "--convert-subs")
	assertSliceContains(t, args, "https://youtu.be/abc")
	assertSliceNotContains(t, args, "--cookies")
	assertSliceNotContains(t, args, "--proxy")
}

func TestBuildArgs_WithCookiesAndProxy(t *testing.T) {
	args := buildArgs(
		"https://youtu.be/abc",
		"/tmp/out/%(id)s.%(ext)s",
		"/cookies.txt",
		"socks5://vds:1080",
	)

	assertSliceContains(t, args, "--cookies")
	assertSliceContains(t, args, "/cookies.txt")
	assertSliceContains(t, args, "--proxy")
	assertSliceContains(t, args, "socks5://vds:1080")
}

func TestBuildArgs_ProxyURL(t *testing.T) {
	args := buildArgs("https://youtu.be/abc", "/tmp/%(id)s.%(ext)s", "", "http://proxy:8080")

	proxyIdx := sliceIndexOf(args, "--proxy")
	if proxyIdx < 0 || proxyIdx+1 >= len(args) {
		t.Fatal("--proxy not found in args")
	}

	if args[proxyIdx+1] != "http://proxy:8080" {
		t.Errorf("expected proxy URL %q, got %q", "http://proxy:8080", args[proxyIdx+1])
	}
}

func TestBuildArgs_SubLangs(t *testing.T) {
	args := buildArgs("https://youtu.be/abc", "/tmp/%(id)s.%(ext)s", "", "")

	idx := sliceIndexOf(args, "--sub-langs")
	if idx < 0 || idx+1 >= len(args) {
		t.Fatal("--sub-langs not found in args")
	}

	langs := args[idx+1]
	for _, lang := range []string{"en", "ru", "auto"} {
		if !strings.Contains(langs, lang) {
			t.Errorf("expected language %q in sub-langs %q", lang, langs)
		}
	}
}

// ─── parser.go tests ─────────────────────────────────────────────────────────

func TestStripSRT_Basic(t *testing.T) {
	srt := []byte("1\n00:00:01,000 --> 00:00:02,500\nHello world\n\n2\n00:00:03,000 --> 00:00:04,000\nSecond line\n")

	got := string(StripSRT(srt))
	if !strings.Contains(got, "Hello world") {
		t.Errorf("expected 'Hello world' in output, got: %q", got)
	}

	if !strings.Contains(got, "Second line") {
		t.Errorf("expected 'Second line' in output, got: %q", got)
	}

	if strings.Contains(got, "-->") {
		t.Error("timestamp lines should have been stripped")
	}

	if strings.HasPrefix(got, "1") {
		t.Error("sequence number '1' should have been stripped")
	}
}

func TestStripSRT_Empty(t *testing.T) {
	got := StripSRT([]byte{})
	if len(got) != 0 {
		t.Errorf("expected empty output for empty input, got %q", got)
	}
}

func TestStripSRT_NoTimestamps(t *testing.T) {
	plain := "Hello world\nThis is plain text"
	got := string(StripSRT([]byte(plain)))

	if got != plain {
		t.Errorf("plain text passthrough failed: got %q, want %q", got, plain)
	}
}

func TestStripSRT_MultiLine(t *testing.T) {
	srt := []byte("1\n00:00:01,000 --> 00:00:02,500\nLine one\nLine two\n\n2\n00:00:03,000 --> 00:00:04,000\nLine three\n")

	got := string(StripSRT(srt))
	for _, want := range []string{"Line one", "Line two", "Line three"} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in output, got: %q", want, got)
		}
	}
}

func TestStripSRT_CollapsesBlankLines(t *testing.T) {
	srt := []byte("1\n00:00:01,000 --> 00:00:02,000\nA\n\n2\n00:00:03,000 --> 00:00:04,000\nB\n")
	got := string(StripSRT(srt))

	if strings.Contains(got, "\n\n\n") {
		t.Error("output should not have more than one consecutive blank line")
	}
}

func TestFindSRTFile_Found(t *testing.T) {
	dir := t.TempDir()
	srtPath := filepath.Join(dir, "VIDEO_ID.en.srt")

	if err := os.WriteFile(srtPath, []byte("1\n00:00:01,000 --> 00:00:02,000\nHello\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := FindSRTFile(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != srtPath {
		t.Errorf("expected %q, got %q", srtPath, got)
	}
}

func TestFindSRTFile_NotFound(t *testing.T) {
	dir := t.TempDir()

	_, err := FindSRTFile(dir)
	if err == nil {
		t.Error("expected error for empty directory, got nil")
	}
}

// ─── errors.go tests ─────────────────────────────────────────────────────────

func TestClassifyStderr_BotDetected(t *testing.T) {
	err := ClassifyStderr("ERROR: Sign in to confirm you're not a bot.")
	if err.Type != apperrors.YouTubeErrorNetworkError {
		t.Errorf("expected YouTubeErrorNetworkError, got %v", err.Type)
	}
}

func TestClassifyStderr_VideoUnavailable(t *testing.T) {
	err := ClassifyStderr("ERROR: Video unavailable.")
	if err.Type != apperrors.YouTubeErrorVideoUnavailable {
		t.Errorf("expected YouTubeErrorVideoUnavailable, got %v", err.Type)
	}
}

func TestClassifyStderr_PrivateVideo(t *testing.T) {
	err := ClassifyStderr("ERROR: Private video. Sign in if you've been granted access.")
	if err.Type != apperrors.YouTubeErrorVideoPrivate {
		t.Errorf("expected YouTubeErrorVideoPrivate, got %v", err.Type)
	}
}

func TestClassifyStderr_NoSubtitles(t *testing.T) {
	err := ClassifyStderr("WARNING: No automatic captions found for en.")
	if err.Type != apperrors.YouTubeErrorNoCaptions {
		t.Errorf("expected YouTubeErrorNoCaptions, got %v", err.Type)
	}
}

func TestClassifyStderr_RateLimited(t *testing.T) {
	err := ClassifyStderr("ERROR: HTTP Error 429: Too Many Requests")
	if err.Type != apperrors.YouTubeErrorRateLimited {
		t.Errorf("expected YouTubeErrorRateLimited, got %v", err.Type)
	}
}

func TestClassifyStderr_Unknown(t *testing.T) {
	err := ClassifyStderr("Something completely unexpected happened here.")
	if err.Type != apperrors.YouTubeErrorUnknown {
		t.Errorf("expected YouTubeErrorUnknown, got %v", err.Type)
	}
}

// ─── fetcher.go unit tests ────────────────────────────────────────────────────

func TestNew_Defaults(t *testing.T) {
	f := New(Config{}, nil)
	if f.cfg.BinaryPath != "yt-dlp" {
		t.Errorf("expected default BinaryPath 'yt-dlp', got %q", f.cfg.BinaryPath)
	}

	if f.cfg.Timeout == 0 {
		t.Error("expected non-zero default Timeout")
	}
}

func TestFetcher_Available_MissingBinary(t *testing.T) {
	f := New(Config{BinaryPath: "/nonexistent/yt-dlp-binary-xyz-abc"}, nil)
	if f.Available(context.Background()) {
		t.Error("Available() should return false for a missing binary")
	}
}

func TestDetectLanguage_EnglishSRT(t *testing.T) {
	lang := detectLanguage("/tmp/ytdlp_xyz/abc123.en.srt")
	if lang != "en" {
		t.Errorf("expected 'en', got %q", lang)
	}
}

func TestDetectLanguage_RussianSRT(t *testing.T) {
	lang := detectLanguage("/tmp/ytdlp_xyz/abc123.ru.srt")
	if lang != "ru" {
		t.Errorf("expected 'ru', got %q", lang)
	}
}

func TestDetectLanguage_NoExtension(_ *testing.T) {
	lang := detectLanguage("/tmp/ytdlp_xyz/plainfile")
	// Should not panic; empty string is acceptable.
	_ = lang
}

// ─── integration tests (require yt-dlp binary) ───────────────────────────────

// TestFetcher_Fetch_PublicVideo performs a real yt-dlp download.
// Skipped when yt-dlp is not installed.
func TestFetcher_Fetch_PublicVideo(t *testing.T) {
	f := New(Config{}, nil)
	if !f.Available(context.Background()) {
		t.Skip("yt-dlp binary not found, skipping integration test")
	}

	// "Me at the zoo" — the first-ever YouTube video (jawed, 2005).
	// It is extremely unlikely to be removed or made private and has captions.
	const testURL = "https://www.youtube.com/watch?v=jNQXAC9IVRw"

	result, err := f.Fetch(context.Background(), testURL)
	if err != nil {
		if ytErr, ok := err.(*apperrors.YouTubeError); ok {
			switch ytErr.Type {
			case apperrors.YouTubeErrorNoCaptions:
				t.Skipf("video has no captions (acceptable): %v", err)
			case apperrors.YouTubeErrorVideoPrivate, apperrors.YouTubeErrorVideoUnavailable:
				t.Skipf("test video unavailable (external condition): %v", err)
			}
		}

		t.Fatalf("unexpected error: %v", err)
	}

	if result.Title == "" {
		t.Error("expected non-empty title")
	}

	if len(result.SRT) == 0 {
		t.Error("expected non-empty SRT content")
	}

	if len(result.TXT) == 0 {
		t.Error("expected non-empty TXT content")
	}
}

// TestFetcher_Fetch_InvalidURL verifies that a non-existent video returns an error.
func TestFetcher_Fetch_InvalidURL(t *testing.T) {
	f := New(Config{}, nil)
	if !f.Available(context.Background()) {
		t.Skip("yt-dlp binary not found, skipping integration test")
	}

	_, err := f.Fetch(context.Background(), "https://www.youtube.com/watch?v=AAAAAAAAAAA")
	if err == nil {
		t.Error("expected error for non-existent video, got nil")
	}
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func assertSliceContains(t *testing.T, slice []string, val string) {
	t.Helper()

	for _, s := range slice {
		if s == val {
			return
		}
	}

	t.Errorf("args %v do not contain %q", slice, val)
}

func assertSliceNotContains(t *testing.T, slice []string, val string) {
	t.Helper()

	for _, s := range slice {
		if s == val {
			t.Errorf("args %v unexpectedly contain %q", slice, val)
			return
		}
	}
}

func sliceIndexOf(slice []string, val string) int {
	for i, s := range slice {
		if s == val {
			return i
		}
	}

	return -1
}
