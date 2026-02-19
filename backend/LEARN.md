# Go - Practical Exercises Tied to the DownSum Project

Each exercise is a real improvement to the project: an optimization, a bug fix, or new functionality.

**Total: 220 exercises**

---

# Part 1: Concurrency (Project Exercises)

## 1. Workers with Graceful Shutdown - COMPLETED

**File:** `internal/worker/pool.go` -> `GracefulStop()` (lines 145-175)

**What was done:**

1. **Configurable drain timeout (30 sec)**
   - Added field `drainTimeout time.Duration` to Pool struct (line 52)
   - Initialized in NewPool with a default of 30 seconds (line 75)

2. **Graceful drain period**
   - After `close(p.stop)`, workers do not exit immediately
   - They drain ALL remaining tasks from the channel via `for task := range p.tasks` (line 213)
   - Each task is fully processed before exit

3. **Logging in-flight tasks**
   - On timeout, log `queueSnapshot` with the count and details of tasks (lines 163-166)
   - Each task processed during drain is logged as "processing task from drain" (line 217)
   - At the end of drain, log `drainedCount` (line 237)

4. **Force kill after timeout**
   - If the drain timeout expires, call `p.cancel()` (line 168)
   - This cancels the context of all in-flight tasks
   - Then wait for `p.wg.Wait()` (line 169)
   - Remaining in-flight processTask() calls return quickly with a context cancelled error

**Correct flow:**

```text
close(p.stop) -> Workers drain remaining tasks -> Process -> Exit
                 | (if timeout expired)
              p.cancel() -> Force kill -> p.wg.Wait()
```

**Result:** Zero-downtime deployments on Railway

---

## 2. Fan-In + Fan-Out

**File:** `internal/service/rag_summary_service.go` -> `embedAndStoreChunks()` (lines 155-207)

**Current state:** Sequential writes to vector store.

**Exercise:**
- Fan-out: 5 workers write in parallel
- Fan-in: collect results and errors
- Do not lose data on partial failure

**Benefit:** 3-5x speedup for RAG indexing

---

## 3. Rate Limiter (time.Ticker + select)

**File:** `internal/service/embedding_service.go` -> `GenerateEmbeddings()` (lines 104-147)

**Current state:** No rate limiting — getting 429 errors under load.

**Exercise:**
- Limit: 50 RPS for OpenAI
- Burst: up to 100 requests
- Proper cancellation via context

**Benefit:** Protection from 429 errors, savings on retries

---

## 4. Priority Queue

**File:** `internal/worker/pool.go` -> `tasks chan *Task` (line 39)

**Current state:** `TaskPriority` enum exists but FIFO.

**Exercise:**
- Replace channel with `container/heap` priority queue
- High priority (delete) before Low (RAG processing)
- Thread-safe via mutex + sync.Cond

**Benefit:** Urgent tasks do not wait in queue

---

## 5. sync.Map + TTL Cache

**File:** `internal/service/embedding_cache.go` (whole file)

**Current state:** `sync.RWMutex` + map + background goroutine cleanup.

**Exercise:**
- Rewrite using `sync.Map`
- TTL via `time.AfterFunc` (no background goroutine)
- Export hit/miss metrics to Prometheus

**Benefit:** Less lock contention, simpler lifecycle

---

## 6. Parallel File Loading

**File:** `internal/handler/summary_handler.go` -> `ListSummaries()` (lines 78-103)

**Current state:** Sequential reads in a loop.

**Exercise:**
- 10 workers read files in parallel
- Semaphore to limit I/O
- Context cancellation

**Benefit:** 3-5x speedup with `include_content=true`

---

## 7. Parallel Map/Reduce

**File:** `internal/service/summary_service.go` -> `runSummaryGeneration()` (lines 393-557)

**Current state:** Sequential chunk processing.

**Exercise:**
- Map: parallel summary generation for chunks (up to 5)
- Reduce: tree-based merging of results
- Preserve order for context

**Benefit:** 4-8x speedup for long videos

---

## 8. Adaptive Semaphore

**File:** `internal/handler/subtitle_handler.go` -> `BulkFetchHandler()` (lines 247-310)

**Current state:** Fixed semaphore `maxConcurrency`.

**Exercise:**
- Start: 5, Min: 2, Max: 10
- Success: +1
- Error (429, timeout): /2

**Benefit:** Auto-adjustment to API load

---

## 9. Event Bus (Pub/Sub)

**New file:** `internal/service/event_bus.go`

**Current state:** Status via polling every 2 seconds.

**Exercise:**
- Topics: `subtitle.*`, `summary.*`, `rag.*`
- Thread-safe Subscribe/Unsubscribe
- Buffered channels for subscribers

**Benefit:** Real-time statuses (for WebSocket in the future)

---

## 10. Deadlock Examples

**New directory:** `internal/tests/concurrency/`

**Exercise:**
- 5+ deadlock examples with explanations
- Fixed versions
- Tests with `-race` flag

**Benefit:** Documentation of common mistakes

---

# Part 2: Slices & Maps

## Level 1 - Basic Operations

### 11. Slice Basics + Pre-allocation

**File:** `internal/service/rag_chunking_service.go` -> `extractSentences()` (line 378)

**Current state:** `var sentences []SubtitleLine` without pre-allocation.

**Exercise:**
- Create a slice with estimated capacity
- Show the difference in allocations via benchmark

**Benefit:** Fewer allocations during chunking

---

### 12. Slice from Array

**File:** `internal/storage/bm25_store.go` -> `Search()` (lines 110-150)

**Current state:** Returns a slice of results.

**Exercise:**
- Show aliasing with subslice
- Explain when `copy()` is needed

**Benefit:** Understanding memory model

---

### 13. Subslice with copy

**File:** `internal/service/reranking_service.go` -> lines 205-207

**Current state:** `rerankedCandidates = rerankedCandidates[:s.config.TopK]`

**Exercise:**
- Check whether copy is needed to avoid memory leak
- Benchmark with a large slice

**Benefit:** Avoid memory leak

---

### 14. Make with capacity

**File:** `internal/service/reranking_service.go` -> `rerankWithLLM()` (line 192)

**Current state:** `filtered := make([]*RerankCandidate, 0)` — no capacity.

**Exercise:**
- Add capacity = len(candidates)
- Benchmark the difference

**Benefit:** Optimization of filtering loop

---

### 15. Nil slice vs Empty slice

**File:** `internal/handler/list_handler.go` -> `scanSubtitleFiles()` (line 60)

**Exercise:**
- `var files []string` — this is a nil slice
- Show the difference from `[]string{}`
- When to use which

**Benefit:** Correct initialization

---

## Level 2 - Manipulations

### 16. Append with growth

**File:** `internal/handler/list_handler.go` -> `scanSubtitleFiles()`

**Current state:** Append in filepath.Walk without pre-allocation.

**Exercise:**
- Replace with `filepath.Glob()` or pre-allocate
- Show capacity growth

**Benefit:** File listing optimization

---

### 17. Copy for independence

**File:** `internal/service/hybrid_search_service.go` -> `reciprocalRankFusion()` (lines 208-260)

**Exercise:**
- Where copy is needed to avoid side effects
- Show mutation through alias

**Benefit:** Data safety

---

### 18. Delete element

**File:** Create helper in `internal/utils/slice_utils.go`

**Exercise:**
- `DeleteAt[T any](s []T, i int) []T`
- With and without order preservation
- Benchmark both variants

**Benefit:** Reusable utility

---

### 19. Delete with order preservation

**File:** `internal/worker/pool.go` -> removing tasks from queue

**Exercise:**
- Implement task deletion by ID
- Preserve priority of remaining tasks

**Benefit:** Cancel task functionality

---

### 20. Insert element

**File:** `internal/utils/slice_utils.go`

**Exercise:**
- `InsertAt[T any](s []T, i int, v T) []T`
- Explain why append+copy is needed

**Benefit:** Reusable utility

---

### 21. Reverse slice

**File:** `internal/service/summary_service.go` — reverse chunks for context

**Exercise:**
- In-place reverse
- Show swap pattern

**Benefit:** Processing chunks in reverse order

---

### 22. Deduplicate

**File:** `internal/storage/bm25_store.go` -> `Index()` (lines 94-99)

**Current state:** Already implemented via `seen map[string]bool`.

**Exercise:**
- Study the pattern
- Apply in `rag_chunking_service.go` for deduplicating sentences

**Benefit:** Remove duplicates in chunks

---

### 23. Filter slice

**File:** `internal/service/reranking_service.go` -> lines 193-200

**Current state:** Filter by MinScore.

**Exercise:**
- Create generic `Filter[T any](s []T, fn func(T) bool) []T`
- With pre-allocation

**Benefit:** Reusable filter

---

## Level 3 - Basic Maps

### 24. Basic Map CRUD

**File:** `internal/service/status_service.go` -> `subtitleStatuses` map

**Exercise:**
- Study the Get/Set/Delete pattern
- Understand why a copy of the struct is returned

**Benefit:** Thread-safe map access

---

### 25. Ok Idiom

**File:** `internal/service/hybrid_search_service.go` -> `reciprocalRankFusion()` (line 218)

**Current state:** `if existing, ok := scores[result.ID]; ok`

**Exercise:**
- Study the pattern
- Show the difference from direct access

**Benefit:** Safe map access

---

### 26. Nil Map trap

**File:** `internal/tests/concurrency/nil_map_test.go` (create)

**Exercise:**
- Show panic when writing to a nil map
- Show that reading returns the zero value

**Benefit:** Documentation of the trap

---

### 27. Delete from Map

**File:** `internal/service/embedding_cache.go` -> TTL deletion

**Exercise:**
- `delete(m, key)` in time.AfterFunc
- Show that delete is nil-safe

**Benefit:** TTL cache implementation

---

### 28. Range Map (order not guaranteed)

**File:** `internal/tests/concurrency/map_order_test.go` (create)

**Exercise:**
- Show that iteration order is different each time
- How to get sorted keys

**Benefit:** Documentation of behavior

---

### 29. Map as Set

**File:** `internal/storage/bm25_store.go` -> `seen := make(map[string]bool)`

**Current state:** Uses `bool`.

**Exercise:**
- Rewrite using `map[string]struct{}`
- Show memory savings

**Benefit:** Memory optimization

---

## Level 4 - Nested Structures

### 30. Map of Slices

**File:** `internal/service/hybrid_search_service.go` -> grouping results by subtitle_id

**Exercise:**
- `map[int64][]*HybridSearchResult`
- Show nested slice initialization

**Benefit:** Result grouping

---

### 31. Nested Maps

**File:** `internal/handler/bulk_handler.go` -> error grouping

**Exercise:**
- `map[string]map[string]int` for error stats by URL and type
- Show double initialization

**Benefit:** Bulk operation statistics

---

### 32. Zero Value Trap

**File:** `internal/tests/concurrency/zero_value_test.go` (create)

**Exercise:**
- `m["nonexistent"]` returns zero value
- How to distinguish "value is 0" from "key does not exist"

**Benefit:** Documentation of behavior

---

## Level 5 - Concurrency with Maps

### 33. Concurrent Map Write (fatal error)

**File:** `internal/tests/concurrency/concurrent_map_test.go` (create)

**Exercise:**
- Show `fatal error: concurrent map writes`
- Reproduce with `-race`

**Benefit:** Documentation of the problem

---

### 34. sync.Map usage

**File:** `internal/middleware/ratelimit.go` -> `limiters map[string]*rate.Limiter`

**Current state:** Regular map + mutex.

**Exercise:**
- Rewrite using `sync.Map`
- Compare performance

**Benefit:** Less contention on rate limiter

---

### 35. Map Growth (does not shrink)

**File:** `internal/tests/concurrency/map_growth_test.go` (create)

**Exercise:**
- Add 10000 elements, delete 9000
- Show that capacity does not decrease
- How to "shrink" a map

**Benefit:** Understanding memory behavior

---

## Level 6 - Edge Cases

### 36. Pointer Trap (slice of structs)

**File:** `internal/service/contextual_enrichment_service.go` -> `EnrichChunks()` (lines 93-121)

**Current state:** `enrichedChunks[idx] = enriched` — direct assignment.

**Exercise:**
- Show the difference between value and pointer in a slice
- When does mutation affect the original

**Benefit:** Understanding memory model

---

### 37. Slice Alias

**File:** `internal/service/contextual_enrichment_service.go` -> `truncateDocument()` (line 272)

**Current state:** `words[:firstPart]` — subslice.

**Exercise:**
- Show aliasing
- When copy is needed

**Benefit:** Data safety

---

### 38. Append Gotcha (new underlying array)

**File:** `internal/tests/concurrency/append_gotcha_test.go` (create)

**Exercise:**
- `append` may create a new array
- Show when alias breaks

**Benefit:** Documentation of behavior

---

### 39. Map Key (only comparable types)

**File:** `internal/tests/concurrency/map_key_test.go` (create)

**Exercise:**
- `map[[2]int]string` works
- `map[[]int]string` — compile error
- Why a struct with a slice cannot be a key

**Benefit:** Understanding constraints

---

### 40. Struct as Map Key

**File:** `internal/service/embedding_cache.go` -> cache key

**Current state:** SHA256 hash of text.

**Exercise:**
- Show an alternative: struct key
- `type CacheKey struct { Text string; Model string }`

**Benefit:** Type-safe cache keys

---

## Level 7 - Performance

### 41. Slice Memory Leak

**File:** `internal/service/reranking_service.go` -> TopK slice (lines 205-207)

**Exercise:**
- A subslice of a large array keeps the entire array in memory
- Show how copy() solves the problem

**Benefit:** Avoid memory leak

---

### 42. Copy vs Reuse benchmark

**File:** `internal/tests/benchmarks/slice_benchmark_test.go` (create)

**Exercise:**
- Benchmark `copy()` vs `append()` vs reuse
- Show allocations

**Benefit:** Choosing the optimal approach

---

### 43. Escape Analysis

**File:** `internal/tests/benchmarks/escape_test.go` (create)

**Exercise:**
- `go build -gcflags="-m"` to show what goes to the heap
- Slice return vs array return

**Benefit:** Understanding allocations

---

### 44. Benchmark Map vs Slice lookup

**File:** `internal/tests/benchmarks/lookup_benchmark_test.go` (create)

**Exercise:**
- At what N is a map faster than a slice
- Show O(1) vs O(n)

**Benefit:** Choosing data structure

---

### 45. sync.Pool for slices

**File:** `internal/service/rag_chunking_service.go` -> buffer reuse

**Exercise:**
- `sync.Pool` for reusing `[]SubtitleLine`
- Show reduction in allocations

**Benefit:** Chunking optimization

---

# Part 3: Go Concurrency - Full Set

## Level 1 - Basic Constructs

### 46. Goroutines and Closures

**File:** `internal/tests/concurrency/closure_test.go` (create)

**Exercise:**
- Bug: all goroutines print the same value
- Fix: pass as parameter

**Benefit:** Documentation of a common mistake

---

### 47. Unbuffered Channel

**File:** `internal/service/chat_service.go` -> `ChatStream()` (lines 290-350)

**Current state:** Uses unbuffered channel for streaming.

**Exercise:**
- Study the producer-consumer pattern
- Show blocking

**Benefit:** Understanding channels

---

### 48. Buffered Channel

**File:** `internal/worker/pool.go` -> `tasks chan *Task`

**Current state:** `make(chan *Task, workers*DefaultTaskBufferMultiplier)`

**Exercise:**
- Study the sizing strategy
- When a buffer helps and when it does not

**Benefit:** Correct buffer size selection

---

### 49. Deadlock on empty channel

**File:** `internal/tests/concurrency/channel_deadlock_test.go` (create)

**Exercise:**
- `ch := make(chan int); <-ch` — deadlock
- Show with timeout

**Benefit:** Documentation of the trap

---

### 50. Select with multiple channels

**File:** `internal/service/openai_provider.go` -> `GenerateCompletionStream()` (lines 135-170)

**Current state:** Select between ctx.Done() and stream.Recv().

**Exercise:**
- Study the pattern
- Add timeout case

**Benefit:** Understanding select

---

## Level 2 - Fan-In / Fan-Out

### 51. Fan-In

**File:** `internal/service/hybrid_search_service.go` -> `Search()` (lines 130-195)

**Exercise:**
- Merge semantic + BM25 results into a single channel
- Show the merge pattern

**Benefit:** Parallel search

---

### 52. Fan-Out

**File:** `internal/service/contextual_enrichment_service.go` -> `EnrichChunks()` (lines 93-121)

**Current state:** Already implemented with semaphore.

**Exercise:**
- Study the pattern
- Understand the role of semaphore

**Benefit:** Understanding fan-out

---

### 53. Worker Pool

**File:** `internal/worker/pool.go` (whole file)

**Exercise:**
- Study the full implementation
- Understand lifecycle: Start -> Submit -> Process -> Stop

**Benefit:** Reference implementation

---

### 54. WaitGroup

**File:** `internal/service/contextual_enrichment_service.go` -> line 95

**Current state:** `var wg sync.WaitGroup`

**Exercise:**
- Study the Add/Done/Wait pattern
- Show common mistakes

**Benefit:** Correct usage

---

### 55. Graceful Shutdown

**File:** `internal/worker/pool.go` -> `GracefulStop()` (lines 165-181)

**Exercise:**
- Study the sequence: close(stop) -> cancel() -> wg.Wait()
- Why order matters

**Benefit:** Understanding shutdown sequence

---

## Level 3 - Advanced Patterns

### 56. Tee (duplication)

**File:** `internal/service/event_bus.go` (create)

**Exercise:**
- Each event is sent to multiple subscribers
- Non-blocking send with select + default

**Benefit:** Event distribution

---

### 57. Broadcast

**File:** `internal/service/event_bus.go` -> Broadcast()

**Exercise:**
- All subscribers receive all messages
- Handling slow consumers

**Benefit:** Pub/Sub implementation

---

### 58. Ping-Pong

**File:** `internal/tests/concurrency/pingpong_test.go` (create)

**Exercise:**
- Two goroutines exchange messages through channels
- Count round-trips

**Benefit:** Understanding channel communication

---

### 59. Pipeline

**File:** `internal/service/summary_service.go` -> `runSummaryGeneration()`

**Exercise:**
- Stage 1: Chunking -> Stage 2: Summarize -> Stage 3: Reduce
- Each stage is a goroutine with a channel

**Benefit:** Structured concurrency

---

### 60. Debounce

**File:** `internal/handler/summary_handler.go` -> `CreateSummary()` (lines 227-290)

**Current state:** No debounce — duplicates are created.

**Exercise:**
- Debounce 500ms for identical (subtitleID, templateID, language)
- Use timer.Reset()

**Benefit:** Avoid duplicates

---

### 61. Batch with timeout

**File:** `internal/service/embedding_service.go` -> `GenerateEmbeddings()`

**Exercise:**
- Collect embeddings into a batch (max 100)
- Flush on timeout (5 sec) even if batch is not full

**Benefit:** API call optimization

---

### 62. Rate Limiter (time.Ticker)

**File:** `internal/service/rate_limiter.go` (create)

**Exercise:**
- `time.Ticker` for token generation
- Buffered channel for burst

**Benefit:** Reusable rate limiter

---

### 63. Backpressure

**File:** `internal/worker/pool.go` -> `SubmitTask()`

**Exercise:**
- Return error if queue > 80% capacity
- HTTP 503 in handler

**Benefit:** Protection against overload

---

### 64. Dynamic Fan-In (reflect.Select)

**File:** `internal/service/event_bus.go` -> dynamic subscribers

**Exercise:**
- Subscribers are added/removed at runtime
- `reflect.Select` for dynamic channel set

**Benefit:** Flexible event handling

---

### 65. Drop if Full

**File:** `internal/service/event_bus.go` -> Publish()

**Exercise:**
- `select { case ch <- event: default: log.Warn("dropped") }`
- Metric for dropped events

**Benefit:** Non-blocking publish

---

## Level 4 - Context and Timing

### 66. Timeout

**File:** `internal/service/summary_service.go` -> `GenerateSummaryWithTemplate()` (lines 291-392)

**Current state:** No timeout.

**Exercise:**
- Add `context.WithTimeout(ctx, 10*time.Minute)`
- Propagate to child operations

**Benefit:** Do not hang on long operations

---

### 67. Context Cancel

**File:** `internal/service/rag_summary_service.go` -> `ProcessSubtitleForRAG()` (lines 80-151)

**Current state:** No ctx.Done() check.

**Exercise:**
- Check ctx.Done() between stages
- Early return on cancellation

**Benefit:** Responsive cancellation

---

### 68. Graceful Drain

**File:** `internal/worker/pool.go` -> worker loop

**Exercise:**
- After close(tasks), drain remaining tasks
- `for task := range tasks { process(task) }`

**Benefit:** Do not lose tasks on shutdown

---

### 69. One-shot Channel

**File:** `internal/worker/pool.go` -> `stop chan struct{}`

**Current state:** `close(p.stop)` as broadcast signal.

**Exercise:**
- Study the pattern
- Why close() and not send?

**Benefit:** Broadcast signaling

---

### 70. Load Balancer

**File:** `internal/service/provider_factory.go` -> provider selection

**Current state:** Always one provider.

**Exercise:**
- Round-robin between providers
- Least-loaded selection

**Benefit:** Load distribution

---

## Level 5 - Edge Cases

### 71. Double Close Panic

**File:** `internal/tests/concurrency/double_close_test.go` (create)

**Exercise:**
- Show panic on double close
- Pattern: sync.Once for close

**Benefit:** Documentation of the trap

---

### 72. Read Closed Channel

**File:** `internal/tests/concurrency/closed_channel_test.go` (create)

**Exercise:**
- `v, ok := <-ch` after close
- ok=false, v=zero value

**Benefit:** Understanding closed channel behavior

---

### 73. Leak Detector

**File:** `internal/tests/concurrency/leak_test.go` (create)

**Exercise:**
- `runtime.NumGoroutine()` before and after
- Find leaking goroutine

**Benefit:** Debugging goroutine leaks

---

### 74. Buffered vs Unbuffered benchmark

**File:** `internal/tests/benchmarks/channel_benchmark_test.go` (create)

**Exercise:**
- Benchmark different buffer sizes
- Show tradeoffs

**Benefit:** Buffer size selection

---

### 75. Dynamic Worker Scaling

**File:** `internal/worker/pool.go` -> AddWorker/RemoveWorker

**Current state:** Fixed number of workers.

**Exercise:**
- Add workers if queue > threshold
- Remove workers if idle > timeout

**Benefit:** Adaptive worker pool

---

## Level 6 - Combined Cases

### 76. MapReduce Pattern

**File:** `internal/service/summary_service.go` -> chunk summarization

**Exercise:**
- Map: parallel chunk -> summary
- Reduce: combine summaries
- Error aggregation

**Benefit:** Parallel processing

---

### 77. Backpressure with Context

**File:** `internal/service/event_bus.go` -> slow subscriber handling

**Exercise:**
- Detect slow subscriber
- Cancel their subscription

**Benefit:** Protection from slow consumers

---

### 78. Priority Queue with channels

**File:** `internal/worker/priority_queue.go` (create)

**Exercise:**
- Priority emulation via multiple channels
- High/Normal/Low channels + select

**Benefit:** Alternative to heap

---

### 79. Retry Pattern

**File:** `internal/service/rag_summary_service.go` -> `vectorStore.BatchUpsert()`

**Current state:** No retry.

**Exercise:**
- Wrap in retry with exponential backoff
- Max 3 attempts

**Benefit:** Resilient vector store operations

---

### 80. Split/Merge

**File:** `internal/service/summary_service.go` -> parallel chunk processing

**Exercise:**
- Split: chunks -> N workers
- Merge: results -> ordered slice

**Benefit:** Ordered parallel processing

---

## Level 7 - Production Patterns

### 81. Fan-In with WaitGroup

**File:** `internal/service/hybrid_search_service.go` -> parallel search

**Exercise:**
- Fan-in semantic + BM25 results
- Correctly close the output channel

**Benefit:** Clean fan-in pattern

---

### 82. HTTP Worker with Shutdown

**File:** `cmd/server/main.go` -> graceful HTTP shutdown

**Exercise:**
- Study server.Shutdown()
- Connect with worker pool shutdown

**Benefit:** Full graceful shutdown

---

### 83. Long-Lived Ticker

**File:** `internal/storage/cache.go` -> cleanup ticker

**Current state:** `time.NewTicker(cleanupInterval)`

**Exercise:**
- Study the pattern
- Correct Stop() on shutdown

**Benefit:** Background tasks

---

### 84. Signal Handling

**File:** `cmd/server/main.go` -> os.Signal handling

**Exercise:**
- `signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)`
- Trigger graceful shutdown

**Benefit:** Production deployment

---

### 85. Observability

**File:** `internal/service/embedding_cache.go` -> export metrics

**Current state:** `Stats()` returns a struct but does not export to Prometheus.

**Exercise:**
- Export hits/misses as Counter
- Add cache_size Gauge

**Benefit:** Production monitoring

---

# Part 4: Go Fundamentals (Interview)

## Level 1 - Interfaces

### 86. Interface definition & implementation

**File:** `internal/service/interfaces.go` (whole file)

**Current state:** Interfaces defined for all services.

**Exercise:**
- Study implicit interface implementation
- Show that a struct satisfies an interface without `implements`
- Explain duck typing

**Benefit:** Understanding Go interfaces

---

### 87. Empty interface (any)

**File:** `internal/storage/bm25_store.go` -> `Metadata map[string]interface{}`

**Exercise:**
- When to use `interface{}` / `any`
- Type assertion: `v.(string)`
- Type switch for handling different types

**Benefit:** Working with generic data

---

### 88. Interface composition

**File:** `internal/service/interfaces.go` -> create a composed interface

**Exercise:**
- Combine several interfaces into one
- `type ReadWriter interface { Reader; Writer }`
- Show embedded interfaces

**Benefit:** Composable design

---

### 89. Interface nil trap

**File:** `internal/tests/fundamentals/interface_nil_test.go` (create)

**Exercise:**
- `var i interface{} = (*MyStruct)(nil)` — i != nil!
- Show when this breaks code
- Correct nil check

**Benefit:** Avoid a common mistake

---

### 90. Type assertion vs type switch

**File:** `internal/handler/error_handler.go` -> error handling

**Exercise:**
- `err.(CustomError)` — panics if wrong type
- `err, ok := err.(CustomError)` — safe version
- Type switch for different error types

**Benefit:** Safe type handling

---

## Level 2 - Error Handling

### 91. Custom errors

**File:** `internal/errors/errors.go` (create or extend)

**Exercise:**
- Create `type AppError struct { Code int; Message string; Cause error }`
- Implement `Error() string`
- Implement `Unwrap() error`

**Benefit:** Structured error handling

---

### 92. Error wrapping (Go 1.13+)

**File:** `internal/service/summary_service.go` -> error handling

**Current state:** `fmt.Errorf("failed: %v", err)` — loses the chain.

**Exercise:**
- Use `fmt.Errorf("failed: %w", err)`
- `errors.Is(err, target)` for checking
- `errors.As(err, &target)` for extracting

**Benefit:** Error chain preservation

---

### 93. Sentinel errors

**File:** `internal/errors/errors.go`

**Exercise:**
- `var ErrNotFound = errors.New("not found")`
- When to use sentinel vs custom errors
- Check via `errors.Is()`

**Benefit:** Standard error patterns

---

### 94. panic/recover

**File:** `internal/middleware/recovery.go` (study)

**Current state:** Recovery middleware catches panics.

**Exercise:**
- Study how `recover()` works in defer
- When panic is acceptable (programming error)
- When to return error (expected failure)

**Benefit:** Graceful error handling

---

### 95. Error handling best practices

**File:** `internal/service/rag_summary_service.go` -> whole file

**Exercise:**
- Find places where errors are ignored
- Add proper error handling
- Wrap errors with context

**Benefit:** Production-ready code

---

## Level 3 - Structs & Memory

### 96. Struct embedding (composition)

**File:** `internal/model/summary.go` -> struct definitions

**Exercise:**
- Show embedding vs field
- Promoted methods
- Shadowing when embedding

**Benefit:** Go-style inheritance

---

### 97. Pointer vs Value receiver

**File:** `internal/service/status_service.go` -> methods

**Exercise:**
- When `func (s *Service)` vs `func (s Service)`
- Mutating the receiver
- Interface satisfaction rules

**Benefit:** Correct receiver selection

---

### 98. Pointer vs Value parameter

**File:** `internal/service/chat_service.go` -> function params

**Exercise:**
- When to pass a pointer, when a value
- Size threshold (~64 bytes)
- Mutation intent

**Benefit:** Performance & clarity

---

### 99. Stack vs Heap allocation

**File:** `internal/tests/benchmarks/allocation_test.go` (create)

**Exercise:**
- `go build -gcflags="-m"` — escape analysis
- When a variable goes to the heap
- How to minimize heap allocations

**Benefit:** Performance optimization

---

### 100. Struct alignment & padding

**File:** `internal/model/chunk.go` -> struct order

**Exercise:**
- Field order affects struct size
- `unsafe.Sizeof()` for verification
- Optimal field ordering

**Benefit:** Memory efficiency

---

## Level 4 - defer, panic, recover

### 101. defer ordering (LIFO)

**File:** `internal/storage/cache.go` -> cleanup

**Exercise:**
- defer executes in reverse order
- Show stack behavior
- Arguments are evaluated immediately

**Benefit:** Correct defer usage

---

### 102. defer in loop

**File:** `internal/repository/chunk_repository.go` -> CreateBatch()

**Exercise:**
- defer in a loop — memory accumulates
- How to avoid: anonymous function
- Or explicit close

**Benefit:** Avoid memory leak

---

### 103. defer with named return

**File:** `internal/tests/fundamentals/defer_return_test.go` (create)

**Exercise:**
- defer can modify named return
- Show the pattern for cleanup with error

**Benefit:** Advanced defer usage

---

### 104. recover must be in defer

**File:** `internal/tests/fundamentals/recover_test.go` (create)

**Exercise:**
- `recover()` only works inside a deferred function
- Direct call returns nil
- Show the correct pattern

**Benefit:** Correct panic handling

---

### 105. panic propagation

**File:** `internal/tests/fundamentals/panic_test.go` (create)

**Exercise:**
- panic propagates up the call stack
- defer executes during unwind
- recover stops propagation

**Benefit:** Understanding panic flow

---

## Level 5 - Generics (Go 1.18+)

### 106. Generic function

**File:** `internal/utils/slice_utils.go` -> generic helpers

**Exercise:**
- `func Filter[T any](s []T, fn func(T) bool) []T`
- `func Map[T, R any](s []T, fn func(T) R) []R`
- Type inference on call

**Benefit:** Reusable utilities

---

### 107. Generic type constraints

**File:** `internal/utils/math_utils.go` (create)

**Exercise:**
- `constraints.Ordered` for comparison
- `comparable` for map keys
- Custom constraint interfaces

**Benefit:** Type-safe generics

---

### 108. Generic struct

**File:** `internal/utils/result.go` (create)

**Exercise:**
- `type Result[T any] struct { Value T; Error error }`
- Methods on generic types
- When generics vs interface{}

**Benefit:** Type-safe containers

---

### 109. Type parameter lists

**File:** `internal/utils/pair.go` (create)

**Exercise:**
- `type Pair[K comparable, V any] struct { Key K; Value V }`
- Multiple type parameters
- Constraint combinations

**Benefit:** Advanced generics

---

### 110. Generic interface

**File:** `internal/service/interfaces.go` -> generic repository

**Exercise:**
- `type Repository[T any] interface { Get(id int64) (T, error) }`
- Implementation for different types

**Benefit:** Generic abstractions

---

## Level 6 - Standard Library

### 111. io.Reader / io.Writer

**File:** `internal/handler/sse_handler.go` -> streaming

**Current state:** Uses `http.Flusher`.

**Exercise:**
- Study the io.Reader/Writer interfaces
- Show composability (io.TeeReader, io.MultiWriter)
- Buffered vs unbuffered

**Benefit:** Streaming patterns

---

### 112. encoding/json

**File:** `internal/model/chat.go` -> JSON tags

**Current state:** Has json tags.

**Exercise:**
- `omitempty` behavior
- Custom Marshal/Unmarshal
- `json.RawMessage` for delayed parsing

**Benefit:** JSON handling

---

### 113. time package

**File:** `internal/service/embedding_cache.go` -> TTL logic

**Exercise:**
- `time.Duration` vs `time.Time`
- `time.After` vs `time.NewTimer` (memory leak!)
- Timezone handling

**Benefit:** Correct time handling

---

### 114. strings vs bytes

**File:** `internal/service/rag_chunking_service.go` -> text processing

**Exercise:**
- When to use `strings.Builder` vs `bytes.Buffer`
- String immutability
- Conversion cost `string([]byte)`

**Benefit:** Efficient string handling

---

### 115. sort package

**File:** `internal/service/reranking_service.go` -> sorting results

**Exercise:**
- `sort.Slice()` with custom less function
- `sort.Interface` implementation
- When stable sort is needed

**Benefit:** Sorting patterns

---

## Level 7 - HTTP & Networking

### 116. http.Handler interface

**File:** `internal/handler/base_handler.go` (if exists) or any handler

**Exercise:**
- `type Handler interface { ServeHTTP(w, r) }`
- HandlerFunc adapter
- Middleware as Handler wrapper

**Benefit:** HTTP fundamentals

---

### 117. HTTP Middleware pattern

**File:** `internal/middleware/auth.go` (study)

**Exercise:**
- Middleware signature: `func(next http.Handler) http.Handler`
- Chaining middleware
- Request/Response modification

**Benefit:** Middleware design

---

### 118. HTTP Client best practices

**File:** `internal/service/openai_provider.go` -> HTTP calls

**Exercise:**
- Reuse `http.Client` (connection pooling)
- Set timeouts (Timeout, IdleConnTimeout)
- Context for cancellation

**Benefit:** Production HTTP clients

---

### 119. Request context

**File:** `internal/handler/chat_handler.go` -> `r.Context()`

**Exercise:**
- Request context lifecycle
- Values in context (user ID, request ID)
- Cancellation on client disconnect

**Benefit:** Context propagation

---

### 120. Response streaming

**File:** `internal/handler/chat_handler.go` -> `HandleChatStream()`

**Current state:** SSE streaming.

**Exercise:**
- Study SSE implementation
- http.Flusher interface
- Chunked transfer encoding

**Benefit:** Streaming responses

---

## Level 8 - Testing

### 121. Table-driven tests

**File:** `internal/service/ai_retry_test.go` (study or create)

**Exercise:**
- `tests := []struct { name string; input; want }{ ... }`
- `t.Run(tt.name, func(t *testing.T) { ... })`
- Subtests for readability

**Benefit:** Test organization

---

### 122. t.Parallel()

**File:** `internal/tests/benchmarks/*_test.go`

**Exercise:**
- `t.Parallel()` for parallel execution
- When safe to use
- Shared state issues

**Benefit:** Faster test runs

---

### 123. Mocking with interfaces

**File:** `internal/mocks/` (study)

**Current state:** Mock files exist.

**Exercise:**
- Study mockery generated mocks
- Manual mock implementation
- When mock vs fake vs stub

**Benefit:** Testable design

---

### 124. Test fixtures

**File:** `internal/tests/testdata/` (create if missing)

**Exercise:**
- Loading test data from files
- `testdata/` directory convention
- Golden files for output comparison

**Benefit:** Test data management

---

### 125. Benchmarks

**File:** `internal/tests/benchmarks/slice_benchmark_test.go`

**Exercise:**
- `func BenchmarkX(b *testing.B) { for i := 0; i < b.N; i++ { ... } }`
- `b.ReportAllocs()` for memory
- `go test -bench=. -benchmem`

**Benefit:** Performance testing

---

## Level 9 - Database

### 126. database/sql basics

**File:** `internal/repository/subtitle_repository.go` (study)

**Exercise:**
- Connection pool management
- `Query` vs `QueryRow` vs `Exec`
- Row scanning

**Benefit:** SQL fundamentals

---

### 127. Prepared statements

**File:** `internal/repository/chunk_repository.go` -> `CreateBatch()`

**Current state:** Uses prepared statement.

**Exercise:**
- Study the pattern
- When to prepare vs inline
- SQL injection prevention

**Benefit:** Secure & efficient SQL

---

### 128. Transactions

**File:** `internal/repository/chunk_repository.go` -> `CreateBatch()`

**Current state:** Uses transaction.

**Exercise:**
- `tx.Begin()`, `tx.Commit()`, `tx.Rollback()`
- defer rollback pattern
- Isolation levels

**Benefit:** Data consistency

---

### 129. Context in database calls

**File:** `internal/repository/` -> all methods

**Exercise:**
- `QueryContext`, `ExecContext` vs `Query`, `Exec`
- Timeout propagation
- Cancellation handling

**Benefit:** Responsive queries

---

### 130. Connection pool tuning

**File:** `internal/db/connection.go` or `cmd/server/main.go`

**Exercise:**
- `SetMaxOpenConns()`, `SetMaxIdleConns()`
- `SetConnMaxLifetime()`, `SetConnMaxIdleTime()`
- Monitoring pool stats

**Benefit:** Production database config

---

## Level 10 - Design Patterns

### 131. Functional Options

**File:** `internal/worker/pool.go` -> `NewPool()`

**Current state:** Takes fixed parameters.

**Exercise:**
- `type Option func(*Pool)`
- `WithWorkers(n int) Option`
- `WithLogger(l *zap.Logger) Option`

**Benefit:** Flexible constructors

---

### 132. Builder pattern

**File:** `internal/service/summary_service.go` -> request building

**Exercise:**
- `type RequestBuilder struct { ... }`
- Method chaining: `b.WithModel("gpt-4").WithTemp(0.7).Build()`
- Validation in Build()

**Benefit:** Complex object construction

---

### 133. Factory pattern

**File:** `internal/service/provider_factory.go` (study)

**Current state:** Factory for AI providers.

**Exercise:**
- Study the pattern
- When factory vs constructor
- Registry pattern variant

**Benefit:** Polymorphic creation

---

### 134. Singleton (sync.Once)

**File:** `internal/logger/logger.go` or config loading

**Exercise:**
- `var once sync.Once; var instance *T`
- Thread-safe initialization
- When singleton is acceptable

**Benefit:** Safe lazy initialization

---

### 135. Dependency Injection

**File:** `internal/app/app.go` -> service initialization

**Current state:** Manual DI in constructors.

**Exercise:**
- Study the current approach
- Constructor injection vs setter injection
- Interface-based dependencies

**Benefit:** Testable architecture

---

# Part 5: Runtime, GC, Profiling & Advanced (136-165)

## Level 11 - Go Runtime & Scheduler

### 136. GMP Model

**File:** `internal/worker/pool.go` (study in context)

**Exercise:**
- G (goroutine), M (OS thread), P (processor)
- How goroutines are distributed across threads
- Work stealing between P
- Draw a GMP diagram

**Benefit:** Understanding how Go executes code

---

### 137. GOMAXPROCS

**File:** `cmd/server/main.go` (add)

**Current state:** Uses default (number of CPUs).

**Exercise:**
- `runtime.GOMAXPROCS(n)` — when to change
- `runtime.NumCPU()` vs `runtime.GOMAXPROCS(0)`
- Experiment: how it affects the worker pool

**Benefit:** Tuning for containers (Docker CPU limits)

---

### 138. runtime.Gosched()

**File:** `internal/worker/pool.go` -> tight loops

**Exercise:**
- When `runtime.Gosched()` is needed
- Preemptive vs cooperative scheduling (before Go 1.14 vs after)
- Experiment: busy loop without Gosched

**Benefit:** Avoid CPU starvation

---

### 139. runtime.LockOSThread()

**File:** `internal/tests/concurrency/` (create example)

**Exercise:**
- When `LockOSThread()` is needed (CGO, GUI, thread-local storage)
- `UnlockOSThread()`
- Why this is an anti-pattern in most cases

**Benefit:** Integration with C libraries

---

### 140. Stack growth

**File:** (theoretical exercise)

**Exercise:**
- Initial size of a goroutine stack (2KB)
- How the stack grows (contiguous stacks)
- Stack vs heap allocation
- `go build -gcflags="-m"` — escape analysis

**Benefit:** Understanding memory model

---

## Level 12 - Garbage Collection

### 141. How GC works

**File:** (theoretical exercise)

**Exercise:**
- Tri-color mark-and-sweep algorithm
- Write barrier
- STW (Stop-The-World) phases
- Concurrent GC

**Benefit:** Answer to a common interview question

---

### 142. GOGC tuning

**File:** `cmd/server/main.go` or environment

**Exercise:**
- `GOGC=100` (default) — what it means
- `GOGC=off` — when to use
- `debug.SetGCPercent()`
- Trade-off: memory vs CPU

**Benefit:** Production tuning

---

### 143. GOMEMLIMIT (Go 1.19+)

**File:** Docker/Kubernetes deployment

**Exercise:**
- Soft memory limit
- How it interacts with GOGC
- `debug.SetMemoryLimit()`
- When to use in containers

**Benefit:** Avoid OOM in Kubernetes

---

### 144. runtime.GC() and runtime.ReadMemStats()

**File:** `internal/tests/benchmarks/` (add)

**Exercise:**
- Forced GC: `runtime.GC()`
- `runtime.ReadMemStats(&m)` — which metrics matter
- HeapAlloc, HeapSys, NumGC, PauseTotalNs
- Add to health endpoint

**Benefit:** Memory debugging

---

### 145. Reduce allocations

**File:** `internal/service/summary_service.go` -> hot paths

**Exercise:**
- `sync.Pool` for object reuse
- Pre-allocated slices
- `strings.Builder` vs `+` concatenation
- Escape analysis: `go build -gcflags="-m"`

**Benefit:** Less GC pressure

---

## Level 13 - Profiling & Debugging

### 146. pprof CPU profiling

**File:** `cmd/server/main.go` -> add pprof endpoint

**Exercise:**
- `import _ "net/http/pprof"`
- `go tool pprof http://localhost:8080/debug/pprof/profile`
- Read flame graph
- Find bottleneck in summarization

**Benefit:** Production debugging

---

### 147. pprof Memory profiling

**File:** `cmd/server/main.go`

**Exercise:**
- `/debug/pprof/heap`
- `go tool pprof -alloc_space` vs `-inuse_space`
- Find memory leak
- `-base` for comparing snapshots

**Benefit:** Memory leak detection

---

### 148. trace tool

**File:** `internal/tests/benchmarks/`

**Exercise:**
- `runtime/trace` package
- `go tool trace trace.out`
- Goroutine analysis
- Network blocking visualization

**Benefit:** Concurrency debugging

---

### 149. Race detector

**File:** `internal/worker/pool.go` -> test

**Exercise:**
- `go test -race ./...`
- `go build -race`
- Understand race detector output
- Fix found races

**Benefit:** Finding data races

---

### 150. Benchmarking best practices

**File:** `internal/tests/benchmarks/`

**Current state:** Benchmarks exist.

**Exercise:**
- `b.ResetTimer()` after setup
- `b.StopTimer()` / `b.StartTimer()`
- `b.ReportAllocs()`
- `-benchtime=5s`, `-count=10`
- `benchstat` for comparison

**Benefit:** Accurate measurements

---

## Level 14 - Reflection

### 151. reflect.TypeOf and reflect.ValueOf

**File:** `internal/utils/` (create reflect_utils.go)

**Exercise:**
- `reflect.TypeOf(x)` — get the type
- `reflect.ValueOf(x)` — get the value
- Kind vs Type
- When reflection is justified

**Benefit:** Dynamic type handling

---

### 152. Struct tags via reflection

**File:** `internal/model/` -> any model

**Exercise:**
- `field.Tag.Get("json")`
- How encoding/json works internally
- Custom struct tags
- Write a simple tag parser

**Benefit:** Understanding how ORM/JSON works

---

### 153. reflect.DeepEqual

**File:** `internal/tests/` -> tests

**Exercise:**
- When to use vs `==`
- Comparing slices, maps, structs
- Performance implications
- `cmp.Equal` from google/go-cmp as an alternative

**Benefit:** Testing complex structures

---

### 154. Dynamic method calls

**File:** `internal/service/provider_factory.go`

**Exercise:**
- `reflect.Value.MethodByName()`
- `reflect.Value.Call()`
- Plugin-style architecture
- Why this is usually a bad idea

**Benefit:** Understanding dynamic dispatch

---

### 155. reflect.MakeFunc

**File:** `internal/tests/concurrency/` (example)

**Exercise:**
- Creating functions at runtime
- Middleware/decorator via reflection
- Performance cost
- When code generation is better

**Benefit:** Advanced metaprogramming

---

## Level 15 - Build & Tooling

### 156. go mod

**File:** `backend/go.mod`

**Exercise:**
- `go mod init`, `go mod tidy`
- `go mod vendor`
- `replace` directive
- `go mod why`, `go mod graph`

**Benefit:** Dependency management

---

### 157. Build flags and ldflags

**File:** `justfile` -> build commands

**Exercise:**
- `-ldflags "-X main.version=1.0.0"`
- `-trimpath`
- `-tags` for conditional compilation
- `//go:build` constraints

**Benefit:** Release builds

---

### 158. Cross-compilation

**File:** `justfile` (add)

**Exercise:**
- `GOOS=linux GOARCH=amd64 go build`
- `GOOS=darwin GOARCH=arm64`
- CGO_ENABLED=0 for static binary
- Multi-platform Docker builds

**Benefit:** Cross-platform releases

---

### 159. go generate

**File:** `backend/internal/mocks/` (study)

**Current state:** Mockery generates mocks.

**Exercise:**
- `//go:generate mockery ...`
- Write your own generator
- `go generate ./...`
- When generate vs runtime

**Benefit:** Code generation

---

### 160. go:embed

**File:** `internal/prompts/` -> embed templates

**Exercise:**
- `//go:embed templates/*`
- `embed.FS` vs `embed.String`
- Embed into binary
- Use for prompt templates

**Benefit:** Self-contained binaries

---

## Level 16 - Language Nuances

### 161. init() functions

**File:** `internal/` -> find all init()

**Exercise:**
- Order of init() execution (by file, by package)
- Dependencies between packages
- Why init() is often an anti-pattern
- Alternatives: explicit initialization

**Benefit:** Understanding startup sequence

---

### 162. Closures and variable capture

**File:** `internal/worker/pool.go` -> goroutine loops

**Exercise:**
- Loop variable capture bug (before Go 1.22)
- `for i := range { go func() { use(i) }() }` — the problem
- Fix: `go func(i int) { use(i) }(i)`
- Go 1.22: LoopVar fix

**Benefit:** Avoid subtle bugs

---

### 163. Constants and iota

**File:** `internal/model/status.go` or `internal/worker/task.go`

**Exercise:**
- Typed vs untyped constants
- `iota` patterns: bitmasks, enum
- `const` at compile-time
- `stringer` for enum

**Benefit:** Clean constant definitions

---

### 164. Type aliases vs type definitions

**File:** `internal/model/`

**Exercise:**
- `type A = B` (alias) vs `type A B` (definition)
- Method sets: alias preserves, definition does not
- When to use alias (gradual refactoring)
- `byte` = `uint8`, `rune` = `int32`

**Benefit:** Type system understanding

---

### 165. Blank identifier and underscore import

**File:** Whole project

**Exercise:**
- `_` for ignoring values
- `import _ "pkg"` for side effects (init, drivers)
- `var _ Interface = (*Type)(nil)` — compile-time check
- Find all `_` in the project and explain them

**Benefit:** Idiomatic Go

---

# Part 6: Staff/Principal Level (166-220)

## Level 17 - System Design

### 166. CAP Theorem in Practice

**File:** (architectural exercise)

**Exercise:**
- Consistency, Availability, Partition tolerance
- CP vs AP systems — examples
- Eventual consistency — when acceptable
- How DownSum chooses trade-offs (SQLite = CP)

**Benefit:** Architectural decisions

---

### 167. Distributed consensus

**File:** (theoretical + practice)

**Exercise:**
- Raft algorithm (etcd, Consul)
- Paxos basics
- Leader election
- Implement simple leader election in Go

**Benefit:** Understanding distributed systems

---

### 168. Sharding strategies

**File:** `internal/repository/` (design doc)

**Exercise:**
- Hash-based vs range-based sharding
- Consistent hashing
- Resharding strategies
- Design sharding for the subtitles table

**Benefit:** Horizontal scaling

---

### 169. Event sourcing

**File:** `internal/service/` (design doc)

**Exercise:**
- Events as source of truth
- Event store design
- Projections and read models
- Design event sourcing for the summary workflow

**Benefit:** Audit trail, temporal queries

---

### 170. CQRS pattern

**File:** `internal/handler/` + `internal/repository/`

**Exercise:**
- Command Query Responsibility Segregation
- Separate read/write models
- Eventual consistency between them
- Where CQRS is useful in DownSum

**Benefit:** Scalable read/write separation

---

## Level 18 - Go Internals Deep Dive

### 171. Go compiler phases

**File:** (theoretical)

**Exercise:**
- Lexing -> Parsing -> Type checking -> SSA -> Machine code
- `go build -gcflags="-S"` — read assembly
- `go build -gcflags="-m -m"` — detailed escape analysis
- Inlining decisions: `-gcflags="-m"`

**Benefit:** Understanding optimizations

---

### 172. SSA (Static Single Assignment)

**File:** (theoretical)

**Exercise:**
- What is SSA form
- `GOSSAFUNC=funcname go build` — visualization
- SSA passes and optimizations
- How to write code that optimizes well

**Benefit:** Deep compiler understanding

---

### 173. Linker and symbol resolution

**File:** `justfile` -> build commands

**Exercise:**
- Static vs dynamic linking
- `go build -ldflags="-w -s"` — strip symbols
- `go tool nm` — symbol table
- Plugin system via `plugin` package

**Benefit:** Smaller binaries, plugins

---

### 174. Memory allocator internals

**File:** (theoretical)

**Exercise:**
- mcache, mcentral, mheap
- Size classes
- Tiny allocator (< 16 bytes)
- `runtime.MemStats` deep dive

**Benefit:** Memory optimization

---

### 175. Scheduler internals

**File:** (theoretical + experiment)

**Exercise:**
- Spinning vs parking
- System monitor (sysmon)
- Preemption signals (Go 1.14+)
- `GODEBUG=schedtrace=1000` — trace scheduler

**Benefit:** Debug scheduling issues

---

## Level 19 - Advanced Networking

### 176. TCP internals in Go

**File:** `internal/service/` (design doc)

**Exercise:**
- `net.TCPConn` internals
- Nagle's algorithm, TCP_NODELAY
- Keep-alive settings
- Connection states and debugging

**Benefit:** Low-latency networking

---

### 177. Connection pooling

**File:** `internal/service/embedding_service.go`

**Current state:** HTTP client with default transport.

**Exercise:**
- `http.Transport` settings
- `MaxIdleConns`, `MaxIdleConnsPerHost`
- `IdleConnTimeout`
- Connection reuse monitoring

**Benefit:** Efficient API calls

---

### 178. HTTP/2 and multiplexing

**File:** `cmd/server/main.go`

**Exercise:**
- HTTP/2 in Go (automatic for HTTPS)
- Stream multiplexing
- Server push
- `golang.org/x/net/http2` for HTTP/2 cleartext

**Benefit:** Modern HTTP

---

### 179. gRPC implementation

**File:** `internal/handler/` (new)

**Exercise:**
- Proto definitions
- Unary vs streaming RPCs
- Interceptors (middleware)
- gRPC-Gateway for REST compatibility

**Benefit:** High-performance RPC

---

### 180. WebSocket handling

**File:** `internal/handler/` (extend for real-time)

**Exercise:**
- `gorilla/websocket` or `nhooyr/websocket`
- Connection lifecycle
- Ping/pong heartbeats
- Scaling WebSockets (sticky sessions vs pub/sub)

**Benefit:** Real-time features

---

## Level 20 - Distributed Patterns

### 181. Circuit breaker

**File:** `internal/service/ai_retry.go` (extend)

**Current state:** Retry logic exists.

**Exercise:**
- States: Closed -> Open -> Half-Open
- `sony/gobreaker` or custom
- Metrics: failure rate, response time
- Per-endpoint circuit breakers

**Benefit:** Graceful degradation

---

### 182. Bulkhead pattern

**File:** `internal/worker/pool.go`

**Exercise:**
- Resource isolation between components
- Separate thread pools
- Semaphore-based bulkheads
- Prevent cascade failures

**Benefit:** Fault isolation

---

### 183. Saga pattern

**File:** `internal/service/summary_service.go`

**Exercise:**
- Distributed transactions via compensating actions
- Choreography vs Orchestration
- Saga state machine
- Implement saga for: fetch -> process -> summarize

**Benefit:** Distributed consistency

---

### 184. Outbox pattern

**File:** `internal/repository/` (new)

**Exercise:**
- Transactional outbox for reliable events
- Polling publisher vs CDC
- Idempotency keys
- At-least-once delivery guarantees

**Benefit:** Reliable event publishing

---

### 185. Idempotency

**File:** `internal/handler/summary_handler.go`

**Exercise:**
- Idempotency keys in headers
- Idempotent endpoint design
- Request deduplication
- Response caching for retries

**Benefit:** Safe retries

---

## Level 21 - Observability

### 186. Distributed tracing

**File:** `internal/middleware/` (new tracing.go)

**Exercise:**
- OpenTelemetry SDK
- Spans, traces, context propagation
- W3C Trace Context headers
- Jaeger/Zipkin integration

**Benefit:** Debug distributed requests

---

### 187. Structured logging at scale

**File:** `internal/logger/logger.go`

**Current state:** zap logger exists.

**Exercise:**
- Log levels strategy
- Correlation IDs
- Sampling for high-volume logs
- Log aggregation (ELK, Loki)

**Benefit:** Production debugging

---

### 188. Metrics design

**File:** `internal/metrics/metrics.go`

**Current state:** Basic metrics exist.

**Exercise:**
- RED method: Rate, Errors, Duration
- USE method: Utilization, Saturation, Errors
- Histogram bucket design
- Cardinality management

**Benefit:** SRE best practices

---

### 189. SLO/SLI/SLA

**File:** (design doc)

**Exercise:**
- Define SLIs for DownSum (latency, availability, error rate)
- Set SLOs (99.9% availability, p99 < 500ms)
- Error budgets
- Alerting based on burn rate

**Benefit:** Reliability engineering

---

### 190. Alerting strategy

**File:** (design doc + prometheus rules)

**Exercise:**
- Symptom-based vs cause-based alerts
- Alert fatigue prevention
- Runbooks
- PagerDuty/Opsgenie integration patterns

**Benefit:** On-call effectiveness

---

## Level 22 - Kubernetes & Cloud Native

### 191. Kubernetes operators

**File:** (new project or design doc)

**Exercise:**
- Custom Resource Definitions (CRDs)
- Controller pattern
- Reconciliation loop
- `kubebuilder` or `operator-sdk`

**Benefit:** Kubernetes automation

---

### 192. Service mesh

**File:** (design doc)

**Exercise:**
- Istio/Linkerd concepts
- Sidecar proxy pattern
- mTLS between services
- Traffic management, canary deployments

**Benefit:** Zero-trust networking

---

### 193. Horizontal Pod Autoscaler

**File:** Kubernetes manifests

**Exercise:**
- CPU/Memory based scaling
- Custom metrics (Prometheus adapter)
- KEDA for event-driven scaling
- Scale-to-zero patterns

**Benefit:** Cost optimization

---

### 194. Health checks design

**File:** `internal/handler/health.go`

**Current state:** Basic health endpoint exists.

**Exercise:**
- Liveness vs Readiness vs Startup probes
- Dependency health checks
- Graceful shutdown + preStop hooks
- Health check cascading prevention

**Benefit:** Reliable deployments

---

### 195. ConfigMaps & Secrets management

**File:** `internal/config/`

**Exercise:**
- External Secrets Operator
- Vault integration
- Config reloading without restart
- Secrets rotation strategy

**Benefit:** Secure configuration

---

## Level 23 - Lock-free & Memory Model

### 196. Go memory model

**File:** (theoretical)

**Exercise:**
- Happens-before relationships
- Synchronization points
- Data race definition
- `sync/atomic` guarantees

**Benefit:** Correct concurrent code

---

### 197. atomic operations

**File:** `internal/service/` (optimization)

**Exercise:**
- `atomic.Int64`, `atomic.Pointer` (Go 1.19+)
- `atomic.Value` for config reload
- Compare-and-swap (CAS)
- When atomic vs mutex

**Benefit:** High-performance counters

---

### 198. Lock-free queue

**File:** `internal/tests/concurrency/` (example)

**Exercise:**
- Michael-Scott queue algorithm
- ABA problem
- `atomic.Pointer` for nodes
- Benchmark vs channel

**Benefit:** Understanding lock-free

---

### 199. False sharing

**File:** `internal/tests/benchmarks/`

**Exercise:**
- CPU cache lines (64 bytes)
- Padding to avoid false sharing
- `_ [64]byte` padding trick
- Benchmark showing the difference

**Benefit:** Cache-friendly code

---

### 200. Memory barriers

**File:** (theoretical)

**Exercise:**
- Compiler vs hardware reordering
- `atomic` as memory barrier
- Sequential consistency vs relaxed ordering
- Why Go does not provide relaxed atomics

**Benefit:** Deep concurrency understanding

---

## Level 24 - Caching at Scale

### 201. Cache strategies

**File:** `internal/storage/cache.go`

**Current state:** LRU cache.

**Exercise:**
- Cache-aside vs Read-through vs Write-through
- Write-behind (async write)
- Refresh-ahead
- Choose strategy for different data

**Benefit:** Optimal caching

---

### 202. Distributed cache

**File:** (design doc + implementation)

**Exercise:**
- Redis client (`go-redis/redis`)
- Connection pooling
- Pipelining
- Redis Cluster vs Sentinel

**Benefit:** Scalable caching

---

### 203. Cache invalidation

**File:** `internal/storage/cache.go`

**Exercise:**
- TTL-based vs event-based invalidation
- Cache stampede prevention (singleflight)
- Probabilistic early expiration
- Tag-based invalidation

**Benefit:** Cache consistency

---

### 204. Multi-tier caching

**File:** `internal/storage/`

**Exercise:**
- L1: in-memory (per-instance)
- L2: distributed (Redis)
- L3: CDN (for static)
- Cache hierarchy design

**Benefit:** Optimized latency

---

### 205. Cache warming

**File:** `cmd/server/main.go`

**Exercise:**
- Startup cache warming
- Lazy vs eager loading
- Background refresh
- Cold start mitigation

**Benefit:** Consistent performance

---

## Level 25 - Message Queues

### 206. Kafka fundamentals

**File:** (design doc + integration)

**Exercise:**
- Topics, partitions, consumer groups
- `segmentio/kafka-go` or `Shopify/sarama`
- Offset management
- Exactly-once semantics

**Benefit:** Event streaming

---

### 207. Message ordering

**File:** (design doc)

**Exercise:**
- Partition key design for ordering
- Out-of-order handling
- Sequence numbers
- Causal ordering

**Benefit:** Correct event processing

---

### 208. Dead letter queues

**File:** `internal/worker/` (extend)

**Exercise:**
- DLQ for failed messages
- Retry policies
- DLQ monitoring and alerting
- Reprocessing strategy

**Benefit:** Reliable processing

---

### 209. Backpressure handling

**File:** `internal/worker/pool.go`

**Exercise:**
- Consumer lag monitoring
- Pause/resume consumption
- Rate limiting consumers
- Scaling consumers dynamically

**Benefit:** Stable system under load

---

### 210. Event schema evolution

**File:** (design doc)

**Exercise:**
- Schema registry (Confluent)
- Backward/forward compatibility
- Protobuf vs Avro vs JSON Schema
- Schema migration strategies

**Benefit:** Safe evolution

---

## Level 26 - Security

### 211. Authentication patterns

**File:** `internal/middleware/auth.go`

**Current state:** JWT + Google OAuth.

**Exercise:**
- OAuth2 flows deep dive
- OIDC vs OAuth2
- Token refresh strategies
- Session management security

**Benefit:** Secure auth

---

### 212. mTLS

**File:** `cmd/server/main.go`

**Exercise:**
- Mutual TLS setup
- Certificate rotation
- Certificate pinning
- Service-to-service auth

**Benefit:** Zero-trust security

---

### 213. Secrets management

**File:** `internal/config/`

**Exercise:**
- HashiCorp Vault integration
- Dynamic secrets
- Secret rotation
- Encryption at rest

**Benefit:** Secure secrets

---

### 214. Input validation & sanitization

**File:** `internal/handler/` (all handlers)

**Exercise:**
- Input validation library (`go-playground/validator`)
- SQL injection prevention (parameterized queries)
- XSS prevention
- Rate limiting per user

**Benefit:** Secure endpoints

---

### 215. Security headers & CORS

**File:** `internal/middleware/`

**Current state:** Basic CORS exists.

**Exercise:**
- Content-Security-Policy
- X-Frame-Options, X-Content-Type-Options
- HSTS
- CORS configuration best practices

**Benefit:** Browser security

---

## Level 27 - Technical Leadership

### 216. RFC/Design doc writing

**File:** `docs/` (create)

**Exercise:**
- RFC template
- Problem statement, proposed solution, alternatives
- Success metrics
- Write an RFC for one of the features

**Benefit:** Technical communication

---

### 217. Architecture Decision Records

**File:** `docs/adr/` (create)

**Exercise:**
- ADR template (context, decision, consequences)
- Documenting trade-offs
- Status: proposed/accepted/deprecated
- Create 3 ADRs for DownSum

**Benefit:** Decision documentation

---

### 218. Code review guidelines

**File:** `docs/CONTRIBUTING.md`

**Exercise:**
- Review checklist
- Constructive feedback guidelines
- Performance review points
- Security review points

**Benefit:** Team quality

---

### 219. Technical debt management

**File:** (process doc)

**Exercise:**
- Tech debt tracking
- Prioritization framework
- Refactoring strategies
- Boy Scout Rule

**Benefit:** Sustainable codebase

---

### 220. Performance budgets

**File:** (process doc)

**Exercise:**
- Define performance budgets (p99 latency, memory)
- CI/CD performance gates
- Performance regression detection
- Capacity planning

**Benefit:** Consistent performance

---

# Resources

- https://gobyexample.com/concurrency
- https://exercism.org/tracks/go/exercises
- https://github.com/tmrts/go-patterns

---

# Completion Checklist

## Part 1: Project Exercises (1-10)

- [x] 1. Graceful Shutdown with drain
- [ ] 2. Fan-in/Fan-out for RAG
- [ ] 3. Rate Limiter for embeddings
- [ ] 4. Priority Queue
- [ ] 5. sync.Map Cache
- [ ] 6. Parallel file loading
- [ ] 7. Map/Reduce summarization
- [ ] 8. Adaptive Semaphore
- [ ] 9. Event Bus
- [ ] 10. Deadlock Examples

## Part 2: Slices & Maps (11-45)
- [ ] Level 1: Basic (11-15)
- [ ] Level 2: Manipulations (16-23)
- [ ] Level 3: Basic Maps (24-29)
- [ ] Level 4: Nested (30-32)
- [ ] Level 5: Concurrency (33-35)
- [ ] Level 6: Edge Cases (36-40)
- [ ] Level 7: Performance (41-45)

## Part 3: Concurrency (46-85)
- [ ] Level 1: Basic (46-50)
- [ ] Level 2: Fan-In/Out (51-55)
- [ ] Level 3: Advanced (56-65)
- [ ] Level 4: Context (66-70)
- [ ] Level 5: Edge Cases (71-75)
- [ ] Level 6: Combined (76-80)
- [ ] Level 7: Production (81-85)

## Part 4: Go Fundamentals (86-135)
- [ ] Level 1: Interfaces (86-90)
- [ ] Level 2: Error Handling (91-95)
- [ ] Level 3: Structs & Memory (96-100)
- [ ] Level 4: defer, panic, recover (101-105)
- [ ] Level 5: Generics (106-110)
- [ ] Level 6: Standard Library (111-115)
- [ ] Level 7: HTTP & Networking (116-120)
- [ ] Level 8: Testing (121-125)
- [ ] Level 9: Database (126-130)
- [ ] Level 10: Design Patterns (131-135)

## Part 5: Runtime, GC, Profiling & Advanced (136-165)
- [ ] Level 11: Go Runtime & Scheduler (136-140)
- [ ] Level 12: Garbage Collection (141-145)
- [ ] Level 13: Profiling & Debugging (146-150)
- [ ] Level 14: Reflection (151-155)
- [ ] Level 15: Build & Tooling (156-160)
- [ ] Level 16: Language Nuances (161-165)

## Part 6: Staff/Principal Level (166-220)
- [ ] Level 17: System Design (166-170)
- [ ] Level 18: Go Internals Deep Dive (171-175)
- [ ] Level 19: Advanced Networking (176-180)
- [ ] Level 20: Distributed Patterns (181-185)
- [ ] Level 21: Observability (186-190)
- [ ] Level 22: Kubernetes & Cloud Native (191-195)
- [ ] Level 23: Lock-free & Memory Model (196-200)
- [ ] Level 24: Caching at Scale (201-205)
- [ ] Level 25: Message Queues (206-210)
- [ ] Level 26: Security (211-215)
- [ ] Level 27: Technical Leadership (216-220)

**Total: 220 exercises**
