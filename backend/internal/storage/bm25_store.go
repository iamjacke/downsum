package storage

import (
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"

	"go.uber.org/zap"
)

// BM25Config holds configuration for BM25 ranking
type BM25Config struct {
	K1       float64 // Term frequency saturation parameter (default: 1.2)
	B        float64 // Length normalization parameter (default: 0.75)
	Language string  // Language for stemming/stopwords (default: "english")
}

// DefaultBM25Config returns sensible defaults
func DefaultBM25Config() BM25Config {
	return BM25Config{
		K1:       1.2,
		B:        0.75,
		Language: "english",
	}
}

// BM25Document represents a document in the BM25 index
type BM25Document struct {
	ID       string
	Content  string
	Tokens   []string
	Metadata map[string]interface{}
}

// BM25SearchResult represents a search result from BM25
type BM25SearchResult struct {
	ID       string
	Score    float64
	Metadata map[string]interface{}
}

// BM25Store implements BM25 ranking algorithm for lexical search
type BM25Store struct {
	config     BM25Config
	documents  map[string]*BM25Document
	docFreq    map[string]int     // Document frequency for each term
	docLengths map[string]int     // Length of each document (in tokens)
	avgDocLen  float64            // Average document length
	totalDocs  int                // Total number of documents
	stopwords  map[string]bool    // Stopwords to filter
	mu         sync.RWMutex
	logger     *zap.Logger
}

// NewBM25Store creates a new BM25 store
func NewBM25Store(config BM25Config, logger *zap.Logger) *BM25Store {
	store := &BM25Store{
		config:     config,
		documents:  make(map[string]*BM25Document),
		docFreq:    make(map[string]int),
		docLengths: make(map[string]int),
		stopwords:  make(map[string]bool),
		logger:     logger,
	}

	// Load stopwords for the configured language
	store.loadStopwords(config.Language)

	return store
}

// Index adds or updates a document in the index
func (s *BM25Store) Index(doc BM25Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Tokenize content
	tokens := s.tokenize(doc.Content)
	doc.Tokens = tokens

	// Remove old document if exists
	if oldDoc, exists := s.documents[doc.ID]; exists {
		s.removeDocFromIndex(oldDoc)
	}

	// Add new document
	s.documents[doc.ID] = &doc
	s.docLengths[doc.ID] = len(tokens)
	s.totalDocs++

	// Update document frequency for each unique term
	seen := make(map[string]bool)
	for _, token := range tokens {
		if !seen[token] {
			s.docFreq[token]++
			seen[token] = true
		}
	}

	// Recalculate average document length
	s.recalculateAvgDocLen()

	return nil
}

// BatchIndex indexes multiple documents at once
func (s *BM25Store) BatchIndex(docs []BM25Document) error {
	for _, doc := range docs {
		if err := s.Index(doc); err != nil {
			return err
		}
	}

	return nil
}

// Delete removes a document from the index
func (s *BM25Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	doc, exists := s.documents[id]
	if !exists {
		return nil
	}

	s.removeDocFromIndex(doc)

	return nil
}

// Search performs a BM25 search and returns ranked results
func (s *BM25Store) Search(query string, topK int) []BM25SearchResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.totalDocs == 0 {
		return []BM25SearchResult{}
	}

	// Tokenize query
	queryTokens := s.tokenize(query)
	if len(queryTokens) == 0 {
		return []BM25SearchResult{}
	}

	// Calculate BM25 score for each document
	scores := make(map[string]float64)

	for docID, doc := range s.documents {
		score := s.calculateBM25Score(doc, queryTokens)
		if score > 0 {
			scores[docID] = score
		}
	}

	// Sort by score
	type scoredDoc struct {
		ID    string
		Score float64
	}

	var scoredDocs []scoredDoc
	for id, score := range scores {
		scoredDocs = append(scoredDocs, scoredDoc{id, score})
	}

	sort.Slice(scoredDocs, func(i, j int) bool {
		return scoredDocs[i].Score > scoredDocs[j].Score
	})

	// Return top K results
	if topK > len(scoredDocs) {
		topK = len(scoredDocs)
	}

	results := make([]BM25SearchResult, topK)
	for i := 0; i < topK; i++ {
		doc := s.documents[scoredDocs[i].ID]
		results[i] = BM25SearchResult{
			ID:       scoredDocs[i].ID,
			Score:    scoredDocs[i].Score,
			Metadata: doc.Metadata,
		}
	}

	return results
}

// SearchWithFilter performs a BM25 search with metadata filtering
func (s *BM25Store) SearchWithFilter(query string, topK int, filter map[string]interface{}) []BM25SearchResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.totalDocs == 0 {
		return []BM25SearchResult{}
	}

	queryTokens := s.tokenize(query)
	if len(queryTokens) == 0 {
		return []BM25SearchResult{}
	}

	scores := make(map[string]float64)

	for docID, doc := range s.documents {
		// Check filter
		if !s.matchesFilter(doc, filter) {
			continue
		}

		score := s.calculateBM25Score(doc, queryTokens)
		if score > 0 {
			scores[docID] = score
		}
	}

	// Sort and return top K
	type scoredDoc struct {
		ID    string
		Score float64
	}

	var scoredDocs []scoredDoc
	for id, score := range scores {
		scoredDocs = append(scoredDocs, scoredDoc{id, score})
	}

	sort.Slice(scoredDocs, func(i, j int) bool {
		return scoredDocs[i].Score > scoredDocs[j].Score
	})

	if topK > len(scoredDocs) {
		topK = len(scoredDocs)
	}

	results := make([]BM25SearchResult, topK)
	for i := 0; i < topK; i++ {
		doc := s.documents[scoredDocs[i].ID]
		results[i] = BM25SearchResult{
			ID:       scoredDocs[i].ID,
			Score:    scoredDocs[i].Score,
			Metadata: doc.Metadata,
		}
	}

	return results
}

// GetDocumentCount returns the total number of indexed documents
func (s *BM25Store) GetDocumentCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.totalDocs
}

// Clear removes all documents from the index
func (s *BM25Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.documents = make(map[string]*BM25Document)
	s.docFreq = make(map[string]int)
	s.docLengths = make(map[string]int)
	s.avgDocLen = 0
	s.totalDocs = 0
}

// Internal methods

func (s *BM25Store) calculateBM25Score(doc *BM25Document, queryTokens []string) float64 {
	score := 0.0
	docLen := float64(s.docLengths[doc.ID])

	// Count term frequencies in document
	termFreq := make(map[string]int)
	for _, token := range doc.Tokens {
		termFreq[token]++
	}

	for _, qToken := range queryTokens {
		tf := float64(termFreq[qToken])
		if tf == 0 {
			continue
		}

		// Document frequency
		df := float64(s.docFreq[qToken])
		if df == 0 {
			continue
		}

		// IDF calculation: log((N - df + 0.5) / (df + 0.5) + 1)
		// Adding +1 inside log ensures IDF is always positive (BM25+ variant)
		n := float64(s.totalDocs)
		idf := math.Log((n-df+0.5)/(df+0.5) + 1)

		// BM25 term score
		k1 := s.config.K1
		b := s.config.B
		avgDL := s.avgDocLen

		numerator := tf * (k1 + 1)
		denominator := tf + k1*(1-b+b*(docLen/avgDL))

		score += idf * (numerator / denominator)
	}

	return score
}

func (s *BM25Store) tokenize(text string) []string {
	// Convert to lowercase
	text = strings.ToLower(text)

	// Remove punctuation and split into words
	wordRegex := regexp.MustCompile(`[\w]+`)
	words := wordRegex.FindAllString(text, -1)

	// Filter stopwords and short words
	var tokens []string

	for _, word := range words {
		// Skip stopwords
		if s.stopwords[word] {
			continue
		}
		// Skip very short words (< 2 characters)
		if len(word) < 2 {
			continue
		}
		// Skip pure numbers
		if isNumeric(word) {
			continue
		}

		// Apply simple stemming (Porter-like suffix removal)
		stemmed := s.simpleStem(word)
		tokens = append(tokens, stemmed)
	}

	return tokens
}

func (s *BM25Store) simpleStem(word string) string {
	// Very simple suffix stripping for English
	suffixes := []string{"ing", "ed", "ly", "es", "s", "ment", "ness", "tion", "sion"}

	for _, suffix := range suffixes {
		if strings.HasSuffix(word, suffix) && len(word) > len(suffix)+2 {
			return strings.TrimSuffix(word, suffix)
		}
	}

	return word
}

func (s *BM25Store) removeDocFromIndex(doc *BM25Document) {
	// Update document frequencies
	seen := make(map[string]bool)
	for _, token := range doc.Tokens {
		if !seen[token] {
			s.docFreq[token]--
			if s.docFreq[token] <= 0 {
				delete(s.docFreq, token)
			}

			seen[token] = true
		}
	}

	// Remove document
	delete(s.documents, doc.ID)
	delete(s.docLengths, doc.ID)
	s.totalDocs--

	// Recalculate average document length
	s.recalculateAvgDocLen()
}

func (s *BM25Store) recalculateAvgDocLen() {
	if s.totalDocs == 0 {
		s.avgDocLen = 0
		return
	}

	total := 0
	for _, length := range s.docLengths {
		total += length
	}

	s.avgDocLen = float64(total) / float64(s.totalDocs)
}

func (s *BM25Store) matchesFilter(doc *BM25Document, filter map[string]interface{}) bool {
	if len(filter) == 0 {
		return true
	}

	for key, value := range filter {
		docValue, exists := doc.Metadata[key]
		if !exists {
			return false
		}

		if docValue != value {
			return false
		}
	}

	return true
}

func (s *BM25Store) loadStopwords(language string) {
	// English stopwords (most common)
	englishStopwords := []string{
		"a", "an", "and", "are", "as", "at", "be", "by", "for", "from",
		"has", "he", "in", "is", "it", "its", "of", "on", "that", "the",
		"to", "was", "were", "will", "with", "the", "this", "but", "they",
		"have", "had", "what", "when", "where", "who", "which", "why", "how",
		"all", "each", "every", "both", "few", "more", "most", "other", "some",
		"such", "no", "nor", "not", "only", "own", "same", "so", "than", "too",
		"very", "just", "can", "could", "should", "would", "now", "also", "am",
		"been", "being", "do", "does", "did", "doing", "i", "me", "my", "myself",
		"we", "our", "ours", "ourselves", "you", "your", "yours", "yourself",
		"yourselves", "him", "his", "himself", "she", "her", "hers", "herself",
		"them", "their", "theirs", "themselves", "here", "there", "about", "above",
		"after", "again", "against", "before", "below", "between", "during", "into",
		"through", "under", "until", "up", "down", "out", "off", "over", "then",
		"once", "any", "because", "if", "or", "while",
	}

	switch strings.ToLower(language) {
	case "english", "en":
		for _, word := range englishStopwords {
			s.stopwords[word] = true
		}
	default:
		// Default to English stopwords
		for _, word := range englishStopwords {
			s.stopwords[word] = true
		}
	}
}

func isNumeric(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}

	return true
}

// BM25Index is a wrapper around BM25Store for subtitle chunks
type BM25Index struct {
	store       *BM25Store
	subtitleID  int64
	logger      *zap.Logger
}

// NewBM25Index creates a new BM25 index for a specific subtitle
func NewBM25Index(subtitleID int64, config BM25Config, logger *zap.Logger) *BM25Index {
	return &BM25Index{
		store:      NewBM25Store(config, logger),
		subtitleID: subtitleID,
		logger:     logger,
	}
}

// IndexChunk adds a chunk to the BM25 index
func (idx *BM25Index) IndexChunk(chunkID string, content string, metadata map[string]interface{}) error {
	if metadata == nil {
		metadata = make(map[string]interface{})
	}

	metadata["subtitle_id"] = idx.subtitleID

	return idx.store.Index(BM25Document{
		ID:       chunkID,
		Content:  content,
		Metadata: metadata,
	})
}

// Search performs a BM25 search
func (idx *BM25Index) Search(query string, topK int) []BM25SearchResult {
	filter := map[string]interface{}{
		"subtitle_id": idx.subtitleID,
	}

	return idx.store.SearchWithFilter(query, topK, filter)
}

// GetStore returns the underlying BM25 store
func (idx *BM25Index) GetStore() *BM25Store {
	return idx.store
}
