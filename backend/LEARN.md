# Go - Практические задания с привязкой к проекту DownSum

Каждое задание — это реальное улучшение проекта: оптимизация, исправление или новый функционал.

**Всего: 220 заданий**

---

# Часть 1: Concurrency (Проектные задания)

## 1. Workers с Graceful Shutdown ✅ COMPLETED

**Файл:** `internal/worker/pool.go` → `GracefulStop()` (строки 145-175)

**Что было сделано:**

1. **Configurable drain timeout (30 сек)**
   - Добавлено поле `drainTimeout time.Duration` в структуру Pool (строка 52)
   - Инициализируется в NewPool с default 30 секундами (строка 75)

2. **Graceful drain period**
   - После `close(p.stop)`, воркеры не сразу выходят
   - Дочитывают ВСЕ оставшиеся задачи из канала через `for task := range p.tasks` (строка 213)
   - Обрабатывают каждую задачу полностью перед выходом

3. **Логирование in-flight задач**
   - При timeout логируем `queueSnapshot` с количеством и деталями задач (строки 163-166)
   - Каждая обработанная при drain логируется как "processing task from drain" (строка 217)
   - В конце drain логируем `drainedCount` (строка 237)

4. **Force kill после timeout**
   - Если drain timeout истек, вызываем `p.cancel()` (строка 168)
   - Это отменяет контекст всех in-flight задач
   - Затем ждем `p.wg.Wait()` (строка 169)
   - Оставшиеся in-flight processTask() возвращают быстро с ошибкой context cancelled

**Правильный flow:**

```text
close(p.stop) → Воркеры дочитывают оставшиеся → Обрабатывают → Выходят
                ↓ (если timeout истек)
             p.cancel() → Force kill → p.wg.Wait()
```

**Результат:** Zero-downtime deployments на Railway ✓

---

## 2. Fan-In + Fan-Out

**Файл:** `internal/service/rag_summary_service.go` → `embedAndStoreChunks()` (строки 155-207)

**Текущее:** Последовательная запись в vector store.

**Задание:**
- Fan-out: 5 воркеров пишут параллельно
- Fan-in: собрать результаты и ошибки
- Не терять данные при partial failure

**Польза:** 3-5x ускорение индексации RAG

---

## 3. Rate Limiter (time.Ticker + select)

**Файл:** `internal/service/embedding_service.go` → `GenerateEmbeddings()` (строки 104-147)

**Текущее:** Нет rate limiting — получаем 429 при нагрузке.

**Задание:**
- Ограничение: 50 RPS для OpenAI
- Burst: до 100 запросов
- Корректная отмена через context

**Польза:** Защита от 429 ошибок, экономия на retry

---

## 4. Priority Queue

**Файл:** `internal/worker/pool.go` → `tasks chan *Task` (строка 39)

**Текущее:** `TaskPriority` enum есть, но FIFO.

**Задание:**
- Заменить канал на `container/heap` priority queue
- High priority (delete) раньше Low (RAG processing)
- Thread-safe через mutex + sync.Cond

**Польза:** Срочные задачи не ждут в очереди

---

## 5. sync.Map + TTL Cache

**Файл:** `internal/service/embedding_cache.go` (весь файл)

**Текущее:** `sync.RWMutex` + map + фоновая горутина cleanup.

**Задание:**
- Переписать на `sync.Map`
- TTL через `time.AfterFunc` (без фоновой горутины)
- Экспортировать метрики hit/miss в Prometheus

**Польза:** Меньше lock contention, проще lifecycle

---

## 6. Параллельная загрузка файлов

**Файл:** `internal/handler/summary_handler.go` → `ListSummaries()` (строки 78-103)

**Текущее:** Последовательное чтение в цикле.

**Задание:**
- 10 воркеров читают файлы параллельно
- Семафор для ограничения I/O
- Context cancellation

**Польза:** 3-5x ускорение при `include_content=true`

---

## 7. Parallel Map/Reduce

**Файл:** `internal/service/summary_service.go` → `runSummaryGeneration()` (строки 393-557)

**Текущее:** Последовательная обработка чанков.

**Задание:**
- Map: параллельная генерация summary для чанков (до 5)
- Reduce: tree-based объединение результатов
- Сохранить порядок для контекста

**Польза:** 4-8x ускорение длинных видео

---

## 8. Adaptive Semaphore

**Файл:** `internal/handler/subtitle_handler.go` → `BulkFetchHandler()` (строки 247-310)

**Текущее:** Фиксированный семафор `maxConcurrency`.

**Задание:**
- Start: 5, Min: 2, Max: 10
- Успех: +1
- Ошибка (429, timeout): /2

**Польза:** Автоподстройка под нагрузку API

---

## 9. Event Bus (Pub/Sub)

**Новый файл:** `internal/service/event_bus.go`

**Текущее:** Статус через polling каждые 2 сек.

**Задание:**
- Topics: `subtitle.*`, `summary.*`, `rag.*`
- Thread-safe Subscribe/Unsubscribe
- Буферизированные каналы для подписчиков

**Польза:** Real-time статусы (для WebSocket в будущем)

---

## 10. Deadlock Examples

**Новая директория:** `internal/tests/concurrency/`

**Задание:**
- 5+ примеров deadlock с объяснениями
- Исправленные версии
- Тесты с `-race` флагом

**Польза:** Документация типичных ошибок

---

# Часть 2: Slices & Maps

## Уровень 1 — Базовые операции

### 11. Slice Basics + Pre-allocation

**Файл:** `internal/service/rag_chunking_service.go` → `extractSentences()` (строка 378)

**Текущее:** `var sentences []SubtitleLine` без pre-allocation.

**Задание:**
- Создать слайс с estimated capacity
- Показать разницу в allocations через benchmark

**Польза:** Меньше аллокаций при chunking

---

### 12. Slice из массива

**Файл:** `internal/storage/bm25_store.go` → `Search()` (строки 110-150)

**Текущее:** Возвращает slice результатов.

**Задание:**
- Показать aliasing при subslice
- Объяснить когда нужен `copy()`

**Польза:** Понимание memory model

---

### 13. Subslice с copy

**Файл:** `internal/service/reranking_service.go` → строка 205-207

**Текущее:** `rerankedCandidates = rerankedCandidates[:s.config.TopK]`

**Задание:**
- Проверить нужен ли copy для избежания memory leak
- Benchmark с большим slice

**Польза:** Избежать утечки памяти

---

### 14. Make с capacity

**Файл:** `internal/service/reranking_service.go` → `rerankWithLLM()` (строка 192)

**Текущее:** `filtered := make([]*RerankCandidate, 0)` — без capacity.

**Задание:**
- Добавить capacity = len(candidates)
- Benchmark разницы

**Польза:** Оптимизация filtering loop

---

### 15. Nil slice vs Empty slice

**Файл:** `internal/handler/list_handler.go` → `scanSubtitleFiles()` (строка 60)

**Задание:**
- `var files []string` — это nil slice
- Показать разницу с `[]string{}`
- Когда какой использовать

**Польза:** Правильная инициализация

---

## Уровень 2 — Манипуляции

### 16. Append с ростом

**Файл:** `internal/handler/list_handler.go` → `scanSubtitleFiles()`

**Текущее:** Append в filepath.Walk без pre-allocation.

**Задание:**
- Заменить на `filepath.Glob()` или pre-allocate
- Показать рост capacity

**Польза:** Оптимизация file listing

---

### 17. Copy для независимости

**Файл:** `internal/service/hybrid_search_service.go` → `reciprocalRankFusion()` (строки 208-260)

**Задание:**
- Где нужен copy чтобы избежать side effects
- Показать мутацию через alias

**Польза:** Безопасность данных

---

### 18. Delete element

**Файл:** Создать helper в `internal/utils/slice_utils.go`

**Задание:**
- `DeleteAt[T any](s []T, i int) []T`
- С сохранением порядка и без
- Benchmark обоих вариантов

**Польза:** Переиспользуемый utility

---

### 19. Delete with order preservation

**Файл:** `internal/worker/pool.go` → удаление задач из очереди

**Задание:**
- Реализовать удаление задачи по ID
- Сохранить приоритет остальных

**Польза:** Cancel task functionality

---

### 20. Insert element

**Файл:** `internal/utils/slice_utils.go`

**Задание:**
- `InsertAt[T any](s []T, i int, v T) []T`
- Объяснить почему нужен append+copy

**Польза:** Переиспользуемый utility

---

### 21. Reverse slice

**Файл:** `internal/service/summary_service.go` — reverse chunks для context

**Задание:**
- In-place reverse
- Показать swap pattern

**Польза:** Обработка чанков в обратном порядке

---

### 22. Deduplicate

**Файл:** `internal/storage/bm25_store.go` → `Index()` (строки 94-99)

**Текущее:** Уже реализовано через `seen map[string]bool`.

**Задание:**
- Изучить паттерн
- Применить в `rag_chunking_service.go` для дедупликации sentences

**Польза:** Убрать дубликаты в чанках

---

### 23. Filter slice

**Файл:** `internal/service/reranking_service.go` → строки 193-200

**Текущее:** Filter по MinScore.

**Задание:**
- Создать generic `Filter[T any](s []T, fn func(T) bool) []T`
- С pre-allocation

**Польза:** Переиспользуемый filter

---

## Уровень 3 — Maps базовые

### 24. Basic Map CRUD

**Файл:** `internal/service/status_service.go` → `subtitleStatuses` map

**Задание:**
- Изучить паттерн Get/Set/Delete
- Понять зачем возвращается копия struct

**Польза:** Thread-safe map access

---

### 25. Ok Idiom

**Файл:** `internal/service/hybrid_search_service.go` → `reciprocalRankFusion()` (строка 218)

**Текущее:** `if existing, ok := scores[result.ID]; ok`

**Задание:**
- Изучить паттерн
- Показать разницу с прямым доступом

**Польза:** Безопасный доступ к map

---

### 26. Nil Map trap

**Файл:** `internal/tests/concurrency/nil_map_test.go` (создать)

**Задание:**
- Показать panic при записи в nil map
- Показать что чтение возвращает zero value

**Польза:** Документация ловушки

---

### 27. Delete from Map

**Файл:** `internal/service/embedding_cache.go` → TTL deletion

**Задание:**
- `delete(m, key)` в time.AfterFunc
- Показать что delete nil-safe

**Польза:** TTL cache implementation

---

### 28. Range Map (порядок не гарантирован)

**Файл:** `internal/tests/concurrency/map_order_test.go` (создать)

**Задание:**
- Показать что порядок итерации разный
- Как получить sorted keys

**Польза:** Документация поведения

---

### 29. Map as Set

**Файл:** `internal/storage/bm25_store.go` → `seen := make(map[string]bool)`

**Текущее:** Использует `bool`.

**Задание:**
- Переписать на `map[string]struct{}`
- Показать экономию памяти

**Польза:** Оптимизация памяти

---

## Уровень 4 — Вложенные структуры

### 30. Map of Slices

**Файл:** `internal/service/hybrid_search_service.go` → группировка результатов по subtitle_id

**Задание:**
- `map[int64][]*HybridSearchResult`
- Показать инициализацию вложенного slice

**Польза:** Группировка результатов

---

### 31. Nested Maps

**Файл:** `internal/handler/bulk_handler.go` → группировка ошибок

**Задание:**
- `map[string]map[string]int` для error stats по URL и типу
- Показать двойную инициализацию

**Польза:** Статистика bulk операций

---

### 32. Zero Value Trap

**Файл:** `internal/tests/concurrency/zero_value_test.go` (создать)

**Задание:**
- `m["nonexistent"]` возвращает zero value
- Как отличить "значение 0" от "ключа нет"

**Польза:** Документация поведения

---

## Уровень 5 — Concurrency с Maps

### 33. Concurrent Map Write (fatal error)

**Файл:** `internal/tests/concurrency/concurrent_map_test.go` (создать)

**Задание:**
- Показать `fatal error: concurrent map writes`
- Воспроизвести с `-race`

**Польза:** Документация проблемы

---

### 34. sync.Map usage

**Файл:** `internal/middleware/ratelimit.go` → `limiters map[string]*rate.Limiter`

**Текущее:** Обычный map + mutex.

**Задание:**
- Переписать на `sync.Map`
- Сравнить performance

**Польза:** Меньше contention на rate limiter

---

### 35. Map Growth (не уменьшается)

**Файл:** `internal/tests/concurrency/map_growth_test.go` (создать)

**Задание:**
- Добавить 10000 элементов, удалить 9000
- Показать что capacity не уменьшается
- Как "сжать" map

**Польза:** Понимание memory behavior

---

## Уровень 6 — Edge Cases

### 36. Pointer Trap (slice of structs)

**Файл:** `internal/service/contextual_enrichment_service.go` → `EnrichChunks()` (строки 93-121)

**Текущее:** `enrichedChunks[idx] = enriched` — direct assignment.

**Задание:**
- Показать разницу value vs pointer в slice
- Когда мутация влияет на оригинал

**Польза:** Понимание memory model

---

### 37. Slice Alias

**Файл:** `internal/service/contextual_enrichment_service.go` → `truncateDocument()` (строка 272)

**Текущее:** `words[:firstPart]` — subslice.

**Задание:**
- Показать aliasing
- Когда нужен copy

**Польза:** Безопасность данных

---

### 38. Append Gotcha (новый underlying array)

**Файл:** `internal/tests/concurrency/append_gotcha_test.go` (создать)

**Задание:**
- `append` может создать новый array
- Показать когда alias ломается

**Польза:** Документация поведения

---

### 39. Map Key (только comparable types)

**Файл:** `internal/tests/concurrency/map_key_test.go` (создать)

**Задание:**
- `map[[2]int]string` работает
- `map[[]int]string` — compile error
- Почему struct с slice не может быть ключом

**Польза:** Понимание constraints

---

### 40. Struct as Map Key

**Файл:** `internal/service/embedding_cache.go` → cache key

**Текущее:** SHA256 hash от текста.

**Задание:**
- Показать альтернативу: struct key
- `type CacheKey struct { Text string; Model string }`

**Польза:** Type-safe cache keys

---

## Уровень 7 — Производительность

### 41. Slice Memory Leak

**Файл:** `internal/service/reranking_service.go` → TopK slice (строки 205-207)

**Задание:**
- Subslice большого array держит весь array в памяти
- Показать как copy() решает проблему

**Польза:** Избежать memory leak

---

### 42. Copy vs Reuse benchmark

**Файл:** `internal/tests/benchmarks/slice_benchmark_test.go` (создать)

**Задание:**
- Benchmark `copy()` vs `append()` vs reuse
- Показать allocations

**Польза:** Выбор оптимального подхода

---

### 43. Escape Analysis

**Файл:** `internal/tests/benchmarks/escape_test.go` (создать)

**Задание:**
- `go build -gcflags="-m"` показать что уходит в heap
- Slice return vs array return

**Польза:** Понимание allocations

---

### 44. Benchmark Map vs Slice lookup

**Файл:** `internal/tests/benchmarks/lookup_benchmark_test.go` (создать)

**Задание:**
- При каком N map быстрее slice
- Показать O(1) vs O(n)

**Польза:** Выбор структуры данных

---

### 45. sync.Pool для slices

**Файл:** `internal/service/rag_chunking_service.go` → buffer reuse

**Задание:**
- `sync.Pool` для переиспользования `[]SubtitleLine`
- Показать уменьшение allocations

**Польза:** Оптимизация chunking

---

# Часть 3: Go Concurrency — Полный набор

## Уровень 1 — Базовые конструкции

### 46. Горутины и замыкания

**Файл:** `internal/tests/concurrency/closure_test.go` (создать)

**Задание:**
- Баг: все горутины печатают одно значение
- Fix: передать как параметр

**Польза:** Документация типичной ошибки

---

### 47. Небуферизованный канал

**Файл:** `internal/service/chat_service.go` → `ChatStream()` (строки 290-350)

**Текущее:** Использует unbuffered channel для streaming.

**Задание:**
- Изучить паттерн producer-consumer
- Показать блокировку

**Польза:** Понимание channels

---

### 48. Буферизованный канал

**Файл:** `internal/worker/pool.go` → `tasks chan *Task`

**Текущее:** `make(chan *Task, workers*DefaultTaskBufferMultiplier)`

**Задание:**
- Изучить sizing strategy
- Когда буфер помогает, когда нет

**Польза:** Правильный выбор buffer size

---

### 49. Deadlock на пустом канале

**Файл:** `internal/tests/concurrency/channel_deadlock_test.go` (создать)

**Задание:**
- `ch := make(chan int); <-ch` — deadlock
- Показать с timeout

**Польза:** Документация ловушки

---

### 50. Select с несколькими каналами

**Файл:** `internal/service/openai_provider.go` → `GenerateCompletionStream()` (строки 135-170)

**Текущее:** Select между ctx.Done() и stream.Recv().

**Задание:**
- Изучить паттерн
- Добавить timeout case

**Польза:** Понимание select

---

## Уровень 2 — Fan-In / Fan-Out

### 51. Fan-In

**Файл:** `internal/service/hybrid_search_service.go` → `Search()` (строки 130-195)

**Задание:**
- Объединить semantic + BM25 results в один канал
- Показать merge pattern

**Польза:** Параллельный поиск

---

### 52. Fan-Out

**Файл:** `internal/service/contextual_enrichment_service.go` → `EnrichChunks()` (строки 93-121)

**Текущее:** Уже реализовано с semaphore.

**Задание:**
- Изучить паттерн
- Понять роль semaphore

**Польза:** Понимание fan-out

---

### 53. Worker Pool

**Файл:** `internal/worker/pool.go` (весь файл)

**Задание:**
- Изучить полную реализацию
- Понять lifecycle: Start → Submit → Process → Stop

**Польза:** Reference implementation

---

### 54. WaitGroup

**Файл:** `internal/service/contextual_enrichment_service.go` → строка 95

**Текущее:** `var wg sync.WaitGroup`

**Задание:**
- Изучить Add/Done/Wait pattern
- Показать типичные ошибки

**Польза:** Правильное использование

---

### 55. Graceful Shutdown

**Файл:** `internal/worker/pool.go` → `GracefulStop()` (строки 165-181)

**Задание:**
- Изучить последовательность: close(stop) → cancel() → wg.Wait()
- Почему порядок важен

**Польза:** Понимание shutdown sequence

---

## Уровень 3 — Расширенные шаблоны

### 56. Tee (дублирование)

**Файл:** `internal/service/event_bus.go` (создать)

**Задание:**
- Каждое событие отправляется нескольким подписчикам
- Non-blocking send с select + default

**Польза:** Event distribution

---

### 57. Broadcast

**Файл:** `internal/service/event_bus.go` → Broadcast()

**Задание:**
- Все подписчики получают все сообщения
- Управление slow consumers

**Польза:** Pub/Sub implementation

---

### 58. Ping-Pong

**Файл:** `internal/tests/concurrency/pingpong_test.go` (создать)

**Задание:**
- Две горутины обмениваются через каналы
- Считать round-trips

**Польза:** Понимание channel communication

---

### 59. Pipeline

**Файл:** `internal/service/summary_service.go` → `runSummaryGeneration()`

**Задание:**
- Stage 1: Chunking → Stage 2: Summarize → Stage 3: Reduce
- Каждая stage — горутина с каналом

**Польза:** Structured concurrency

---

### 60. Debounce

**Файл:** `internal/handler/summary_handler.go` → `CreateSummary()` (строки 227-290)

**Текущее:** Нет debounce — дубликаты создаются.

**Задание:**
- Debounce 500ms для одинаковых (subtitleID, templateID, language)
- Используй timer.Reset()

**Польза:** Избежать дубликатов

---

### 61. Batch с timeout

**Файл:** `internal/service/embedding_service.go` → `GenerateEmbeddings()`

**Задание:**
- Собирать embeddings в batch (max 100)
- Flush по timeout (5 сек) даже если batch не полный

**Польза:** Оптимизация API calls

---

### 62. Rate Limiter (time.Ticker)

**Файл:** `internal/service/rate_limiter.go` (создать)

**Задание:**
- `time.Ticker` для генерации токенов
- Buffered channel для burst

**Польза:** Reusable rate limiter

---

### 63. Backpressure

**Файл:** `internal/worker/pool.go` → `SubmitTask()`

**Задание:**
- Вернуть error если очередь > 80% capacity
- HTTP 503 в handler

**Польза:** Защита от перегрузки

---

### 64. Dynamic Fan-In (reflect.Select)

**Файл:** `internal/service/event_bus.go` → dynamic subscribers

**Задание:**
- Подписчики добавляются/удаляются runtime
- `reflect.Select` для dynamic channel set

**Польза:** Flexible event handling

---

### 65. Drop if Full

**Файл:** `internal/service/event_bus.go` → Publish()

**Задание:**
- `select { case ch <- event: default: log.Warn("dropped") }`
- Метрика dropped events

**Польза:** Non-blocking publish

---

## Уровень 4 — Контекст и тайминги

### 66. Timeout

**Файл:** `internal/service/summary_service.go` → `GenerateSummaryWithTemplate()` (строки 291-392)

**Текущее:** Нет timeout.

**Задание:**
- Добавить `context.WithTimeout(ctx, 10*time.Minute)`
- Propagate to child operations

**Польза:** Не зависать на долгих операциях

---

### 67. Context Cancel

**Файл:** `internal/service/rag_summary_service.go` → `ProcessSubtitleForRAG()` (строки 80-151)

**Текущее:** Нет проверки ctx.Done().

**Задание:**
- Проверять ctx.Done() между stages
- Early return при cancellation

**Польза:** Responsive cancellation

---

### 68. Graceful Drain

**Файл:** `internal/worker/pool.go` → worker loop

**Задание:**
- После close(tasks) дочитать оставшиеся
- `for task := range tasks { process(task) }`

**Польза:** Не терять tasks при shutdown

---

### 69. One-shot Channel

**Файл:** `internal/worker/pool.go` → `stop chan struct{}`

**Текущее:** `close(p.stop)` как broadcast signal.

**Задание:**
- Изучить паттерн
- Почему close() а не send?

**Польза:** Broadcast signaling

---

### 70. Load Balancer

**Файл:** `internal/service/provider_factory.go` → provider selection

**Текущее:** Всегда один provider.

**Задание:**
- Round-robin между providers
- Least-loaded selection

**Польза:** Распределение нагрузки

---

## Уровень 5 — Edge Cases

### 71. Double Close Panic

**Файл:** `internal/tests/concurrency/double_close_test.go` (создать)

**Задание:**
- Показать panic при двойном close
- Паттерн: sync.Once для close

**Польза:** Документация ловушки

---

### 72. Read Closed Channel

**Файл:** `internal/tests/concurrency/closed_channel_test.go` (создать)

**Задание:**
- `v, ok := <-ch` после close
- ok=false, v=zero value

**Польза:** Понимание closed channel behavior

---

### 73. Leak Detector

**Файл:** `internal/tests/concurrency/leak_test.go` (создать)

**Задание:**
- `runtime.NumGoroutine()` до и после
- Найти leaking goroutine

**Польза:** Debugging goroutine leaks

---

### 74. Buffered vs Unbuffered benchmark

**Файл:** `internal/tests/benchmarks/channel_benchmark_test.go` (создать)

**Задание:**
- Benchmark разных buffer sizes
- Показать tradeoffs

**Польза:** Выбор buffer size

---

### 75. Dynamic Worker Scaling

**Файл:** `internal/worker/pool.go` → AddWorker/RemoveWorker

**Текущее:** Фиксированное количество воркеров.

**Задание:**
- Добавлять воркеров если queue > threshold
- Удалять если idle > timeout

**Польза:** Адаптивный worker pool

---

## Уровень 6 — Комбинированные кейсы

### 76. MapReduce Pattern

**Файл:** `internal/service/summary_service.go` → chunk summarization

**Задание:**
- Map: parallel chunk → summary
- Reduce: combine summaries
- Error aggregation

**Польза:** Parallel processing

---

### 77. Backpressure with Context

**Файл:** `internal/service/event_bus.go` → slow subscriber handling

**Задание:**
- Detect slow subscriber
- Cancel их subscription

**Польза:** Защита от slow consumers

---

### 78. Priority Queue с каналами

**Файл:** `internal/worker/priority_queue.go` (создать)

**Задание:**
- Эмуляция priority через multiple channels
- High/Normal/Low channels + select

**Польза:** Alternative to heap

---

### 79. Retry Pattern

**Файл:** `internal/service/rag_summary_service.go` → `vectorStore.BatchUpsert()`

**Текущее:** Нет retry.

**Задание:**
- Обернуть в retry с exponential backoff
- Max 3 attempts

**Польза:** Resilient vector store operations

---

### 80. Split/Merge

**Файл:** `internal/service/summary_service.go` → parallel chunk processing

**Задание:**
- Split: chunks → N workers
- Merge: results → ordered slice

**Польза:** Ordered parallel processing

---

## Уровень 7 — Production паттерны

### 81. Fan-In с WaitGroup

**Файл:** `internal/service/hybrid_search_service.go` → parallel search

**Задание:**
- Fan-in semantic + BM25 results
- Корректно закрыть output channel

**Польза:** Clean fan-in pattern

---

### 82. HTTP Worker with Shutdown

**Файл:** `cmd/server/main.go` → graceful HTTP shutdown

**Задание:**
- Изучить server.Shutdown()
- Связать с worker pool shutdown

**Польза:** Full graceful shutdown

---

### 83. Long-Lived Ticker

**Файл:** `internal/storage/cache.go` → cleanup ticker

**Текущее:** `time.NewTicker(cleanupInterval)`

**Задание:**
- Изучить паттерн
- Корректный Stop() при shutdown

**Польза:** Background tasks

---

### 84. Signal Handling

**Файл:** `cmd/server/main.go` → os.Signal handling

**Задание:**
- `signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)`
- Trigger graceful shutdown

**Польза:** Production deployment

---

### 85. Observability

**Файл:** `internal/service/embedding_cache.go` → export metrics

**Текущее:** `Stats()` возвращает struct, но не экспортирует в Prometheus.

**Задание:**
- Экспортировать hits/misses как Counter
- Добавить cache_size Gauge

**Польза:** Мониторинг в production

---

# Часть 4: Go Fundamentals (Собеседование)

## Уровень 1 — Interfaces

### 86. Interface definition & implementation

**Файл:** `internal/service/interfaces.go` (весь файл)

**Текущее:** Определены интерфейсы для всех сервисов.

**Задание:**
- Изучить implicit interface implementation
- Показать что struct удовлетворяет interface без `implements`
- Объяснить duck typing

**Польза:** Понимание Go interfaces

---

### 87. Empty interface (any)

**Файл:** `internal/storage/bm25_store.go` → `Metadata map[string]interface{}`

**Задание:**
- Когда использовать `interface{}` / `any`
- Type assertion: `v.(string)`
- Type switch для обработки разных типов

**Польза:** Работа с generic данными

---

### 88. Interface composition

**Файл:** `internal/service/interfaces.go` → создать composed interface

**Задание:**
- Объединить несколько интерфейсов в один
- `type ReadWriter interface { Reader; Writer }`
- Показать embedding interfaces

**Польза:** Composable design

---

### 89. Interface nil trap

**Файл:** `internal/tests/fundamentals/interface_nil_test.go` (создать)

**Задание:**
- `var i interface{} = (*MyStruct)(nil)` — i != nil!
- Показать когда это ломает код
- Правильная проверка на nil

**Польза:** Избежать типичной ошибки

---

### 90. Type assertion vs type switch

**Файл:** `internal/handler/error_handler.go` → error handling

**Задание:**
- `err.(CustomError)` — panic если неверный тип
- `err, ok := err.(CustomError)` — безопасная версия
- Type switch для разных типов ошибок

**Польза:** Безопасная работа с типами

---

## Уровень 2 — Error Handling

### 91. Custom errors

**Файл:** `internal/errors/errors.go` (создать или расширить)

**Задание:**
- Создать `type AppError struct { Code int; Message string; Cause error }`
- Implement `Error() string`
- Implement `Unwrap() error`

**Польза:** Structured error handling

---

### 92. Error wrapping (Go 1.13+)

**Файл:** `internal/service/summary_service.go` → error handling

**Текущее:** `fmt.Errorf("failed: %v", err)` — теряем chain.

**Задание:**
- Использовать `fmt.Errorf("failed: %w", err)`
- `errors.Is(err, target)` для проверки
- `errors.As(err, &target)` для извлечения

**Польза:** Error chain preservation

---

### 93. Sentinel errors

**Файл:** `internal/errors/errors.go`

**Задание:**
- `var ErrNotFound = errors.New("not found")`
- Когда использовать sentinel vs custom errors
- Проверка через `errors.Is()`

**Польза:** Standard error patterns

---

### 94. panic/recover

**Файл:** `internal/middleware/recovery.go` (изучить)

**Текущее:** Recovery middleware ловит panic.

**Задание:**
- Изучить как `recover()` работает в defer
- Когда panic приемлем (programming error)
- Когда return error (expected failure)

**Польза:** Graceful error handling

---

### 95. Error handling best practices

**Файл:** `internal/service/rag_summary_service.go` → весь файл

**Задание:**
- Найти места где error игнорируется
- Добавить proper error handling
- Wrap errors с контекстом

**Польза:** Production-ready code

---

## Уровень 3 — Structs & Memory

### 96. Struct embedding (composition)

**Файл:** `internal/model/summary.go` → struct definitions

**Задание:**
- Показать embedding vs field
- Promoted methods
- Shadowing при embedding

**Польза:** Go-style inheritance

---

### 97. Pointer vs Value receiver

**Файл:** `internal/service/status_service.go` → методы

**Задание:**
- Когда `func (s *Service)` vs `func (s Service)`
- Мутация receiver
- Interface satisfaction rules

**Польза:** Правильный выбор receiver

---

### 98. Pointer vs Value parameter

**Файл:** `internal/service/chat_service.go` → function params

**Задание:**
- Когда передавать pointer, когда value
- Size threshold (~64 bytes)
- Mutation intent

**Польза:** Performance & clarity

---

### 99. Stack vs Heap allocation

**Файл:** `internal/tests/benchmarks/allocation_test.go` (создать)

**Задание:**
- `go build -gcflags="-m"` — escape analysis
- Когда переменная уходит в heap
- Как минимизировать heap allocations

**Польза:** Performance optimization

---

### 100. Struct alignment & padding

**Файл:** `internal/model/chunk.go` → struct order

**Задание:**
- Порядок полей влияет на размер struct
- `unsafe.Sizeof()` для проверки
- Оптимальный порядок полей

**Польза:** Memory efficiency

---

## Уровень 4 — defer, panic, recover

### 101. defer ordering (LIFO)

**Файл:** `internal/storage/cache.go` → cleanup

**Задание:**
- defer выполняется в обратном порядке
- Показать stack behavior
- Аргументы evaluate сразу

**Польза:** Правильное использование defer

---

### 102. defer in loop

**Файл:** `internal/repository/chunk_repository.go` → CreateBatch()

**Задание:**
- defer в loop — память накапливается
- Как избежать: anonymous function
- Или explicit close

**Польза:** Избежать memory leak

---

### 103. defer with named return

**Файл:** `internal/tests/fundamentals/defer_return_test.go` (создать)

**Задание:**
- defer может модифицировать named return
- Показать паттерн для cleanup с error

**Польза:** Advanced defer usage

---

### 104. recover must be in defer

**Файл:** `internal/tests/fundamentals/recover_test.go` (создать)

**Задание:**
- `recover()` работает только в deferred function
- Прямой вызов возвращает nil
- Показать правильный паттерн

**Польза:** Correct panic handling

---

### 105. panic propagation

**Файл:** `internal/tests/fundamentals/panic_test.go` (создать)

**Задание:**
- panic всплывает по call stack
- defer выполняется при unwind
- recover останавливает propagation

**Польза:** Understanding panic flow

---

## Уровень 5 — Generics (Go 1.18+)

### 106. Generic function

**Файл:** `internal/utils/slice_utils.go` → generic helpers

**Задание:**
- `func Filter[T any](s []T, fn func(T) bool) []T`
- `func Map[T, R any](s []T, fn func(T) R) []R`
- Type inference при вызове

**Польза:** Reusable utilities

---

### 107. Generic type constraints

**Файл:** `internal/utils/math_utils.go` (создать)

**Задание:**
- `constraints.Ordered` для сравнения
- `comparable` для map keys
- Custom constraint interfaces

**Польза:** Type-safe generics

---

### 108. Generic struct

**Файл:** `internal/utils/result.go` (создать)

**Задание:**
- `type Result[T any] struct { Value T; Error error }`
- Methods on generic types
- Когда generics vs interface{}

**Польза:** Type-safe containers

---

### 109. Type parameter lists

**Файл:** `internal/utils/pair.go` (создать)

**Задание:**
- `type Pair[K comparable, V any] struct { Key K; Value V }`
- Multiple type parameters
- Constraints combinations

**Польза:** Advanced generics

---

### 110. Generic interface

**Файл:** `internal/service/interfaces.go` → generic repository

**Задание:**
- `type Repository[T any] interface { Get(id int64) (T, error) }`
- Implementation для разных типов

**Польза:** Generic abstractions

---

## Уровень 6 — Standard Library

### 111. io.Reader / io.Writer

**Файл:** `internal/handler/sse_handler.go` → streaming

**Текущее:** Использует `http.Flusher`.

**Задание:**
- Изучить io.Reader/Writer interfaces
- Показать composability (io.TeeReader, io.MultiWriter)
- Buffered vs unbuffered

**Польза:** Streaming patterns

---

### 112. encoding/json

**Файл:** `internal/model/chat.go` → JSON tags

**Текущее:** Есть json tags.

**Задание:**
- `omitempty` behavior
- Custom Marshal/Unmarshal
- `json.RawMessage` для delayed parsing

**Польза:** JSON handling

---

### 113. time package

**Файл:** `internal/service/embedding_cache.go` → TTL logic

**Задание:**
- `time.Duration` vs `time.Time`
- `time.After` vs `time.NewTimer` (memory leak!)
- Timezone handling

**Польза:** Correct time handling

---

### 114. strings vs bytes

**Файл:** `internal/service/rag_chunking_service.go` → text processing

**Задание:**
- Когда `strings.Builder` vs `bytes.Buffer`
- String immutability
- Conversion cost `string([]byte)`

**Польза:** Efficient string handling

---

### 115. sort package

**Файл:** `internal/service/reranking_service.go` → sorting results

**Задание:**
- `sort.Slice()` with custom less function
- `sort.Interface` implementation
- Stable sort когда нужен

**Польза:** Sorting patterns

---

## Уровень 7 — HTTP & Networking

### 116. http.Handler interface

**Файл:** `internal/handler/base_handler.go` (если есть) или любой handler

**Задание:**
- `type Handler interface { ServeHTTP(w, r) }`
- HandlerFunc adapter
- Middleware как Handler wrapper

**Польза:** HTTP fundamentals

---

### 117. HTTP Middleware pattern

**Файл:** `internal/middleware/auth.go` (изучить)

**Задание:**
- Middleware signature: `func(next http.Handler) http.Handler`
- Chaining middleware
- Request/Response modification

**Польза:** Middleware design

---

### 118. HTTP Client best practices

**Файл:** `internal/service/openai_provider.go` → HTTP calls

**Задание:**
- Reuse `http.Client` (connection pooling)
- Set timeouts (Timeout, IdleConnTimeout)
- Context for cancellation

**Польза:** Production HTTP clients

---

### 119. Request context

**Файл:** `internal/handler/chat_handler.go` → `r.Context()`

**Задание:**
- Request context lifecycle
- Values in context (user ID, request ID)
- Cancellation on client disconnect

**Польза:** Context propagation

---

### 120. Response streaming

**Файл:** `internal/handler/chat_handler.go` → `HandleChatStream()`

**Текущее:** SSE streaming.

**Задание:**
- Изучить SSE implementation
- http.Flusher interface
- Chunked transfer encoding

**Польза:** Streaming responses

---

## Уровень 8 — Testing

### 121. Table-driven tests

**Файл:** `internal/service/ai_retry_test.go` (изучить или создать)

**Задание:**
- `tests := []struct { name string; input; want }{ ... }`
- `t.Run(tt.name, func(t *testing.T) { ... })`
- Subtests для readability

**Польза:** Test organization

---

### 122. t.Parallel()

**Файл:** `internal/tests/benchmarks/*_test.go`

**Задание:**
- `t.Parallel()` для parallel execution
- Когда безопасно использовать
- Shared state issues

**Польза:** Faster test runs

---

### 123. Mocking with interfaces

**Файл:** `internal/mocks/` (изучить)

**Текущее:** Есть mock файлы.

**Задание:**
- Изучить mockery generated mocks
- Manual mock implementation
- Когда mock vs fake vs stub

**Польза:** Testable design

---

### 124. Test fixtures

**Файл:** `internal/tests/testdata/` (создать если нет)

**Задание:**
- Загрузка test data из файлов
- `testdata/` directory convention
- Golden files для output comparison

**Польза:** Test data management

---

### 125. Benchmarks

**Файл:** `internal/tests/benchmarks/slice_benchmark_test.go`

**Задание:**
- `func BenchmarkX(b *testing.B) { for i := 0; i < b.N; i++ { ... } }`
- `b.ReportAllocs()` для memory
- `go test -bench=. -benchmem`

**Польза:** Performance testing

---

## Уровень 9 — Database

### 126. database/sql basics

**Файл:** `internal/repository/subtitle_repository.go` (изучить)

**Задание:**
- Connection pool management
- `Query` vs `QueryRow` vs `Exec`
- Row scanning

**Польза:** SQL fundamentals

---

### 127. Prepared statements

**Файл:** `internal/repository/chunk_repository.go` → `CreateBatch()`

**Текущее:** Использует prepared statement.

**Задание:**
- Изучить паттерн
- Когда prepare vs inline
- SQL injection prevention

**Польза:** Secure & efficient SQL

---

### 128. Transactions

**Файл:** `internal/repository/chunk_repository.go` → `CreateBatch()`

**Текущее:** Использует transaction.

**Задание:**
- `tx.Begin()`, `tx.Commit()`, `tx.Rollback()`
- defer rollback pattern
- Isolation levels

**Польза:** Data consistency

---

### 129. Context in database calls

**Файл:** `internal/repository/` → все методы

**Задание:**
- `QueryContext`, `ExecContext` vs `Query`, `Exec`
- Timeout propagation
- Cancellation handling

**Польза:** Responsive queries

---

### 130. Connection pool tuning

**Файл:** `internal/db/connection.go` или `cmd/server/main.go`

**Задание:**
- `SetMaxOpenConns()`, `SetMaxIdleConns()`
- `SetConnMaxLifetime()`, `SetConnMaxIdleTime()`
- Monitoring pool stats

**Польза:** Production database config

---

## Уровень 10 — Design Patterns

### 131. Functional Options

**Файл:** `internal/worker/pool.go` → `NewPool()`

**Текущее:** Принимает фиксированные параметры.

**Задание:**
- `type Option func(*Pool)`
- `WithWorkers(n int) Option`
- `WithLogger(l *zap.Logger) Option`

**Польза:** Flexible constructors

---

### 132. Builder pattern

**Файл:** `internal/service/summary_service.go` → request building

**Задание:**
- `type RequestBuilder struct { ... }`
- Method chaining: `b.WithModel("gpt-4").WithTemp(0.7).Build()`
- Validation in Build()

**Польза:** Complex object construction

---

### 133. Factory pattern

**Файл:** `internal/service/provider_factory.go` (изучить)

**Текущее:** Factory для AI providers.

**Задание:**
- Изучить паттерн
- Когда factory vs constructor
- Registry pattern variant

**Польза:** Polymorphic creation

---

### 134. Singleton (sync.Once)

**Файл:** `internal/logger/logger.go` или config loading

**Задание:**
- `var once sync.Once; var instance *T`
- Thread-safe initialization
- Когда singleton приемлем

**Польза:** Safe lazy initialization

---

### 135. Dependency Injection

**Файл:** `internal/app/app.go` → service initialization

**Текущее:** Manual DI в конструкторах.

**Задание:**
- Изучить текущий подход
- Constructor injection vs setter injection
- Interface-based dependencies

**Польза:** Testable architecture

---

# Часть 5: Runtime, GC, Profiling & Advanced (136-165)

## Уровень 11 — Go Runtime & Scheduler

### 136. GMP модель

**Файл:** `internal/worker/pool.go` (изучить в контексте)

**Задание:**
- G (goroutine), M (OS thread), P (processor)
- Как горутины распределяются по тредам
- Work stealing между P
- Нарисовать диаграмму GMP

**Польза:** Понимание как Go исполняет код

---

### 137. GOMAXPROCS

**Файл:** `cmd/server/main.go` (добавить)

**Текущее:** Используется дефолт (кол-во CPU).

**Задание:**
- `runtime.GOMAXPROCS(n)` — когда менять
- `runtime.NumCPU()` vs `runtime.GOMAXPROCS(0)`
- Эксперимент: как влияет на worker pool

**Польза:** Tuning для контейнеров (Docker CPU limits)

---

### 138. runtime.Gosched()

**Файл:** `internal/worker/pool.go` → tight loops

**Задание:**
- Когда нужен `runtime.Gosched()`
- Preemptive vs cooperative scheduling (до Go 1.14 vs после)
- Эксперимент: busy loop без Gosched

**Польза:** Избежать CPU starvation

---

### 139. runtime.LockOSThread()

**Файл:** `internal/tests/concurrency/` (создать пример)

**Задание:**
- Когда нужен `LockOSThread()` (CGO, GUI, thread-local storage)
- `UnlockOSThread()`
- Почему это anti-pattern в большинстве случаев

**Польза:** Интеграция с C-библиотеками

---

### 140. Stack growth

**Файл:** (теоретическое задание)

**Задание:**
- Начальный размер стека горутины (2KB)
- Как стек растёт (contiguous stacks)
- Stack vs heap allocation
- `go build -gcflags="-m"` — escape analysis

**Польза:** Понимание memory model

---

## Уровень 12 — Garbage Collection

### 141. Как работает GC

**Файл:** (теоретическое задание)

**Задание:**
- Tri-color mark-and-sweep algorithm
- Write barrier
- STW (Stop-The-World) фазы
- Concurrent GC

**Польза:** Ответ на популярный вопрос собеса

---

### 142. GOGC tuning

**Файл:** `cmd/server/main.go` или environment

**Задание:**
- `GOGC=100` (default) — что это значит
- `GOGC=off` — когда использовать
- `debug.SetGCPercent()`
- Trade-off: memory vs CPU

**Польза:** Production tuning

---

### 143. GOMEMLIMIT (Go 1.19+)

**Файл:** Docker/Kubernetes deployment

**Задание:**
- Soft memory limit
- Как взаимодействует с GOGC
- `debug.SetMemoryLimit()`
- Когда использовать в контейнерах

**Польза:** Избежать OOM в Kubernetes

---

### 144. runtime.GC() и runtime.ReadMemStats()

**Файл:** `internal/tests/benchmarks/` (добавить)

**Задание:**
- Форсированный GC: `runtime.GC()`
- `runtime.ReadMemStats(&m)` — какие метрики важны
- HeapAlloc, HeapSys, NumGC, PauseTotalNs
- Добавить в health endpoint

**Польза:** Memory debugging

---

### 145.减少 allocations

**Файл:** `internal/service/summary_service.go` → hot paths

**Задание:**
- `sync.Pool` для переиспользования объектов
- Pre-allocated slices
- `strings.Builder` vs `+` concatenation
- Escape analysis: `go build -gcflags="-m"`

**Польза:** Меньше давления на GC

---

## Уровень 13 — Profiling & Debugging

### 146. pprof CPU profiling

**Файл:** `cmd/server/main.go` → добавить pprof endpoint

**Задание:**
- `import _ "net/http/pprof"`
- `go tool pprof http://localhost:8080/debug/pprof/profile`
- Читать flame graph
- Найти bottleneck в summarization

**Польза:** Production debugging

---

### 147. pprof Memory profiling

**Файл:** `cmd/server/main.go`

**Задание:**
- `/debug/pprof/heap`
- `go tool pprof -alloc_space` vs `-inuse_space`
- Найти memory leak
- `-base` для сравнения snapshots

**Польза:** Memory leak detection

---

### 148. trace tool

**Файл:** `internal/tests/benchmarks/`

**Задание:**
- `runtime/trace` package
- `go tool trace trace.out`
- Goroutine analysis
- Network blocking visualization

**Польза:** Concurrency debugging

---

### 149. Race detector

**Файл:** `internal/worker/pool.go` → тестировать

**Задание:**
- `go test -race ./...`
- `go build -race`
- Понимать output race detector
- Исправить найденные races

**Польза:** Поиск data races

---

### 150. Benchmarking best practices

**Файл:** `internal/tests/benchmarks/`

**Текущее:** Есть бенчмарки.

**Задание:**
- `b.ResetTimer()` после setup
- `b.StopTimer()` / `b.StartTimer()`
- `b.ReportAllocs()`
- `-benchtime=5s`, `-count=10`
- `benchstat` для сравнения

**Польза:** Accurate measurements

---

## Уровень 14 — Reflection

### 151. reflect.TypeOf и reflect.ValueOf

**Файл:** `internal/utils/` (создать reflect_utils.go)

**Задание:**
- `reflect.TypeOf(x)` — получить тип
- `reflect.ValueOf(x)` — получить значение
- Kind vs Type
- Когда reflection оправдан

**Польза:** Dynamic type handling

---

### 152. Struct tags через reflection

**Файл:** `internal/model/` → любая модель

**Задание:**
- `field.Tag.Get("json")`
- Как работает encoding/json внутри
- Custom struct tags
- Написать simple tag parser

**Польза:** Понимание как работают ORM/JSON

---

### 153. reflect.DeepEqual

**Файл:** `internal/tests/` → тесты

**Задание:**
- Когда использовать vs `==`
- Сравнение slices, maps, structs
- Performance implications
- `cmp.Equal` из google/go-cmp как альтернатива

**Польза:** Testing complex structures

---

### 154. Dynamic method calls

**Файл:** `internal/service/provider_factory.go`

**Задание:**
- `reflect.Value.MethodByName()`
- `reflect.Value.Call()`
- Plugin-style architecture
- Почему это обычно плохая идея

**Польза:** Понимание dynamic dispatch

---

### 155. reflect.MakeFunc

**Файл:** `internal/tests/concurrency/` (пример)

**Задание:**
- Создание функций в runtime
- Middleware/decorator через reflection
- Performance cost
- Когда code generation лучше

**Польза:** Advanced metaprogramming

---

## Уровень 15 — Build & Tooling

### 156. go mod

**Файл:** `backend/go.mod`

**Задание:**
- `go mod init`, `go mod tidy`
- `go mod vendor`
- `replace` directive
- `go mod why`, `go mod graph`

**Польза:** Dependency management

---

### 157. Build flags и ldflags

**Файл:** `justfile` → build commands

**Задание:**
- `-ldflags "-X main.version=1.0.0"`
- `-trimpath`
- `-tags` для conditional compilation
- `//go:build` constraints

**Польза:** Release builds

---

### 158. Cross-compilation

**Файл:** `justfile` (добавить)

**Задание:**
- `GOOS=linux GOARCH=amd64 go build`
- `GOOS=darwin GOARCH=arm64`
- CGO_ENABLED=0 для static binary
- Multi-platform Docker builds

**Польза:** Cross-platform releases

---

### 159. go generate

**Файл:** `backend/internal/mocks/` (изучить)

**Текущее:** Mockery генерирует моки.

**Задание:**
- `//go:generate mockery ...`
- Написать свой generator
- `go generate ./...`
- Когда generate vs runtime

**Польза:** Code generation

---

### 160. go:embed

**Файл:** `internal/prompts/` → embed templates

**Задание:**
- `//go:embed templates/*`
- `embed.FS` vs `embed.String`
- Embed в binary
- Использовать для prompt templates

**Польза:** Self-contained binaries

---

## Уровень 16 — Language Nuances

### 161. init() functions

**Файл:** `internal/` → найти все init()

**Задание:**
- Порядок выполнения init() (по файлам, пакетам)
- Зависимости между пакетами
- Почему init() — часто anti-pattern
- Альтернативы: explicit initialization

**Польза:** Понимание startup sequence

---

### 162. Closures и variable capture

**Файл:** `internal/worker/pool.go` → goroutine loops

**Задание:**
- Loop variable capture bug (до Go 1.22)
- `for i := range { go func() { use(i) }() }` — проблема
-Fix: `go func(i int) { use(i) }(i)`
- Go 1.22: LoopVar fix

**Польза:** Избежать subtle bugs

---

### 163. Constants и iota

**Файл:** `internal/model/status.go` или `internal/worker/task.go`

**Задание:**
- Typed vs untyped constants
- `iota` patterns: bitmasks, enum
- `const` в compile-time
- `stringer` для enum

**Польза:** Clean constant definitions

---

### 164. Type aliases vs type definitions

**Файл:** `internal/model/`

**Задание:**
- `type A = B` (alias) vs `type A B` (definition)
- Method sets: alias сохраняет, definition — нет
- Когда использовать alias (gradual refactoring)
- `byte` = `uint8`, `rune` = `int32`

**Польза:** Type system understanding

---

### 165. Blank identifier и underscore import

**Файл:** Весь проект

**Задание:**
- `_` для игнорирования значений
- `import _ "pkg"` для side effects (init, drivers)
- `var _ Interface = (*Type)(nil)` — compile-time check
- Найти все `_` в проекте и объяснить

**Польза:** Idiomatic Go

---

# Часть 6: Staff/Principal Level (166-220)

## Уровень 17 — System Design

### 166. CAP теорема на практике

**Файл:** (архитектурное задание)

**Задание:**
- Consistency, Availability, Partition tolerance
- CP vs AP системы — примеры
- Eventual consistency — когда приемлемо
- Как DownSum выбирает trade-offs (SQLite = CP)

**Польза:** Архитектурные решения

---

### 167. Distributed consensus

**Файл:** (теоретическое + практика)

**Задание:**
- Raft алгоритм (etcd, Consul)
- Paxos basics
- Leader election
- Реализовать простой leader election на Go

**Польза:** Понимание distributed systems

---

### 168. Sharding strategies

**Файл:** `internal/repository/` (design doc)

**Задание:**
- Hash-based vs range-based sharding
- Consistent hashing
- Resharding strategies
- Спроектировать sharding для subtitles table

**Польза:** Horizontal scaling

---

### 169. Event sourcing

**Файл:** `internal/service/` (design doc)

**Задание:**
- Events as source of truth
- Event store design
- Projections и read models
- Спроектировать event sourcing для summary workflow

**Польза:** Audit trail, temporal queries

---

### 170. CQRS pattern

**Файл:** `internal/handler/` + `internal/repository/`

**Задание:**
- Command Query Responsibility Segregation
- Separate read/write models
- Eventual consistency между ними
- Где CQRS полезен в DownSum

**Польза:** Scalable read/write separation

---

## Уровень 18 — Go Internals Deep Dive

### 171. Go compiler phases

**Файл:** (теоретическое)

**Задание:**
- Lexing → Parsing → Type checking → SSA → Machine code
- `go build -gcflags="-S"` — читать assembly
- `go build -gcflags="-m -m"` — подробный escape analysis
- Inline decisions: `-gcflags="-m"`

**Польза:** Понимание оптимизаций

---

### 172. SSA (Static Single Assignment)

**Файл:** (теоретическое)

**Задание:**
- Что такое SSA форма
- `GOSSAFUNC=funcname go build` — визуализация
- SSA passes и оптимизации
- Как писать код, который хорошо оптимизируется

**Польза:** Deep compiler understanding

---

### 173. Linker и symbol resolution

**Файл:** `justfile` → build commands

**Задание:**
- Static vs dynamic linking
- `go build -ldflags="-w -s"` — strip symbols
- `go tool nm` — symbol table
- Plugin system через `plugin` package

**Польза:** Smaller binaries, plugins

---

### 174. Memory allocator internals

**Файл:** (теоретическое)

**Задание:**
- mcache, mcentral, mheap
- Size classes
- Tiny allocator (< 16 bytes)
- `runtime.MemStats` deep dive

**Польза:** Memory optimization

---

### 175. Scheduler internals

**Файл:** (теоретическое + эксперимент)

**Задание:**
- Spinning vs parking
- System monitor (sysmon)
- Preemption signals (Go 1.14+)
- `GODEBUG=schedtrace=1000` — trace scheduler

**Польза:** Debug scheduling issues

---

## Уровень 19 — Advanced Networking

### 176. TCP internals в Go

**Файл:** `internal/service/` (design doc)

**Задание:**
- `net.TCPConn` internals
- Nagle's algorithm, TCP_NODELAY
- Keep-alive settings
- Connection states и debugging

**Польза:** Low-latency networking

---

### 177. Connection pooling

**Файл:** `internal/service/embedding_service.go`

**Текущее:** HTTP client с дефолтным transport.

**Задание:**
- `http.Transport` settings
- `MaxIdleConns`, `MaxIdleConnsPerHost`
- `IdleConnTimeout`
- Connection reuse monitoring

**Польза:** Efficient API calls

---

### 178. HTTP/2 и multiplexing

**Файл:** `cmd/server/main.go`

**Задание:**
- HTTP/2 в Go (автоматический для HTTPS)
- Stream multiplexing
- Server push
- `golang.org/x/net/http2` для HTTP/2 cleartext

**Польза:** Modern HTTP

---

### 179. gRPC implementation

**Файл:** `internal/handler/` (новый)

**Задание:**
- Proto definitions
- Unary vs streaming RPCs
- Interceptors (middleware)
- gRPC-Gateway для REST compatibility

**Польза:** High-performance RPC

---

### 180. WebSocket handling

**Файл:** `internal/handler/` (расширить для real-time)

**Задание:**
- `gorilla/websocket` или `nhooyr/websocket`
- Connection lifecycle
- Ping/pong heartbeats
- Scaling WebSockets (sticky sessions vs pub/sub)

**Польза:** Real-time features

---

## Уровень 20 — Distributed Patterns

### 181. Circuit breaker

**Файл:** `internal/service/ai_retry.go` (расширить)

**Текущее:** Есть retry logic.

**Задание:**
- States: Closed → Open → Half-Open
- `sony/gobreaker` или свой
- Metrics: failure rate, response time
- Per-endpoint circuit breakers

**Польза:** Graceful degradation

---

### 182. Bulkhead pattern

**Файл:** `internal/worker/pool.go`

**Задание:**
- Изоляция ресурсов между компонентами
- Separate thread pools
- Semaphore-based bulkheads
- Prevent cascade failures

**Польза:** Fault isolation

---

### 183. Saga pattern

**Файл:** `internal/service/summary_service.go`

**Задание:**
- Distributed transactions через compensating actions
- Choreography vs Orchestration
- Saga state machine
- Реализовать saga для: fetch → process → summarize

**Польза:** Distributed consistency

---

### 184. Outbox pattern

**Файл:** `internal/repository/` (новый)

**Задание:**
- Transactional outbox для reliable events
- Polling publisher vs CDC
- Idempotency keys
- At-least-once delivery guarantees

**Польза:** Reliable event publishing

---

### 185. Idempotency

**Файл:** `internal/handler/summary_handler.go`

**Задание:**
- Idempotency keys в headers
- Idempotent endpoints design
- Request deduplication
- Response caching для retries

**Польза:** Safe retries

---

## Уровень 21 — Observability

### 186. Distributed tracing

**Файл:** `internal/middleware/` (новый tracing.go)

**Задание:**
- OpenTelemetry SDK
- Spans, traces, context propagation
- W3C Trace Context headers
- Jaeger/Zipkin integration

**Польза:** Debug distributed requests

---

### 187. Structured logging at scale

**Файл:** `internal/logger/logger.go`

**Текущее:** Есть zap logger.

**Задание:**
- Log levels strategy
- Correlation IDs
- Sampling для high-volume logs
- Log aggregation (ELK, Loki)

**Польза:** Production debugging

---

### 188. Metrics design

**Файл:** `internal/metrics/metrics.go`

**Текущее:** Есть базовые метрики.

**Задание:**
- RED method: Rate, Errors, Duration
- USE method: Utilization, Saturation, Errors
- Histogram buckets design
- Cardinality management

**Польза:** SRE best practices

---

### 189. SLO/SLI/SLA

**Файл:** (design doc)

**Задание:**
- Define SLIs для DownSum (latency, availability, error rate)
- Set SLOs (99.9% availability, p99 < 500ms)
- Error budgets
- Alerting based on burn rate

**Польза:** Reliability engineering

---

### 190. Alerting strategy

**Файл:** (design doc + prometheus rules)

**Задание:**
- Symptom-based vs cause-based alerts
- Alert fatigue prevention
- Runbooks
- PagerDuty/Opsgenie integration patterns

**Польза:** On-call effectiveness

---

## Уровень 22 — Kubernetes & Cloud Native

### 191. Kubernetes operators

**Файл:** (новый проект или design doc)

**Задание:**
- Custom Resource Definitions (CRDs)
- Controller pattern
- Reconciliation loop
- `kubebuilder` или `operator-sdk`

**Польза:** Kubernetes automation

---

### 192. Service mesh

**Файл:** (design doc)

**Задание:**
- Istio/Linkerd concepts
- Sidecar proxy pattern
- mTLS между сервисами
- Traffic management, canary deployments

**Польза:** Zero-trust networking

---

### 193. Horizontal Pod Autoscaler

**Файл:** Kubernetes manifests

**Задание:**
- CPU/Memory based scaling
- Custom metrics (Prometheus adapter)
- KEDA для event-driven scaling
- Scale-to-zero patterns

**Польза:** Cost optimization

---

### 194. Health checks design

**Файл:** `internal/handler/health.go`

**Текущее:** Есть базовый health endpoint.

**Задание:**
- Liveness vs Readiness vs Startup probes
- Dependency health checks
- Graceful shutdown + preStop hooks
- Health check cascading prevention

**Польза:** Reliable deployments

---

### 195. ConfigMaps & Secrets management

**Файл:** `internal/config/`

**Задание:**
- External Secrets Operator
- Vault integration
- Config reloading without restart
- Secrets rotation strategy

**Польза:** Secure configuration

---

## Уровень 23 — Lock-free & Memory Model

### 196. Go memory model

**Файл:** (теоретическое)

**Задание:**
- Happens-before relationships
- Synchronization points
- Data race definition
- `sync/atomic` guarantees

**Польза:** Correct concurrent code

---

### 197. atomic operations

**Файл:** `internal/service/` (оптимизация)

**Задание:**
- `atomic.Int64`, `atomic.Pointer` (Go 1.19+)
- `atomic.Value` для config reload
- Compare-and-swap (CAS)
- Когда atomic vs mutex

**Польза:** High-performance counters

---

### 198. Lock-free queue

**Файл:** `internal/tests/concurrency/` (пример)

**Задание:**
- Michael-Scott queue algorithm
- ABA problem
- `atomic.Pointer` для nodes
- Benchmark vs channel

**Польза:** Understanding lock-free

---

### 199. False sharing

**Файл:** `internal/tests/benchmarks/`

**Задание:**
- CPU cache lines (64 bytes)
- Padding для избежания false sharing
- `_ [64]byte` padding trick
- Benchmark показывающий разницу

**Польза:** Cache-friendly code

---

### 200. Memory barriers

**Файл:** (теоретическое)

**Задание:**
- Compiler vs hardware reordering
- `atomic` как memory barrier
- Sequential consistency vs relaxed ordering
- Почему Go не даёт relaxed atomics

**Польза:** Deep concurrency understanding

---

## Уровень 24 — Caching at Scale

### 201. Cache strategies

**Файл:** `internal/storage/cache.go`

**Текущее:** LRU cache.

**Задание:**
- Cache-aside vs Read-through vs Write-through
- Write-behind (async write)
- Refresh-ahead
- Выбрать стратегию для разных данных

**Польза:** Optimal caching

---

### 202. Distributed cache

**Файл:** (design doc + implementation)

**Задание:**
- Redis client (`go-redis/redis`)
- Connection pooling
- Pipelining
- Redis Cluster vs Sentinel

**Польза:** Scalable caching

---

### 203. Cache invalidation

**Файл:** `internal/storage/cache.go`

**Задание:**
- TTL-based vs event-based invalidation
- Cache stampede prevention (singleflight)
- Probabilistic early expiration
- Tag-based invalidation

**Польза:** Cache consistency

---

### 204. Multi-tier caching

**Файл:** `internal/storage/`

**Задание:**
- L1: in-memory (per-instance)
- L2: distributed (Redis)
- L3: CDN (for static)
- Cache hierarchy design

**Польза:** Optimized latency

---

### 205. Cache warming

**Файл:** `cmd/server/main.go`

**Задание:**
- Startup cache warming
- Lazy vs eager loading
- Background refresh
- Cold start mitigation

**Польза:** Consistent performance

---

## Уровень 25 — Message Queues

### 206. Kafka fundamentals

**Файл:** (design doc + integration)

**Задание:**
- Topics, partitions, consumer groups
- `segmentio/kafka-go` или `Shopify/sarama`
- Offset management
- Exactly-once semantics

**Польза:** Event streaming

---

### 207. Message ordering

**Файл:** (design doc)

**Задание:**
- Partition key design для ordering
- Out-of-order handling
- Sequence numbers
- Causal ordering

**Польза:** Correct event processing

---

### 208. Dead letter queues

**Файл:** `internal/worker/` (расширить)

**Задание:**
- DLQ для failed messages
- Retry policies
- DLQ monitoring и alerting
- Reprocessing strategy

**Польза:** Reliable processing

---

### 209. Backpressure handling

**Файл:** `internal/worker/pool.go`

**Задание:**
- Consumer lag monitoring
- Pause/resume consumption
- Rate limiting consumers
- Scaling consumers dynamically

**Польза:** Stable system under load

---

### 210. Event schema evolution

**Файл:** (design doc)

**Задание:**
- Schema registry (Confluent)
- Backward/forward compatibility
- Protobuf vs Avro vs JSON Schema
- Schema migration strategies

**Польза:** Safe evolution

---

## Уровень 26 — Security

### 211. Authentication patterns

**Файл:** `internal/middleware/auth.go`

**Текущее:** JWT + Google OAuth.

**Задание:**
- OAuth2 flows deep dive
- OIDC vs OAuth2
- Token refresh strategies
- Session management security

**Польза:** Secure auth

---

### 212. mTLS

**Файл:** `cmd/server/main.go`

**Задание:**
- Mutual TLS setup
- Certificate rotation
- Certificate pinning
- Service-to-service auth

**Польза:** Zero-trust security

---

### 213. Secrets management

**Файл:** `internal/config/`

**Задание:**
- HashiCorp Vault integration
- Dynamic secrets
- Secret rotation
- Encryption at rest

**Польза:** Secure secrets

---

### 214. Input validation & sanitization

**Файл:** `internal/handler/` (все handlers)

**Задание:**
- Input validation library (`go-playground/validator`)
- SQL injection prevention (parameterized queries)
- XSS prevention
- Rate limiting per user

**Польза:** Secure endpoints

---

### 215. Security headers & CORS

**Файл:** `internal/middleware/`

**Текущее:** Есть базовый CORS.

**Задание:**
- Content-Security-Policy
- X-Frame-Options, X-Content-Type-Options
- HSTS
- CORS configuration best practices

**Польза:** Browser security

---

## Уровень 27 — Technical Leadership

### 216. RFC/Design doc writing

**Файл:** `docs/` (создать)

**Задание:**
- RFC template
- Problem statement, proposed solution, alternatives
- Success metrics
- Написать RFC для одной из фич

**Польза:** Technical communication

---

### 217. Architecture Decision Records

**Файл:** `docs/adr/` (создать)

**Задание:**
- ADR template (context, decision, consequences)
- Documenting trade-offs
- Status: proposed/accepted/deprecated
- Создать 3 ADR для DownSum

**Польза:** Decision documentation

---

### 218. Code review guidelines

**Файл:** `docs/CONTRIBUTING.md`

**Задание:**
- Review checklist
- Constructive feedback guidelines
- Performance review points
- Security review points

**Польза:** Team quality

---

### 219. Technical debt management

**Файл:** (process doc)

**Задание:**
- Tech debt tracking
- Prioritization framework
- Refactoring strategies
- Boy Scout Rule

**Польза:** Sustainable codebase

---

### 220. Performance budgets

**Файл:** (process doc)

**Задание:**
- Define performance budgets (p99 latency, memory)
- CI/CD performance gates
- Performance regression detection
- Capacity planning

**Польза:** Consistent performance

---

# Ресурсы

- https://gobyexample.com/concurrency
- https://exercism.org/tracks/go/exercises
- https://github.com/tmrts/go-patterns

---

# Чеклист выполнения

## Часть 1: Проектные задания (1-10)

- [x] 1. Graceful Shutdown с drain ✅
- [ ] 2. Fan-in/Fan-out для RAG
- [ ] 3. Rate Limiter для embeddings
- [ ] 4. Priority Queue
- [ ] 5. sync.Map Cache
- [ ] 6. Parallel file loading
- [ ] 7. Map/Reduce summarization
- [ ] 8. Adaptive Semaphore
- [ ] 9. Event Bus
- [ ] 10. Deadlock Examples

## Часть 2: Slices & Maps (11-45)
- [ ] Уровень 1: Базовые (11-15)
- [ ] Уровень 2: Манипуляции (16-23)
- [ ] Уровень 3: Maps базовые (24-29)
- [ ] Уровень 4: Вложенные (30-32)
- [ ] Уровень 5: Concurrency (33-35)
- [ ] Уровень 6: Edge Cases (36-40)
- [ ] Уровень 7: Performance (41-45)

## Часть 3: Concurrency (46-85)
- [ ] Уровень 1: Базовые (46-50)
- [ ] Уровень 2: Fan-In/Out (51-55)
- [ ] Уровень 3: Расширенные (56-65)
- [ ] Уровень 4: Контекст (66-70)
- [ ] Уровень 5: Edge Cases (71-75)
- [ ] Уровень 6: Комбинированные (76-80)
- [ ] Уровень 7: Production (81-85)

## Часть 4: Go Fundamentals (86-135)
- [ ] Уровень 1: Interfaces (86-90)
- [ ] Уровень 2: Error Handling (91-95)
- [ ] Уровень 3: Structs & Memory (96-100)
- [ ] Уровень 4: defer, panic, recover (101-105)
- [ ] Уровень 5: Generics (106-110)
- [ ] Уровень 6: Standard Library (111-115)
- [ ] Уровень 7: HTTP & Networking (116-120)
- [ ] Уровень 8: Testing (121-125)
- [ ] Уровень 9: Database (126-130)
- [ ] Уровень 10: Design Patterns (131-135)

## Часть 5: Runtime, GC, Profiling & Advanced (136-165)
- [ ] Уровень 11: Go Runtime & Scheduler (136-140)
- [ ] Уровень 12: Garbage Collection (141-145)
- [ ] Уровень 13: Profiling & Debugging (146-150)
- [ ] Уровень 14: Reflection (151-155)
- [ ] Уровень 15: Build & Tooling (156-160)
- [ ] Уровень 16: Language Nuances (161-165)

## Часть 6: Staff/Principal Level (166-220)
- [ ] Уровень 17: System Design (166-170)
- [ ] Уровень 18: Go Internals Deep Dive (171-175)
- [ ] Уровень 19: Advanced Networking (176-180)
- [ ] Уровень 20: Distributed Patterns (181-185)
- [ ] Уровень 21: Observability (186-190)
- [ ] Уровень 22: Kubernetes & Cloud Native (191-195)
- [ ] Уровень 23: Lock-free & Memory Model (196-200)
- [ ] Уровень 24: Caching at Scale (201-205)
- [ ] Уровень 25: Message Queues (206-210)
- [ ] Уровень 26: Security (211-215)
- [ ] Уровень 27: Technical Leadership (216-220)

**Всего: 220 заданий**
