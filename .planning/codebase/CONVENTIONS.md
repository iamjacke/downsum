# Coding Conventions

**Analysis Date:** 2026-02-06

## Naming Patterns

**Files:**
- Go services: `{name}_service.go` - `subtitle_service.go`
- Go handlers: `{name}_handler.go` - `subtitle_handler.go`
- Go repositories: `{name}_repository.go` - `notebook_repository.go`
- Go tests: `{name}_test.go` - `subtitle_handler_test.go`
- Integration tests: `{name}_integration_test.go`
- Migrations: `{number}_{description}.sql` - `000001_create_subtitles_table.sql`
- TypeScript hooks: `use-{name}.ts` - `use-browser-tabs.ts`
- React components: `{PascalCase}.tsx` - `SubtitleViewer.tsx`

**Functions:**
- Go exported: `PascalCase` - `GetSubtitle`, `CreateSummary`
- Go private: `camelCase` - `parseResponse`, `validateInput`
- TypeScript: `camelCase` - `fetchSubtitles`
- React hooks: `useCamelCase` - `useBrowserTabs`
- Event handlers: `handle{Action}` - `handleRefresh`, `handleClose`

**Variables:**
- Go local: `camelCase` - `videoID`, `subtitle`
- Go constants: `PascalCase` - `PriorityLow`, `PriorityHigh`
- TypeScript: `camelCase` - `isLoading`, `currentTab`
- Constants: `UPPER_CASE` - `API_BASE_URL`

**Types:**
- Go interfaces: `{Name}` or `{Name}Interface` - `SubtitleRepository`
- Go structs: `PascalCase` - `SubtitleHandler`, `SummaryService`
- TypeScript interfaces: `PascalCase` - `BrowserTab`, `AuthState`
- TypeScript types: `PascalCase` - `UseBrowserTabsReturn`

## Code Style

**Formatting:**
- Go: gofmt enforced via `just fmt-backend`
- TypeScript: 2 space indentation
- Line length: No hard limit, typical 100-120 chars

**Linting:**
- Go: golangci-lint with 8 linters - `backend/.golangci.yml`
  - govet, staticcheck, errcheck, unparam
  - unused, gocritic, revive, prealloc
- TypeScript: strict mode enabled - `frontend/tsconfig.json`

**Semicolons:**
- Go: None (Go style)
- TypeScript: Required

**Quotes:**
- Go: Double quotes for strings, backticks for raw
- TypeScript: Double quotes

## Import Organization

**Go Order:**
1. Standard library
2. External packages
3. Internal packages

**Go Grouping:**
- Blank line between groups
- goimports handles automatically

**TypeScript Order:**
1. React/framework imports
2. External packages
3. Internal modules
4. Relative imports
5. Type imports

## Error Handling

**Go Patterns:**
- Return `(result, error)` tuples
- Wrap errors with context: `fmt.Errorf("failed to X: %w", err)`
- Check errors immediately after call
- Use custom error types in `backend/internal/errors/`

**Error Types:**
- `ErrNotFound` - Resource not found
- `ErrValidation` - Input validation failed
- `ErrUnauthorized` - Authentication failed

**Logging:**
- Use zap structured logger
- Never use `fmt.Println` or `log.Println`
- Log with context: `logger.Error("failed to fetch", zap.String("videoID", id))`

## Logging

**Framework:**
- Go: Zap structured logger - `backend/internal/logger/logger.go`
- Levels: debug, info, warn, error

**Patterns:**
- Structured logging with context fields
- Log at service boundaries
- Include request ID in logs
- Example: `logger.Info("fetching subtitle", zap.String("videoID", id))`

## Comments

**When to Comment:**
- Explain why, not what
- Document business logic and edge cases
- Package-level comments required

**Go Doc:**
- Required for exported functions
- Format:
  ```go
  // GetSubtitle retrieves a subtitle by video ID.
  //
  // Returns ErrNotFound if subtitle doesn't exist.
  func (s *SubtitleService) GetSubtitle(ctx context.Context, id string) (*model.Subtitle, error)
  ```

**Struct Comments:**
- Above struct definition
- Explain purpose and usage

**TODO Comments:**
- Format: `// TODO: description`
- Include context for deferred work

## Function Design

**Size:**
- Keep under 50 lines when possible
- Extract helpers for complex logic

**Parameters:**
- First parameter: `context.Context` for I/O operations
- Max 3-4 parameters, use options struct for more
- Pointer receivers for methods that modify state

**Return Values:**
- Always return error as last value
- Use named returns sparingly
- Return early for guard clauses

## Module Design

**Exports:**
- Interfaces in `interfaces.go` or same file as implementation
- Keep public API minimal
- Use internal/ for private packages

**Dependency Injection:**
- Constructor injection via App struct
- Services receive interfaces, not concrete types
- Enables testing with mocks

**Package Structure:**
- One concern per package
- Avoid circular dependencies
- Use interfaces at package boundaries

---

*Convention analysis: 2026-02-06*
*Update when patterns change*
