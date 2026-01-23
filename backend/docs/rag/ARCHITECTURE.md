# RAG Architecture Documentation

## Overview

This document describes the advanced RAG (Retrieval-Augmented Generation) system implemented in DownSum, inspired by Google's NotebookLM and incorporating best practices from Anthropic's Contextual Retrieval and Jina AI's Late Chunking approaches.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        NOTEBOOKLM-STYLE RAG PIPELINE                        │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                    PHASE 1: INGESTION                               │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                     │    │
│  │  Subtitle File                                                      │    │
│  │       │                                                             │    │
│  │       ▼                                                             │    │
│  │  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐              │    │
│  │  │   Parse     │───▶│   Smart     │───▶│ Contextual  │              │    │
│  │  │ Timestamps  │    │  Chunking   │    │ Enrichment  │              │    │
│  │  │ & Speakers  │    │             │    │   (LLM)     │              │    │
│  │  └─────────────┘    └─────────────┘    └─────────────┘              │    │
│  │                            │                  │                     │    │
│  │                            ▼                  ▼                     │    │
│  │                     ┌─────────────┐    ┌─────────────┐              │    │
│  │                     │  Embedding  │    │    BM25     │              │    │
│  │                     │  Generation │    │   Indexing  │              │    │
│  │                     └─────────────┘    └─────────────┘              │    │
│  │                            │                  │                     │    │
│  │                            ▼                  ▼                     │    │
│  │                     ┌─────────────┐    ┌─────────────┐              │    │
│  │                     │   Qdrant    │    │  BM25 Index │              │    │
│  │                     │  (vectors)  │    │  (lexical)  │              │    │
│  │                     └─────────────┘    └─────────────┘              │    │
│  │                                                                     │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                    PHASE 2: RETRIEVAL                               │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                     │    │
│  │  User Query                                                         │    │
│  │       │                                                             │    │
│  │       ├──────────────────┬──────────────────┐                       │    │
│  │       ▼                  ▼                  │                       │    │
│  │  ┌─────────────┐    ┌─────────────┐         │                       │    │
│  │  │  Semantic   │    │   Lexical   │         │                       │    │
│  │  │   Search    │    │   Search    │         │                       │    │
│  │  │  (Qdrant)   │    │   (BM25)    │         │                       │    │
│  │  └─────────────┘    └─────────────┘         │                       │    │
│  │       │                  │                  │                       │    │
│  │       └────────┬─────────┘                  │                       │    │
│  │                ▼                            │                       │    │
│  │       ┌─────────────┐                       │                       │    │
│  │       │   Hybrid    │                       │                       │    │
│  │       │ Rank Fusion │                       │                       │    │
│  │       │   (RRF)     │                       │                       │    │
│  │       └─────────────┘                       │                       │    │
│  │                │                            │                       │    │
│  │                ▼                            │                       │    │
│  │       ┌─────────────┐              ┌─────────────┐                  │    │
│  │       │  Reranking  │◀─────────────│   Query     │                  │    │
│  │       │  (Cross-    │              │  Embedding  │                  │    │
│  │       │  Encoder)   │              └─────────────┘                  │    │
│  │       └─────────────┘                                               │    │
│  │                │                                                    │    │
│  │                ▼                                                    │    │
│  │       Top-K Relevant Chunks                                         │    │
│  │                                                                     │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                    PHASE 3: GENERATION                              │    │
│  ├─────────────────────────────────────────────────────────────────────┤    │
│  │                                                                     │    │
│  │  ┌─────────────────────────────────────────────────────────────┐    │    │
│  │  │                    GROUNDED PROMPT                          │    │    │
│  │  ├─────────────────────────────────────────────────────────────┤    │    │
│  │  │                                                             │    │    │
│  │  │  System: You are an AI assistant that answers questions     │    │    │
│  │  │  ONLY using the provided sources. Always cite sources       │    │    │
│  │  │  using [1], [2], etc.                                       │    │    │
│  │  │                                                             │    │    │
│  │  │  Sources:                                                   │    │    │
│  │  │  [1] [00:05:30] "Content from chunk 1..."                   │    │    │
│  │  │  [2] [00:12:45] "Content from chunk 2..."                   │    │    │
│  │  │                                                             │    │    │
│  │  │  Question: {user_query}                                     │    │    │
│  │  │                                                             │    │    │
│  │  └─────────────────────────────────────────────────────────────┘    │    │
│  │                          │                                          │    │
│  │                          ▼                                          │    │
│  │                    LLM Generation                                   │    │
│  │                          │                                          │    │
│  │                          ▼                                          │    │
│  │  ┌─────────────────────────────────────────────────────────────┐    │    │
│  │  │  Response with inline citations:                            │    │    │
│  │  │  "The speaker explains [1] that the main challenge was...   │    │    │
│  │  │   Later, they mention [2] that the solution involved..."    │    │    │
│  │  └─────────────────────────────────────────────────────────────┘    │    │
│  │                                                                     │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Components

### 1. Smart Chunking

The smart chunking system uses multiple strategies to create semantically coherent chunks:

#### 1.1 Semantic Chunking
- Uses embeddings to detect topic boundaries
- Splits when cosine similarity between consecutive sentences drops below threshold
- Preserves complete ideas within chunks

#### 1.2 Speaker-based Chunking
- Groups content by speaker (for interviews, podcasts)
- Keeps each speaker's turn together
- Useful for multi-speaker content

#### 1.3 Timestamp-based Chunking
- Detects natural pauses in video (gaps > 3 seconds)
- Aligns chunks with video segments
- Preserves temporal context

#### 1.4 Hybrid Strategy
- Combines all three approaches
- Primary: Semantic boundaries
- Secondary: Speaker changes
- Tertiary: Timestamp gaps
- Fallback: Token-based splitting for oversized chunks

### 2. Contextual Enrichment (Anthropic-style)

Based on [Anthropic's Contextual Retrieval](https://www.anthropic.com/news/contextual-retrieval):

```
For each chunk, we generate a short context (50-100 tokens) using LLM:

Prompt:
<document>{{WHOLE_DOCUMENT}}</document>
<chunk>{{CHUNK_CONTENT}}</chunk>

Please give a short succinct context to situate this chunk within
the overall document for the purposes of improving search retrieval
of the chunk. Answer only with the succinct context and nothing else.

Result:
"This segment from a Python tutorial discusses authentication flow,
specifically JWT token validation. The speaker is explaining..."
```

**Benefits:**
- Adds missing context (e.g., "The company" → "Apple Inc.")
- Improves retrieval accuracy by 35%
- Enables better semantic matching

### 3. Dual Indexing

#### 3.1 Vector Index (Qdrant)
- Stores contextual embeddings
- Enables semantic similarity search
- Uses cosine distance metric

#### 3.2 BM25 Index
- Lexical matching for exact terms
- Handles technical terminology
- Complements semantic search

### 4. Hybrid Search with Reciprocal Rank Fusion (RRF)

Combines results from both search methods:

```go
// Reciprocal Rank Fusion formula
score(d) = Σ 1 / (k + rank_i(d))

where:
- d = document
- k = constant (typically 60)
- rank_i(d) = rank of document d in result list i
```

**Algorithm:**
1. Get top-50 from semantic search
2. Get top-50 from BM25 search
3. Merge using RRF scoring
4. Return top-N combined results

### 5. Reranking

Uses a cross-encoder model to re-score retrieved chunks:

```
Query + Chunk → Cross-Encoder → Relevance Score
```

**Options:**
- Cohere Rerank API
- Local cross-encoder (ms-marco-MiniLM-L-6-v2)
- LLM-based reranking

**Process:**
1. Retrieve top-50 candidates from hybrid search
2. Score each with cross-encoder
3. Select top-10 for generation

### 6. Grounded Generation

Ensures responses are strictly based on provided sources:

```
System Prompt:
You are an AI assistant that answers questions using ONLY the
provided sources. Follow these rules strictly:

1. ONLY use information from the provided sources
2. ALWAYS cite sources using [1], [2], etc.
3. If the answer is not in the sources, say "I cannot find this
   information in the provided sources"
4. Never make up information or use external knowledge
5. Include timestamps when referencing specific moments

Sources:
[1] [00:05:30-00:06:15] "..."
[2] [00:12:45-00:13:20] "..."
...
```

## Performance Benchmarks

Based on Anthropic's research:

| Configuration | Retrieval Failure Rate | Improvement |
|--------------|----------------------|-------------|
| Baseline embeddings only | 5.7% | - |
| + Contextual Enrichment | 3.7% | 35% ↓ |
| + BM25 Hybrid Search | 2.9% | 49% ↓ |
| + Reranking | 1.9% | **67% ↓** |

## Configuration

```yaml
# config/dev.yaml
rag:
  enabled: true

  chunking:
    strategy: "hybrid"  # semantic | speaker | timestamp | hybrid | sliding_window
    semantic:
      similarity_threshold: 0.75
      min_chunk_size: 100
      max_chunk_size: 1000
    speaker:
      enabled: true
    timestamp:
      enabled: true
      gap_threshold: 3s
    fallback:
      chunk_size: 500
      chunk_overlap: 100

  contextual_enrichment:
    enabled: true
    model: "gpt-4-turbo"
    max_context_tokens: 100
    batch_size: 10

  indexing:
    vector:
      type: "qdrant"
      collection: "subtitle_chunks"
    bm25:
      enabled: true
      language: "english"

  retrieval:
    hybrid:
      enabled: true
      rrf_k: 60
      semantic_weight: 0.5
      bm25_weight: 0.5
    top_k_initial: 50
    top_k_final: 10

  reranking:
    enabled: true
    model: "cross-encoder/ms-marco-MiniLM-L-6-v2"
    # Or use API: model: "cohere-rerank-v3"

  generation:
    grounding: strict
    citation_style: "inline"  # inline | footnote
    include_timestamps: true
```

## API Endpoints

### Process Subtitle for RAG
```
POST /api/v1/rag/process/{subtitleID}
```

### Generate Summary with Citations
```
POST /api/v1/rag/summaries/deep
{
  "subtitle_id": 123,
  "custom_query": "What were the main technical challenges?",
  "include_citations": true
}
```

### Response Format
```json
{
  "content": "The speaker explains [1] that the main challenge was...",
  "citations": [
    {
      "id": "[1]",
      "chunk_id": "abc123",
      "start_time": "00:05:30",
      "end_time": "00:06:15",
      "text": "The main challenge we faced was...",
      "relevance_score": 0.92
    }
  ]
}
```

## References

1. [Anthropic Contextual Retrieval](https://www.anthropic.com/news/contextual-retrieval)
2. [Jina AI Late Chunking](https://jina.ai/news/late-chunking-in-long-context-embedding-models/)
3. [Weaviate Chunking Strategies](https://weaviate.io/blog/chunking-strategies-for-rag)
4. [NotebookLM Architecture](https://mgx.dev/blog/notebooklm)
5. [NVIDIA RAG Benchmarks 2024](https://www.firecrawl.dev/blog/best-chunking-strategies-rag-2025)
