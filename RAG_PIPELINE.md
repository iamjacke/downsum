# RAG (Retrieval-Augmented Generation) Pipeline

## Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         RAG PIPELINE FLOW                                    │
└─────────────────────────────────────────────────────────────────────────────┘

1. SUBTITLE CONTENT
   │
   ▼
2. CHUNKING (Multiple Strategies)
   ├── Sliding Window (token-based)
   ├── Speaker-based (groups by speaker)
   ├── Timestamp-based (time gaps)
   └── Hybrid (combines strategies)
   │
   ▼
3. INDEXING
   ├── BM25 Store (inverted index)
   └── Vector Store (Qdrant - embeddings)
   │
   ▼
4. RETRIEVAL
   ├── BM25 Search (keyword matching)
   ├── Vector Search (semantic similarity)
   └── Hybrid Search (RRF fusion)
   │
   ▼
5. RERANKING
   │
   ▼
6. GENERATION (with context)
   └── LLM generates summary using retrieved chunks
```

## Detailed Flow

### Phase 1: Content Ingestion

```
Subtitle Files (SRT/VTT/TXT)
    │
    ▼
┌─────────────────────────────────────┐
│  ParseSubtitleContent()             │
│  • Extract timestamps               │
│  • Extract speaker info [Name]      │
│  • Clean formatting                 │
└─────────────────────────────────────┘
    │
    ▼
Parsed Segments (with metadata)
    │
    ├── Text: "Machine learning is..."
    ├── Start: 00:01:30
    ├── End: 00:01:35
    └── Speaker: "Alice"
```

### Phase 2: Chunking Strategies

#### A. Sliding Window Chunking
```
Input: "This is a long subtitle about machine learning..."

Chunk 1 (tokens 0-500):
"This is a long subtitle about machine learning..."

Chunk 2 (tokens 400-900):  [100 token overlap]
"learning and neural networks. It covers deep..."

Chunk 3 (tokens 800-1300): [100 token overlap]
"deep learning concepts and practical applications..."
```

#### B. Speaker-Based Chunking
```
Input:
[Alice] Introduction to ML
[Alice] ML basics
[Bob] Now let's talk about neural networks
[Bob] Deep learning concepts
[Alice] Back to ML applications

Output Chunks:
Chunk 1: [Alice] "Introduction to ML ML basics"
Chunk 2: [Bob] "Now let's talk about neural networks Deep learning concepts"
Chunk 3: [Alice] "Back to ML applications"
```

#### C. Timestamp-Based Chunking
```
Input with time gaps:
[00:00:00] Welcome
[00:00:05] Introduction
[00:00:30] Topic change    <-- 25s gap
[00:00:31] New subject

Chunk 1: [00:00:00-00:00:05] "Welcome Introduction"
Chunk 2: [00:00:30-00:00:31] "Topic change New subject"
```

### Phase 3: Indexing

#### BM25 Indexing
```
┌────────────────────────────────────────┐
│           BM25 Store                   │
├────────────────────────────────────────┤
│  Documents:                            │
│  ├─ chunk_1: "machine learning basics" │
│  ├─ chunk_2: "neural networks deep"    │
│  └─ chunk_3: "training models"         │
│                                        │
│  Inverted Index:                       │
│  ├─ machine → [chunk_1]                │
│  ├─ learning → [chunk_1]               │
│  ├─ neural → [chunk_2]                 │
│  ├─ network → [chunk_2]                │
│  └─ training → [chunk_3]               │
└────────────────────────────────────────┘
```

#### Vector Indexing (Qdrant)
```
┌────────────────────────────────────────┐
│         Vector Store (Qdrant)          │
├────────────────────────────────────────┤
│  Collection: subtitle_chunks           │
│  Vector Size: 1536 (OpenAI embeddings) │
│                                        │
│  Points:                               │
│  ├─ id: "chunk_1"                      │
│  │  vector: [0.023, -0.156, ...]       │
│  │  payload: {                         │
│  │    subtitle_id: 123,                │
│  │    chunk_index: 0,                  │
│  │    content: "machine learning..."   │
│  │  }                                  │
│  └─ ...                                │
└────────────────────────────────────────┘
```

### Phase 4: Search & Retrieval

#### BM25 Search
```
Query: "machine learning algorithms"

Step 1: Tokenize query
→ ["machine", "learning", "algorithms"]

Step 2: Find document intersections
├─ machine → [chunk_1, chunk_5]
├─ learning → [chunk_1, chunk_2, chunk_5]
└─ algorithms → [chunk_5, chunk_8]

Step 3: Calculate BM25 scores
├─ chunk_1: score = 2.45  (matches: machine, learning)
├─ chunk_5: score = 5.12  (matches all 3, highest)
└─ chunk_8: score = 1.89  (matches: algorithms)

Result (sorted by score):
[chunk_5, chunk_1, chunk_8]
```

#### Vector Search
```
Query: "machine learning algorithms"

Step 1: Generate query embedding
→ [0.034, -0.128, 0.892, ...] (1536 dimensions)

Step 2: Cosine similarity search in Qdrant
├─ chunk_5: similarity = 0.92
├─ chunk_2: similarity = 0.85
└─ chunk_1: similarity = 0.78

Result (sorted by similarity):
[chunk_5, chunk_2, chunk_1]
```

#### Hybrid Search (RRF - Reciprocal Rank Fusion)
```
BM25 Results:        Vector Results:
1. chunk_5           1. chunk_5
2. chunk_1           2. chunk_2
3. chunk_8           3. chunk_1

RRF Score = Σ 1/(k + rank)
k = 60 (constant)

chunk_5:  1/(60+1) + 1/(60+1) = 0.0164 + 0.0164 = 0.0328 ✓ Highest
chunk_1:  1/(60+2) + 1/(60+3) = 0.0161 + 0.0159 = 0.0320
chunk_2:  0 + 1/(60+2)        = 0.0161
chunk_8:  1/(60+3) + 0        = 0.0159

Final Ranking: [chunk_5, chunk_1, chunk_2, chunk_8]
```

### Phase 5: Contextual Enrichment

```
Retrieved Chunk:
"Machine learning algorithms require training data"

Enrichment (adds surrounding context):
┌─────────────────────────────────────────┐
│ Previous Chunk (chunk_4)                │
│ "Introduction to AI and ML concepts"    │
├─────────────────────────────────────────┤
│ Current Chunk (chunk_5) [HIGHLIGHTED]   │
│ "Machine learning algorithms require..."│
├─────────────────────────────────────────┤
│ Next Chunk (chunk_6)                    │
│ "Training involves optimization..."     │
└─────────────────────────────────────────┘
```

### Phase 6: Generation

```
┌─────────────────────────────────────────────────────────┐
│                    LLM Prompt                            │
├─────────────────────────────────────────────────────────┤
│ System: You are a helpful assistant...                  │
│                                                         │
│ Context from retrieved chunks:                          │
│ ---                                                     │
│ [1] Introduction to AI and ML concepts                  │
│ [2] Machine learning algorithms require training data   │
│ [3] Training involves optimization techniques           │
│ ---                                                     │
│                                                         │
│ Query: Explain how machine learning works               │
│                                                         │
│ Generate a comprehensive answer using the context...    │
└─────────────────────────────────────────────────────────┘
    │
    ▼
┌─────────────────────────────────────────────────────────┐
│                    Response                              │
├─────────────────────────────────────────────────────────┤
│ Machine learning is a subset of AI that enables...      │
│                                                         │
│ Citations: [1], [2], [3]                                │
└─────────────────────────────────────────────────────────┘
```

## Two-Tier Summary System

### Base Summary (Quick Overview)
```
Input: All chunks
    │
    ▼
Extractive + Abstractive
    │
    ▼
Output: 2-3 paragraph summary
Time: ~10-30 seconds
```

### Deep Summary (Comprehensive Analysis)
```
Input: Base summary + Full chunks
    │
    ▼
Detailed Analysis:
├─ Key concepts explained
├─ Practical applications
├─ Code examples (if present)
└─ Action items / Takeaways
    │
    ▼
Output: Structured markdown with:
├─ Executive Summary
├─ Detailed Sections
├─ Key Takeaways
└─ Action Items
Time: ~1-3 minutes
```

## API Flow

```
POST /api/v1/rag/subtitles/{id}/index
    │
    ▼
┌─────────────────────────────────────┐
│ 1. Parse subtitle content           │
│ 2. Chunk using strategy             │
│ 3. Generate embeddings              │
│ 4. Store in BM25 + Qdrant           │
│ 5. Return chunk count               │
└─────────────────────────────────────┘

POST /api/v1/rag/search
    │
    ▼
┌─────────────────────────────────────┐
│ Request: {                          │
│   "query": "machine learning",      │
│   "subtitle_id": 123,               │
│   "top_k": 5                        │
│ }                                   │
│                                     │
│ Response: {                         │
│   "results": [                      │
│     {                               │
│       "chunk_id": "chunk_5",        │
│       "content": "...",             │
│       "score": 0.92,                │
│       "source": "hybrid"            │
│     }                               │
│   ]                                 │
│ }                                   │
└─────────────────────────────────────┘

POST /api/v1/rag/summaries/deep
    │
    ▼
┌─────────────────────────────────────┐
│ 1. Retrieve relevant chunks         │
│ 2. Build enriched context           │
│ 3. Generate deep summary            │
│ 4. Store with citations             │
│ 5. Return summary ID                │
└─────────────────────────────────────┘
```

## Performance Characteristics

| Operation | Time | Throughput |
|-----------|------|------------|
| Parse SRT (1000 lines) | ~40ms | 25K lines/sec |
| Chunking (sliding window) | ~20ms | 500 tokens/chunk |
| BM25 Indexing (1000 docs) | ~5.7ms | 175K docs/sec |
| BM25 Search (1000 docs) | ~329μs | 3K queries/sec |
| Vector Search (Qdrant) | ~50ms | 20 queries/sec |
| Hybrid Search | ~80ms | 12 queries/sec |
| Base Summary Generation | ~15s | 4 summaries/min |
| Deep Summary Generation | ~60s | 1 summary/min |

## Caching Strategy

```
┌─────────────────────────────────────────┐
│         Embedding Cache                  │
│  (LRU cache with TTL)                   │
├─────────────────────────────────────────┤
│ Key: hash(content)                      │
│ Value: embedding vector                 │
│ TTL: 24 hours                           │
│ Hit Rate: ~60-70%                       │
└─────────────────────────────────────────┘

Cache Lookup Flow:
1. Calculate content hash
2. Check cache first
3. Cache hit → return embedding
4. Cache miss → call OpenAI API
5. Store in cache for future use
```

## Error Handling

```
┌─────────────────────────────────────────┐
│           Retry Strategy                 │
├─────────────────────────────────────────┤
│ OpenAI API:                             │
│   Max retries: 3                        │
│   Backoff: exponential (1s, 2s, 4s)     │
│                                         │
│ Qdrant Connection:                      │
│   Health check: every 30s               │
│   Reconnect: automatic                  │
│                                         │
│ Fallbacks:                              │
│   Vector search fail → BM25 only        │
│   LLM fail → return error with context  │
└─────────────────────────────────────────┘
```
