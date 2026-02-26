// Package retrieval provides hierarchical retrieval, BM25 indexing, hybrid
// search, and context budget management for RAG pipelines.
package retrieval

import (
	"sort"

	"github.com/Jacke/downsum/pkg/tokencount"
)

// Chunk is a contiguous fragment of a source document used in retrieval.
type Chunk struct {
	ID        string
	SourceID  string // notebook chunk's parent/source ID
	Content   string
	Level     int // 1=L1 section, 2=L2 paragraph, 3=L3 sentence
	CharStart int
	CharEnd   int
}

// RankedChunk is a Chunk with its retrieval score.
type RankedChunk struct {
	Chunk Chunk
	Score float64
}

// Source represents a document source for context building.
type Source struct {
	ID       string
	Title    string
	FullText string
	Summary  string
}

// ChunkMeta is minimal citation metadata for a retrieved chunk.
type ChunkMeta struct {
	ID        string
	SourceID  string
	Level     int
	CharStart int
	CharEnd   int
}

// ContextMode controls how a source is included in the LLM context window.
type ContextMode string

const (
	ModeFullText  ContextMode = "full"    // include complete source text
	ModeSummary   ContextMode = "summary" // include only the pre-generated summary
	ModeRAGChunks ContextMode = "chunks"  // include only top retrieved chunks
)

// ContextItem is a single source entry ready for inclusion in the LLM prompt.
type ContextItem struct {
	SourceID  string
	Title     string
	Content   string
	Mode      ContextMode
	TokenCost int
	Citations []ChunkMeta
}

// BudgetManager decides what goes into the LLM context window given a fixed token budget.
type BudgetManager struct {
	ModelLimit      int // e.g. 200_000 for Claude
	SystemReserve   int // tokens reserved for system prompt
	ResponseReserve int // tokens reserved for LLM response
	HistoryTokens   int // dynamic: tokens already used by conversation history
}

// DefaultBudgetManager returns a manager tuned for Claude 3.5 Sonnet.
func DefaultBudgetManager() *BudgetManager {
	return &BudgetManager{
		ModelLimit:      200_000,
		SystemReserve:   2_048,
		ResponseReserve: 4_096,
	}
}

// Available returns the number of tokens available for documents.
func (b *BudgetManager) Available() int {
	return b.ModelLimit - b.SystemReserve - b.ResponseReserve - b.HistoryTokens
}

// BuildContext constructs the ordered list of ContextItems that fits within the token budget.
//
// Strategy:
//  1. For each source that has retrieved chunks → ModeRAGChunks (only relevant chunks)
//  2. For remaining budget: if source.FullText fits → ModeFullText
//  3. Otherwise → ModeSummary
//
// Sources with more retrieved chunks (higher relevance signal) are prioritised first.
func (b *BudgetManager) BuildContext(
	sources []Source,
	rankedChunks []RankedChunk,
	query string,
) []ContextItem {
	budget := b.Available()
	if budget <= 0 {
		return nil
	}

	// Build source → chunks index.
	sourceChunks := make(map[string][]RankedChunk)
	for _, rc := range rankedChunks {
		sourceChunks[rc.Chunk.SourceID] = append(sourceChunks[rc.Chunk.SourceID], rc)
	}

	// Sort sources: those with retrieved chunks first, then by chunk count desc.
	sorted := make([]Source, len(sources))
	copy(sorted, sources)
	sort.SliceStable(sorted, func(i, j int) bool {
		ci := len(sourceChunks[sorted[i].ID])
		cj := len(sourceChunks[sorted[j].ID])
		return ci > cj
	})

	var items []ContextItem
	for _, src := range sorted {
		if budget <= 0 {
			break
		}

		chunks := sourceChunks[src.ID]
		if len(chunks) > 0 {
			item := buildChunkItem(src, chunks, budget)
			if item.TokenCost > 0 {
				items = append(items, item)
				budget -= item.TokenCost
			}
			continue
		}

		// No retrieved chunks for this source — try full text or summary.
		fullCost := estimateTokens(src.FullText)
		if src.FullText != "" && fullCost <= budget {
			items = append(items, ContextItem{
				SourceID:  src.ID,
				Title:     src.Title,
				Content:   src.FullText,
				Mode:      ModeFullText,
				TokenCost: fullCost,
			})
			budget -= fullCost
			continue
		}

		summaryCost := estimateTokens(src.Summary)
		if src.Summary != "" && summaryCost <= budget {
			items = append(items, ContextItem{
				SourceID:  src.ID,
				Title:     src.Title,
				Content:   src.Summary,
				Mode:      ModeSummary,
				TokenCost: summaryCost,
			})
			budget -= summaryCost
		}
	}

	return items
}

// buildChunkItem assembles a ModeRAGChunks ContextItem from the source's
// retrieved chunks, fitting as many high-scoring chunks as the budget allows.
func buildChunkItem(src Source, chunks []RankedChunk, budget int) ContextItem {
	// Sort chunks by score descending, then include as many as fit the budget.
	sort.SliceStable(chunks, func(i, j int) bool {
		return chunks[i].Score > chunks[j].Score
	})

	var content string
	var metas []ChunkMeta
	cost := 0

	for _, rc := range chunks {
		c := rc.Chunk
		chunkCost := estimateTokens(c.Content)
		if cost+chunkCost > budget {
			break
		}
		if content != "" {
			content += "\n\n---\n\n"
		}
		content += c.Content
		cost += chunkCost
		metas = append(metas, ChunkMeta{
			ID:        c.ID,
			SourceID:  c.SourceID,
			Level:     c.Level,
			CharStart: c.CharStart,
			CharEnd:   c.CharEnd,
		})
	}

	return ContextItem{
		SourceID:  src.ID,
		Title:     src.Title,
		Content:   content,
		Mode:      ModeRAGChunks,
		TokenCost: cost,
		Citations: metas,
	}
}

// estimateTokens returns a rough token count for a text string.
// Delegates to tokencount.Estimate for consistency across packages.
func estimateTokens(text string) int {
	return tokencount.Estimate(text)
}
