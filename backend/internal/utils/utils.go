package utils

import (
	"net/url"
	"strings"
)

// ExtractVideoID extracts the video ID from a YouTube URL
func ExtractVideoID(youtubeURL string) string {
	// Handle youtu.be URLs
	if strings.Contains(youtubeURL, "youtu.be") {
		parts := strings.Split(youtubeURL, "/")
		if len(parts) > 0 {
			return parts[len(parts)-1]
		}
	}

	// Handle youtube.com URLs
	if strings.Contains(youtubeURL, "youtube.com") {
		u, err := url.Parse(youtubeURL)
		if err != nil {
			return ""
		}
		q := u.Query()
		return q.Get("v")
	}

	return ""
}
