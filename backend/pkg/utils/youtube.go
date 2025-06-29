// Package utils provides common utility functions for the application.
package utils

import (
	"net/url"
	"strings"
)

// ExtractVideoID extracts the video ID from a YouTube URL.
// It supports both youtu.be and youtube.com URLs.
//
// Examples:
//   - https://www.youtube.com/watch?v=dQw4w9WgXcQ -> dQw4w9WgXcQ
//   - https://youtu.be/dQw4w9WgXcQ -> dQw4w9WgXcQ
//
// Returns an empty string if the URL is invalid or doesn't contain a video ID.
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
