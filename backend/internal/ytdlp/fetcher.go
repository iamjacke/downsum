// Package ytdlp wraps the yt-dlp binary to download YouTube subtitles.
// It is intended as a reliable primary subtitle source, with downsub.com as fallback.
package ytdlp

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	apperrors "github.com/Jacke/downsum/internal/errors"
	"go.uber.org/zap"
)

// Sentinel is placed in PyOutput.Token to signal that yt-dlp already wrote
// subtitle.srt and subtitle.txt to storage; DownloadAndSaveSubtitleWithPyOut
// should read from storage instead of downloading again.
const Sentinel = "ytdlp://already-saved"

// Config holds configuration for the yt-dlp fetcher.
type Config struct {
	// BinaryPath is the name or absolute path of the yt-dlp executable.
	// Defaults to "yt-dlp" (resolved via $PATH).
	BinaryPath string

	// CookiesFile is the path to a Netscape-format cookies file for authenticated requests.
	// Optional; when empty, yt-dlp runs without cookies.
	CookiesFile string

	// ProxyURL is passed to yt-dlp as --proxy (e.g. "socks5://host:1080").
	// Optional.
	ProxyURL string

	// TempDir is the scratch directory for yt-dlp output files.
	// When empty, os.MkdirTemp is used and the directory is removed after Fetch.
	TempDir string

	// Timeout is the maximum time Fetch may run.
	// Defaults to 120s.
	Timeout time.Duration
}

// SubtitleResult holds the data returned by a successful Fetch call.
type SubtitleResult struct {
	Title    string
	SRT      []byte
	TXT      []byte
	Language string // detected from yt-dlp output filename, e.g. "en", "ru"
}

// Fetcher executes yt-dlp and parses its output.
type Fetcher struct {
	cfg    Config
	logger *zap.Logger
}

// New creates a Fetcher with sensible defaults applied to cfg.
func New(cfg Config, logger *zap.Logger) *Fetcher {
	if cfg.BinaryPath == "" {
		cfg.BinaryPath = "yt-dlp"
	}

	if cfg.Timeout == 0 {
		cfg.Timeout = 120 * time.Second
	}

	return &Fetcher{cfg: cfg, logger: logger}
}

// Available returns true if the yt-dlp binary is reachable via $PATH or cfg.BinaryPath.
func (f *Fetcher) Available(_ context.Context) bool {
	_, err := exec.LookPath(f.cfg.BinaryPath)
	return err == nil
}

// Fetch downloads subtitles for videoURL using yt-dlp.
// It creates a temp directory, runs yt-dlp, reads the produced .srt file,
// converts it to plain text, and returns a SubtitleResult.
func (f *Fetcher) Fetch(ctx context.Context, videoURL string) (*SubtitleResult, error) {
	// Prepare scratch directory.
	tmpDir := f.cfg.TempDir
	cleanup := false

	if tmpDir == "" {
		var err error

		tmpDir, err = os.MkdirTemp("", "ytdlp_*")
		if err != nil {
			return nil, fmt.Errorf("ytdlp: create temp dir: %w", err)
		}

		cleanup = true
	}

	if cleanup {
		defer func() { _ = os.RemoveAll(tmpDir) }()
	}

	outTemplate := tmpDir + "/%(id)s.%(ext)s"
	args := buildArgs(videoURL, outTemplate, f.cfg.CookiesFile, f.cfg.ProxyURL)

	ctx, cancel := context.WithTimeout(ctx, f.cfg.Timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, f.cfg.BinaryPath, args...) //nolint:gosec

	var (
		stdoutBuf strings.Builder
		stderrBuf strings.Builder
	)

	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	if err := cmd.Run(); err != nil {
		stderr := stderrBuf.String()
		if f.logger != nil {
			f.logger.Error("yt-dlp command failed",
				zap.String("url", videoURL),
				zap.String("stderr", stderr),
				zap.Error(err))
		}

		return nil, ClassifyStderr(stderr)
	}

	// --print "%(title)s" writes one line to stdout.
	title := strings.TrimSpace(stdoutBuf.String())
	if title == "" {
		title = "Unknown"
	}

	// Locate the produced .srt file.
	// yt-dlp exits 0 but writes nothing when no subtitles are available →
	// treat that as NoCaptions so the caller can fall back to downsub.com.
	srtPath, err := FindSRTFile(tmpDir)
	if err != nil {
		return nil, apperrors.NewYouTubeError(apperrors.YouTubeErrorNoCaptions, "yt-dlp produced no subtitle file for this video")
	}

	srtContent, err := os.ReadFile(srtPath)
	if err != nil {
		return nil, fmt.Errorf("ytdlp: read srt: %w", err)
	}

	txtContent := StripSRT(srtContent)
	lang := detectLanguage(srtPath)

	if f.logger != nil {
		f.logger.Info("yt-dlp fetch successful",
			zap.String("url", videoURL),
			zap.String("title", title),
			zap.String("lang", lang),
			zap.Int("srt_bytes", len(srtContent)),
			zap.Int("txt_bytes", len(txtContent)))
	}

	return &SubtitleResult{
		Title:    title,
		SRT:      srtContent,
		TXT:      txtContent,
		Language: lang,
	}, nil
}

// detectLanguage extracts the language code from a yt-dlp output filename.
// yt-dlp names files like "VIDEO_ID.en.srt" or "VIDEO_ID.ru.srt".
func detectLanguage(path string) string {
	// Take the base name.
	base := path
	if idx := strings.LastIndex(path, "/"); idx >= 0 {
		base = path[idx+1:]
	}

	// Remove ".srt" extension, then take the last dot-separated segment.
	base = strings.TrimSuffix(base, ".srt")
	parts := strings.Split(base, ".")

	if len(parts) >= 2 {
		return parts[len(parts)-1]
	}

	return ""
}
