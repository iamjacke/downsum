# Codebase Concerns

**Analysis Date:** 2026-02-06

## Tech Debt

**Hardcoded Summary Generation Values:**
- Issue: `GenerateSummary()` uses hardcoded values instead of parameters
- Files: `backend/internal/service/summary_service.go` (lines ~143-149)
- Values hardcoded: Language="en", PromptTemplateID=1, RevisionNumber=1, StoragePath="", TokenCount=0, ProcessingTime=0
- Impact: Limits flexibility, makes testing harder
- Fix approach: Accept these as parameters or use config

**Legacy Summary Service Constructor:**
- Issue: `NewSummaryServiceLegacy()` still in use
- Files: `backend/internal/service/summary_service.go` (lines ~97-124)
- Impact: Maintains two code paths, increases maintenance burden
- Fix approach: Migrate all callers to new constructor, remove legacy

**Deprecated Subtitle Content Methods:**
- Issue: Old Python-based methods still exist
- Files: `backend/internal/service/subtitle_content_service.go` (lines ~231, ~300)
- Deprecated: `GetSubtitlePyOutputWithRetry()`, `downloadSubtitle()`
- Fix approach: Remove after confirming no usage

**Database Queries in Components:**
- Issue: Manual webhook signature validation duplicated
- Files: Multiple webhook endpoints may duplicate validation logic
- Fix approach: Create shared middleware or utility

## Known Bugs

**Race Condition in Subscription Updates:**
- Symptoms: UI shows stale state briefly after async operations
- Trigger: Fast navigation after status changes
- Files: State management in worker handlers
- Workaround: Polling eventually corrects state
- Fix: Add optimistic UI updates or real-time sync

**Skipped Test Due to Nil Mock:**
- Symptoms: Test skipped, reduces coverage
- Files: `backend/internal/service/subtitle_service_test.go` (line ~900)
- Cause: Nil YouTubeService mock causes panic
- Fix: Properly configure mock before test

## Security Considerations

**CORS Configuration:**
- Risk: Multiple localhost origins allowed, may be too permissive
- Files: `backend/internal/middleware/middleware.go` (lines ~108-114)
- Current mitigation: Only localhost origins, production should be stricter
- Recommendations: Environment-specific CORS config, validate production origins

**S3 Credentials in Logs:**
- Risk: S3 configuration errors may expose credential context
- Files: `backend/internal/app/s3.go` (lines ~25-29)
- Current mitigation: Only logs warnings, not actual credentials
- Recommendations: Use structured logging, ensure no credential leakage

**JWT Secret Validation:**
- Risk: No runtime validation of secret length
- Files: `backend/internal/utils/jwt.go`
- Current mitigation: Documentation states min 32 chars
- Recommendations: Add startup validation, fail fast if too short

## Performance Bottlenecks

**Large Service Files:**
- Problem: Several files exceed 800+ lines, harder to maintain
- Files:
  - `backend/internal/service/rag_summary_service.go` (1,662 lines)
  - `backend/internal/db/db.go` (1,288 lines)
  - `backend/internal/service/summary_service.go` (1,188 lines)
  - `backend/internal/app/app.go` (1,034 lines)
- Cause: Feature accumulation without refactoring
- Fix: Extract focused services, split by responsibility

**Subtitle Parsing Inefficiency:**
- Problem: Simple line-based chunking instead of proper SRT/VTT parser
- Files: `backend/internal/workflow/source/youtube.go` (lines ~157-187)
- Cause: TODO noted, incomplete implementation
- Fix: Implement proper SRT/VTT parser with timestamp handling

**Global Singleton Pattern:**
- Problem: Activity singleton with RWMutex may bottleneck
- Files: `backend/internal/workflow/activities/activities.go` (lines ~48-62)
- Cause: Shared state across requests
- Fix: Consider request-scoped instances or finer-grained locking

## Fragile Areas

**Mock-based Test Fragility:**
- Why fragile: Mocks use `panic()` for unset return values
- Files: All files in `backend/internal/mocks/` (53 panic instances)
- Common failures: Tests crash if mock not properly configured
- Safe modification: Always verify mock setup before assertions
- Fix: Configure default returns or use safer mock patterns

**Middleware Order Dependency:**
- Why fragile: Middleware must execute in specific order
- Files: `backend/internal/app/routes.go`
- Common failures: Auth before logging may miss request info
- Safe modification: Document order requirements, add tests

**State Machine Transitions:**
- Why fragile: Invalid transitions could corrupt data
- Files: `backend/internal/service/state.go`
- Common failures: Concurrent updates may race
- Safe modification: Use database transactions, add validation

## Scaling Limits

**SQLite Concurrency:**
- Current capacity: Single-writer, suitable for moderate load
- Limit: High write concurrency may bottleneck
- Symptoms: Write contention, slow inserts
- Scaling path: PostgreSQL migration for production scale

**Worker Pool Size:**
- Current capacity: Default 5 workers
- Limit: CPU-bound tasks may saturate
- Scaling path: Make configurable, auto-scale based on load

## Dependencies at Risk

**Deprecated YouTube API:**
- Risk: Watch Later API deprecated by YouTube in 2016
- Files: `backend/internal/service/playlist_service.go` (lines ~209, ~245)
- Impact: Feature may not work
- Migration plan: Remove or find alternative

## Missing Critical Features

**Rate Limiting Not Implemented:**
- Problem: `RateLimit()` function has empty implementation
- Files: `backend/internal/middleware/middleware.go` (line ~95)
- Blocks: Production readiness, abuse prevention
- Fix: Implement using golang.org/x/time/rate

**RAG Query Stub:**
- Problem: `QueryNotebook()` returns placeholder "TODO: Implement"
- Files: `backend/internal/workflow/workflows/notebook.go` (lines ~165-170)
- Blocks: Notebook search functionality
- Fix: Implement using existing HybridSearchService

## Test Coverage Gaps

**Admin Endpoints:**
- What's not tested: `backend/internal/handler/admin_handler.go`
- Risk: Admin operations could break unnoticed
- Priority: Medium
- Difficulty: Requires auth mock setup

**Workflow Integration:**
- What's not tested: Full workflow execution paths
- Risk: Multi-step workflows may fail
- Priority: High
- Difficulty: Complex setup, multiple service mocks

**Error Recovery Paths:**
- What's not tested: Circuit breaker, retry logic edge cases
- Risk: Failure handling may not work as expected
- Priority: Medium
- Difficulty: Requires fault injection

## Documentation Gaps

**Workflow System:**
- What's missing: Architecture docs for go-workflows integration
- Files: `backend/internal/workflow/`
- Impact: Hard to understand workflow lifecycle

**RAG Pipeline:**
- What's missing: Detailed docs on chunking, embedding, search
- Files: `backend/internal/service/rag_*.go`
- Impact: Difficult to tune or debug RAG behavior

---

*Concerns audit: 2026-02-06*
*Update as issues are fixed or new ones discovered*
