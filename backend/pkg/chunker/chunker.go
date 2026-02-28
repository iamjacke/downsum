// Package chunker provides hierarchical text chunking for RAG pipelines.
// It produces three levels of chunks:
//
//   - L1 (~2000 chars): top-level sections
//   - L2 (~500 chars): paragraphs within sections
//   - L3 (~100 chars): sentences within paragraphs
//
// Each lower-level chunk records its parent's ID for hierarchical retrieval.
package chunker

import (
	"strings"
	"unicode"

	"github.com/google/uuid"
)

// Level identifies the granularity of a chunk in the hierarchy.
type Level int

// Chunk granularity levels used throughout the hierarchy.
const (
	L1 Level = 1 // Section   (~2000 chars)
	L2 Level = 2 // Paragraph (~500 chars)
	L3 Level = 3 // Sentence  (~100 chars)
)

// Chunk is a contiguous slice of the original text at a particular level.
type Chunk struct {
	ID        string
	ParentID  string // empty for L1 chunks
	Level     Level
	Text      string
	CharStart int
	CharEnd   int
}

// Config controls the target sizes for each level.
type Config struct {
	L1Size int // default 2000
	L2Size int // default 500
	L3Size int // default 100
}

func (c *Config) setDefaults() {
	if c.L1Size <= 0 {
		c.L1Size = 2000
	}
	if c.L2Size <= 0 {
		c.L2Size = 500
	}
	if c.L3Size <= 0 {
		c.L3Size = 100
	}
}

// Chunker splits text into a three-level hierarchy of chunks.
type Chunker struct {
	cfg Config
}

// New returns a Chunker with the given config (zero values use defaults).
func New(cfg Config) *Chunker {
	cfg.setDefaults()
	return &Chunker{cfg: cfg}
}

// segment is a string slice with its byte offset in the parent string.
type segment struct {
	text  string
	start int
}

// Chunk splits text into all three levels and returns them together.
func (c *Chunker) Chunk(text string) []Chunk {
	var all []Chunk

	l1segs := splitOnBoundary(text, c.cfg.L1Size, "\n\n")
	for _, s1 := range l1segs {
		l1 := Chunk{
			ID:        uuid.New().String(),
			Level:     L1,
			Text:      s1.text,
			CharStart: s1.start,
			CharEnd:   s1.start + len(s1.text),
		}
		all = append(all, l1)

		l2segs := splitOnBoundary(s1.text, c.cfg.L2Size, "\n")
		for _, s2 := range l2segs {
			l2 := Chunk{
				ID:        uuid.New().String(),
				ParentID:  l1.ID,
				Level:     L2,
				Text:      s2.text,
				CharStart: s1.start + s2.start,
				CharEnd:   s1.start + s2.start + len(s2.text),
			}
			all = append(all, l2)

			l3segs := splitOnSentence(s2.text, c.cfg.L3Size)
			for _, s3 := range l3segs {
				l3 := Chunk{
					ID:        uuid.New().String(),
					ParentID:  l2.ID,
					Level:     L3,
					Text:      s3.text,
					CharStart: l2.CharStart + s3.start,
					CharEnd:   l2.CharStart + s3.start + len(s3.text),
				}
				all = append(all, l3)
			}
		}
	}

	return all
}

// ChunkLevel returns only chunks of the requested level.
func (c *Chunker) ChunkLevel(text string, level Level) []Chunk {
	all := c.Chunk(text)
	var out []Chunk
	for _, ch := range all {
		if ch.Level == level {
			out = append(out, ch)
		}
	}
	return out
}

// splitOnBoundary splits text at sep, merging short pieces together up to
// targetSize, and hard-wrapping any piece that still exceeds targetSize.
func splitOnBoundary(text string, targetSize int, sep string) []segment {
	parts := strings.Split(text, sep)
	var segs []segment
	var cur strings.Builder
	curStart := 0
	pos := 0

	flush := func() {
		s := strings.TrimSpace(cur.String())
		if s != "" {
			segs = append(segs, segment{text: s, start: curStart})
		}
		cur.Reset()
	}

	for _, p := range parts {
		partLen := len(p)
		if partLen == 0 {
			pos += len(sep)
			continue
		}

		if cur.Len() == 0 {
			curStart = pos
		}

		projectedLen := cur.Len()
		if projectedLen > 0 {
			projectedLen += len(sep)
		}
		projectedLen += partLen

		if projectedLen > targetSize && cur.Len() > 0 {
			flush()
			curStart = pos
		}

		if cur.Len() > 0 {
			cur.WriteString(sep)
		}
		cur.WriteString(p)
		pos += partLen + len(sep)

		if cur.Len() > targetSize {
			flush()
		}
	}
	flush()

	// Hard-wrap segments that still exceed targetSize.
	var result []segment
	for _, s := range segs {
		if len(s.text) <= targetSize {
			result = append(result, s)
			continue
		}
		offset := s.start
		remaining := s.text
		for len(remaining) > 0 {
			end := targetSize
			if end > len(remaining) {
				end = len(remaining)
			}
			if end < len(remaining) {
				// Try to break at whitespace.
				for end > 0 && !unicode.IsSpace(rune(remaining[end-1])) {
					end--
				}
				if end == 0 {
					end = targetSize // no whitespace found
				}
			}
			piece := strings.TrimSpace(remaining[:end])
			if piece != "" {
				result = append(result, segment{text: piece, start: offset})
			}
			offset += end
			remaining = remaining[end:]
		}
	}

	return result
}

// splitOnSentence splits text at sentence-ending punctuation (., !, ?) followed
// by whitespace or end of text.  Pieces are hard-wrapped at targetSize.
func splitOnSentence(text string, targetSize int) []segment {
	var segs []segment
	var cur strings.Builder
	curStart := 0
	bytePos := 0

	for i, r := range text {
		if cur.Len() == 0 {
			curStart = i
		}
		cur.WriteRune(r)
		bytePos = i + len(string(r))

		isSentenceEnd := r == '.' || r == '!' || r == '?'
		atEnd := bytePos >= len(text)
		var nextIsSpace bool
		if !atEnd {
			next := []rune(text[bytePos:])
			nextIsSpace = len(next) > 0 && unicode.IsSpace(next[0])
		}

		shouldFlush := (isSentenceEnd && (nextIsSpace || atEnd)) || cur.Len() >= targetSize
		if shouldFlush {
			s := strings.TrimSpace(cur.String())
			if s != "" {
				segs = append(segs, segment{text: s, start: curStart})
			}
			cur.Reset()
		}
	}

	if cur.Len() > 0 {
		s := strings.TrimSpace(cur.String())
		if s != "" {
			segs = append(segs, segment{text: s, start: curStart})
		}
	}

	return segs
}
