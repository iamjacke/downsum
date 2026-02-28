// Package svc provides legacy subtitle service helpers and URL extraction utilities.
package svc

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"go.uber.org/zap"
)

// SubtitleService provides subtitle management operations backed by a repository and storage provider.
type SubtitleService struct {
	Logger        *zap.Logger
	Repo          repository.SubtitleRepository
	S3Uploader    func(videoID, dir string) error
	Downloader    func(title, token, videoID string) (string, error)
	MetaFetcher   func(videoID, dir string, force bool) (model.SubtitleInfo, error)
	StoragePathFn func() string
}

// HasSubtitles reports whether subtitle files exist locally for the given video ID.
func (s *SubtitleService) HasSubtitles(videoID string) bool {
	path := filepath.Join(s.StoragePathFn(), videoID)

	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return info.IsDir()
}

// ErrInvalidURL is returned when the provided URL is empty or cannot be parsed.
var ErrInvalidURL = errors.New("invalid or empty URL")

// ExtractYouTubeID extracts the 11-character YouTube video ID from a URL or plain ID string.
func ExtractYouTubeID(link string) string {
	// Check if the input is a plain video ID
	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9_-]{11}$`, link); matched {
		return link
	}

	u, err := url.Parse(link)
	if err != nil {
		return ""
	}

	if u.Host == "youtu.be" {
		return strings.TrimPrefix(u.Path, "/")
	}

	if u.Host == "www.youtube.com" || u.Host == "youtube.com" {
		query := u.Query()

		if v := query.Get("v"); v != "" {
			return v
		}

		parts := strings.Split(u.Path, "/")
		if len(parts) > 1 {
			return parts[len(parts)-1]
		}
	}

	re := regexp.MustCompile(`(?i)(?:v=|\/)([a-zA-Z0-9_-]{11})`)
	match := re.FindStringSubmatch(link)

	if len(match) > 1 {
		return match[1]
	}

	return ""
}

// NormalizeYouTubeURLWithValidation normalizes a YouTube URL to the canonical watch URL format.
func NormalizeYouTubeURLWithValidation(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", ErrInvalidURL
	}

	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", ErrInvalidURL
	}

	switch {
	case u.Host == "youtu.be":
		return "https://www.youtube.com/watch?v=" + strings.Trim(u.Path, "/"), nil

	case strings.HasPrefix(u.Path, "/watch"):
		q := u.Query()
		id := q.Get("v")

		if id != "" {
			return "https://www.youtube.com/watch?v=" + id, nil
		}

	case strings.HasPrefix(u.Path, "/embed/"):
		return "https://www.youtube.com/watch?v=" + strings.TrimPrefix(u.Path, "/embed/"), nil

	case strings.HasPrefix(u.Path, "/shorts/"):
		return "https://www.youtube.com/watch?v=" + strings.TrimPrefix(u.Path, "/shorts/"), nil
	}

	// fallback: try regex to find video ID
	re := regexp.MustCompile(`[a-zA-Z0-9_-]{11}`)
	if id := re.FindString(raw); len(id) == 11 {
		return "https://www.youtube.com/watch?v=" + id, nil
	}

	return "", ErrInvalidURL
}
