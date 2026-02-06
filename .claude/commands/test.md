# Test Command

Run tests for the DownSum project based on what files have changed.

## Steps

1. **Detect changed files**
   - Run `git diff --name-only HEAD` to see uncommitted changes
   - Run `git diff --name-only HEAD~1` to see recent commits

2. **Run appropriate tests**

   **If Go files changed (backend/):**
   ```bash
   cd backend && go test ./... -v
   ```

   **If specific packages changed:**
   - `internal/handler/` → `go test ./internal/handler -v`
   - `internal/service/` → `go test ./internal/service -v`
   - `internal/worker/` → `go test ./internal/worker -v`

   **If TypeScript files changed (frontend/):**
   ```bash
   cd frontend && npm test
   ```

   **If Python files changed (scripts/):**
   ```bash
   cd scripts && python -m pytest (if tests exist)
   ```

3. **Report results**
   - Show test summary
   - Highlight any failures
   - Suggest fixes if tests fail

## Quick Commands
- All Go tests: `cd backend && go test ./...`
- Go tests with race detection: `cd backend && go test -race ./...`
- Go benchmarks: `cd backend && go test ./internal/tests/benchmarks -bench=. -benchmem`
