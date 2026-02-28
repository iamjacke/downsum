// Package main implements the short_en CLI tool for downloading YouTube subtitles.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/Jacke/downsum/internal/downsub"
)

func main() {
	ctx := context.Background()
	if err := run(ctx, os.Stdout, os.Args[1:]); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run(ctx context.Context, out io.Writer, args []string) error {
	fs := flag.NewFlagSet("short_en", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	outputType := fs.String("type", "", "Download subtitle content (txt or srt)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return errors.New("usage: short_en <YouTube URL> [--type txt|srt]")
	}

	videoURL := fs.Arg(0)

	result, err := downsub.Fetch(ctx, videoURL)
	if err != nil && !errors.Is(err, downsub.ErrNoSubtitleToken) {
		return err
	}

	if result == nil {
		return errors.New("downsub returned nil result")
	}

	if _, err := fmt.Fprintf(out, `{"title":"%s","status":"%s","token":"%s","download_srt":"%s","download_txt":"%s"}`+"\n",
		result.Title,
		result.Status,
		result.Token,
		result.DownloadSRT,
		result.DownloadTXT,
	); err != nil {
		return err
	}

	if errors.Is(err, downsub.ErrNoSubtitleToken) {
		return nil
	}

	if *outputType == "txt" || *outputType == "srt" {
		downloadAndSave(ctx, *outputType, videoURL, result)
	}

	return nil
}

func downloadAndSave(ctx context.Context, format, videoURL string, res *downsub.Result) {
	videoID := extractVideoID(videoURL)
	if videoID == "" {
		log.Printf("Unable to determine video ID from URL: %s", videoURL)
		return
	}

	data, err := downsub.Download(ctx, res, format)
	if err != nil {
		log.Printf("Download %s failed: %v", format, err)
		return
	}

	baseDir := storageBaseDir()
	dir := filepath.Join(baseDir, videoID)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("Create directory %s failed: %v", dir, err)
		return
	}

	path := filepath.Join(dir, fmt.Sprintf("subtitle.%s", format))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Printf("Save %s subtitle failed: %v", format, err)
		return
	}

	log.Printf("Saved %s subtitle to %s", format, path)
}

func storageBaseDir() string {
	if base := os.Getenv("DOWNSUM_STORAGE_DIR"); base != "" {
		return base
	}

	return "storage"
}

func extractVideoID(videoURL string) string {
	parsed, err := url.Parse(videoURL)
	if err != nil {
		return ""
	}

	if parsed.Host == "youtu.be" {
		return strings.Trim(parsed.Path, "/")
	}

	if query := parsed.Query().Get("v"); query != "" {
		return query
	}

	segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(segments) > 0 {
		return segments[len(segments)-1]
	}

	return ""
}
