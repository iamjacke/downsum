package ytdlp

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// StripSRT removes SRT sequence numbers and timestamp lines from srt,
// returning the plain subtitle text.
// Consecutive blank lines are collapsed to a single blank line.
func StripSRT(srt []byte) []byte {
	lines := strings.Split(strings.ReplaceAll(string(srt), "\r\n", "\n"), "\n")

	out := make([]string, 0, len(lines))

	blankRun := 0

	for _, line := range lines {
		line = strings.TrimRight(line, "\r ")

		// Skip pure-digit lines (SRT sequence numbers).
		if isDigitOnly(line) {
			continue
		}

		// Skip timestamp lines (contain "-->").
		if strings.Contains(line, "-->") {
			continue
		}

		if line == "" {
			blankRun++
			if blankRun <= 1 {
				out = append(out, "")
			}

			continue
		}

		blankRun = 0

		out = append(out, line)
	}

	result := strings.TrimSpace(strings.Join(out, "\n"))

	return []byte(result)
}

// FindSRTFile returns the absolute path of the first .srt file found in dir.
// Returns an error if no .srt file is present.
func FindSRTFile(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}

	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".srt") {
			return filepath.Join(dir, e.Name()), nil
		}
	}

	return "", errors.New("no SRT file found in output directory")
}

// isDigitOnly returns true when s consists entirely of ASCII digits (and is non-empty).
func isDigitOnly(s string) bool {
	if s == "" {
		return false
	}

	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}
