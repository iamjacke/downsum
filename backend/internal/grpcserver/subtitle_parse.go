package grpcserver

import (
	strconv "strconv"
	strings "strings"

	downsubv1 "github.com/Jacke/downsum/internal/grpcserver/pb/downsubv1"
)

func parseSRT(raw string) []*downsubv1.SubtitleSegment {
	lines := strings.Split(raw, "\n")

	var segments []*downsubv1.SubtitleSegment

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}

		if isNumericLine(line) && i+1 < len(lines) {
			i++
			line = strings.TrimSpace(lines[i])
		}

		if !strings.Contains(line, "-->") {
			continue
		}

		startMs, endMs, ok := parseTimeRange(line)
		if !ok {
			continue
		}

		i++

		var textLines []string

		for ; i < len(lines); i++ {
			textLine := strings.TrimSpace(lines[i])
			if textLine == "" {
				break
			}

			textLines = append(textLines, textLine)
		}

		segments = append(segments, &downsubv1.SubtitleSegment{
			StartMs: startMs,
			EndMs:   endMs,
			Text:    strings.Join(textLines, " "),
		})
	}

	return segments
}

func parseVTT(raw string) []*downsubv1.SubtitleSegment {
	lines := strings.Split(raw, "\n")

	var segments []*downsubv1.SubtitleSegment

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "WEBVTT") || strings.HasPrefix(line, "NOTE") {
			continue
		}

		if !strings.Contains(line, "-->") {
			continue
		}

		startMs, endMs, ok := parseTimeRange(line)
		if !ok {
			continue
		}

		i++

		var textLines []string

		for ; i < len(lines); i++ {
			textLine := strings.TrimSpace(lines[i])
			if textLine == "" {
				break
			}

			textLines = append(textLines, textLine)
		}

		segments = append(segments, &downsubv1.SubtitleSegment{
			StartMs: startMs,
			EndMs:   endMs,
			Text:    strings.Join(textLines, " "),
		})
	}

	return segments
}

func parsePlainText(raw string) []*downsubv1.SubtitleSegment {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil
	}

	return []*downsubv1.SubtitleSegment{
		{
			StartMs: 0,
			EndMs:   0,
			Text:    text,
		},
	}
}

func parseTimeRange(line string) (int64, int64, bool) {
	parts := strings.Split(line, "-->")
	if len(parts) < 2 {
		return 0, 0, false
	}

	startPart := strings.TrimSpace(parts[0])
	endPart := strings.TrimSpace(parts[1])
	startFields := strings.Fields(startPart)

	endFields := strings.Fields(endPart)
	if len(startFields) == 0 || len(endFields) == 0 {
		return 0, 0, false
	}

	startMs, ok := parseTimecodeMs(startFields[0])
	if !ok {
		return 0, 0, false
	}

	endMs, ok := parseTimecodeMs(endFields[0])
	if !ok {
		return 0, 0, false
	}

	return startMs, endMs, true
}

func parseTimecodeMs(value string) (int64, bool) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}

	var hours int

	var minutes int

	var seconds int

	var millis int

	if len(parts) == 3 {
		parsed, ok := parseInt(parts[0])
		if !ok {
			return 0, false
		}

		hours = parsed
		parts = parts[1:]
	}

	parsedMinutes, ok := parseInt(parts[0])
	if !ok {
		return 0, false
	}

	minutes = parsedMinutes

	secPart := parts[1]
	separator := ","

	if strings.Contains(secPart, ".") {
		separator = "."
	}

	secParts := strings.SplitN(secPart, separator, 2)

	parsedSeconds, ok := parseInt(secParts[0])
	if !ok {
		return 0, false
	}

	seconds = parsedSeconds

	if len(secParts) == 2 {
		parsedMillis, ok := parseInt(secParts[1])
		if !ok {
			return 0, false
		}

		switch len(secParts[1]) {
		case 1:
			millis = parsedMillis * 100
		case 2:
			millis = parsedMillis * 10
		default:
			millis = parsedMillis
		}
	}

	totalSeconds := (hours*60+minutes)*60 + seconds

	return int64(totalSeconds*1000 + millis), true
}

func parseInt(value string) (int, bool) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, false
	}

	return parsed, true
}

func isNumericLine(value string) bool {
	if value == "" {
		return false
	}

	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}
