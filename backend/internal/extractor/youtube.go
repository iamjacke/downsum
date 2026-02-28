package extractor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go.uber.org/zap"
)

// YouTubeExtractor downloads YouTube transcripts using yt-dlp.
type YouTubeExtractor struct {
	binary string
	logger *zap.Logger
}

// Supports returns true for the "youtube" source type.
func (y *YouTubeExtractor) Supports(sourceType string) bool {
	return sourceType == "youtube"
}

// Extract downloads the transcript for a YouTube video URL.
// It writes subtitle files to a temp directory, parses the JSON3 format,
// and returns the combined plain-text transcript.
func (y *YouTubeExtractor) Extract(ctx context.Context, videoURL string) (*Result, error) {
	// Create a temp directory for yt-dlp output.
	tmpDir, err := os.MkdirTemp("", "ytdlp-extract-*")
	if err != nil {
		return nil, fmt.Errorf("youtube extractor: create temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	outTemplate := filepath.Join(tmpDir, "%(id)s")

	// Use a timeout-bounded context.
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, y.binary,
		"--write-auto-subs",
		"--write-subs",
		"--sub-lang", "en",
		"--sub-format", "json3",
		"--skip-download",
		"--no-playlist",
		"-o", outTemplate,
		videoURL,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		y.logger.Warn("yt-dlp extraction failed",
			zap.String("url", videoURL),
			zap.ByteString("output", output),
			zap.Error(err),
		)
		return nil, fmt.Errorf("youtube extractor: yt-dlp failed: %w (output: %s)", err, string(output))
	}

	// Find the generated .json3 subtitle file.
	var json3File string
	entries, _ := os.ReadDir(tmpDir)
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json3") {
			json3File = filepath.Join(tmpDir, entry.Name())
			break
		}
	}

	if json3File == "" {
		return nil, fmt.Errorf("youtube extractor: no .json3 subtitle file found for %s", videoURL)
	}

	data, err := os.ReadFile(json3File)
	if err != nil {
		return nil, fmt.Errorf("youtube extractor: read json3 file: %w", err)
	}

	text, err := parseJSON3Transcript(data)
	if err != nil {
		return nil, fmt.Errorf("youtube extractor: parse json3: %w", err)
	}

	// Extract video ID for the title (best-effort from URL).
	title := extractVideoTitle(videoURL)

	return &Result{
		Text:       text,
		Title:      title,
		SourceType: "youtube",
	}, nil
}

// ─── JSON3 parsing ────────────────────────────────────────────────────────────

type json3Event struct {
	Segs []struct {
		UTF8 string `json:"utf8"`
	} `json:"segs"`
}

type json3Transcript struct {
	Events []json3Event `json:"events"`
}

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

func parseJSON3Transcript(data []byte) (string, error) {
	var transcript json3Transcript
	if err := json.Unmarshal(data, &transcript); err != nil {
		return "", err
	}

	var sb strings.Builder
	for _, event := range transcript.Events {
		for _, seg := range event.Segs {
			text := htmlTagRe.ReplaceAllString(seg.UTF8, "")
			text = strings.ReplaceAll(text, "\n", " ")
			sb.WriteString(text)
			sb.WriteString(" ")
		}
		sb.WriteString("\n")
	}

	return strings.TrimSpace(sb.String()), nil
}

func extractVideoTitle(videoURL string) string {
	// Attempt to extract video ID from standard YouTube URL formats.
	patterns := []string{
		`[?&]v=([A-Za-z0-9_-]{11})`,
		`youtu\.be/([A-Za-z0-9_-]{11})`,
		`/shorts/([A-Za-z0-9_-]{11})`,
	}
	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		if matches := re.FindStringSubmatch(videoURL); len(matches) > 1 {
			return "YouTube: " + matches[1]
		}
	}
	return videoURL
}
