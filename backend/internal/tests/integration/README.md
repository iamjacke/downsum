# Integration Tests

This directory contains comprehensive integration tests for the DownSum backend application. These tests use real dependencies like databases, HTTP servers, and file I/O to validate end-to-end functionality.

## Test Files

### auth_integration_test.go
Tests the complete authentication flow with real database operations:
- OAuth2 login flow
- JWT token generation and validation
- Refresh token functionality
- Cookie security flags (HttpOnly, Secure, SameSite)
- User CRUD operations
- Concurrent user operations
- Database consistency

**Test Coverage:**
- `TestAuthIntegration_CompleteFlow` - Full auth flow from login to profile
- `TestAuthIntegration_RefreshTokenFlow` - Token refresh mechanism
- `TestAuthIntegration_CookieSecurityFlags` - Security settings validation
- `TestAuthIntegration_DatabaseOperations` - User database operations

### storage_integration_test.go
Tests storage layer with both local filesystem and cached storage:
- Local filesystem operations (create, read, update, delete)
- LRU cache behavior and eviction
- File listing and path handling
- Concurrent storage operations
- Error handling (read-only, invalid paths, cancellation)
- File system integrity

**Test Coverage:**
- `TestStorageIntegration_LocalStorage` - Basic storage operations
- `TestStorageIntegration_CachedStorage` - Cache hit/miss, eviction
- `TestStorageIntegration_PathHandling` - Various path formats
- `TestStorageIntegration_ErrorHandling` - Error scenarios
- `TestStorageIntegration_FileSystemIntegrity` - Consistency checks

### worker_pool_integration_test.go
Tests worker pool task processing with real dependencies:
- Task submission and execution
- Priority-based task ordering
- Concurrent task processing
- Database operations during task execution
- Retry logic with exponential backoff
- State management during processing
- Graceful shutdown behavior
- Error handling and panic recovery

**Test Coverage:**
- `TestWorkerPoolIntegration_BasicTaskProcessing` - Task execution basics
- `TestWorkerPoolIntegration_FetchTaskWithDatabase` - Database integration
- `TestWorkerPoolIntegration_StateManagement` - State transitions
- `TestWorkerPoolIntegration_GracefulShutdown` - Shutdown behavior
- `TestWorkerPoolIntegration_ErrorHandling` - Error scenarios

### subtitle_flow_integration_test.go
Tests the complete subtitle processing flow end-to-end:
- Subtitle fetch and download workflow
- HTTP endpoint integration
- Database state consistency
- Concurrent subtitle operations
- Error recovery mechanisms
- Storage failure handling

**Test Coverage:**
- `TestSubtitleFlowIntegration_EndToEnd` - Complete fetch → process → complete flow
- `TestSubtitleFlowIntegration_HTTPEndpoints` - HTTP handler integration
- `TestSubtitleFlowIntegration_DatabaseConsistency` - Concurrent operations
- `TestSubtitleFlowIntegration_ErrorRecovery` - Error handling and recovery

### summary_integration_test.go
Tests AI-powered summary generation with database integration:
- Summary CRUD operations
- Prompt template management
- Multi-language summary support
- Referential integrity (foreign keys)
- Concurrent summary operations
- Cascade delete behavior

**Test Coverage:**
- `TestSummaryIntegration_CRUDOperations` - Basic CRUD operations
- `TestSummaryIntegration_PromptTemplates` - Template management
- `TestSummaryIntegration_MultiLanguage` - Multi-language support
- `TestSummaryIntegration_RelationshipIntegrity` - Foreign key constraints
- `TestSummaryIntegration_ConcurrentOperations` - Concurrent access

## Running Tests

### Run All Integration Tests
```bash
cd backend
go test ./internal/tests/integration/... -v
```

### Run Specific Test File
```bash
cd backend
go test ./internal/tests/integration/auth_integration_test.go -v
```

### Run Specific Test Function
```bash
cd backend
go test ./internal/tests/integration -run TestAuthIntegration_CompleteFlow -v
```

### Run with Race Detector
```bash
cd backend
go test ./internal/tests/integration/... -race -v
```

### Run with Coverage
```bash
cd backend
go test ./internal/tests/integration/... -cover -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Test Requirements

### Environment Variables
Some tests require environment variables:
```bash
export JWT_SECRET="test-jwt-secret-key-must-be-32-characters-long!!"
export REFRESH_TOKEN_SECRET="test-refresh-secret-key-32-chars!!"
export ENV="DEV"
```

### Dependencies
- SQLite3 (for database tests)
- File system access (for storage tests)
- Network access (optional, for real YouTube API tests)

## Test Characteristics

### Database Tests
- Use temporary SQLite databases (`t.TempDir()`)
- Each test creates isolated database
- Schema initialized from SQL files
- Automatic cleanup after tests

### Storage Tests
- Use temporary directories
- Test both local and S3-compatible storage
- Verify file system consistency
- Test concurrent access patterns

### HTTP Tests
- Use `httptest` for in-process HTTP servers
- Test real HTTP handlers with full middleware stack
- Validate request/response formats
- Test error scenarios

### Worker Pool Tests
- Test real task processing with goroutines
- Validate concurrency and synchronization
- Test graceful shutdown behavior
- Verify retry logic and error handling

## Best Practices

1. **Isolation**: Each test uses isolated resources (temp DB, temp storage)
2. **Cleanup**: Use `t.TempDir()` and `defer` for automatic cleanup
3. **Timeouts**: Use context timeouts to prevent hanging tests
4. **Concurrency**: Test concurrent operations to catch race conditions
5. **Error Cases**: Test both happy path and error scenarios
6. **Real Dependencies**: Use real SQLite, real file I/O, real HTTP servers

## Continuous Integration

Integration tests are designed to run in CI environments:
- No external dependencies required (except SQLite)
- Self-contained with temporary resources
- Fast execution (most tests complete in < 5 seconds)
- Deterministic (no flaky tests)

## Troubleshooting

### Tests Fail with "database locked"
- Ensure previous test runs completed cleanup
- Check for abandoned database connections
- Run tests sequentially: `go test -p 1`

### Storage Tests Fail
- Verify write permissions in test directory
- Check disk space availability
- Ensure no file handle leaks

### Worker Pool Tests Timeout
- Increase timeout values for slower machines
- Check goroutine leaks with `-race` flag
- Verify proper cleanup in test teardown

## Future Enhancements

Planned additions:
- [ ] S3 storage integration tests (requires mock S3 or Localstack)
- [ ] OpenAI API integration tests (with mock server)
- [ ] Redis integration tests (for caching)
- [ ] Full E2E tests with real YouTube videos
- [ ] Performance benchmarks for critical paths
- [ ] Load testing for worker pool

## Contributing

When adding new integration tests:
1. Follow existing test structure and naming conventions
2. Use table-driven tests where appropriate
3. Test both success and error paths
4. Include concurrent operation tests
5. Document test purpose and coverage
6. Ensure tests are isolated and can run in parallel
