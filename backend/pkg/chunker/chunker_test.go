package chunker_test

import (
	"strings"
	"testing"

	"github.com/Jacke/downsum/pkg/chunker"
)

func TestChunk_LevelsPresent(t *testing.T) {
	text := buildText(10) // 10 paragraphs
	c := chunker.New(chunker.Config{})
	chunks := c.Chunk(text)

	counts := map[chunker.Level]int{}
	for _, ch := range chunks {
		counts[ch.Level]++
	}

	if counts[chunker.L1] == 0 {
		t.Error("expected L1 chunks")
	}
	if counts[chunker.L2] == 0 {
		t.Error("expected L2 chunks")
	}
	if counts[chunker.L3] == 0 {
		t.Error("expected L3 chunks")
	}
}

func TestChunk_ParentChildLinks(t *testing.T) {
	text := buildText(5)
	c := chunker.New(chunker.Config{})
	chunks := c.Chunk(text)

	// Build lookup by ID.
	byID := make(map[string]chunker.Chunk, len(chunks))
	for _, ch := range chunks {
		byID[ch.ID] = ch
	}

	for _, ch := range chunks {
		if ch.Level == chunker.L1 {
			if ch.ParentID != "" {
				t.Errorf("L1 chunk %s should have no parent, got %q", ch.ID, ch.ParentID)
			}
			continue
		}
		parent, ok := byID[ch.ParentID]
		if !ok {
			t.Errorf("chunk %s (L%d) has unknown parentID %q", ch.ID, ch.Level, ch.ParentID)
			continue
		}
		wantParentLevel := ch.Level - 1
		if parent.Level != wantParentLevel {
			t.Errorf("chunk L%d has parent at L%d, want L%d", ch.Level, parent.Level, wantParentLevel)
		}
	}
}

func TestChunk_CharOffsets(t *testing.T) {
	text := "Hello world. Foo bar baz. End of line.\n\nSecond paragraph here."
	c := chunker.New(chunker.Config{L1Size: 2000, L2Size: 100, L3Size: 20})
	chunks := c.Chunk(text)

	for _, ch := range chunks {
		if ch.CharStart < 0 || ch.CharEnd > len(text)+1 {
			t.Errorf("chunk L%d out of bounds: start=%d end=%d textLen=%d",
				ch.Level, ch.CharStart, ch.CharEnd, len(text))
		}
		if ch.CharStart > ch.CharEnd {
			t.Errorf("chunk L%d has start > end: %d > %d", ch.Level, ch.CharStart, ch.CharEnd)
		}
	}
}

func TestChunk_TextCoverage(t *testing.T) {
	text := "Sentence one. Sentence two! Sentence three?"
	c := chunker.New(chunker.Config{L1Size: 2000, L2Size: 200, L3Size: 20})
	l3s := c.ChunkLevel(text, chunker.L3)

	combined := ""
	for _, ch := range l3s {
		combined += ch.Text + " "
	}
	combined = strings.TrimSpace(combined)

	// Every word from the original should appear in the combined output.
	for _, word := range strings.Fields(text) {
		word = strings.Trim(word, ".!?")
		if !strings.Contains(combined, word) {
			t.Errorf("word %q lost after L3 chunking", word)
		}
	}
}

func TestChunkLevel_Filter(t *testing.T) {
	text := buildText(3)
	c := chunker.New(chunker.Config{})

	for _, lvl := range []chunker.Level{chunker.L1, chunker.L2, chunker.L3} {
		chunks := c.ChunkLevel(text, lvl)
		for _, ch := range chunks {
			if ch.Level != lvl {
				t.Errorf("ChunkLevel(%d) returned chunk with level %d", lvl, ch.Level)
			}
		}
	}
}

func TestChunk_EmptyText(t *testing.T) {
	c := chunker.New(chunker.Config{})
	if chunks := c.Chunk(""); len(chunks) != 0 {
		t.Errorf("expected 0 chunks for empty text, got %d", len(chunks))
	}
}

func TestChunk_ShortText(t *testing.T) {
	c := chunker.New(chunker.Config{})
	chunks := c.Chunk("Hello.")
	// Should produce at least one chunk at each level.
	if len(chunks) == 0 {
		t.Error("expected at least one chunk for short text")
	}
}

// buildText returns a multiline text with n paragraphs.
func buildText(n int) string {
	para := "The quick brown fox jumps over the lazy dog. " +
		"Pack my box with five dozen liquor jugs. " +
		"How vexingly quick daft zebras jump!"
	var sb strings.Builder
	for i := 0; i < n; i++ {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString(para)
	}
	return sb.String()
}
