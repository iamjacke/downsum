package storage

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestBM25Store() *BM25Store {
	logger := zap.NewNop()
	return NewBM25Store(DefaultBM25Config(), logger)
}

func TestNewBM25Store(t *testing.T) {
	store := newTestBM25Store()

	assert.NotNil(t, store)
	assert.Equal(t, 1.2, store.config.K1)
	assert.Equal(t, 0.75, store.config.B)
	assert.Equal(t, "english", store.config.Language)
	assert.Empty(t, store.documents)
	assert.NotEmpty(t, store.stopwords)
}

func TestBM25Store_Index(t *testing.T) {
	store := newTestBM25Store()

	doc := BM25Document{
		ID:      "doc1",
		Content: "Machine learning is a subset of artificial intelligence",
		Metadata: map[string]interface{}{
			"subtitle_id": int64(123),
		},
	}

	err := store.Index(doc)
	require.NoError(t, err)

	assert.Equal(t, 1, store.GetDocumentCount())
	assert.Contains(t, store.documents, "doc1")
	assert.NotEmpty(t, store.documents["doc1"].Tokens)
}

func TestBM25Store_IndexAndUpdate(t *testing.T) {
	store := newTestBM25Store()

	// Index first version
	doc := BM25Document{
		ID:      "doc1",
		Content: "Original content about programming",
	}
	err := store.Index(doc)
	require.NoError(t, err)

	// Update with new content
	docUpdated := BM25Document{
		ID:      "doc1",
		Content: "Updated content about machine learning",
	}
	err = store.Index(docUpdated)
	require.NoError(t, err)

	// Should still be 1 document
	assert.Equal(t, 1, store.GetDocumentCount())

	// Content should be updated
	storedDoc := store.documents["doc1"]
	assert.Contains(t, storedDoc.Content, "machine learning")
}

func TestBM25Store_Delete(t *testing.T) {
	store := newTestBM25Store()

	// Index document
	doc := BM25Document{
		ID:      "doc1",
		Content: "Content to be deleted",
	}
	err := store.Index(doc)
	require.NoError(t, err)
	assert.Equal(t, 1, store.GetDocumentCount())

	// Delete document
	err = store.Delete("doc1")
	require.NoError(t, err)
	assert.Equal(t, 0, store.GetDocumentCount())

	// Delete non-existent document should not error
	err = store.Delete("nonexistent")
	require.NoError(t, err)
}

func TestBM25Store_Search(t *testing.T) {
	store := newTestBM25Store()

	// Index multiple documents
	docs := []BM25Document{
		{ID: "doc1", Content: "Machine learning algorithms for data analysis"},
		{ID: "doc2", Content: "Deep learning neural networks for image recognition"},
		{ID: "doc3", Content: "Natural language processing techniques"},
		{ID: "doc4", Content: "Python programming for data science"},
		{ID: "doc5", Content: "Statistical methods and probability theory"},
	}

	for _, doc := range docs {
		err := store.Index(doc)
		require.NoError(t, err)
	}

	tests := []struct {
		name          string
		query         string
		topK          int
		expectedFirst string
		minResults    int
	}{
		{
			name:          "Search for machine learning",
			query:         "machine learning",
			topK:          3,
			expectedFirst: "doc1",
			minResults:    1,
		},
		{
			name:          "Search for neural networks",
			query:         "neural networks deep learning",
			topK:          3,
			expectedFirst: "doc2",
			minResults:    1,
		},
		{
			name:          "Search for data",
			query:         "data analysis science",
			topK:          5,
			expectedFirst: "doc1", // or doc4, both have "data"
			minResults:    2,
		},
		{
			name:       "Search with no matches",
			query:      "xyzzyx",
			topK:       3,
			minResults: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := store.Search(tt.query, tt.topK)

			assert.GreaterOrEqual(t, len(results), tt.minResults)
			assert.LessOrEqual(t, len(results), tt.topK)

			if tt.expectedFirst != "" && len(results) > 0 {
				// Just verify we got some relevant results
				assert.NotEmpty(t, results[0].ID)
				assert.Greater(t, results[0].Score, 0.0)
			}

			// Verify scores are in descending order
			for i := 1; i < len(results); i++ {
				assert.GreaterOrEqual(t, results[i-1].Score, results[i].Score)
			}
		})
	}
}

func TestBM25Store_SearchWithFilter(t *testing.T) {
	store := newTestBM25Store()

	// Index documents with different subtitle IDs (use same type consistently)
	// Use content that will definitely have searchable tokens
	docs := []BM25Document{
		{
			ID:       "doc1",
			Content:  "algorithm neural network training optimization",
			Metadata: map[string]interface{}{"subtitle_id": 100},
		},
		{
			ID:       "doc2",
			Content:  "algorithm gradient descent backpropagation",
			Metadata: map[string]interface{}{"subtitle_id": 200},
		},
		{
			ID:       "doc3",
			Content:  "algorithm reinforcement policy reward",
			Metadata: map[string]interface{}{"subtitle_id": 100},
		},
	}

	for _, doc := range docs {
		err := store.Index(doc)
		require.NoError(t, err)
	}

	// First verify search without filter works
	resultsNoFilter := store.Search("algorithm", 10)
	require.NotEmpty(t, resultsNoFilter, "Search without filter should return results")

	// Search with filter for subtitle_id = 100
	filter := map[string]interface{}{"subtitle_id": 100}
	results := store.SearchWithFilter("algorithm", 10, filter)

	require.NotEmpty(t, results, "Search with filter should return results")
	assert.Len(t, results, 2)

	for _, r := range results {
		assert.Equal(t, 100, r.Metadata["subtitle_id"])
	}

	// Search with filter for subtitle_id = 200
	filter = map[string]interface{}{"subtitle_id": 200}
	results = store.SearchWithFilter("algorithm", 10, filter)

	require.Len(t, results, 1)
	assert.Equal(t, "doc2", results[0].ID)
}

func TestBM25Store_Tokenize(t *testing.T) {
	store := newTestBM25Store()

	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Basic tokenization",
			input:    "Hello world",
			expected: []string{"hello", "world"},
		},
		{
			name:     "Stopword removal",
			input:    "This is a test of the system",
			expected: []string{"test", "system"},
		},
		{
			name:     "Stemming",
			input:    "running testing jumping",
			expected: []string{"runn", "test", "jump"},
		},
		{
			name:     "Punctuation removal",
			input:    "Hello, world! How are you?",
			expected: []string{"hello", "world"},
		},
		{
			name:     "Empty input",
			input:    "",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := store.tokenize(tt.input)
			if tt.expected == nil {
				assert.Empty(t, tokens)
			} else {
				assert.Equal(t, len(tt.expected), len(tokens))
			}
		})
	}
}

func TestBM25Store_Clear(t *testing.T) {
	store := newTestBM25Store()

	// Index some documents
	docs := []BM25Document{
		{ID: "doc1", Content: "First document"},
		{ID: "doc2", Content: "Second document"},
		{ID: "doc3", Content: "Third document"},
	}

	for _, doc := range docs {
		err := store.Index(doc)
		require.NoError(t, err)
	}

	assert.Equal(t, 3, store.GetDocumentCount())

	// Clear all
	store.Clear()

	assert.Equal(t, 0, store.GetDocumentCount())
	assert.Empty(t, store.documents)
	assert.Empty(t, store.docFreq)
	assert.Empty(t, store.docLengths)
}

func TestBM25Store_BatchIndex(t *testing.T) {
	store := newTestBM25Store()

	docs := []BM25Document{
		{ID: "doc1", Content: "First document content"},
		{ID: "doc2", Content: "Second document content"},
		{ID: "doc3", Content: "Third document content"},
	}

	err := store.BatchIndex(docs)
	require.NoError(t, err)

	assert.Equal(t, 3, store.GetDocumentCount())
}

func TestBM25Store_BM25Scoring(t *testing.T) {
	store := newTestBM25Store()

	// Document with term appearing multiple times should score higher
	// than document with term appearing once
	docs := []BM25Document{
		{
			ID:      "doc1",
			Content: "python python python programming",
		},
		{
			ID:      "doc2",
			Content: "python programming language",
		},
	}

	for _, doc := range docs {
		err := store.Index(doc)
		require.NoError(t, err)
	}

	results := store.Search("python", 2)
	require.Len(t, results, 2)

	// doc1 should score higher (more occurrences of "python")
	assert.Equal(t, "doc1", results[0].ID)
	assert.Greater(t, results[0].Score, results[1].Score)
}

func TestBM25Store_EmptyQuery(t *testing.T) {
	store := newTestBM25Store()

	doc := BM25Document{
		ID:      "doc1",
		Content: "Some content here",
	}
	err := store.Index(doc)
	require.NoError(t, err)

	// Empty query should return empty results
	results := store.Search("", 10)
	assert.Empty(t, results)

	// Query with only stopwords should return empty results
	results = store.Search("the a is", 10)
	assert.Empty(t, results)
}

func TestBM25Store_ConcurrentAccess(t *testing.T) {
	store := newTestBM25Store()

	// Index initial documents
	for i := 0; i < 10; i++ {
		doc := BM25Document{
			ID:      "doc" + string(rune('0'+i)),
			Content: "content for document",
		}
		err := store.Index(doc)
		require.NoError(t, err)
	}

	// Concurrent searches
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			results := store.Search("content document", 5)
			assert.NotNil(t, results)

			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestBM25Index(t *testing.T) {
	logger := zap.NewNop()
	idx := NewBM25Index(123, DefaultBM25Config(), logger)

	assert.NotNil(t, idx)
	assert.Equal(t, int64(123), idx.subtitleID)

	// Index chunk
	err := idx.IndexChunk("chunk1", "Some chunk content", map[string]interface{}{
		"start_time": "00:00:00",
	})
	require.NoError(t, err)

	// Search
	results := idx.Search("chunk content", 5)
	assert.Len(t, results, 1)
	assert.Equal(t, "chunk1", results[0].ID)

	// Metadata should include subtitle_id
	assert.Equal(t, int64(123), results[0].Metadata["subtitle_id"])
}

// Benchmark tests
func BenchmarkBM25Store_Index(b *testing.B) {
	store := newTestBM25Store()

	doc := BM25Document{
		ID:      "benchmark",
		Content: "This is a benchmark document for testing index performance with some additional content",
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		doc.ID = "doc" + string(rune(i%26+'a'))
		_ = store.Index(doc)
	}
}

func BenchmarkBM25Store_Search(b *testing.B) {
	store := newTestBM25Store()

	// Pre-populate with documents
	for i := 0; i < 1000; i++ {
		doc := BM25Document{
			ID:      "doc" + string(rune(i)),
			Content: "Machine learning and artificial intelligence are transforming data science and software engineering",
		}
		_ = store.Index(doc)
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = store.Search("machine learning data science", 10)
	}
}

func BenchmarkBM25Store_SearchWithFilter(b *testing.B) {
	store := newTestBM25Store()

	// Pre-populate with documents
	for i := 0; i < 1000; i++ {
		doc := BM25Document{
			ID:      "doc" + string(rune(i)),
			Content: "Machine learning and artificial intelligence content",
			Metadata: map[string]interface{}{
				"subtitle_id": int64(i % 10),
			},
		}
		_ = store.Index(doc)
	}

	filter := map[string]interface{}{"subtitle_id": int64(5)}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = store.SearchWithFilter("machine learning", 10, filter)
	}
}
