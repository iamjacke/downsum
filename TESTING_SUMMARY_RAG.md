# Summary & RAG Testing Guide

## Overview

This document explains how the summary and RAG (Retrieval-Augmented Generation) tests work in the DownSum project.

## Test Structure

```
backend/internal/
├── service/
│   ├── *_test.go                 # Unit tests for services
│   ├── rag_summary_service_test.go
│   ├── rag_chunking_service_test.go
│   ├── smart_chunking_service_test.go
│   └── hybrid_search_service_test.go
├── handler/
│   └── summary_handler_test.go   # Handler tests (skipped - marked with skiptest build tag)
├── tests/
│   ├── integration/
│   │   └── summary_integration_test.go
│   ├── e2e/
│   │   └── rag_pipeline_test.go
│   └── benchmarks/
│       └── rag_benchmark_test.go
```

---

## Unit Tests

### 1. RAG Summary Service Tests

**File:** `internal/service/rag_summary_service_test.go`

These tests verify the RAG summary generation logic:

```go
// Example: Test parsing base summary response
TestRAGSummaryService_ParseBaseSummaryResponse
  ├── valid_JSON_response           // Tests normal JSON parsing
  ├── JSON_with_markdown_code_block // Tests JSON wrapped in markdown
  ├── JSON_with_generic_code_block  // Tests generic code blocks
  ├── invalid_JSON                  // Tests error handling
  └── empty_JSON                    // Tests empty responses
```

**What it tests:**
- Parsing LLM responses in various formats
- Cost calculation for different providers (OpenAI, OpenRouter)
- Prompt building for base and deep summaries

### 2. RAG Chunking Service Tests

**File:** `internal/service/rag_chunking_service_test.go`

Tests subtitle content parsing and chunking:

```go
TestRAGChunkingService_ParseSubtitleContent_SRT        // SRT format parsing
TestRAGChunkingService_ParseSubtitleContent_VTT        // VTT format parsing
TestRAGChunkingService_ParseSubtitleContent_WithSpeakers
TestRAGChunkingService_ChunkSubtitle_SlidingWindow     // Chunking strategy
```

**What it tests:**
- Parsing SRT/VTT subtitle formats
- Extracting timestamps and speaker information
- Chunking content using sliding window algorithm

### 3. Smart Chunking Service Tests

**File:** `internal/service/smart_chunking_service_test.go`

Tests advanced chunking strategies:

```go
TestSmartChunkingService_SlidingWindowChunk    // Token-based sliding window
TestSmartChunkingService_SpeakerChunk          // Speaker-aware chunking
TestSmartChunkingService_TimestampChunk        // Time-based chunking
TestSmartChunkingService_HybridChunk           // Combined strategies
TestSmartChunkingService_FindSemanticBoundaries // Sentence boundaries
```

**What it tests:**
- Different chunking strategies based on content type
- Semantic boundary detection (sentences)
- Speaker grouping
- Timestamp gap detection

---

## Integration Tests

**File:** `internal/tests/integration/summary_integration_test.go`

These tests run against a real SQLite database with migrations:

```bash
# Run integration tests
go test ./internal/tests/integration/... -tags=integration -v
```

### Test Cases:

1. **CRUD Operations**
   - Create summary with all fields
   - Get summary by ID
   - List summaries by subtitle
   - Update summary status and path
   - Delete summary

2. **Prompt Templates**
   - Create/retrieve templates
   - List all templates
   - Update template content
   - Delete templates

3. **Multi-language Support**
   - Create summaries in different languages
   - Language-specific prompt selection

**Example flow:**
```go
// 1. Setup test database with migrations
testDB := SetupTestDBWithFile(t)

// 2. Create repositories
summaryRepo := repository.NewSummaryRepository(testDB.DB)

// 3. Create test data
summary := &model.Summary{
    SubtitleID:       subtitle.ID,
    PromptTemplateID: template.ID,
    Status:           "pending",
}

// 4. Test operations
err := summaryRepo.Create(ctx, summary)
retrieved, err := summaryRepo.Get(ctx, summary.ID)
```

---

## E2E Tests

**File:** `internal/tests/e2e/rag_pipeline_test.go`

End-to-end tests verify the complete RAG pipeline:

### Test: ChunkingAndIndexing

```go
TestRAGPipeline_ChunkingAndIndexing
```

**Flow:**
1. Parse SRT content with timestamps and speakers
2. Chunk content using sliding window (500 tokens, 100 overlap)
3. Save chunks to database via mock repository
4. Verify chunks have content, token counts, and correct subtitleID

### Test: HybridSearch

```go
TestRAGPipeline_HybridSearch
```

**Flow:**
1. Create test chunks with different content
2. Index subtitle in BM25 store
3. Search for "machine learning"
4. Verify most relevant chunk is returned first

### Test: ReciprocalRankFusion

```go
TestRAGPipeline_ReciprocalRankFusion
```

Tests the RRF algorithm configuration:
- RRF Constant: 60
- Semantic Weight: 0.5
- BM25 Weight: 0.5

---

## Benchmarks

**File:** `internal/tests/benchmarks/rag_benchmark_test.go`

Performance tests for BM25 operations:

```bash
# Run benchmarks
go test ./internal/tests/benchmarks/... -bench=. -benchtime=1s
```

### Results Example:

```
BenchmarkBM25Store_Index_Small-14       30378    40273 ns/op    // 10 docs
BenchmarkBM25Store_Index_Medium-14       3546   333917 ns/op    // 100 docs
BenchmarkBM25Store_Index_Large-14         213  5682272 ns/op    // 1000 docs

BenchmarkBM25Store_Search_100Docs-14    40044    30064 ns/op
BenchmarkBM25Store_Search_1000Docs-14    3906   329136 ns/op
BenchmarkBM25Store_Search_10000Docs-14    394  3199591 ns/op
```

**Interpretation:**
- Indexing 1000 docs: ~5.7ms
- Searching 1000 docs: ~329μs
- Memory usage: ~2.6 MB for 1000 docs

---

## How to Run Tests

### All Tests
```bash
cd backend

# Unit tests only
go test ./internal/...

# Unit tests (excluding integration/e2e)
go test ./internal/... -skip "E2E|Integration"

# Integration tests (requires SQLite)
go test ./internal/tests/integration/... -tags=integration

# E2E tests
go test ./internal/tests/e2e/... -v

# Benchmarks
go test ./internal/tests/benchmarks/... -bench=. -benchtime=1s
```

### Specific Test Categories

```bash
# RAG-related tests
go test ./internal/service/... -run "RAG" -v

# Summary tests
go test ./internal/service/... -run "Summary" -v

# Smart chunking
go test ./internal/service/... -run "SmartChunk" -v

# Hybrid search
go test ./internal/service/... -run "Hybrid" -v
```

---

## Mock Objects

Tests use mock repositories to isolate components:

### MockChunkRepository
```go
type MockChunkRepository struct {
    mock.Mock
}

func (m *MockChunkRepository) Create(ctx context.Context, chunk *model.SubtitleChunk) error {
    args := m.Called(ctx, chunk)
    return args.Error(0)
}
// ... other methods
```

### Usage in Tests
```go
mockChunkRepo := new(MockChunkRepository)
mockChunkRepo.On("DeleteBySubtitle", ctx, subtitleID).Return(nil)
mockChunkRepo.On("CreateBatch", ctx, mock.AnythingOfType("[]*model.SubtitleChunk")).Return(nil)

// Run test
chunks, err := ragChunkingSvc.ChunkSubtitle(ctx, subtitleID, content, opts)

// Verify
mockChunkRepo.AssertExpectations(t)
```

---

## Test Data Generators

### Generate SRT Content
```go
func generateSRTContent(lines int) string
// Creates SRT format with timestamps
```

### Generate Documents for BM25
```go
func generateDocuments(count int) []storage.BM25Document
// Creates test documents with various topics
```

### Example SRT Content
```srt
1
00:00:00,000 --> 00:00:03,000
This is subtitle line number 1 with some content.

2
00:00:03,000 --> 00:00:06,000
This is subtitle line number 2 with some content.
```

---

## Common Test Patterns

### 1. Table-Driven Tests
```go
tests := []struct {
    name           string
    input          string
    expectedStatus int
}{
    {"valid case", "test", http.StatusOK},
    {"empty input", "", http.StatusBadRequest},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        // test logic
    })
}
```

### 2. Setup/Teardown with Temp DB
```go
func TestSomething(t *testing.T) {
    testDB := SetupTestDBWithFile(t)  // Auto-cleanup after test
    defer testDB.Cleanup()
    
    // Use testDB.DB for operations
}
```

### 3. Mock Verification
```go
mockRepo.On("Get", ctx, id).Return(expectedSummary, nil)

// ... run code

mockRepo.AssertExpectations(t)  // Verify all expected calls were made
```

---

## Coverage

To check test coverage:

```bash
go test ./internal/service/... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Current coverage areas:
- ✅ RAG chunking and indexing
- ✅ BM25 search
- ✅ Hybrid search (RRF)
- ✅ Smart chunking strategies
- ✅ Summary response parsing
- ✅ Cost calculation
- ⏳ Handler tests (temporarily disabled)
- ⏳ Full RAG pipeline with real Qdrant

---

## Debugging Failed Tests

### Enable Verbose Output
```bash
go test ./internal/service/... -v -run "TestName"
```

### Use Logger in Tests
```go
logger, _ := zap.NewDevelopment()  // Use NewNop() for silent
defer logger.Sync()
```

### Check Mock Expectations
```go
// Add at end of test
mockRepo.AssertExpectations(t)
```

### Inspect Generated Content
```go
// In chunking tests
for i, chunk := range chunks {
    t.Logf("Chunk %d: %s", i, chunk.Content)
}
```
