# Testing Patterns

**Analysis Date:** 2026-02-06

## Test Framework

**Go Backend:**
- Runner: Native Go `testing` package
- Assertion: `github.com/stretchr/testify` (assert, require)
- Mocking: `github.com/stretchr/testify/mock`
- Mock generation: mockery - `backend/.mockery.yaml`
- Config: `backend/.golangci.yml`

**Frontend:**
- Runner: Vitest - `frontend/vitest.config.ts`
- Setup: `frontend/test/setup.ts`
- Rendering: `@testing-library/react`
- User events: `@testing-library/user-event`
- Coverage: V8 provider

**Run Commands:**
```bash
# Go - all tests
cd backend && go test ./...

# Go - specific package
cd backend && go test ./internal/handler -v

# Go - specific test
cd backend && go test ./internal/handler -run TestAuthHandler

# Go - integration tests
cd backend && go test -tags=integration ./...

# Go - benchmarks
cd backend && go test ./internal/tests/benchmarks -bench=. -benchmem

# Frontend - all tests
cd frontend && npm test

# Frontend - coverage
cd frontend && npm run test:coverage
```

## Test File Organization

**Go Location:**
- Unit tests: Same package - `{name}_test.go`
- Integration: `backend/internal/tests/integration/{name}_integration_test.go`
- E2E: `backend/internal/tests/e2e/{name}_test.go`
- Benchmarks: `backend/internal/tests/benchmarks/{name}_benchmark_test.go`

**Frontend Location:**
- Hook tests: `frontend/hooks/{name}.test.ts`
- Component tests: `frontend/components/{Name}.test.tsx`

**File Counts:**
- Go test files: 58 total
- Integration tests: 7 files
- Frontend tests: 3 files

**Structure:**
```
backend/internal/
  handler/
    subtitle_handler.go
    subtitle_handler_test.go     # Unit test
  service/
    subtitle_service.go
    subtitle_service_test.go     # Unit test
  tests/
    integration/                  # Integration tests
    e2e/                         # End-to-end tests
    benchmarks/                  # Performance tests
```

## Test Structure

**Go Unit Test Pattern:**
```go
func TestGetSubtitle(t *testing.T) {
    // Arrange
    mock := &MockSubtitleRepository{}
    mock.On("GetByID", mock.Anything, "abc123").Return(&model.Subtitle{}, nil)
    service := NewSubtitleService(mock, logger)

    // Act
    result, err := service.GetSubtitle(ctx, "abc123")

    // Assert
    require.NoError(t, err)
    assert.NotNil(t, result)
    mock.AssertExpectations(t)
}
```

**Go Integration Test Pattern:**
```go
//go:build integration

func TestIntegrationWorkerPool(t *testing.T) {
    logger := TestLogger(t)
    pool := worker.NewPool(logger, 2)
    pool.Start()
    defer pool.GracefulStop()

    // Test implementation
}
```

**Frontend Test Pattern:**
```typescript
describe("ComponentName", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("should render correctly", () => {
    render(<Component />);
    expect(screen.getByText("text")).toBeInTheDocument();
  });

  it("should handle user interaction", async () => {
    const user = userEvent.setup();
    render(<Component />);
    await user.click(screen.getByRole("button"));
    await waitFor(() => {
      expect(screen.getByText("updated")).toBeInTheDocument();
    });
  });
});
```

## Mocking

**Go Framework:**
- Tool: mockery for auto-generation
- Config: `backend/.mockery.yaml`
- Output: `backend/internal/mocks/`

**Go Patterns:**
```go
// Mock setup
mock := &mocks.MockSubtitleRepository{}
mock.On("GetByID", mock.Anything, "id").Return(nil, nil)

// Verify calls
mock.AssertCalled(t, "GetByID", mock.Anything, "id")
mock.AssertExpectations(t)
```

**What to Mock:**
- External APIs (OpenAI, YouTube)
- Database repositories
- File system operations
- Time/dates

**What NOT to Mock:**
- Pure functions
- Simple utilities
- Internal business logic

**Frontend Mocking:**
```typescript
vi.mock("../lib/api-client", () => ({
  fetchSubtitles: vi.fn(),
}));

const mockFetch = vi.mocked(fetchSubtitles);
mockFetch.mockResolvedValue({ data: [] });
```

## Fixtures and Factories

**Go Test Data:**
```go
func createTestSubtitle(overrides ...func(*model.Subtitle)) *model.Subtitle {
    s := &model.Subtitle{
        VideoID: "test-id",
        Title:   "Test Video",
        Status:  "completed",
    }
    for _, override := range overrides {
        override(s)
    }
    return s
}
```

**Location:**
- Inline factories in test files
- Shared fixtures in `tests/fixtures/` (if needed)

## Coverage

**Go Requirements:**
- No enforced target
- Run with: `go test -cover ./...`

**Frontend Requirements:**
- Goals: 80% statements, 75% branches, 85% functions
- Config: `frontend/vitest.config.ts`
- Reporters: text, json, html

**View Coverage:**
```bash
# Go
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Frontend
npm run test:coverage
open coverage/index.html
```

## Test Types

**Unit Tests:**
- Scope: Single function/method in isolation
- Mocking: All external dependencies
- Speed: < 100ms per test
- Build tag: None (default)

**Integration Tests:**
- Scope: Multiple modules together
- Mocking: External services only
- Build tag: `//go:build integration`
- Location: `backend/internal/tests/integration/`

**E2E Tests:**
- Scope: Full HTTP request/response cycle
- Setup: `httptest.NewServer()`
- Build tag: `//go:build integration`
- Location: `backend/internal/tests/e2e/`

**Benchmarks:**
- Scope: Performance measurement
- Pattern: `func Benchmark{Name}(b *testing.B)`
- Location: `backend/internal/tests/benchmarks/`

## Common Patterns

**Async Testing (Go):**
```go
done := make(chan struct{})
go func() {
    result := asyncOperation()
    assert.Equal(t, expected, result)
    close(done)
}()
select {
case <-done:
case <-time.After(5 * time.Second):
    t.Fatal("timeout")
}
```

**Error Testing (Go):**
```go
_, err := service.GetSubtitle(ctx, "invalid")
require.Error(t, err)
assert.ErrorIs(t, err, ErrNotFound)
```

**Async Testing (Frontend):**
```typescript
it("handles async state", async () => {
  render(<Component />);
  await waitFor(() => {
    expect(screen.getByText("loaded")).toBeInTheDocument();
  });
});
```

**Table-Driven Tests (Go):**
```go
tests := []struct {
    name    string
    input   string
    want    string
    wantErr bool
}{
    {"valid input", "abc", "ABC", false},
    {"empty input", "", "", true},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        got, err := process(tt.input)
        if tt.wantErr {
            require.Error(t, err)
            return
        }
        require.NoError(t, err)
        assert.Equal(t, tt.want, got)
    })
}
```

---

*Testing analysis: 2026-02-06*
*Update when test patterns change*
