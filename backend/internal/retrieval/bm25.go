package retrieval

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

const (
	bm25K1 = 1.5
	bm25B  = 0.75
)

type docEntry struct {
	chunk  Chunk
	tf     map[string]int
	length int
}

// BM25Index is an in-memory BM25 retrieval index over a set of chunks.
// It is rebuilt per-query-session (not persisted) — suitable for notebook
// sizes up to ~50k chunks.
type BM25Index struct {
	docs    []docEntry
	idf     map[string]float64
	avgLen  float64
	numDocs int
}

// NewBM25Index builds a BM25 index from the provided chunks.
// An empty or nil slice produces a valid but empty index.
func NewBM25Index(chunks []Chunk) *BM25Index {
	idx := &BM25Index{
		docs:    make([]docEntry, len(chunks)),
		idf:     make(map[string]float64),
		numDocs: len(chunks),
	}

	df := make(map[string]int)
	totalLen := 0

	for i, ch := range chunks {
		tokens := tokenize(ch.Content)
		tf := make(map[string]int, len(tokens))
		for _, t := range tokens {
			tf[t]++
		}
		for t := range tf {
			df[t]++
		}
		idx.docs[i] = docEntry{chunk: ch, tf: tf, length: len(tokens)}
		totalLen += len(tokens)
	}

	if len(chunks) > 0 {
		idx.avgLen = float64(totalLen) / float64(len(chunks))
	}

	n := float64(len(chunks))
	for term, freq := range df {
		idx.idf[term] = math.Log((n-float64(freq)+0.5)/(float64(freq)+0.5) + 1)
	}

	return idx
}

// Search returns the top-k chunks by BM25 score for the given query.
// Only chunks with a positive score are returned. If topK exceeds the number
// of positive-scoring chunks the returned slice will be shorter.
func (idx *BM25Index) Search(query string, topK int) []RankedChunk {
	if idx.numDocs == 0 {
		return nil
	}

	queryTokens := tokenize(query)
	if len(queryTokens) == 0 {
		return nil
	}

	type scored struct {
		idx   int
		score float64
	}
	scores := make([]scored, len(idx.docs))

	for i, doc := range idx.docs {
		var score float64
		dl := float64(doc.length)
		for _, qt := range queryTokens {
			idf := idx.idf[qt]
			if idf == 0 {
				continue
			}
			freq := float64(doc.tf[qt])
			numerator := freq * (bm25K1 + 1)
			denominator := freq + bm25K1*(1-bm25B+bm25B*dl/idx.avgLen)
			score += idf * (numerator / denominator)
		}
		scores[i] = scored{i, score}
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score
	})

	n := topK
	if n > len(scores) {
		n = len(scores)
	}
	result := make([]RankedChunk, 0, n)
	for _, s := range scores[:n] {
		if s.score <= 0 {
			break
		}
		result = append(result, RankedChunk{
			Chunk: idx.docs[s.idx].chunk,
			Score: s.score,
		})
	}
	return result
}

// tokenize lowercases text and splits it on non-alphanumeric runes,
// discarding tokens of two characters or fewer.
func tokenize(text string) []string {
	text = strings.ToLower(text)
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	result := make([]string, 0, len(words))
	for _, w := range words {
		if len(w) > 2 {
			result = append(result, w)
		}
	}
	return result
}
