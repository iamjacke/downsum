// Package utils provides common utility functions for the application.
package utils

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

var (
	errInvalidYouTubeURL = errors.New("invalid or unsupported YouTube URL or ID")
	ytIDRegexp           = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)
)

// ExtractVideoID extracts the video ID from a YouTube URL or plain ID.
// Returns videoID and error if not found or invalid.
func ExtractVideoID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errInvalidYouTubeURL
	}

	// 1. Plain video ID
	if ytIDRegexp.MatchString(input) {
		return input, nil
	}

	// 2. Try to parse as URL
	u, err := url.Parse(input)
	if err != nil || u.Host == "" {
		// fallback: try to find ID by regex in the string
		if id := findYouTubeIDByRegex(input); id != "" {
			return id, nil
		}

		return "", errInvalidYouTubeURL
	}

	host := strings.ToLower(u.Host)
	path := strings.Trim(u.Path, "/")

	switch {
	case host == "youtu.be":
		// youtu.be/ID
		id := path
		if idx := strings.Index(id, "/"); idx != -1 {
			id = id[:idx]
		}

		id = stripQuery(id)
		if ytIDRegexp.MatchString(id) {
			return id, nil
		}
	case strings.Contains(host, "youtube.com"):
		// youtube.com/watch?v=ID
		if strings.HasPrefix(path, "watch") {
			id := u.Query().Get("v")
			if ytIDRegexp.MatchString(id) {
				return id, nil
			}
		}
		// youtube.com/embed/ID, /v/ID, /shorts/ID, /live/ID
		for _, prefix := range []string{"embed/", "v/", "shorts/", "live/"} {
			if strings.HasPrefix(path, prefix) {
				id := strings.TrimPrefix(path, prefix)
				id = stripQuery(id)

				if ytIDRegexp.MatchString(id) {
					return id, nil
				}
			}
		}
	}

	// fallback: try to find ID by regex in the whole input
	if id := findYouTubeIDByRegex(input); id != "" {
		return id, nil
	}

	return "", errInvalidYouTubeURL
}

// findYouTubeIDByRegex tries to find a valid YouTube video ID in a string
func findYouTubeIDByRegex(s string) string {
	ids := ytIDRegexp.FindAllString(s, -1)
	for _, id := range ids {
		if ytIDRegexp.MatchString(id) {
			return id
		}
	}

	return ""
}

// stripQuery removes query parameters from a string (e.g. ID?param=1 -> ID)
func stripQuery(s string) string {
	if idx := strings.Index(s, "?"); idx != -1 {
		return s[:idx]
	}

	return s
}
